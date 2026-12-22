# Development plan

1. **Architecture and constraints:** reviewed requirements; document data boundaries, state machines, protocol, schema, security conflict, and limitations.
2. **Project initialization:** scaffold Flutter Android app, establish formatting/analyze/test baseline, document agent rules.
3. **Offline gallery demo:** navigation, responsive gallery/dashboard/settings, theme persistence, selected-media import, local metadata and safe empty states.
4. **Media reliability:** private storage, hashing, duplicate prevention, playback/share/export, database migrations, focused tests.
5. **Identity and pairing:** Flutter stores Ed25519 identity material in Android-backed secure storage and handles the existing custom invitation scheme; Go registration, invitations, replacement states, and recovery transitions are tested. Verified HTTPS App Links and full app-side recovery are not complete.
6. **Go signaling service:** implement and test device/pairing/signaling API, rate limiting, replay resistance; validate with Go tooling.
7. **Peer sync and restore:** WebRTC, bounded chunks, resumable transfer, authoritative manifest deltas (including favourites/albums), verification and explicit restoration. Primary-recovery media restoration is part of this phase.
8. **Android background work:** WorkManager constraints, retries, foreground transfer rules and user-visible progress.
9. **Security and release validation:** unit/widget/backend tests, analyze, APK build, emulator checks, deployment and full documentation.
10. **Pairing website:** static Pages site and direct invitation/recovery routes are prepared under `pairing-web/`. Deployment and live status checks await public read-only Go resolvers, CORS, a chosen Pages hostname, production signing fingerprints, and HTTPS route handling in Flutter.

Phases 5-9 require separate validation and infrastructure; they must not be represented as complete merely because UI is present.
