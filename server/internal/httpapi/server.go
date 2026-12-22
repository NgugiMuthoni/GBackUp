package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/NgugiMuthoni/GBackUp/server/internal/pairing"
)

const (
	maxRequestBytes        = 1 << 20
	maxSignalBytes         = 8 << 20
	maxSignalQueues        = 1024
	challengeTTL           = 5 * time.Minute
	signatureWindow        = 5 * time.Minute
	DefaultRecoveryLinkTTL = 30 * time.Minute
)

var (
	errInvalidSignature = errors.New("invalid request signature")
	errReplayedNonce    = errors.New("replayed request nonce")
)

type Server struct {
	store           *pairing.Store
	recoveryLinkTTL time.Duration

	mu            sync.Mutex
	challenges    map[string]time.Time
	rates         map[string]rateWindow
	recoveryRates map[string]rateWindow
	signalMu      sync.Mutex
	signals       map[string][]signalMessage
	sequence      uint64
	signalBytes   int
}

type rateWindow struct {
	start time.Time
	count int
}

type signalMessage struct {
	Sequence  uint64          `json:"sequence"`
	From      string          `json:"fromDeviceId"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"createdAt"`
}

func NewHandler(store *pairing.Store) http.Handler {
	return newHandler(store, DefaultRecoveryLinkTTL)
}

func NewHandlerWithRecoveryLinkTTL(store *pairing.Store, recoveryLinkTTL time.Duration) (http.Handler, error) {
	if recoveryLinkTTL < pairing.MinRecoveryLinkTTL || recoveryLinkTTL > pairing.MaxRecoveryLinkTTL {
		return nil, errors.New("recovery link lifetime is outside the allowed range")
	}
	return newHandler(store, recoveryLinkTTL), nil
}

func newHandler(store *pairing.Store, recoveryLinkTTL time.Duration) http.Handler {
	server := &Server{
		store:           store,
		recoveryLinkTTL: recoveryLinkTTL,
		challenges:      make(map[string]time.Time),
		rates:           make(map[string]rateWindow),
		recoveryRates:   make(map[string]rateWindow),
		signals:         make(map[string][]signalMessage),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.health)
	mux.HandleFunc("POST /v1/challenges", server.createChallenge)
	mux.HandleFunc("POST /v1/devices/register", server.registerDevice)
	mux.HandleFunc("POST /v1/invitations", server.authenticate(server.createInvitation))
	mux.HandleFunc("POST /v1/pairings/claim", server.authenticate(server.claimInvitation))
	mux.HandleFunc("GET /v1/replacements/pending", server.authenticate(server.pendingReplacements))
	mux.HandleFunc("POST /v1/replacements/{requestID}/decision", server.authenticate(server.decideReplacement))
	mux.HandleFunc("POST /v1/replacements/{requestID}/approval", server.authenticate(server.approveReplacement))
	mux.HandleFunc("POST /v1/pairings/{pairingID}/recovery-links", server.authenticate(server.createRecoveryLink))
	mux.HandleFunc("POST /v1/recovery/requests", server.authenticate(server.submitRecoveryRequest))
	mux.HandleFunc("GET /v1/recovery/requests/pending", server.authenticate(server.pendingRecoveryRequests))
	mux.HandleFunc("POST /v1/recovery/requests/{requestID}/decision", server.authenticate(server.decideRecovery))
	mux.HandleFunc("GET /v1/pairings/{pairingID}", server.authenticate(server.getPairing))
	mux.HandleFunc("POST /v1/pairings/{pairingID}/signals", server.authenticate(server.postSignal))
	mux.HandleFunc("GET /v1/pairings/{pairingID}/signals", server.authenticate(server.getSignals))
	return server.rateLimit(mux)
}

type handlerFunc func(http.ResponseWriter, *http.Request, pairing.Device)

func (s *Server) authenticate(next handlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		deviceID := r.Header.Get("X-Device-ID")
		device, ok := s.store.DeviceActive(deviceID)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unknown device identity")
			return
		}
		if err := s.verifyRequest(device, r, body); err != nil {
			if errors.Is(err, errInvalidSignature) || errors.Is(err, errReplayedNonce) {
				writeError(w, http.StatusUnauthorized, "request signature is invalid or replayed")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not validate request nonce")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next(w, r, device)
	}
}

func (s *Server) createRecoveryLink(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	if !s.allowRecoveryOperation(device.ID, time.Now()) {
		writeError(w, http.StatusTooManyRequests, "recovery operation rate limit exceeded")
		return
	}
	link, token, err := s.store.CreateRecoveryLink(r.PathValue("pairingID"), device.ID, s.recoveryLinkTTL)
	if errors.Is(err, pairing.ErrNotAuthorized) {
		writeError(w, http.StatusForbidden, "only the paired backup device can create a recovery link")
		return
	}
	if errors.Is(err, pairing.ErrPairingConflict) {
		writeError(w, http.StatusConflict, "a primary recovery is already pending")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create recovery link")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":     token,
		"expiresAt": link.ExpiresAt,
	})
}

type recoveryRequestBody struct {
	Token string `json:"token"`
}

func (s *Server) submitRecoveryRequest(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	if !s.allowRecoveryOperation(device.ID, time.Now()) {
		writeError(w, http.StatusTooManyRequests, "recovery request rate limit exceeded")
		return
	}
	var body recoveryRequestBody
	if err := decodeJSON(r, &body); err != nil || body.Token == "" || len(body.Token) > 128 {
		writeError(w, http.StatusBadRequest, "a valid recovery token is required")
		return
	}
	request, err := s.store.SubmitRecoveryRequest(body.Token, device.ID)
	switch {
	case errors.Is(err, pairing.ErrUnknownRecoveryLink):
		writeError(w, http.StatusNotFound, "recovery link was not found")
	case errors.Is(err, pairing.ErrRecoveryLinkExpired):
		writeError(w, http.StatusGone, "recovery link has expired")
	case errors.Is(err, pairing.ErrRecoveryLinkUsed):
		writeError(w, http.StatusConflict, "recovery link has already been used")
	case errors.Is(err, pairing.ErrUnknownDevice):
		writeError(w, http.StatusUnauthorized, "recovery device is not registered")
	case errors.Is(err, pairing.ErrPairingConflict):
		writeError(w, http.StatusConflict, "recovery request is no longer available")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not submit recovery request")
	default:
		writeJSON(w, http.StatusAccepted, request)
	}
}

func (s *Server) pendingRecoveryRequests(w http.ResponseWriter, _ *http.Request, device pairing.Device) {
	writeJSON(w, http.StatusOK, map[string]any{
		"requests": s.store.PendingRecoveries(device.ID),
	})
}

type recoveryDecisionBody struct {
	Approve *bool `json:"approve"`
}

func (s *Server) decideRecovery(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	var body recoveryDecisionBody
	if err := decodeJSON(r, &body); err != nil || body.Approve == nil {
		writeError(w, http.StatusBadRequest, "invalid recovery decision")
		return
	}
	request, newPairing, err := s.store.DecideRecovery(
		r.PathValue("requestID"),
		device.ID,
		*body.Approve,
	)
	switch {
	case errors.Is(err, pairing.ErrUnknownRecoveryRequest):
		writeError(w, http.StatusNotFound, "recovery request was not found")
	case errors.Is(err, pairing.ErrNotAuthorized):
		writeError(w, http.StatusForbidden, "only the paired backup device can decide recovery")
	case err != nil:
		writeError(w, http.StatusConflict, "recovery request is no longer actionable")
	case newPairing == nil:
		writeJSON(w, http.StatusOK, map[string]any{"request": request})
	default:
		writeJSON(w, http.StatusCreated, map[string]any{
			"request": request,
			"pairing": newPairing,
		})
	}
}

func (s *Server) allowRecoveryOperation(deviceID string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, window := range s.recoveryRates {
		if now.Sub(window.start) >= time.Minute {
			delete(s.recoveryRates, id)
		}
	}
	window, exists := s.recoveryRates[deviceID]
	if !exists && len(s.recoveryRates) >= 10000 {
		return false
	}
	if now.Sub(window.start) >= time.Minute {
		window = rateWindow{start: now}
	}
	if window.count >= 5 {
		return false
	}
	window.count++
	s.recoveryRates[deviceID] = window
	return true
}

func (s *Server) createChallenge(w http.ResponseWriter, _ *http.Request) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create device challenge")
		return
	}
	challenge := base64.RawURLEncoding.EncodeToString(random)
	now := time.Now()
	s.mu.Lock()
	for issued, expires := range s.challenges {
		if now.After(expires) {
			delete(s.challenges, issued)
		}
	}
	if len(s.challenges) >= 10000 {
		s.mu.Unlock()
		writeError(w, http.StatusServiceUnavailable, "device registration is temporarily busy")
		return
	}
	s.challenges[challenge] = now.Add(challengeTTL)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{
		"challenge":        challenge,
		"expiresInSeconds": int(challengeTTL.Seconds()),
	})
}

type registerRequest struct {
	PublicKey string `json:"publicKey"`
	Challenge string `json:"challenge"`
	Signature string `json:"signature"`
	Name      string `json:"name"`
}

func (s *Server) registerDevice(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	var request registerRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid registration request")
		return
	}
	publicKey, err := base64.StdEncoding.DecodeString(request.PublicKey)
	if err != nil || len(publicKey) != ed25519.PublicKeySize {
		writeError(w, http.StatusBadRequest, "public key must be an Ed25519 key")
		return
	}
	signature, err := base64.StdEncoding.DecodeString(request.Signature)
	if err != nil || len(signature) != ed25519.SignatureSize {
		writeError(w, http.StatusBadRequest, "registration signature is invalid")
		return
	}
	if !ed25519.Verify(
		ed25519.PublicKey(publicKey),
		[]byte("gbackup-register-v1\n"+request.Challenge),
		signature,
	) {
		writeError(w, http.StatusUnauthorized, "registration proof is invalid")
		return
	}
	s.mu.Lock()
	expires, ok := s.challenges[request.Challenge]
	if ok {
		delete(s.challenges, request.Challenge)
	}
	s.mu.Unlock()
	if !ok || time.Now().After(expires) {
		writeError(w, http.StatusUnauthorized, "device challenge is missing, expired, or used")
		return
	}
	device, err := s.store.RegisterDevice(publicKey, strings.TrimSpace(request.Name))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not register device")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"deviceId": device.ID})
}

func (s *Server) createInvitation(w http.ResponseWriter, _ *http.Request, device pairing.Device) {
	invitation, err := s.store.CreateInvitation(device.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create invitation")
		return
	}
	writeJSON(w, http.StatusCreated, invitation)
}

type claimRequest struct {
	InvitationID string `json:"invitationId"`
}

func (s *Server) claimInvitation(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	var request claimRequest
	if err := decodeJSON(r, &request); err != nil || request.InvitationID == "" {
		writeError(w, http.StatusBadRequest, "invitationId is required")
		return
	}
	result, err := s.store.Claim(request.InvitationID, device.ID)
	switch {
	case errors.Is(err, pairing.ErrUnknownInvitation):
		writeError(w, http.StatusNotFound, "invitation was not found")
	case errors.Is(err, pairing.ErrUnknownDevice):
		writeError(w, http.StatusUnauthorized, "device is not registered")
	case errors.Is(err, pairing.ErrPairingConflict):
		writeError(w, http.StatusConflict, "a device cannot pair with its own invitation")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not process pairing claim")
	case result.Pairing != nil:
		writeJSON(w, http.StatusCreated, result)
	default:
		writeJSON(w, http.StatusAccepted, result)
	}
}

func (s *Server) pendingReplacements(w http.ResponseWriter, _ *http.Request, device pairing.Device) {
	writeJSON(w, http.StatusOK, map[string]any{
		"requests": s.store.PendingReplacements(device.ID),
	})
}

type decisionRequest struct {
	Terminate bool `json:"terminate"`
}

func (s *Server) decideReplacement(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	var request decisionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid replacement decision")
		return
	}
	updated, err := s.store.DecideReplacement(r.PathValue("requestID"), device.ID, request.Terminate)
	if errors.Is(err, pairing.ErrUnknownRequest) {
		writeError(w, http.StatusNotFound, "replacement request was not found")
		return
	}
	if errors.Is(err, pairing.ErrNotAuthorized) {
		writeError(w, http.StatusForbidden, "only the current backup device can decide")
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, "replacement request is no longer actionable")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

type approvalRequest struct {
	Approve bool `json:"approve"`
}

func (s *Server) approveReplacement(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	var request approvalRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid replacement approval")
		return
	}
	pair, err := s.store.ApproveReplacement(r.PathValue("requestID"), device.ID, request.Approve)
	if errors.Is(err, pairing.ErrUnknownRequest) {
		writeError(w, http.StatusNotFound, "replacement request was not found")
		return
	}
	if errors.Is(err, pairing.ErrNotAuthorized) {
		writeError(w, http.StatusForbidden, "only the invitation owner can approve")
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, "replacement request is no longer actionable")
		return
	}
	if !request.Approve {
		writeJSON(w, http.StatusOK, map[string]string{"state": "denied"})
		return
	}
	writeJSON(w, http.StatusCreated, pair)
}

func (s *Server) getPairing(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	pair, ok := s.store.Pairing(r.PathValue("pairingID"))
	if !ok {
		writeError(w, http.StatusNotFound, "pairing was not found")
		return
	}
	if pair.OwnerID != device.ID && pair.BackupID != device.ID {
		writeError(w, http.StatusForbidden, "device is not part of this pairing")
		return
	}
	writeJSON(w, http.StatusOK, pair)
}

type signalRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func (s *Server) postSignal(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	pairingID := r.PathValue("pairingID")
	target, ok := s.store.OtherParticipant(pairingID, device.ID)
	if !ok {
		writeError(w, http.StatusForbidden, "an active pairing with this device is required")
		return
	}
	var request signalRequest
	if err := decodeJSON(r, &request); err != nil ||
		!validSignalType(request.Type) ||
		len(request.Payload) == 0 ||
		len(request.Payload) > 64<<10 ||
		!json.Valid(request.Payload) {
		writeError(w, http.StatusBadRequest, "signal type or payload is invalid")
		return
	}

	s.signalMu.Lock()
	defer s.signalMu.Unlock()
	now := time.Now().UTC()
	s.pruneSignalQueues(now)
	inboxKey := pairingID + ":" + target
	queue := pruneSignals(s.signals[inboxKey], now)
	if len(queue) >= 100 || s.signalBytes+len(request.Payload) > maxSignalBytes {
		if len(queue) == 0 {
			delete(s.signals, inboxKey)
		} else {
			s.signals[inboxKey] = queue
		}
		writeError(w, http.StatusTooManyRequests, "peer signal queue is full")
		return
	}
	if _, exists := s.signals[inboxKey]; !exists && len(s.signals) >= maxSignalQueues {
		writeError(w, http.StatusServiceUnavailable, "signal service is temporarily busy")
		return
	}
	s.sequence++
	queue = append(queue, signalMessage{
		Sequence:  s.sequence,
		From:      device.ID,
		Type:      request.Type,
		Payload:   append(json.RawMessage(nil), request.Payload...),
		CreatedAt: now,
	})
	s.signals[inboxKey] = queue
	s.signalBytes += len(request.Payload)
	writeJSON(w, http.StatusAccepted, map[string]uint64{"sequence": s.sequence})
}

func (s *Server) getSignals(w http.ResponseWriter, r *http.Request, device pairing.Device) {
	pairingID := r.PathValue("pairingID")
	if _, ok := s.store.OtherParticipant(pairingID, device.ID); !ok {
		writeError(w, http.StatusForbidden, "an active pairing is required")
		return
	}
	after := uint64(0)
	if value := r.URL.Query().Get("after"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "after must be a non-negative sequence")
			return
		}
		after = parsed
	}
	s.signalMu.Lock()
	defer s.signalMu.Unlock()
	s.pruneSignalQueues(time.Now().UTC())
	inboxKey := pairingID + ":" + device.ID
	queue := s.signals[inboxKey]
	messages := make([]signalMessage, 0)
	for _, message := range queue {
		if message.Sequence > after {
			messages = append(messages, message)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": messages})
}

func validSignalType(value string) bool {
	switch value {
	case "offer", "answer", "ice_candidate":
		return true
	default:
		return false
	}
}

func pruneSignals(queue []signalMessage, now time.Time) []signalMessage {
	alive := queue[:0]
	for _, message := range queue {
		if now.Sub(message.CreatedAt) <= 5*time.Minute {
			alive = append(alive, message)
		}
	}
	return alive
}

func (s *Server) pruneSignalQueues(now time.Time) {
	for key, queue := range s.signals {
		alive := pruneSignals(queue, now)
		if len(alive) == 0 {
			delete(s.signals, key)
			for _, message := range queue {
				s.signalBytes -= len(message.Payload)
			}
			continue
		}
		if len(alive) != len(queue) {
			aliveSequences := make(map[uint64]struct{}, len(alive))
			for _, message := range alive {
				aliveSequences[message.Sequence] = struct{}{}
			}
			for _, message := range queue {
				if _, exists := aliveSequences[message.Sequence]; !exists {
					s.signalBytes -= len(message.Payload)
				}
			}
			s.signals[key] = alive
		}
	}
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) verifyRequest(device pairing.Device, r *http.Request, body []byte) error {
	timestamp := r.Header.Get("X-Timestamp")
	nonce := r.Header.Get("X-Nonce")
	signatureText := r.Header.Get("X-Signature")
	unixTime, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || nonce == "" || len(nonce) > 128 {
		return errInvalidSignature
	}
	now := time.Now()
	signedAt := time.Unix(unixTime, 0)
	if signedAt.Before(now.Add(-signatureWindow)) || signedAt.After(now.Add(signatureWindow)) {
		return errInvalidSignature
	}
	signature, err := base64.StdEncoding.DecodeString(signatureText)
	if err != nil {
		return errInvalidSignature
	}
	bodyHash := sha256.Sum256(body)
	canonical := strings.Join([]string{
		timestamp,
		nonce,
		r.Method,
		r.URL.RequestURI(),
		hex.EncodeToString(bodyHash[:]),
	}, "\n")
	if !ed25519.Verify(
		ed25519.PublicKey(device.PublicKey),
		[]byte(canonical),
		signature,
	) {
		return errInvalidSignature
	}
	consumed, err := s.store.ConsumeNonce(device.ID, nonce, now.Add(signatureWindow), now)
	if err != nil {
		return err
	}
	if !consumed {
		return errReplayedNonce
	}
	return nil
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		now := time.Now()
		s.mu.Lock()
		for address, existing := range s.rates {
			if now.Sub(existing.start) >= time.Minute {
				delete(s.rates, address)
			}
		}
		window := s.rates[host]
		if _, exists := s.rates[host]; !exists && len(s.rates) >= 10000 {
			s.mu.Unlock()
			writeError(w, http.StatusServiceUnavailable, "request limiter is temporarily busy")
			return
		}
		if now.Sub(window.start) >= time.Minute {
			window = rateWindow{start: now}
		}
		window.count++
		s.rates[host] = window
		s.mu.Unlock()
		if window.count > 120 {
			writeError(w, http.StatusTooManyRequests, "request rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decodeJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return errors.New("request must contain one JSON value")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
