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
- `POST /v1/pairings/claim` with `{ "invitationId": "..." }`: atomically creates the initial pairing if the owner has never paired. Otherwise creates a replacement request; it never replaces an active pair. The Flutter app requires the receiving user to confirm before it sends this signed request.
- `GET /v1/replacements/pending`: list requests addressed to the authenticated current backup device or invitation owner. Requests remain available while devices are offline.
- `POST /v1/replacements/{requestID}/decision` with `{ "terminate": false }`: reject while preserving the active pairing, or set `terminate` to `true` to end the old relationship and retain B's files.
- `POST /v1/replacements/{requestID}/approval` with `{ "approve": true }`: only the invitation owner may approve a replacement after B's termination. Rejection leaves the invitation requiring owner approval for future claims.
- `GET /v1/pairings/{pairingID}`: fetch state as either authenticated participant.
- `POST /v1/pairings/{pairingID}/signals`: send a JSON `offer`, `answer`, or `ice_candidate` message to the other active participant. Payloads are limited to 64 KiB.
- `GET /v1/pairings/{pairingID}/signals?after={sequence}`: poll bounded, in-memory signaling messages for the authenticated participant. Messages expire after five minutes, and queues have per-peer and global size limits.
- `POST /v1/pairings/{pairingID}/recovery-links`: only the paired backup device can issue a recovery token. Returns the token once and its expiry; default lifetime is 30 minutes and server configuration accepts 1 minute through 24 hours.
- `POST /v1/recovery/requests` with `{ "token": "..." }`: a newly registered, signed device submits a recovery request. The token is single-use; a duplicate retry from the same candidate returns the original pending request.
- `GET /v1/recovery/requests/pending`: list pending requests for the authenticated backup device, including the candidate device name and identity.
- `POST /v1/recovery/requests/{requestID}/decision` with `{ "approve": false }`: reject the request while leaving the existing primary and backup pairing active. The consumed token cannot be retried; issue another from B if needed.
- `POST /v1/recovery/requests/{requestID}/decision` with `{ "approve": true }`: only B can approve. The service atomically creates the new primary pairing, transfers permanent invitation ownership, marks the former pairing recovered, and revokes A's old identity. B remains the backup device.
- `GET /healthz`: unauthenticated service health.

Configure the link lifetime with `GBACKUP_RECOVERY_LINK_TTL` (Go duration syntax, for example `45m`). Expired, used, and superseded tokens are rejected. Only the SHA-256 digest of the random 256-bit token is persisted. Recovery operations are rate-limited per authenticated device to five per minute in addition to the general source-address limit. The token cannot replace the signed request identity or B's approval.

The recovery endpoint returns a one-time token, not a recovery URL. Android recovery-link creation/handling and the link-to-request UI are not implemented.

## Pairing website resolver requirements

The static Cloudflare Pages site in `pairing-web/` uses configurable read-only resolver paths:

- `GET /v1/public/invitations/{id}` should return only a public status such as `{"status":"valid"}` or `{"status":"revoked"}`. Unknown IDs should return `404`.
- `GET /v1/public/recoveries/{id}` should return only `{"status":"valid"}` for an unused, unexpired recovery link, `410` for expired links, and `404` for unknown, revoked, or used links.

These are **proposed integration contracts, not implemented routes**. The current service has no unauthenticated invitation/recovery lookup and no CORS middleware. Do not configure the Pages site to call the authenticated claim or recovery-submission endpoints as a substitute. Add exact-origin CORS for the chosen Pages host, allow only `GET`/`OPTIONS`, omit credentials, rate-limit lookups, and return no device names, owner IDs, pairing details, tokens, or media metadata. The current recovery API returns a one-time token rather than a separate public recovery ID; that model must change before `/recover/{id}` can resolve safely.

The website's `/.well-known/assetlinks.json` is a template. Android HTTPS App Links also require exact-host intent filters and Flutter route handling; those are not enabled in the current app.

## Persistence and limitations

The service writes public identities, invitation/pairing state, replacement requests, and replay nonces to a private JSON state file. It stores no media. Protect and back up the state file as sensitive coordination metadata.

WebSocket signaling, presence, WebRTC data transfer, TURN configuration, and a production persistent database remain unimplemented; do not deploy this API as a complete backup service. The app creates `gbackup://invite?server=...&invitationId=...` links, which Android handles with an unverified custom URI scheme; HTTPS App Links are not configured. The first-claim race for an unpaired permanent invitation remains a documented product/security conflict in `SECURITY.md`.

The Flutter client currently covers device registration, invitation creation, and signed invitation claims only. The recovery endpoints establish an authenticated state transition only. Backup manifest browsing, media transfer/resume, and gallery restoration are not implemented; a successful recovery currently restores identity/pairing state, not media.
