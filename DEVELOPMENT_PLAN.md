# Development plan

1. **Architecture and constraints:** reviewed requirements; document data boundaries, state machines, protocol, schema, security conflict, and limitations.
2. **Project initialization:** scaffold Flutter Android app, establish formatting/analyze/test baseline, document agent rules.
3. **Offline gallery demo:** navigation, responsive gallery/dashboard/settings, theme persistence, selected-media import, local metadata and safe empty states.
4. **Media reliability:** private storage, hashing, duplicate prevention, playback/share/export, database migrations, focused tests.
5. **Identity and pairing:** Keystore identity, invitation/deep links, persisted pairing states, replacement state machine and tests. Go-side primary recovery link/request/approval transitions are now implemented, but Flutter identity, link handling, and UI integration remain.
6. **Go signaling service:** implement and test device/pairing/signaling API, rate limiting, replay resistance; validate with Go tooling.
7. **Peer sync and restore:** WebRTC, bounded chunks, resumable transfer, authoritative manifest deltas (including favourites/albums), verification and explicit restoration. Primary-recovery media restoration is part of this phase.
8. **Android background work:** WorkManager constraints, retries, foreground transfer rules and user-visible progress.
9. **Security and release validation:** unit/widget/backend tests, analyze, APK build, emulator checks, deployment and full documentation.

Phases 5-9 require separate validation and infrastructure; they must not be represented as complete merely because UI is present.
