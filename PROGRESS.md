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

## 2026-12-22 — Primary-device recovery foundation

- Added a recovery path separate from backup-device replacement. The paired backup device can issue a random 256-bit single-use token with a configurable 1-minute to 24-hour expiry (default 30 minutes); only the SHA-256 token digest is stored.
- A newly registered, signed device can submit a request. The backup device can inspect the requesting device name/ID and explicitly approve or reject. Reject leaves the old pairing active and consumes the link. Approval atomically keeps the same backup device, creates a new primary pairing, transfers permanent invitation ownership, marks the previous pairing recovered, and revokes the old primary identity. Signed requests from revoked identities are refused. Per-device recovery actions are limited to five per minute.
- Added API/state tests for approval, rejection, expiry, link reuse, token-at-rest secrecy, candidate self-approval prevention, repeated recovery, backup retention, and revoked-identity denial. This feature currently exists only in the Go coordinator; the Backup tab shows the requested recovery action disabled because app identity/link integration is not implemented.
- Documented manifest fields for stable IDs, names, dates, favourites, and album membership. The schema is a target contract only: manifest browsing, media transfer/resume, metadata restoration, SHA-256 verification of restored media, and the complete recovery acceptance criteria remain unimplemented.
- Rebuilt and packaged `releases/GBackUp-v0.1.0-build3.apk` with the disabled, clearly explained recovery action. The script retained two versions (under the three-version cap); its SHA-256 matches the build output and APK signature verification passed.
- Tried to launch the API 37 emulator for a fresh smoke test, but Android Debug Bridge remained `offline` and the emulator did not finish booting within three minutes. The APK therefore was not installed/launched in this phase; the prior build2 import/restart test remains the latest runtime check.

## 2026-12-22 — Phone B invitation display

- Added a dedicated “Invitation link for Phone B” panel to the Backup screen. When supplied a valid link it displays it as selectable text and provides Copy link and Share link actions; without one, the screen explains that pairing-service integration is required and disables those actions rather than inventing a URL.
- Added widget coverage for the unavailable-link state and the configured-link display/actions. The Flutter app still does not obtain a real invitation from the Go service, so generating or seeing a live link requires the pending pairing-client/server integration.
- `flutter analyze` and all 4 Flutter tests pass. Built and signature-checked `releases/GBackUp-v0.1.0-build4.apk`; its checksum matches the Flutter build output. The release script retains at most three versions. The emulator remains offline, so this build has not yet been installed and runtime-checked.
