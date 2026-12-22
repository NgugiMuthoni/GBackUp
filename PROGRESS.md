# Project progress

## 2026-12-22 — Initial setup

- Reviewed the full product prompt and inspected the repository (only the MIT license was present).
- Recorded target architecture, database/API contracts, state machine, workflow, security risks, and phased delivery plan.
- Environment: Flutter 3.50.3/Dart 3.14.3, Android SDK 36, and Go 1.27.5 available; Go is installed at `C:\Program Files\Go\bin` but is not on this shell's PATH. Android API 37 emulator configured; no physical Android device attached.
- Security design has an unresolved conflict between automatic first pairing and protecting a public reusable invitation from unauthorized first claims.
- Implementation and validation status will be updated at each phase; no features are claimed complete until verified.

## 2026-12-22 — Flutter offline gallery demo

- Scaffolded the Android Flutter app and added app-private media storage, SQLite metadata, streaming SHA-256 deduplication, photo/video filters, filename search, smart collections, a photo zoom/video player view, favourites, share, confirmed local deletion, theme persistence, storage usage, and an honest unpaired/transfer-not-configured dashboard.
- Added focused widget tests for offline navigation, explicit pairing limitations, and persisted theme choice, plus a known-vector test for file hashing.
- `dart format`, `flutter analyze`, and `flutter test` passed after implementation (3 tests); the Android API 37 emulator was booted for validation.
- Not implemented yet: pairing identity and server, signaling/WebRTC/TURN transfer, backup/restore manifest and queue, Android WorkManager, export to shared storage, app links, and actual-device/network tests. The UI does not claim these features are working.

## 2026-12-22 — Coordination service foundation

- Added a Go HTTP service with challenge-based Ed25519 device registration, signed request authentication, persisted replay-nonce protection, permanent invitations, and the initial/replacement pairing state machine.
- Added authenticated HTTP offer/answer/ICE polling with bounded, short-lived in-memory queues. The server persists coordination metadata only and refuses non-loopback cleartext listeners.
- Added Go tests for replacement rejection/termination/approval, preventing approval bypass after termination, durable state/nonces, registration signatures, request replay, and paired-only signaling. `go test -count=1 ./...` and `go vet ./...` pass.
- Built the Go server binary and verified its live `/healthz` endpoint on loopback.
- Replaced the Android photo picker with the document-provider picker after the API 37 emulator's system Photo Picker crashed during the import interaction. The updated import path was validated in the final APK below.
- Built and launched the updated release APK on the API 37 emulator. Imported an image through the document provider, saw it in the gallery, and confirmed the local library remained after force-stop/relaunch. No GBackUp app-process crash occurred during this validation.
- The APK is signed with Flutter's default Android debug key and is for demonstration only. The project is still a local-gallery and coordination-service prototype; Flutter Keystore identity, WebRTC media transfer, backup manifests/restoration, WorkManager, verified App Links, production signing/deployment, and physical-device tests are outstanding.
- Packaged the verified demo APK at `releases/GBackUp-v0.1.0-build2.apk`; added a PowerShell packaging script that retains no more than three versioned APKs. Its syntax is validated, but this machine's PowerShell execution policy blocked running the script, so the already-built APK was copied manually. Replaced the scaffold README with setup instructions, security notes, verification results, architecture, and an explicit implemented/pending feature list.
- Final `flutter analyze`, `flutter test` (3 tests), Go `go test -count=1 ./...`, and `go vet ./...` passed. The packaged APK hash matches the verified build output, and APK signature verification succeeded.
