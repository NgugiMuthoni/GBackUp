# Security and privacy

## Security boundaries

- Original photos/videos stay in app-private device storage unless the user exports them.
- Signaling carries pairing metadata and WebRTC setup messages only; never upload media to the coordination server.
- Use TLS for API/signaling and WebRTC's DTLS/SRTP-protected peer transport. Validate device signatures against registered public identities.
- Keep private keys in Android Keystore. Do not serialize private keys, tokens, or media contents into logs, URLs, source, or ordinary preferences.
- Stage received files, calculate SHA-256, and make them visible/restorable only after verification and atomic commit.
- Device loss/reinstall loses access to its installation identity; ordinary backup-device replacement follows the explicit B-termination/A-approval process, while primary loss follows the separate B-approved recovery process. Existing media remains local to each device unless app data is cleared or the app is uninstalled.
- Primary-device recovery is a distinct flow: only active backup device B can mint a cryptographically random, expiring, single-use token. The server stores its digest; a token only submits a request and never authorizes recovery by itself. B explicitly approves or rejects the new authenticated device. Approval changes the primary identity and revokes the old identity atomically while retaining B as backup.

## Invitation risk

A permanent link is reusable and public-looking by design. Making it sufficient to grant access is unsafe; making initial pairing automatic without confirmation from A leaves a first-claim race. A valid B signature proves B controls its key, not that A intended to pair with B. A production-safe design needs an additional channel (for example a short confirmation code exchanged by the people/devices) or approval on A. This is a product requirement conflict, not something TLS alone solves.

The Android client stores its Ed25519 seed using `flutter_secure_storage`, registers a public identity, signs API requests, and asks the receiving user to confirm before submitting an invitation claim. The Go service still accepts the first claim for an unused invitation without owner-phone approval; the receiving confirmation does not close that owner-authorization gap. The current `gbackup://` scheme is also unverified and may be claimed by another installed app. Do not treat either the link or the app handoff as proof of the owner's intent.

The static pairing website is informational only: it never submits a claim, approves pairing, or sends a recovery request. It uses no credentials/cookies and renders only an allowlisted resolver status. Public resolver endpoints and exact-origin CORS are not implemented in Go, so the website leaves its API origin unset and fails closed. Recovery URLs must use a public opaque ID distinct from the current bearer recovery token; never place the current token in the URL or serve it to the browser.

## Threats and mitigations

- **Replay:** signed nonce-bound messages, timestamp windows, persisted nonce/session tracking.
- **Unauthorized replacement:** keep the existing pair intact until B explicitly terminates; require A approval before new pairing activates.
- **Recovery token theft/replay:** bind the token to its pairing, expire it, consume it on the first request, rate-limit authenticated recovery operations, require B approval, and reject revoked device identities. Rejection preserves the old pairing and requires a newly issued recovery token for another attempt.
- **Corruption/duplicate retries:** content hash verification, idempotency keys, staging files, atomic commits.
- **Server compromise:** server holds public identity and coordination metadata only; peer media remains end-to-end encrypted.
- **Resource abuse:** bounded signaling message sizes, rate limits, connection limits, and backoff.
- **Data loss:** warn before destructive operations; do not cascade deletes or delete backups on restore/unpair; provide export and clear uninstall/clear-data warnings.

## Validation required before production

Review key algorithms and Android Keystore integration; test replay/unauthorized pairing; audit dependencies; validate HTTPS/App Links; exercise direct and TURN-only paths; test process death, reboot, battery constraints, network changes, and storage exhaustion on real devices. These checks are not complete until executed.

The current coordination service accepts Ed25519 public keys and signed requests, persists public pairing metadata and short-lived replay nonces, and requires TLS for non-loopback listeners. Flutter key material uses Android-backed secure storage, but owner-approved initial pairing, a verified HTTPS App Link, a deployed service, and two-device validation are not complete. Do not expose this prototype as a production pairing system.
