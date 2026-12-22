# Coordination API (target contract)

All endpoints require TLS. WebSocket signaling sessions authenticate each message with a signed, short-lived nonce-bound envelope. The service stores device/pairing metadata only. Media bytes are not accepted by HTTP or WebSocket endpoints.

## Endpoints

- `POST /v1/devices/register`: submit public key and signed server challenge; returns device ID and fresh challenge.
- `POST /v1/invitations`: authenticated A creates/retrieves its permanent opaque invitation ID.
- `POST /v1/pairings/claim`: B proves possession of its private key and submits invitation ID; atomic first claim only if the slot is empty.
- `POST /v1/pairings/{id}/replacement-requests`: C asks for replacement; notifies B without displacing it.
- `POST /v1/pairings/{id}/replacement-decision`: B rejects or terminates; termination retains B's files and puts C in an approval-waiting state.
- `POST /v1/pairings/{id}/approval`: A approves/rejects the waiting replacement.
- `GET /v1/presence/{peerId}`: authenticated availability hint.
- `GET /v1/manifest?after={sequence}`: peer data-channel protocol, not a server media-store endpoint.
- `WS /v1/signaling`: authenticated, size-limited SDP/ICE and pairing events only.

## Signaling envelopes

Each message carries protocol version, sender/target device IDs, pairing ID, monotonically increasing nonce, issued-at time, message type, bounded payload, and signature. Reject stale timestamps, nonce replay, unknown pairing participants, oversized payloads, and unsupported versions. SDP/ICE payloads are passed through only to an authorized peer.

## Operational requirements

Apply per-IP and per-invitation rate limits; redact identifiers and payloads from routine logs; persist pairing decisions transactionally; retain pending replacement requests across temporary disconnects; do not expire an active pairing. Production endpoints, certificates, authentication, and persistence remain deployment configuration, never client-embedded secrets.
