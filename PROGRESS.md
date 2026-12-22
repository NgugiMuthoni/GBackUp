# Project progress

## 2026-12-22 — Initial setup

- Reviewed the full product prompt and inspected the repository (only the MIT license was present).
- Recorded target architecture, database/API contracts, state machine, workflow, security risks, and phased delivery plan.
- Environment: Flutter 3.50.3/Dart 3.14.3 and Android SDK 36 available; Android API 37 emulator configured; no Go executable; no physical Android device attached.
- Security design has an unresolved conflict between automatic first pairing and protecting a public reusable invitation from unauthorized first claims.
- Implementation and validation status will be updated at each phase; no features are claimed complete until verified.

## 2026-12-22 — Flutter offline gallery demo

- Scaffolded the Android Flutter app and added app-private media storage, SQLite metadata, streaming SHA-256 deduplication, photo/video filters, filename search, smart collections, a photo zoom/video player view, favourites, share, confirmed local deletion, theme persistence, storage usage, and an honest unpaired/transfer-not-configured dashboard.
- Added focused widget tests for offline navigation, explicit pairing limitations, and persisted theme choice, plus a known-vector test for file hashing.
- `dart format`, `flutter analyze`, and `flutter test` passed after implementation (3 tests); release APK build is in progress and the Android API 37 emulator has booted.
- Not implemented yet: pairing identity and server, signaling/WebRTC/TURN transfer, backup/restore manifest and queue, Android WorkManager, export to shared storage, app links, and actual-device/network tests. The UI does not claim these features are working.

## 2026-12-22 — Coordination service foundation

- Added a Go HTTP service with challenge-based Ed25519 device registration, signed request authentication, persisted replay-nonce protection, permanent invitations, and the initial/replacement pairing state machine.
- Added authenticated HTTP offer/answer/ICE polling with bounded, short-lived in-memory queues. The server persists coordination metadata only and refuses non-loopback cleartext listeners.
- Added Go tests for replacement rejection/termination/approval, preventing approval bypass after termination, durable state/nonces, registration signatures, request replay, and paired-only signaling. `go test -count=1 ./...` and `go vet ./...` pass.
- Built the Go server binary and verified its live `/healthz` endpoint on loopback.
- Replaced the Android photo picker with the document-provider picker after the API 37 emulator's system Photo Picker crashed during the import interaction. The updated import path and final APK still need emulator validation.
- The first APK built and launched on the emulator, but it predates the latest import-provider changes. Current implementation remains a local-gallery and coordination-service prototype; Flutter Keystore identity, WebRTC media transfer, backup manifests/restoration, WorkManager, verified App Links, and production deployment are still outstanding.
