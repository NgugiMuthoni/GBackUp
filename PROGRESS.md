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

- Added a dedicated “Invitation link for Phone B” panel to the Backup screen. Copy and Share remain enabled; if no link is saved, either opens a paste prompt that validates an HTTP(S) URL, saves it, and displays it as selectable text. A saved link can then be copied or shared directly.
- Added widget coverage for link entry, persistence, selection, and enabled actions. The Flutter app still does not obtain a real invitation from the Go service; users must provide an existing invitation URL until pairing-client/server integration is implemented.
- `flutter analyze` and all 4 Flutter tests pass. Built and signature-checked `releases/GBackUp-v0.1.0-build5.apk`; its checksum matches the Flutter build output. The release script pruned older APKs to keep no more than three versions. The emulator remains offline, so this build has not yet been installed and runtime-checked.

## 2026-12-22 — App-generated Phone B invitation

- Added a Flutter pairing API client that creates a persistent Ed25519 device identity in Android-backed secure storage, completes the Go challenge registration, signs the invitation request, and creates a `gbackup://invite` URI. The Backup screen now accepts the pairing-service origin, creates and persists the invitation, and surfaces API/save errors.
- Wired Android custom-scheme delivery and the app-links plugin. The receiving phone presents an explicit confirmation before registering its own identity and submitting the signed invitation claim. The generated link is then displayed, copied, or shared directly from the app.
- Added API-client tests for registration/request signatures, link output, insecure service URL rejection, and claim request signatures; added widget coverage for the receiving confirmation. `dart format`, `flutter analyze`, all 8 Flutter tests, Go `go test -count=1 ./...`, and `go vet ./...` pass.
- The custom URI scheme is not verified Android App Links. The existing Go service automatically accepts the first claim for an unused invitation without owner-phone approval, so the invitation locator still has a documented first-claim race. No public pairing service URL is deployed; users must run/deploy the Go service and configure its HTTPS origin. Pairing does not implement media transfer, and recovery remains backend-only.
- Built and packaged `releases/GBackUp-v0.1.0-build6.apk`; Android v2 signing verification passed and its SHA-256 matches the Flutter build output. The release folder retains builds 4–6.
- Started the configured API 37 emulator for runtime validation, but ADB still reports it `offline`; no physical device is attached. The APK has not been installed or launched, and real-device/cross-network pairing is unverified.

## 2026-12-22 — Cloudflare Pages pairing website

- Repository inspection found no existing HTML/CSS/JavaScript site, Pages configuration, or Android HTTPS App Link filter. The Go API has authenticated invitation creation/claim and recovery-token endpoints, but no public read-only invitation/recovery resolvers or CORS middleware. Recovery creates a bearer token, not a separate public recovery ID.
- Added a dependency-free static Pages site under `pairing-web/` with direct `/pair/{id}` and `/recover/{id}` rewrites, ID validation, allowlisted status rendering, generic unavailable/error states, app-open/install guidance, CSP/security headers, a 404 page, and an `assetlinks.json` signing-fingerprint placeholder.
- Resolver origin remains blank by default. The page fails closed and never calls the authenticated claim/recovery APIs; its README documents the public resolver/CORS contracts needed before live lookups. The app still needs exact-host HTTPS filters and Flutter URL handling before verified App Links can work end to end.
- Added built-in Node tests for route parsing, rewrites, asset-links JSON, status mapping, malformed IDs, HTTPS config, backend outage, and credential-free resolver requests. `node --test` passes (12 tests). Flutter `analyze` and all 8 Flutter tests also pass after correcting stale invitation-helper copy.
- Browser smoke checks of `/`, `/pair/test-invitation-id`, and `/recover/test-recovery-id` passed using a local Pages-style rewrite server; with the intentionally blank API origin, both direct links show the generic unavailable state. Live valid/revoked/expired responses, Android installed/uninstalled behavior, deployed HTTPS, and verified App Links remain untested because no resolver API, Pages domain, production signing fingerprint, or online emulator/device is available.

## 2026-12-22 — Cloudflare deployment routing fix

- Reproduced Cloudflare error 100324 with Wrangler Pages Dev 4.177.0. It identified `/pair/* /index.html 200` and `/recover/* /index.html 200` as loops: the `/index.html` target is normalized to `/`, which re-enters the wildcard source rule.
- Changed both 200 proxy targets to `/`. Wrangler now parses both rules with no loop warnings. No `wrangler.jsonc`/`wrangler.toml`, Worker entry point, or package deploy script exists; the reported `npx wrangler deploy` plus Worker name `gbackup` indicates a Worker/static-assets deployment, not Pages.
- Local Wrangler Pages checks returned 200 for `/`, `/pair/test-id`, `/recover/test-id`, malformed pair/recovery routes, and CSS/JS/asset-links; an unknown route returned 404. Browser checks showed malformed invitation/recovery messages and the custom 404 page. No Cloudflare credentials were used and no deployment was triggered.
- `node --check app.js` and `node --test` pass (12 tests). The expected Git-connected Pages settings remain root `pairing-web`, Framework None, an empty build command, output `.`, and branch `main`. Ignore local `.wrangler/` state. The live backend resolver and Android App Links blockers documented above remain.
