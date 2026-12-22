package pairing

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	ErrUnknownDevice          = errors.New("unknown device")
	ErrUnknownInvitation      = errors.New("unknown invitation")
	ErrUnknownRequest         = errors.New("unknown replacement request")
	ErrUnknownRecoveryLink    = errors.New("unknown recovery link")
	ErrUnknownRecoveryRequest = errors.New("unknown recovery request")
	ErrRecoveryLinkExpired    = errors.New("recovery link expired")
	ErrRecoveryLinkUsed       = errors.New("recovery link already used")
	ErrPairingConflict        = errors.New("pairing state conflict")
	ErrNotAuthorized          = errors.New("device is not authorized for this operation")
)

const (
	MinRecoveryLinkTTL = time.Minute
	MaxRecoveryLinkTTL = 24 * time.Hour
)

type Device struct {
	ID        string     `json:"id"`
	PublicKey []byte     `json:"publicKey"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"createdAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
}

type Invitation struct {
	ID      string `json:"id"`
	OwnerID string `json:"ownerId"`
	// EverPaired keeps post-replacement claims behind the owner's approval.
	EverPaired bool      `json:"everPaired"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Pairing struct {
	ID        string    `json:"id"`
	OwnerID   string    `json:"ownerId"`
	BackupID  string    `json:"backupId"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ReplacementRequest struct {
	ID            string    `json:"id"`
	InvitationID  string    `json:"invitationId"`
	OwnerID       string    `json:"ownerId"`
	CurrentBackup string    `json:"currentBackupId"`
	CandidateID   string    `json:"candidateId"`
	State         string    `json:"state"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type RecoveryLink struct {
	PairingID string    `json:"pairingId"`
	BackupID  string    `json:"backupDeviceId"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	Used      bool      `json:"used"`
	RequestID string    `json:"requestId,omitempty"`
}

type RecoveryRequest struct {
	ID                 string    `json:"id"`
	PairingID          string    `json:"pairingId"`
	BackupID           string    `json:"backupDeviceId"`
	OldPrimaryID       string    `json:"oldPrimaryDeviceId"`
	CandidateID        string    `json:"candidateDeviceId"`
	CandidateName      string    `json:"candidateDeviceName"`
	CandidateCreatedAt time.Time `json:"candidateDeviceCreatedAt"`
	State              string    `json:"state"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
	NewPairingID       string    `json:"newPairingId,omitempty"`
}

type state struct {
	Devices          map[string]Device             `json:"devices"`
	Invitations      map[string]Invitation         `json:"invitations"`
	Pairings         map[string]Pairing            `json:"pairings"`
	Replacements     map[string]ReplacementRequest `json:"replacements"`
	RecoveryLinks    map[string]RecoveryLink       `json:"recoveryLinks"`
	RecoveryRequests map[string]RecoveryRequest    `json:"recoveryRequests"`
	SeenNonces       map[string]int64              `json:"seenNonces"`
}

func emptyState() state {
	return state{
		Devices:          make(map[string]Device),
		Invitations:      make(map[string]Invitation),
		Pairings:         make(map[string]Pairing),
		Replacements:     make(map[string]ReplacementRequest),
		RecoveryLinks:    make(map[string]RecoveryLink),
		RecoveryRequests: make(map[string]RecoveryRequest),
		SeenNonces:       make(map[string]int64),
	}
}

type Store struct {
	mu   sync.RWMutex
	path string
	data state
}

func OpenStore(path string) (*Store, error) {
	store := &Store{path: path, data: emptyState()}
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read pairing state: %w", err)
	}
	if err := json.Unmarshal(contents, &store.data); err != nil {
		return nil, fmt.Errorf("decode pairing state: %w", err)
	}
	ensureMaps(&store.data)
	return store, nil
}

func ensureMaps(data *state) {
	if data.Devices == nil {
		data.Devices = make(map[string]Device)
	}
	if data.Invitations == nil {
		data.Invitations = make(map[string]Invitation)
	}
	if data.Pairings == nil {
		data.Pairings = make(map[string]Pairing)
	}
	if data.Replacements == nil {
		data.Replacements = make(map[string]ReplacementRequest)
	}
	if data.RecoveryLinks == nil {
		data.RecoveryLinks = make(map[string]RecoveryLink)
	}
	if data.RecoveryRequests == nil {
		data.RecoveryRequests = make(map[string]RecoveryRequest)
	}
	if data.SeenNonces == nil {
		data.SeenNonces = make(map[string]int64)
	}
}

func (s *Store) RegisterDevice(publicKey []byte, name string) (Device, error) {
	if len(publicKey) == 0 {
		return Device{}, errors.New("public key is required")
	}
	fingerprint := sha256.Sum256(publicKey)
	device := Device{
		ID:        hex.EncodeToString(fingerprint[:]),
		PublicKey: append([]byte(nil), publicKey...),
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	err := s.update(func(next *state) error {
		if existing, ok := next.Devices[device.ID]; ok {
			device = existing
			return nil
		}
		next.Devices[device.ID] = device
		return nil
	})
	return device, err
}

func (s *Store) Device(id string) (Device, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	device, ok := s.data.Devices[id]
	return device, ok
}

func (s *Store) DeviceActive(id string) (Device, bool) {
	device, ok := s.Device(id)
	return device, ok && device.RevokedAt == nil
}

func (s *Store) CreateInvitation(ownerID string) (Invitation, error) {
	if _, ok := s.DeviceActive(ownerID); !ok {
		return Invitation{}, ErrUnknownDevice
	}
	id, err := randomID(24)
	if err != nil {
		return Invitation{}, err
	}
	var invitation Invitation
	err = s.update(func(next *state) error {
		for _, existing := range next.Invitations {
			if existing.OwnerID == ownerID {
				invitation = existing
				return nil
			}
		}
		invitation = Invitation{ID: id, OwnerID: ownerID, CreatedAt: time.Now().UTC()}
		next.Invitations[invitation.ID] = invitation
		return nil
	})
	return invitation, err
}

type ClaimResult struct {
	Pairing   *Pairing            `json:"pairing,omitempty"`
	Request   *ReplacementRequest `json:"replacementRequest,omitempty"`
	NextState string              `json:"state"`
}

func (s *Store) Claim(invitationID, candidateID string) (ClaimResult, error) {
	if _, ok := s.DeviceActive(candidateID); !ok {
		return ClaimResult{}, ErrUnknownDevice
	}
	pairingID, err := randomID(18)
	if err != nil {
		return ClaimResult{}, err
	}
	requestID, err := randomID(18)
	if err != nil {
		return ClaimResult{}, err
	}
	var result ClaimResult
	err = s.update(func(next *state) error {
		invitation, ok := next.Invitations[invitationID]
		if !ok {
			return ErrUnknownInvitation
		}
		if invitation.OwnerID == candidateID {
			return ErrPairingConflict
		}
		if active := activePair(next, invitation.OwnerID); active != nil {
			for _, request := range next.Replacements {
				if request.InvitationID == invitationID &&
					request.CandidateID == candidateID &&
					(request.State == "pending_backup" || request.State == "awaiting_owner") {
					copy := request
					result = ClaimResult{Request: &copy, NextState: request.State}
					return nil
				}
			}
			now := time.Now().UTC()
			request := ReplacementRequest{
				ID:            requestID,
				InvitationID:  invitationID,
				OwnerID:       invitation.OwnerID,
				CurrentBackup: active.BackupID,
				CandidateID:   candidateID,
				State:         "pending_backup",
				CreatedAt:     now,
				UpdatedAt:     now,
			}
			next.Replacements[request.ID] = request
			copy := request
			result = ClaimResult{Request: &copy, NextState: request.State}
			return nil
		}
		if invitation.EverPaired {
			now := time.Now().UTC()
			request := ReplacementRequest{
				ID:           requestID,
				InvitationID: invitationID,
				OwnerID:      invitation.OwnerID,
				CandidateID:  candidateID,
				State:        "awaiting_owner",
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			next.Replacements[request.ID] = request
			copy := request
			result = ClaimResult{Request: &copy, NextState: request.State}
			return nil
		}
		now := time.Now().UTC()
		pairing := Pairing{
			ID:        pairingID,
			OwnerID:   invitation.OwnerID,
			BackupID:  candidateID,
			State:     "active",
			CreatedAt: now,
			UpdatedAt: now,
		}
		next.Pairings[pairing.ID] = pairing
		invitation.EverPaired = true
		next.Invitations[invitation.ID] = invitation
		copy := pairing
		result = ClaimResult{Pairing: &copy, NextState: pairing.State}
		return nil
	})
	return result, err
}

func (s *Store) DecideReplacement(requestID, backupID string, terminate bool) (ReplacementRequest, error) {
	var updated ReplacementRequest
	err := s.update(func(next *state) error {
		request, ok := next.Replacements[requestID]
		if !ok {
			return ErrUnknownRequest
		}
		if request.CurrentBackup != backupID || request.State != "pending_backup" {
			return ErrNotAuthorized
		}
		now := time.Now().UTC()
		if !terminate {
			request.State = "rejected"
		} else {
			active := activePair(next, request.OwnerID)
			if active == nil || active.BackupID != backupID {
				return ErrPairingConflict
			}
			active.State = "terminated"
			active.UpdatedAt = now
			next.Pairings[active.ID] = *active
			request.State = "awaiting_owner"
		}
		request.UpdatedAt = now
		next.Replacements[requestID] = request
		updated = request
		return nil
	})
	return updated, err
}

func (s *Store) ApproveReplacement(requestID, ownerID string, approve bool) (Pairing, error) {
	pairingID, err := randomID(18)
	if err != nil {
		return Pairing{}, err
	}
	var newPairing Pairing
	err = s.update(func(next *state) error {
		request, ok := next.Replacements[requestID]
		if !ok {
			return ErrUnknownRequest
		}
		if request.OwnerID != ownerID || request.State != "awaiting_owner" {
			return ErrNotAuthorized
		}
		if activePair(next, ownerID) != nil {
			return ErrPairingConflict
		}
		now := time.Now().UTC()
		if !approve {
			request.State = "denied"
			request.UpdatedAt = now
			next.Replacements[requestID] = request
			return nil
		}
		if _, ok := next.Devices[request.CandidateID]; !ok ||
			next.Devices[request.CandidateID].RevokedAt != nil {
			return ErrPairingConflict
		}
		newPairing = Pairing{
			ID:        pairingID,
			OwnerID:   ownerID,
			BackupID:  request.CandidateID,
			State:     "active",
			CreatedAt: now,
			UpdatedAt: now,
		}
		next.Pairings[newPairing.ID] = newPairing
		request.State = "approved"
		request.UpdatedAt = now
		next.Replacements[requestID] = request
		return nil
	})
	return newPairing, err
}

func (s *Store) PendingReplacements(deviceID string) []ReplacementRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pending := make([]ReplacementRequest, 0)
	for _, request := range s.data.Replacements {
		if request.CurrentBackup == deviceID && request.State == "pending_backup" ||
			request.OwnerID == deviceID && request.State == "awaiting_owner" {
			pending = append(pending, request)
		}
	}
	return pending
}

func (s *Store) CreateRecoveryLink(pairingID, backupID string, ttl time.Duration) (RecoveryLink, string, error) {
	if ttl < MinRecoveryLinkTTL || ttl > MaxRecoveryLinkTTL {
		return RecoveryLink{}, "", errors.New("recovery link lifetime is outside the allowed range")
	}
	randomToken := make([]byte, 32)
	if _, err := rand.Read(randomToken); err != nil {
		return RecoveryLink{}, "", fmt.Errorf("generate recovery token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(randomToken)
	tokenHash := recoveryTokenHash(token)
	now := time.Now().UTC()
	link := RecoveryLink{
		PairingID: pairingID,
		BackupID:  backupID,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}
	err := s.update(func(next *state) error {
		pair, ok := next.Pairings[pairingID]
		if !ok || pair.State != "active" || pair.BackupID != backupID {
			return ErrNotAuthorized
		}
		for _, request := range next.RecoveryRequests {
			if request.PairingID == pairingID && request.State == "pending" {
				return ErrPairingConflict
			}
		}
		for key, existing := range next.RecoveryLinks {
			if existing.PairingID == pairingID {
				delete(next.RecoveryLinks, key)
			}
		}
		next.RecoveryLinks[tokenHash] = link
		return nil
	})
	return link, token, err
}

func (s *Store) SubmitRecoveryRequest(token, candidateID string) (RecoveryRequest, error) {
	if _, ok := s.DeviceActive(candidateID); !ok {
		return RecoveryRequest{}, ErrUnknownDevice
	}
	requestID, err := randomID(18)
	if err != nil {
		return RecoveryRequest{}, err
	}
	tokenHash := recoveryTokenHash(token)
	var request RecoveryRequest
	err = s.update(func(next *state) error {
		link, ok := next.RecoveryLinks[tokenHash]
		if !ok {
			return ErrUnknownRecoveryLink
		}
		if time.Now().UTC().After(link.ExpiresAt) {
			return ErrRecoveryLinkExpired
		}
		if link.Used {
			if existing, exists := next.RecoveryRequests[link.RequestID]; exists &&
				existing.CandidateID == candidateID && existing.State == "pending" {
				request = existing
				return nil
			}
			return ErrRecoveryLinkUsed
		}
		pair, exists := next.Pairings[link.PairingID]
		if !exists || pair.State != "active" || pair.BackupID != link.BackupID {
			return ErrPairingConflict
		}
		if candidateID == pair.OwnerID || candidateID == pair.BackupID || activeParticipant(next, candidateID) {
			return ErrPairingConflict
		}
		for _, existing := range next.RecoveryRequests {
			if existing.PairingID == pair.ID && existing.State == "pending" {
				return ErrPairingConflict
			}
		}
		now := time.Now().UTC()
		request = RecoveryRequest{
			ID:                 requestID,
			PairingID:          pair.ID,
			BackupID:           pair.BackupID,
			OldPrimaryID:       pair.OwnerID,
			CandidateID:        candidateID,
			CandidateName:      next.Devices[candidateID].Name,
			CandidateCreatedAt: next.Devices[candidateID].CreatedAt,
			State:              "pending",
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		link.Used = true
		link.RequestID = request.ID
		next.RecoveryLinks[tokenHash] = link
		next.RecoveryRequests[request.ID] = request
		return nil
	})
	return request, err
}

func (s *Store) PendingRecoveries(backupID string) []RecoveryRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pending := make([]RecoveryRequest, 0)
	for _, request := range s.data.RecoveryRequests {
		pair, ok := s.data.Pairings[request.PairingID]
		if request.BackupID == backupID && request.State == "pending" &&
			ok && pair.State == "active" && pair.BackupID == backupID {
			pending = append(pending, request)
		}
	}
	return pending
}

func (s *Store) DecideRecovery(requestID, backupID string, approve bool) (RecoveryRequest, *Pairing, error) {
	var updated RecoveryRequest
	var activated *Pairing
	err := s.update(func(next *state) error {
		request, ok := next.RecoveryRequests[requestID]
		if !ok {
			return ErrUnknownRecoveryRequest
		}
		if request.BackupID != backupID {
			return ErrNotAuthorized
		}
		if request.State == "approved" && approve {
			pairing, exists := next.Pairings[request.NewPairingID]
			if !exists || pairing.State != "active" || pairing.OwnerID != request.CandidateID ||
				pairing.BackupID != backupID {
				return ErrPairingConflict
			}
			updated = request
			activated = &pairing
			return nil
		}
		if request.State == "rejected" && !approve {
			updated = request
			return nil
		}
		if request.State != "pending" {
			return ErrNotAuthorized
		}
		oldPair, ok := next.Pairings[request.PairingID]
		if !ok || oldPair.State != "active" || oldPair.OwnerID != request.OldPrimaryID ||
			oldPair.BackupID != backupID {
			return ErrPairingConflict
		}
		now := time.Now().UTC()
		if !approve {
			request.State = "rejected"
			request.UpdatedAt = now
			next.RecoveryRequests[request.ID] = request
			updated = request
			return nil
		}
		newDevice, ok := next.Devices[request.CandidateID]
		if !ok || newDevice.RevokedAt != nil || activeParticipant(next, newDevice.ID) {
			return ErrPairingConflict
		}
		oldDevice, ok := next.Devices[request.OldPrimaryID]
		if !ok || oldDevice.RevokedAt != nil {
			return ErrPairingConflict
		}
		invitationFound := false
		for id, invitation := range next.Invitations {
			if invitation.OwnerID == request.OldPrimaryID {
				invitation.OwnerID = newDevice.ID
				invitation.EverPaired = true
				next.Invitations[id] = invitation
				invitationFound = true
			}
		}
		if !invitationFound {
			return ErrPairingConflict
		}
		newPairingID, err := randomID(18)
		if err != nil {
			return err
		}

		oldPair.State = "recovered"
		oldPair.UpdatedAt = now
		next.Pairings[oldPair.ID] = oldPair
		newPairing := Pairing{
			ID:        newPairingID,
			OwnerID:   newDevice.ID,
			BackupID:  backupID,
			State:     "active",
			CreatedAt: now,
			UpdatedAt: now,
		}
		next.Pairings[newPairing.ID] = newPairing
		oldDevice.RevokedAt = &now
		next.Devices[oldDevice.ID] = oldDevice
		request.State = "approved"
		request.NewPairingID = newPairing.ID
		request.UpdatedAt = now
		next.RecoveryRequests[request.ID] = request
		for hash, link := range next.RecoveryLinks {
			if link.RequestID == request.ID {
				link.Used = true
				next.RecoveryLinks[hash] = link
			}
		}
		updated = request
		activated = &newPairing
		return nil
	})
	return updated, activated, err
}

func (s *Store) Pairing(id string) (Pairing, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pairing, ok := s.data.Pairings[id]
	return pairing, ok
}

func (s *Store) OtherParticipant(pairingID, deviceID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pair, ok := s.data.Pairings[pairingID]
	if !ok || pair.State != "active" {
		return "", false
	}
	if pair.OwnerID == deviceID {
		return pair.BackupID, true
	}
	if pair.BackupID == deviceID {
		return pair.OwnerID, true
	}
	return "", false
}

func (s *Store) ConsumeNonce(deviceID, nonce string, expiresAt, now time.Time) (bool, error) {
	consumed := false
	err := s.update(func(next *state) error {
		for key, expires := range next.SeenNonces {
			if expires <= now.Unix() {
				delete(next.SeenNonces, key)
			}
		}
		key := deviceID + ":" + nonce
		if next.SeenNonces[key] > now.Unix() {
			return nil
		}
		next.SeenNonces[key] = expiresAt.Unix()
		consumed = true
		return nil
	})
	return consumed, err
}

func activePair(data *state, ownerID string) *Pairing {
	for _, pairing := range data.Pairings {
		if pairing.OwnerID == ownerID && pairing.State == "active" {
			copy := pairing
			return &copy
		}
	}
	return nil
}

func activeParticipant(data *state, deviceID string) bool {
	for _, pair := range data.Pairings {
		if pair.State == "active" && (pair.OwnerID == deviceID || pair.BackupID == deviceID) {
			return true
		}
	}
	return false
}

func recoveryTokenHash(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func (s *Store) update(mutate func(*state) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	encoded, err := json.Marshal(s.data)
	if err != nil {
		return fmt.Errorf("copy pairing state: %w", err)
	}
	var next state
	if err := json.Unmarshal(encoded, &next); err != nil {
		return fmt.Errorf("copy pairing state: %w", err)
	}
	ensureMaps(&next)
	if err := mutate(&next); err != nil {
		return err
	}
	// Publish a state transition only after its durable write succeeds.
	if err := s.persist(next); err != nil {
		return err
	}
	s.data = next
	return nil
}

func (s *Store) persist(next state) error {
	if s.path == "" {
		return nil
	}
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("create pairing state directory: %w", err)
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return fmt.Errorf("encode pairing state: %w", err)
	}
	file, err := os.CreateTemp(directory, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary pairing state: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return fmt.Errorf("protect temporary pairing state: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("write pairing state: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync pairing state: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close pairing state: %w", err)
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("replace pairing state: %w", err)
	}
	return nil
}

func randomID(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate random identifier: %w", err)
	}
	return hex.EncodeToString(value), nil
}
