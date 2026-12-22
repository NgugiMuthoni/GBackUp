# Architecture

## System overview

```text
Flutter Android app A  <-- TLS/WSS signaling -->  Go coordination service
       |                                             |
  SQLite + private files                    pairing/presence state only
       |
  WebRTC data channel <=====================> Flutter Android app B
                          direct DTLS/SRTP
                   optional coturn relay (encrypted)
```

The app is offline-first. Android platform services are adapters behind domain interfaces, so gallery and queue behavior can be tested without Android services or network infrastructure. Signaling coordinates peers; it does not proxy or persist originals. TURN relays encrypted traffic and can incur bandwidth charges.

## Flutter layers

- `app/`: bootstrap, route/navigation, theme.
- `features/gallery/`: browsing, import, item details, media actions.
- `features/backup/`: status, manifest browsing, queue, restore.
- `features/pairing/`: device identity and pairing UI/state.
- `features/settings/`: preferences and storage/privacy controls.
- `data/`: SQLite repositories and app-private file store.
- `domain/`: entities, validation, hashing, queue/restore rules.
- `platform/`: Android media access, Keystore, WorkManager, notifications, App Links.
- `transport/`: signaling and peer transport abstractions.

## Go service

`cmd/server` starts the service. `internal/api` exposes versioned HTTPS/WebSocket endpoints; `identity` validates signed challenges; `pairing` enforces the one-active-peer state machine; `signaling` forwards bounded SDP/ICE messages; `store` persists only device and pairing metadata; `ratelimit` protects public invitation and registration endpoints. Use explicit persistence interfaces and never accept media payloads.

## Data flow

Import copies a user-selected file into app-private storage, hashes it incrementally, inserts metadata transactionally, and creates an idempotent A→B transfer job unless an identical verified item exists. A worker connects only when constraints allow, sends bounded chunks, and resumes from a persisted offset. B writes to a staging file, verifies the final hash, atomically commits the original and manifest record, then acknowledges. A records completion only after a verified receipt.

Restoration is initiated by the user. A fetches manifest deltas, selects available entries, requests each stable ID, receives into staging storage, verifies SHA-256, checks existing ID/hash, and commits a distinct local record without altering B.

## Pairing state transitions

```text
UNPAIRED --initial claim--> PAIRED(A,B)
PAIRED(A,B) --C requests--> REPLACEMENT_PENDING(A,B,C)
REPLACEMENT_PENDING --B rejects--> PAIRED(A,B)
REPLACEMENT_PENDING --B terminates--> WAITING_FOR_A_APPROVAL(A,C)
WAITING_FOR_A_APPROVAL --A rejects--> UNPAIRED (B's files retained)
WAITING_FOR_A_APPROVAL --A approves--> PAIRED(A,C)
```

B's termination ends only the relationship; it never deletes local files. A's approval is mandatory for every replacement. The service must not time out or silently take over an active slot.

## Manifest and synchronization

B is authoritative for entries it actually holds. Every manifest entry contains a stable media ID, content SHA-256, original filename, MIME type, size, media kind, original/receipt timestamps, sequence/version, and availability/integrity state. A stores its last synchronized sequence and asks for changes after it. Removal/missing content is represented as unavailable/tombstoned metadata, never as an instruction to delete A's original.

## Main risks

- Public reusable invitation plus automatic initial pairing has a first-claim authorization ambiguity (specified in `SECURITY.md`).
- Verified App Links need a controlled HTTPS domain and Android asset links.
- Network traversal is not guaranteed; TURN hosting and relay bandwidth may be necessary.
- WorkManager is persistent but not immediate; battery/network constraints and vendor policies delay work.
- Local private app files can be removed by uninstall/clear-data; export is necessary.
- Real Android transfer/reboot/battery validation requires configured devices and deployed signaling/TURN services.
