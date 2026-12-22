# GBackUp

GBackUp is an Android gallery prototype for keeping media locally and coordinating a future peer-to-peer backup between two devices. The gallery works offline and stores imported originals in app-private storage.

> **Prototype status:** the local gallery and a Go pairing/signaling foundation are implemented and tested. Automatic backup, WebRTC media transfer, backup browsing/restoration, Android background work, verified App Links, and production device pairing are **not implemented**. The app deliberately shows “No device paired”; it does not simulate successful backups. Do not rely on this prototype as the only copy of important files.

## What works today

- Import photos and videos using Android's document provider.
- Copy imports into the app's private media directory and index metadata in SQLite.
- Stream SHA-256 over files; skip an import when an identical intact media ID is already present.
- Browse a lazy grid with photo/video/favourites filters, filename search, and smart collections.
- View photos with zoom and play videos in the built-in player.
- Favourite, share, inspect SHA-256/file details, and explicitly delete a local item. Deleting here has no remote effect.
- Persist system/light/dark theme preference.
- Show local app-media storage usage and warn about uninstall/clear-data loss.
- Run a Go coordination API with signed device registration/requests, pairing/replacement state transitions, and bounded short-lived HTTP offer/answer/ICE message polling.
- Run separate Go primary-device recovery endpoints: B issues a hashed-at-rest single-use recovery token; a new registered identity requests recovery; B explicitly approves or rejects; approval transfers the primary slot and revokes the old identity without replacing B.
- Keep a demo APK in `releases/`; [`scripts/build_demo.ps1`](scripts/build_demo.ps1) keeps at most the three newest versioned APKs.

## Not ready for production

The app and service do not yet implement the requested complete backup product. In particular:

- The Flutter app does not create/register an identity with Android Keystore or call the Go API.
- There is no invitation-link/App Links flow in the Android app.
- The Backup tab shows a disabled “Recover Primary Device” affordance. Recovery link/API flows are backend-only; the app cannot initiate, approve, or open them yet.
- The Backup tab includes an “Invitation link for Phone B” panel. Copy and Share stay enabled; if no link is saved, either action asks you to paste an existing HTTP(S) invitation, then saves and displays it. The app still cannot generate an invitation because pairing-service integration is not wired into this demo.
- Recovery currently restores pairing identity only. Backup manifest browsing, original media transfer/resume, selected/all restore, metadata application, and corruption/incomplete-backup recovery are not implemented.
- Go signaling messages are HTTP-polled; WebRTC connections, chunked file transfer, TURN/coturn, and transfer resume are absent.
- There is no automatic A→B backup queue, manual B→A sending, authoritative backup manifest, or media restoration workflow.
- WorkManager, foreground transfer services, notifications, network constraints, and reboot recovery are absent.
- No shared-storage export workflow, user-created albums, slideshow, external video-player setting, or actual Wi-Fi-only transfer option is implemented.
- The Go service's state is a local JSON file, not a production database. Signal queues are in memory and expire after five minutes.
- The API 37 emulator was used for an import/restart smoke test. No physical Android device, two-device transfer, NAT traversal, battery-restriction, or deployed-server test has been performed.
- The APK is signed with Flutter's default Android debug key. It is an installable demo, not a production-signed release.

See [`PROGRESS.md`](PROGRESS.md) for phase status and [`DEVELOPMENT_PLAN.md`](DEVELOPMENT_PLAN.md) for remaining phases.

## Architecture

```text
Android Phone A (Flutter) -- signed HTTPS requests --> Go coordination API
          |                                             |
   private files + SQLite                       pairing/signaling metadata
          |
          +-- planned WebRTC data channel <----> Android Phone B
                       optional coturn relay
```

The intended design is offline-first. The coordination server must never receive original media; a deployed TURN relay may relay encrypted WebRTC traffic and incur bandwidth charges. The current Go API relays only bounded JSON signaling messages and does not carry files.

The reusable invitation identifier is not a credential. A remaining product/security conflict is that “automatically accept the first backup device” cannot prove the owner's intent if anyone can obtain the permanent public link. A production pairing design needs an additional out-of-band confirmation or an explicit compromise; see [`SECURITY.md`](SECURITY.md).

### Project layout

```text
lib/
  app/                 App bootstrap, theme, and navigation
  data/                SQLite media repository and private file imports
  domain/              Media entities and filters
  features/
    albums/            Smart collections
    backup/            Honest pairing/backup status
    gallery/           Media grid and viewer
    settings/          Theme, storage, and privacy settings
server/
  cmd/gbackup-server/  Go HTTP service entry point
  internal/httpapi/    Signed REST API and signal polling
  internal/pairing/    Durable pairing and replacement state machine
test/                  Flutter widget and hash tests
scripts/               APK packaging and three-version retention
releases/              Versioned demo APK artifacts
```

## Local media and data

Imports are copied into the app's private documents directory under `media/`; SQLite metadata is stored in `gbackup.db`. The implemented database currently contains the `media` table and indexes. Media IDs are the content SHA-256 hex digest, so identical file contents are deduplicated. Hashing is streamed rather than loading an entire video into memory. Grid photos use bounded decode sizes; videos are played from their local file.

The fuller target schema—including albums, transfer jobs, restore jobs, pairings, and B's authoritative backup manifest—is described in [`DATABASE_SCHEMA.md`](DATABASE_SCHEMA.md), but those tables are not all implemented yet. Uninstalling the app or clearing its data may delete private files; export important media before doing so.

## Go coordination API

### Run locally

Install Go 1.27 or newer, then from the repository root:

```powershell
$env:Path = "$env:ProgramFiles\Go\bin;$env:Path"
Set-Location .\server
go test -count=1 ./...
go vet ./...
go run .\cmd\gbackup-server
```

The default listener is `127.0.0.1:8080`, and the default state file is `server\data\state.json`. `GET http://127.0.0.1:8080/healthz` returns `{"status":"ok"}`.

To listen beyond loopback, configure both `GBACKUP_TLS_CERT` and `GBACKUP_TLS_KEY`; the server enforces TLS 1.2 or newer. For example:

```powershell
$env:GBACKUP_LISTEN_ADDR = ':8443'
$env:GBACKUP_TLS_CERT = 'C:\path\to\fullchain.pem'
$env:GBACKUP_TLS_KEY = 'C:\path\to\private-key.pem'
$env:GBACKUP_STATE_PATH = 'C:\var\lib\gbackup\state.json'
go run .\cmd\gbackup-server
```

Protect the state file: it contains public device identities, invitation/pairing state, replacement requests, and replay-protection nonces. It contains no media or private keys. The service uses a private file mode and atomic replacement, but this storage is not a substitute for a production database/backup strategy.

Set `GBACKUP_RECOVERY_LINK_TTL` to configure the separate primary recovery token expiry, for example `45m`; valid values range from `1m` to `24h` (default `30m`). B generates these tokens only for its active pair. The token is returned once and must be treated as sensitive; the API does not yet produce a working Android App Link. The replacement device still needs its own registered Ed25519 identity, and B must approve each request. See [`API_DOCUMENTATION.md`](API_DOCUMENTATION.md) for all recovery endpoints and [`SECURITY.md`](SECURITY.md) for the guarantees and limitations.

Implemented routes include challenge/device registration, permanent invitations, first claims, replacement decisions/approval, pairing lookup, `/signals` POST/poll, and `/healthz`. Authenticated requests use Ed25519 signatures, timestamps, body hashes, and persisted per-device nonces. Detailed wire shapes and signature construction are in [`API_DOCUMENTATION.md`](API_DOCUMENTATION.md).

The invitation first-claim behavior remains a security tradeoff: possession of the invitation ID plus a self-authenticated device key can win an unpaired invitation. The link itself contains no private key, but it does not prove that the owner intended the claimant.

## Build and run the Android app

Prerequisites: Flutter/Dart, Android SDK/build tools, and an Android device or emulator.

```powershell
flutter pub get
flutter analyze
flutter test
flutter build apk --release --build-name=0.1.0 --build-number=5
```

The APK is written to `build\app\outputs\flutter-apk\app-release.apk`. For this demo, use the repository script to copy it into `releases/` and prune versions older than the newest three:

```powershell
.\scripts\build_demo.ps1 -Version 0.1.0 -BuildNumber 5
```

Increment the build number for each new APK so an existing version is not overwritten. If Windows blocks local PowerShell scripts under the current execution policy, follow the machine's approved policy; the APK can still be copied manually from the build output.

Current demo artifact: [`releases/GBackUp-v0.1.0-build5.apk`](releases/GBackUp-v0.1.0-build5.apk) (debug-signed; install for evaluation only). Install it with:

```powershell
adb install -r .\releases\GBackUp-v0.1.0-build5.apk
```

For distribution, configure a private release keystore outside the repository and update the Android release signing configuration. Never commit signing keys or passwords.

## Verification performed

- `dart format lib test`, `flutter analyze`, and `flutter test` pass (4 tests).
- `go test -count=1 ./...` and `go vet ./...` pass.
- The Go executable was built and its local `/healthz` endpoint returned `ok`.
- The previous demo APK (`build2`) installed and launched on the Android API 37 emulator. An image was imported through the document provider, appeared in the gallery, and remained after force-stop/relaunch.
- The current `build5` APK compiled, was signed, and matches its copied release artifact; a new emulator run could not be completed because ADB reported the emulator offline.

This does not validate real devices, two-device pairing, WebRTC, large transfers, restoration, TURN, background scheduling, or production signing.

## Requirements and design references

- [`PROJECT_SPECIFICATION.md`](PROJECT_SPECIFICATION.md) — product behavior and explicit acceptance gaps.
- [`ARCHITECTURE.md`](ARCHITECTURE.md) — system boundaries, data flow, and pairing state machine.
- [`DATABASE_SCHEMA.md`](DATABASE_SCHEMA.md) — implemented versus target local schema.
- [`API_DOCUMENTATION.md`](API_DOCUMENTATION.md) — signed Go API contracts and current limitations.
- [`SECURITY.md`](SECURITY.md) — threat model, invitation conflict, and production validation.
- [`DEVELOPMENT_PLAN.md`](DEVELOPMENT_PLAN.md) — incremental completion plan.
- [`PROGRESS.md`](PROGRESS.md) — current implementation and test status.
- [`AGENTS.md`](AGENTS.md) — repository engineering rules.

## License

MIT. See [`LICENSE`](LICENSE).
