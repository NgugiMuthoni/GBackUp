package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NgugiMuthoni/GBackUp/server/internal/pairing"
)

func TestChallengeRegistrationAndSignedInvitationRequest(t *testing.T) {
	store, err := pairing.OpenStore("")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(store)
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	challengeResponse := httptest.NewRecorder()
	handler.ServeHTTP(
		challengeResponse,
		httptest.NewRequest(http.MethodPost, "/v1/challenges", nil),
	)
	if challengeResponse.Code != http.StatusCreated {
		t.Fatalf("challenge status = %d", challengeResponse.Code)
	}
	var challenge struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(challengeResponse.Body.Bytes(), &challenge); err != nil {
		t.Fatal(err)
	}

	registrationBody, err := json.Marshal(registerRequest{
		PublicKey: base64.StdEncoding.EncodeToString(publicKey),
		Challenge: challenge.Challenge,
		Signature: base64.StdEncoding.EncodeToString(
			ed25519.Sign(privateKey, []byte("gbackup-register-v1\n"+challenge.Challenge)),
		),
		Name: "Phone A",
	})
	if err != nil {
		t.Fatal(err)
	}
	registrationResponse := httptest.NewRecorder()
	handler.ServeHTTP(
		registrationResponse,
		httptest.NewRequest(
			http.MethodPost,
			"/v1/devices/register",
			bytes.NewReader(registrationBody),
		),
	)
	if registrationResponse.Code != http.StatusCreated {
		t.Fatalf("registration status = %d: %s", registrationResponse.Code, registrationResponse.Body)
	}
	var registration struct {
		DeviceID string `json:"deviceId"`
	}
	if err := json.Unmarshal(registrationResponse.Body.Bytes(), &registration); err != nil {
		t.Fatal(err)
	}

	body := []byte("{}")
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := "unique-test-nonce-01"
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/invitations",
		bytes.NewReader(body),
	)
	request.Header.Set("X-Device-ID", registration.DeviceID)
	request.Header.Set("X-Timestamp", timestamp)
	request.Header.Set("X-Nonce", nonce)
	request.Header.Set(
		"X-Signature",
		base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, []byte(canonicalRequest(timestamp, nonce, request, body)))),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("invitation status = %d: %s", response.Code, response.Body)
	}

	replay := httptest.NewRequest(
		http.MethodPost,
		"/v1/invitations",
		bytes.NewReader(body),
	)
	replay.Header = request.Header.Clone()
	replayResponse := httptest.NewRecorder()
	handler.ServeHTTP(replayResponse, replay)
	if replayResponse.Code != http.StatusUnauthorized {
		t.Fatalf("replayed request status = %d, want 401", replayResponse.Code)
	}
}

func TestSignalsRelayOnlyBetweenActivePairMembers(t *testing.T) {
	store := mustStore(t)
	ownerKey, ownerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	backupKey, backupPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	outsiderKey, outsiderPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := store.RegisterDevice(ownerKey, "Phone A")
	if err != nil {
		t.Fatal(err)
	}
	backup, err := store.RegisterDevice(backupKey, "Phone B")
	if err != nil {
		t.Fatal(err)
	}
	outsider, err := store.RegisterDevice(outsiderKey, "Phone C")
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := store.CreateInvitation(owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	claim, err := store.Claim(invitation.ID, backup.ID)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(store)
	body := []byte(`{"type":"offer","payload":{"sdp":"test"}}`)
	post := signedRequest(
		http.MethodPost,
		"/v1/pairings/"+claim.Pairing.ID+"/signals",
		body,
		owner,
		ownerPrivate,
		"offer-1",
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, post)
	if response.Code != http.StatusAccepted {
		t.Fatalf("signal post status = %d: %s", response.Code, response.Body)
	}

	get := signedRequest(
		http.MethodGet,
		"/v1/pairings/"+claim.Pairing.ID+"/signals?after=0",
		nil,
		backup,
		backupPrivate,
		"poll-1",
	)
	pollResponse := httptest.NewRecorder()
	handler.ServeHTTP(pollResponse, get)
	if pollResponse.Code != http.StatusOK ||
		!strings.Contains(pollResponse.Body.String(), owner.ID) {
		t.Fatalf("paired device could not read signal: %d %s", pollResponse.Code, pollResponse.Body)
	}

	unauthorized := signedRequest(
		http.MethodGet,
		"/v1/pairings/"+claim.Pairing.ID+"/signals?after=0",
		nil,
		outsider,
		outsiderPrivate,
		"poll-2",
	)
	unauthorizedResponse := httptest.NewRecorder()
	handler.ServeHTTP(unauthorizedResponse, unauthorized)
	if unauthorizedResponse.Code != http.StatusForbidden {
		t.Fatalf("unpaired device signal poll status = %d, want 403", unauthorizedResponse.Code)
	}
}

func signedRequest(
	method, requestURI string,
	body []byte,
	device pairing.Device,
	privateKey ed25519.PrivateKey,
	nonce string,
) *http.Request {
	request := httptest.NewRequest(method, requestURI, bytes.NewReader(body))
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	request.Header.Set("X-Device-ID", device.ID)
	request.Header.Set("X-Timestamp", timestamp)
	request.Header.Set("X-Nonce", nonce)
	request.Header.Set(
		"X-Signature",
		base64.StdEncoding.EncodeToString(
			ed25519.Sign(privateKey, []byte(canonicalRequest(timestamp, nonce, request, body))),
		),
	)
	return request
}

func canonicalRequest(timestamp, nonce string, request *http.Request, body []byte) string {
	bodyHash := sha256.Sum256(body)
	return strings.Join([]string{
		timestamp,
		nonce,
		request.Method,
		request.URL.RequestURI(),
		hex.EncodeToString(bodyHash[:]),
	}, "\n")
}

func TestInvalidRegistrationProofIsRejected(t *testing.T) {
	handler := NewHandler(mustStore(t))
	publicKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(registerRequest{
		PublicKey: base64.StdEncoding.EncodeToString(publicKey),
		Challenge: "not-issued",
		Signature: base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize)),
	})
	response := httptest.NewRecorder()
	handler.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodPost, "/v1/devices/register", bytes.NewReader(body)),
	)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("invalid proof status = %d, want 401", response.Code)
	}
}

func TestPrimaryRecoveryRequiresBackupApprovalAndRevokesOldIdentity(t *testing.T) {
	store := mustStore(t)
	oldPublic, oldPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	backupPublic, backupPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	newPublic, newPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	oldPrimary, err := store.RegisterDevice(oldPublic, "Phone A")
	if err != nil {
		t.Fatal(err)
	}
	backup, err := store.RegisterDevice(backupPublic, "Phone B")
	if err != nil {
		t.Fatal(err)
	}
	newPrimary, err := store.RegisterDevice(newPublic, "Replacement Phone A")
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := store.CreateInvitation(oldPrimary.ID)
	if err != nil {
		t.Fatal(err)
	}
	oldPairing, err := store.Claim(invitation.ID, backup.ID)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(store)

	create := signedRequest(
		http.MethodPost,
		"/v1/pairings/"+oldPairing.Pairing.ID+"/recovery-links",
		[]byte("{}"),
		backup,
		backupPrivate,
		"recovery-link-create",
	)
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create recovery link status=%d body=%s", createResponse.Code, createResponse.Body)
	}
	var link struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(createResponse.Body.Bytes(), &link); err != nil || link.Token == "" {
		t.Fatalf("recovery token was not returned: %#v %v", link, err)
	}

	requestBody, _ := json.Marshal(recoveryRequestBody{Token: link.Token})
	submit := signedRequest(
		http.MethodPost,
		"/v1/recovery/requests",
		requestBody,
		newPrimary,
		newPrivate,
		"recovery-request-submit",
	)
	submitResponse := httptest.NewRecorder()
	handler.ServeHTTP(submitResponse, submit)
	if submitResponse.Code != http.StatusAccepted {
		t.Fatalf("submit recovery request status=%d body=%s", submitResponse.Code, submitResponse.Body)
	}
	var recovery pairing.RecoveryRequest
	if err := json.Unmarshal(submitResponse.Body.Bytes(), &recovery); err != nil ||
		recovery.CandidateName != newPrimary.Name || recovery.State != "pending" {
		t.Fatalf("recovery request did not expose authenticated candidate details: %#v %v", recovery, err)
	}

	pending := signedRequest(
		http.MethodGet,
		"/v1/recovery/requests/pending",
		nil,
		backup,
		backupPrivate,
		"recovery-pending-list",
	)
	pendingResponse := httptest.NewRecorder()
	handler.ServeHTTP(pendingResponse, pending)
	if pendingResponse.Code != http.StatusOK ||
		!strings.Contains(pendingResponse.Body.String(), newPrimary.Name) {
		t.Fatalf("backup device could not review recovery candidate: %d %s", pendingResponse.Code, pendingResponse.Body)
	}

	missingDecision := signedRequest(
		http.MethodPost,
		"/v1/recovery/requests/"+recovery.ID+"/decision",
		[]byte(`{}`),
		backup,
		backupPrivate,
		"recovery-missing-decision",
	)
	missingDecisionResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingDecisionResponse, missingDecision)
	if missingDecisionResponse.Code != http.StatusBadRequest {
		t.Fatalf("recovery requires an explicit approval or rejection: status=%d", missingDecisionResponse.Code)
	}

	decision := signedRequest(
		http.MethodPost,
		"/v1/recovery/requests/"+recovery.ID+"/decision",
		[]byte(`{"approve":true}`),
		backup,
		backupPrivate,
		"recovery-approve",
	)
	decisionResponse := httptest.NewRecorder()
	handler.ServeHTTP(decisionResponse, decision)
	if decisionResponse.Code != http.StatusCreated ||
		!strings.Contains(decisionResponse.Body.String(), newPrimary.ID) {
		t.Fatalf("backup approval did not transfer primary role: %d %s", decisionResponse.Code, decisionResponse.Body)
	}

	oldAccess := signedRequest(
		http.MethodGet,
		"/v1/pairings/"+oldPairing.Pairing.ID,
		nil,
		oldPrimary,
		oldPrivate,
		"recovery-old-identity-access",
	)
	oldResponse := httptest.NewRecorder()
	handler.ServeHTTP(oldResponse, oldAccess)
	if oldResponse.Code != http.StatusUnauthorized {
		t.Fatalf("revoked primary identity remained authenticated: status=%d", oldResponse.Code)
	}
}

func TestRecoveryLinkLifetimeAndPerDeviceRateLimit(t *testing.T) {
	store := mustStore(t)
	if _, err := NewHandlerWithRecoveryLinkTTL(store, pairing.MinRecoveryLinkTTL-time.Second); err == nil {
		t.Fatal("recovery links shorter than the minimum lifetime must be rejected")
	}
	if _, err := NewHandlerWithRecoveryLinkTTL(store, pairing.MaxRecoveryLinkTTL+time.Second); err == nil {
		t.Fatal("recovery links longer than the maximum lifetime must be rejected")
	}
	now := time.Now()
	server := &Server{recoveryRates: make(map[string]rateWindow)}
	for attempt := 0; attempt < 5; attempt++ {
		if !server.allowRecoveryOperation("device", now) {
			t.Fatalf("recovery request %d was unexpectedly rate limited", attempt+1)
		}
	}
	if server.allowRecoveryOperation("device", now) {
		t.Fatal("sixth recovery operation in a minute should be rate limited")
	}
	if !server.allowRecoveryOperation("device", now.Add(time.Minute)) {
		t.Fatal("recovery rate limit should reset after one minute")
	}
}

func mustStore(t *testing.T) *pairing.Store {
	t.Helper()
	store, err := pairing.OpenStore("")
	if err != nil {
		t.Fatal(err)
	}
	return store
}
