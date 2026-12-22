package pairing

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testDevice(t *testing.T, store *Store, name string) Device {
	t.Helper()
	publicKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	device, err := store.RegisterDevice(publicKey, name)
	if err != nil {
		t.Fatal(err)
	}
	return device
}

func TestInitialClaimAndPermanentInvitation(t *testing.T) {
	store, err := OpenStore("")
	if err != nil {
		t.Fatal(err)
	}
	owner := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")

	invitation, err := store.CreateInvitation(owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	reused, err := store.CreateInvitation(owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if invitation.ID != reused.ID {
		t.Fatal("invitation identifier changed when it was reused")
	}

	result, err := store.Claim(invitation.ID, backup.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.Pairing == nil || result.Pairing.State != "active" {
		t.Fatalf("initial claim should pair without replacement approval: %#v", result)
	}
}

func TestRejectedReplacementKeepsExistingPairActive(t *testing.T) {
	store, _ := OpenStore("")
	owner := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	candidate := testDevice(t, store, "Phone C")
	invitation, _ := store.CreateInvitation(owner.ID)
	active, _ := store.Claim(invitation.ID, backup.ID)

	requested, err := store.Claim(invitation.ID, candidate.ID)
	if err != nil || requested.Request == nil || requested.NextState != "pending_backup" {
		t.Fatalf("replacement request should wait for B: result=%#v err=%v", requested, err)
	}
	_, err = store.DecideReplacement(requested.Request.ID, backup.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	current, ok := store.Pairing(active.Pairing.ID)
	if !ok || current.State != "active" || current.BackupID != backup.ID {
		t.Fatalf("rejecting replacement disrupted the current pairing: %#v", current)
	}
}

func TestReplacementTerminationAndOwnerApproval(t *testing.T) {
	store, _ := OpenStore("")
	owner := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	candidate := testDevice(t, store, "Phone C")
	invitation, _ := store.CreateInvitation(owner.ID)
	active, _ := store.Claim(invitation.ID, backup.ID)
	requested, _ := store.Claim(invitation.ID, candidate.ID)

	terminated, err := store.DecideReplacement(requested.Request.ID, backup.ID, true)
	if err != nil || terminated.State != "awaiting_owner" {
		t.Fatalf("B should terminate and leave C waiting for A: %#v %v", terminated, err)
	}
	oldPair, _ := store.Pairing(active.Pairing.ID)
	if oldPair.State != "terminated" {
		t.Fatalf("old pairing should end without deleting its record: %#v", oldPair)
	}
	approved, err := store.ApproveReplacement(requested.Request.ID, owner.ID, true)
	if err != nil || approved.BackupID != candidate.ID || approved.State != "active" {
		t.Fatalf("A's approval should activate C: %#v %v", approved, err)
	}
}

func TestReplacementCannotBypassOwnerApprovalAfterTermination(t *testing.T) {
	store, _ := OpenStore("")
	owner := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	candidate := testDevice(t, store, "Phone C")
	other := testDevice(t, store, "Phone D")
	invitation, _ := store.CreateInvitation(owner.ID)
	_, _ = store.Claim(invitation.ID, backup.ID)
	requested, _ := store.Claim(invitation.ID, candidate.ID)
	_, err := store.DecideReplacement(requested.Request.ID, backup.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.ApproveReplacement(requested.Request.ID, owner.ID, false)
	if err != nil {
		t.Fatal(err)
	}

	result, err := store.Claim(invitation.ID, other.ID)
	if err != nil || result.Pairing != nil || result.Request == nil ||
		result.Request.State != "awaiting_owner" {
		t.Fatalf("later claimant bypassed A's replacement approval: result=%#v err=%v", result, err)
	}
}

func TestReplacementDecisionAuthorization(t *testing.T) {
	store, _ := OpenStore("")
	owner := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	candidate := testDevice(t, store, "Phone C")
	invitation, _ := store.CreateInvitation(owner.ID)
	_, _ = store.Claim(invitation.ID, backup.ID)
	requested, _ := store.Claim(invitation.ID, candidate.ID)

	_, err := store.DecideReplacement(requested.Request.ID, candidate.ID, true)
	if !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("non-backup device must not terminate the active pair: %v", err)
	}
}

func TestPairingStatePersistsAcrossRestart(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	store, err := OpenStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	owner := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	invitation, err := store.CreateInvitation(owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	active, err := store.Claim(invitation.ID, backup.ID)
	if err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	reused, err := reopened.CreateInvitation(owner.ID)
	if err != nil || reused.ID != invitation.ID {
		t.Fatalf("permanent invitation was not persisted: %#v %v", reused, err)
	}
	pair, ok := reopened.Pairing(active.Pairing.ID)
	if !ok || pair.State != "active" {
		t.Fatalf("active pairing was not persisted: %#v", pair)
	}
}

func TestRequestNonceCannotBeReusedAfterRestart(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	store, err := OpenStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	device := testDevice(t, store, "Phone A")
	now := time.Now().UTC()
	consumed, err := store.ConsumeNonce(device.ID, "nonce-1", now.Add(5*time.Minute), now)
	if err != nil || !consumed {
		t.Fatalf("first nonce use should succeed: consumed=%t err=%v", consumed, err)
	}

	reopened, err := OpenStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	consumed, err = reopened.ConsumeNonce(
		device.ID,
		"nonce-1",
		now.Add(5*time.Minute),
		now.Add(time.Second),
	)
	if err != nil || consumed {
		t.Fatalf("nonce replay should be rejected after restart: consumed=%t err=%v", consumed, err)
	}
}

func TestRecoveryApprovalReplacesOnlyPrimaryAndRevokesOldIdentity(t *testing.T) {
	store, _ := OpenStore("")
	primary := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	replacement := testDevice(t, store, "Replacement Phone A")
	invitation, err := store.CreateInvitation(primary.ID)
	if err != nil {
		t.Fatal(err)
	}
	oldPairing, err := store.Claim(invitation.ID, backup.ID)
	if err != nil {
		t.Fatal(err)
	}
	link, token, err := store.CreateRecoveryLink(oldPairing.Pairing.ID, backup.ID, 10*time.Minute)
	if err != nil || token == "" || link.Used {
		t.Fatalf("create recovery link: link=%#v tokenPresent=%t err=%v", link, token != "", err)
	}
	request, err := store.SubmitRecoveryRequest(token, replacement.ID)
	if err != nil || request.State != "pending" || request.CandidateName != replacement.Name {
		t.Fatalf("submit recovery request: request=%#v err=%v", request, err)
	}
	retried, err := store.SubmitRecoveryRequest(token, replacement.ID)
	if err != nil || retried.ID != request.ID {
		t.Fatalf("same candidate retry should return the pending request: %#v %v", retried, err)
	}
	updated, newPairing, err := store.DecideRecovery(request.ID, backup.ID, true)
	if err != nil || updated.State != "approved" || newPairing == nil {
		t.Fatalf("approve recovery: request=%#v pairing=%#v err=%v", updated, newPairing, err)
	}
	if newPairing.OwnerID != replacement.ID || newPairing.BackupID != backup.ID ||
		newPairing.State != "active" {
		t.Fatalf("recovery did not preserve B as backup: %#v", newPairing)
	}
	_, retriedPairing, err := store.DecideRecovery(request.ID, backup.ID, true)
	if err != nil || retriedPairing == nil || retriedPairing.ID != newPairing.ID {
		t.Fatalf("retrying an approved recovery should return the same pairing: %#v %v", retriedPairing, err)
	}
	old, ok := store.Pairing(oldPairing.Pairing.ID)
	if !ok || old.State != "recovered" {
		t.Fatalf("old relationship should be retained as recovered history: %#v", old)
	}
	if _, ok := store.DeviceActive(primary.ID); ok {
		t.Fatal("old primary identity remained active after recovery")
	}
	if other, ok := store.OtherParticipant(newPairing.ID, backup.ID); !ok || other != replacement.ID {
		t.Fatalf("backup should now recognize the new primary: other=%q ok=%t", other, ok)
	}
	updatedInvitation, err := store.CreateInvitation(replacement.ID)
	if err != nil || updatedInvitation.ID != invitation.ID || updatedInvitation.OwnerID != replacement.ID {
		t.Fatalf("permanent invitation did not transfer to the recovered primary: %#v %v", updatedInvitation, err)
	}
	if _, err := store.SubmitRecoveryRequest(token, replacement.ID); !errors.Is(err, ErrRecoveryLinkUsed) {
		t.Fatalf("recovery token should be unusable after completion: %v", err)
	}
	finalPrimary := testDevice(t, store, "Final Phone A")
	_, nextToken, err := store.CreateRecoveryLink(newPairing.ID, backup.ID, 10*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	nextRequest, err := store.SubmitRecoveryRequest(nextToken, finalPrimary.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, finalPairing, err := store.DecideRecovery(nextRequest.ID, backup.ID, true)
	if err != nil || finalPairing == nil || finalPairing.OwnerID != finalPrimary.ID ||
		finalPairing.BackupID != backup.ID {
		t.Fatalf("a later recovery should preserve the same backup device: %#v %v", finalPairing, err)
	}
	if _, ok := store.DeviceActive(replacement.ID); ok {
		t.Fatal("identity replaced by a subsequent recovery remained active")
	}
}

func TestRecoveryRejectionPreservesPairAndConsumesLink(t *testing.T) {
	store, _ := OpenStore("")
	primary := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	candidate := testDevice(t, store, "Replacement A")
	invitation, _ := store.CreateInvitation(primary.ID)
	pairing, _ := store.Claim(invitation.ID, backup.ID)
	_, token, err := store.CreateRecoveryLink(pairing.Pairing.ID, backup.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	request, err := store.SubmitRecoveryRequest(token, candidate.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.DecideRecovery(request.ID, candidate.ID, true); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("recovery candidate must not approve its own request: %v", err)
	}
	rejected, newPairing, err := store.DecideRecovery(request.ID, backup.ID, false)
	if err != nil || rejected.State != "rejected" || newPairing != nil {
		t.Fatalf("recovery rejection failed: request=%#v pairing=%#v err=%v", rejected, newPairing, err)
	}
	retried, _, err := store.DecideRecovery(request.ID, backup.ID, false)
	if err != nil || retried.State != "rejected" {
		t.Fatalf("retrying a rejection should return the same decision: %#v %v", retried, err)
	}
	current, ok := store.Pairing(pairing.Pairing.ID)
	if !ok || current.State != "active" || current.BackupID != backup.ID {
		t.Fatalf("rejecting recovery disrupted B's backup relationship: %#v", current)
	}
	if _, err := store.SubmitRecoveryRequest(token, candidate.ID); !errors.Is(err, ErrRecoveryLinkUsed) {
		t.Fatalf("rejected recovery token should not be reusable: %v", err)
	}
}

func TestRecoveryLinkExpiresAndCannotBeCreatedByPrimary(t *testing.T) {
	store, _ := OpenStore("")
	primary := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	candidate := testDevice(t, store, "Replacement A")
	invitation, _ := store.CreateInvitation(primary.ID)
	pairing, _ := store.Claim(invitation.ID, backup.ID)
	if _, _, err := store.CreateRecoveryLink(pairing.Pairing.ID, primary.ID, time.Minute); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("primary device must not create B's recovery link: %v", err)
	}
	_, token, err := store.CreateRecoveryLink(pairing.Pairing.ID, backup.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	err = store.update(func(next *state) error {
		for hash, link := range next.RecoveryLinks {
			link.ExpiresAt = time.Now().UTC().Add(-time.Second)
			next.RecoveryLinks[hash] = link
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SubmitRecoveryRequest(token, candidate.ID); !errors.Is(err, ErrRecoveryLinkExpired) {
		t.Fatalf("expired recovery token must be rejected: %v", err)
	}
}

func TestRecoveryTokenIsNotPersistedInPlaintext(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	store, err := OpenStore(statePath)
	if err != nil {
		t.Fatal(err)
	}
	primary := testDevice(t, store, "Phone A")
	backup := testDevice(t, store, "Phone B")
	invitation, _ := store.CreateInvitation(primary.ID)
	active, _ := store.Claim(invitation.ID, backup.ID)
	_, token, err := store.CreateRecoveryLink(active.Pairing.ID, backup.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(contents), token) {
		t.Fatal("recovery token was persisted in plaintext")
	}
}
