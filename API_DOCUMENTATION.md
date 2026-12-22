# Coordination API

The Go service lives in `server/`. The implemented endpoints coordinate identities and pairings only; original media is never accepted by the HTTP service. Signaling/WebRTC transport is not implemented yet.

All authenticated requests require Ed25519 signatures. Local development defaults to `127.0.0.1:8080`; public listeners require HTTPS configured with a certificate and private key. Request bodies are limited to 1 MiB and source addresses are limited to 120 requests per minute.

## Device registration

### `POST /v1/challenges`

Returns a random, single-use challenge valid for five minutes:

```json
{ "challenge": "base64url...", "expiresInSeconds": 300 }
```

### `POST /v1/devices/register`

Register a public Ed25519 key by proving possession of its private key:

```json
{
  "publicKey": "base64-standard-encoded-32-byte-key",
  "challenge": "challenge-from-server",
  "signature": "base64-standard-encoded-signature",
  "name": "Phone A"
}
```

The signature covers UTF-8 `gbackup-register-v1\n{challenge}`. The response includes a stable device ID derived from SHA-256 of the public key. Private keys remain client-side.

## Authenticated requests

Set `X-Device-ID`, `X-Timestamp` (Unix seconds), `X-Nonce` (unique per device), and `X-Signature` (standard Base64 Ed25519 signature). The signed UTF-8 message is:

```text
{timestamp}
{nonce}
{HTTP method}
{request URI including query}
{lowercase hex SHA-256 of exact request body bytes}
```

Nonces are persisted with pairing metadata and expire after the five-minute signature window. Timestamps outside that window and replayed nonces are rejected.

## Pairing endpoints

- `POST /v1/invitations`: create or retrieve the device owner's permanent invitation identifier.
- `POST /v1/pairings/claim` with `{ "invitationId": "..." }`: atomically creates the initial pairing if the owner has never paired. Otherwise creates a replacement request; it never replaces an active pair.
- `GET /v1/replacements/pending`: list requests addressed to the authenticated current backup device or invitation owner. Requests remain available while devices are offline.
- `POST /v1/replacements/{requestID}/decision` with `{ "terminate": false }`: reject while preserving the active pairing, or set `terminate` to `true` to end the old relationship and retain B's files.
- `POST /v1/replacements/{requestID}/approval` with `{ "approve": true }`: only the invitation owner may approve a replacement after B's termination. Rejection leaves the invitation requiring owner approval for future claims.
- `GET /v1/pairings/{pairingID}`: fetch state as either authenticated participant.
- `POST /v1/pairings/{pairingID}/signals`: send a JSON `offer`, `answer`, or `ice_candidate` message to the other active participant. Payloads are limited to 64 KiB.
- `GET /v1/pairings/{pairingID}/signals?after={sequence}`: poll bounded, in-memory signaling messages for the authenticated participant. Messages expire after five minutes, and queues have per-peer and global size limits.
- `GET /healthz`: unauthenticated service health.

## Persistence and limitations

The service writes public identities, invitation/pairing state, replacement requests, and replay nonces to a private JSON state file. It stores no media. Protect and back up the state file as sensitive coordination metadata.

WebSocket signaling, presence, WebRTC data transfer, TURN configuration, and a production persistent database remain unimplemented; do not deploy this API as a complete backup service. The first-claim race for an unpaired permanent invitation remains a documented product/security conflict in `SECURITY.md`.
