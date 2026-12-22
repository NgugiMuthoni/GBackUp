package pairing

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"path/filepath"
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
