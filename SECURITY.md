# Security and privacy

## Security boundaries

- Original photos/videos stay in app-private device storage unless the user exports them.
- Signaling carries pairing metadata and WebRTC setup messages only; never upload media to the coordination server.
- Use TLS for API/signaling and WebRTC's DTLS/SRTP-protected peer transport. Validate device signatures against registered public identities.
- Keep private keys in Android Keystore. Do not serialize private keys, tokens, or media contents into logs, URLs, source, or ordinary preferences.
- Stage received files, calculate SHA-256, and make them visible/restorable only after verification and atomic commit.
- Device loss/reinstall loses access to its installation identity; replacement must follow the explicit B-termination/A-approval process. Existing media remains local to each device unless app data is cleared or the app is uninstalled.

## Invitation risk

A permanent link is reusable and public-looking by design. Making it sufficient to grant access is unsafe; making initial pairing automatic without confirmation from A leaves a first-claim race. A valid B signature proves B controls its key, not that A intended to pair with B. A production-safe design needs an additional channel (for example a short confirmation code exchanged by the people/devices) or approval on A. This is a product requirement conflict, not something TLS alone solves.

## Threats and mitigations

- **Replay:** signed nonce-bound messages, timestamp windows, persisted nonce/session tracking.
- **Unauthorized replacement:** keep the existing pair intact until B explicitly terminates; require A approval before new pairing activates.
- **Corruption/duplicate retries:** content hash verification, idempotency keys, staging files, atomic commits.
- **Server compromise:** server holds public identity and coordination metadata only; peer media remains end-to-end encrypted.
- **Resource abuse:** bounded signaling message sizes, rate limits, connection limits, and backoff.
- **Data loss:** warn before destructive operations; do not cascade deletes or delete backups on restore/unpair; provide export and clear uninstall/clear-data warnings.

## Validation required before production

Review key algorithms and Android Keystore integration; test replay/unauthorized pairing; audit dependencies; validate HTTPS/App Links; exercise direct and TURN-only paths; test process death, reboot, battery constraints, network changes, and storage exhaustion on real devices. These checks are not complete until executed.

The current coordination service accepts Ed25519 public keys and signed requests, persists public pairing metadata and short-lived replay nonces, and requires TLS for non-loopback listeners. Flutter-side key creation/Keystore integration is not implemented, so the server API must not be exposed as an operational pairing system yet.
