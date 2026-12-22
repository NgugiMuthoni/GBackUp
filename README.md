# GBackUp

GBackUp is an Android gallery prototype for keeping media locally and coordinating a future peer-to-peer backup between two devices. The gallery works offline and stores imported originals in app-private storage.

> **Prototype status:** the local gallery and a Go pairing/signaling foundation are implemented and tested. The app can create/share a signed-service invitation, and a receiving installation can explicitly submit a claim. A static Cloudflare Pages site is prepared under [`pairing-web/`](pairing-web/), but no Pages site is deployed and the Go API has no public link-resolver endpoints. This does not transfer media or constitute a production-ready backup system. Automatic backup, WebRTC media transfer, backup browsing/restoration, Android background work, verified HTTPS App Links, and production service deployment are **not implemented**. Do not rely on this prototype as the only copy of important files.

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
- Create permanent invitations from the Backup screen using an HTTPS pairing-service URL, display/copy/share the generated `gbackup://invite` URI, and receive it in the Android app. The receiving phone displays a confirmation before registering its own Ed25519 identity and submitting a signed claim.
- Keep a demo APK in `releases/`; [`scripts/build_demo.ps1`](scripts/build_demo.ps1) keeps at most the three newest versioned APKs.

## Not ready for production

The app and service do not yet implement the requested complete backup product. In particular:

- The app has an unverified custom-scheme invitation handler, not verified Android HTTPS App Links; another installed app could register the same scheme.
- A static Cloudflare Pages pairing website is prepared in [`pairing-web/`](pairing-web/). Direct path routing and status UI are implemented, but resolver requests stay unavailable by default because matching public Go endpoints and CORS are absent.
- A pairing service URL must be configured by the user. No public service/domain is deployed for this project. A/B must reach the same HTTPS service for cross-network pairing.
- The Backup tab shows a disabled “Recover Primary Device” affordance. Recovery link/API flows are backend-only; the app cannot initiate, approve, or open them yet.
- The Backup tab includes an “Invitation link for Phone B” panel. Enter the service origin (for example `https://pair.example.org`) and tap “Create invitation link”; the app then saves and displays the returned link so it can be copied or shared. Copy/Share also remain available for previously entered links.
- The Go service automatically accepts the first claim for an invitation that has never been paired. Therefore the link is a locator, not an authorization secret, but the current first-claim behavior still has a documented race: anyone who obtains the invitation may claim it first. Do not share links publicly; a production-safe owner-approval flow is still required.
- `pairing-web/` contains Pages setup, route rewrites, security headers, and an Android Digital Asset Links template. Replace the signing fingerprint and finish the app's HTTPS route handling before enabling verified App Links. See [`pairing-web/README.md`](pairing-web/README.md) for missing public resolver API contracts and deployment blockers.
- Recovery currently restores pairing identity only. Backup manifest browsing, original media transfer/resume, selected/all restore, metadata application, and corruption/incomplete-backup recovery are not implemented.
- Go signaling messages are HTTP-polled; WebRTC connections, chunked file transfer, TURN/coturn, and transfer resume are absent.
- There is no automatic A→B backup queue, manual B→A sending, authoritative backup manifest, or media restoration workflow.
- WorkManager, foreground transfer services, notifications, network constraints, and reboot recovery are absent.
- No shared-storage export workflow, user-created albums, slideshow, external video-player setting, or actual Wi-Fi-only transfer option is implemented.
- The Go service's state is a local JSON file, not a production database. Signal queues are in memory and expire after five minutes.
- The API 37 emulator was used for an import/restart smoke test. No physical Android device, two-device transfer, NAT traversal, battery-restriction, or deployed-server test has been performed.
- The APK is signed with Flutter's default Android debug key. It is an installable demo, not a production-signed release.

See [`PROGRESS.md`](PROGRESS.md) for phase status and [`DEVELOPMENT_PLAN.md`](DEVELOPMENT_PLAN.md) for remaining phases.

## Create and share a Phone B invitation

There is no hosted pairing service configured for this project. The Go service source is in [`server/`](server/). For two phones, deploy that service behind HTTPS and make it reachable to both devices; enter the same service origin in the Backup screen on Phone A. Tap **Create invitation link**, then copy or share the generated link from the app. On Phone B, open the link with GBackUp installed and confirm the pairing request.

The current service automatically pairs the first claimant for a never-used invitation. It does not yet ask Phone A to approve that initial claimant, so only share the invitation privately with the intended device. Pairing currently synchronizes no media.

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

The reusable invitation identifier is not a credential. The receiving app asks the user before sending a claim, but the Go service currently accepts the first claim automatically; that confirms the receiving user's intent, not the owner's. A production pairing design needs approval on the owner phone or another trusted confirmation; see [`SECURITY.md`](SECURITY.md).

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
pairing-web/            Static Cloudflare Pages landing site and direct-link routes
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

The invitation first-claim behavior remains a security tradeoff: a registered receiving phone's explicit confirmation submits a claim, and the service can pair the first claimant without a separate approval on the owner phone. The link itself contains no private key, but it does not prove that the owner intended the claimant. Use only a trusted, private deployment until owner approval is implemented.

## Build and run the Android app

Prerequisites: Flutter/Dart, Android SDK/build tools, and an Android device or emulator.

```powershell
flutter pub get
flutter analyze
flutter test
flutter build apk --release --build-name=0.1.0 --build-number=6
```

The APK is written to `build\app\outputs\flutter-apk\app-release.apk`. For this demo, use the repository script to copy it into `releases/` and prune versions older than the newest three:

```powershell
.\scripts\build_demo.ps1 -Version 0.1.0 -BuildNumber 6
```

Increment the build number for each new APK so an existing version is not overwritten. If Windows blocks local PowerShell scripts under the current execution policy, follow the machine's approved policy; the APK can still be copied manually from the build output.

Current demo artifact: [`releases/GBackUp-v0.1.0-build6.apk`](releases/GBackUp-v0.1.0-build6.apk) (debug-signed; install for evaluation only). Install it with:

```powershell
adb install -r .\releases\GBackUp-v0.1.0-build6.apk
```

For distribution, configure a private release keystore outside the repository and update the Android release signing configuration. Never commit signing keys or passwords.

## Verification performed

- `dart format lib test`, `flutter analyze`, and `flutter test` pass (8 tests).
- `node --test` in `pairing-web/` covers 12 static-site tests; local browser checks of the homepage and direct invitation/recovery routes render as expected with the resolver unconfigured.
- `go test -count=1 ./...` and `go vet ./...` pass.
- The Go executable was built and its local `/healthz` endpoint returned `ok`.
- The previous demo APK (`build2`) installed and launched on the Android API 37 emulator. An image was imported through the document provider, appeared in the gallery, and remained after force-stop/relaunch.
- The current `build6` APK compiles and is debug-signed; a new emulator run could not be completed because ADB reported the emulator offline.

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
