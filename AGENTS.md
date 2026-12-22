# Project working guide

## Scope

GBackUp is an offline-first Android gallery and peer-backup application. Keep local gallery behavior independent from network availability. The signaling service must never store original media.

## Architecture

- Flutter/Dart owns the Android UI, local media workflows, SQLite metadata, and Android platform adapters.
- Go owns device registration, authenticated pairing state, and WebRTC signaling only.
- WebRTC data channels carry encrypted peer-to-peer media; self-hosted coturn is an optional relay.
- Keep presentation, domain rules, persistence, platform services, and transport code in separate modules.
- Treat Phone B's backup manifest as authoritative. Never propagate deletions or delete B's files as a side effect of restore or unpairing.

## Security invariants

- The permanent invitation URL is an identifier, not an authentication secret.
- Device identity must be cryptographically authenticated; replacement always requires B's termination and A's approval.
- Never log private keys, invitation credentials, or media contents.
- Verify SHA-256 before marking received files restorable.
- If an invariant cannot be implemented and tested, document the limitation rather than implying it works.

## Development

- Keep this file and `PROGRESS.md` current at each implementation phase.
- Add concise comments only when they clarify non-obvious behavior or a safety invariant.
- Add focused tests for behavior changed; run Flutter analyze/tests and Android builds before release.
- Preserve existing files and user changes. Keep at most three versioned demo artifacts in `releases/`.
- Update the architecture/spec/schema/API/security documentation when implementation changes those contracts.
- Do not add AI co-author or attribution trailers to commits.
- Never claim real-device or cross-network behavior has been validated without testing it on devices and deployed infrastructure.

## Known environment limitations

- Flutter and Android SDK are available; Go is not currently installed.
- A configured Android emulator is available but must be started for runtime UI checks.
- App Links require a verified website/domain. Cross-network peer transfer requires a deployed signaling endpoint and may require coturn.
