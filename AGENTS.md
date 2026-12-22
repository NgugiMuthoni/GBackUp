# Project working guide

## Scope

GBackUp is an offline-first Android gallery and peer-backup application. Keep local gallery behavior independent from network availability. The signaling service must never store original media.

## Architecture

- Flutter/Dart owns the Android UI, local media workflows, SQLite metadata, and Android platform adapters.
- Go currently owns challenge registration, signed pairing requests, replacement/recovery state, and bounded HTTP signaling messages. Flutter's pairing client stores Ed25519 identity material in Android-backed secure storage and signs service requests.
- WebRTC data channels and coturn are architectural targets; peer media transport has not been implemented.
- Invitation links use an unverified `gbackup://` URI scheme for app handoff. Treat the link as a locator, not a credential; production deployment and the initial first-claim authorization tradeoff remain unresolved.
- `pairing-web/` is a static Cloudflare Pages site. Keep it fail-closed until public read-only resolver endpoints and exact-origin CORS exist; never expose or consume recovery bearer tokens from the page.
- Keep presentation, domain rules, persistence, platform services, and transport code in separate modules.
- Treat Phone B's backup manifest as authoritative. Never propagate deletions or delete B's files as a side effect of restore or unpairing.

## Security invariants

- The permanent invitation URL is an identifier, not an authentication secret.
- Device identity must be cryptographically authenticated; ordinary backup-device replacement requires B's termination and A's approval, while primary-device recovery is a separate B-approved transition that preserves B.
- Never log private keys, invitation credentials, recovery tokens, or media contents.
- Verify SHA-256 before marking received files restorable.
- If an invariant cannot be implemented and tested, document the limitation rather than implying it works.

## Development

- Keep this file and `PROGRESS.md` current at each implementation phase.
- Add concise comments only when they clarify non-obvious behavior or a safety invariant.
- Add focused tests for behavior changed; run Flutter analyze/tests and Android builds before release.
- Run backend checks from `server/` with `go test -count=1 ./...` and `go vet ./...`.
- Preserve existing files and user changes. Keep at most three versioned demo artifacts in `releases/`.
- Update the architecture/spec/schema/API/security documentation when implementation changes those contracts.
- Do not add AI co-author or attribution trailers to commits.
- Never claim real-device or cross-network behavior has been validated without testing it on devices and deployed infrastructure.

## Known environment limitations

- Flutter, Android SDK, and Go are installed.
- A configured Android emulator is available but must be started for runtime UI checks.
- No physical Android device is attached; the current APK uses the default Android debug signing key.
- Custom-scheme invitation handling is not Android-verified App Links and could be claimed by another installed app. Cross-network pairing requires a deployed HTTPS signaling endpoint; peer transfer may also require coturn.
- Pages association JSON contains a signing-certificate placeholder. Do not claim HTTPS App Links are verified until the production fingerprint, exact-host Android filters, and Flutter HTTPS route handling are configured and tested.
