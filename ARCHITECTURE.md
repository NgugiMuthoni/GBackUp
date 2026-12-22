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
- `pairing-web/`: static Cloudflare Pages landing site for permanent invitation and recovery paths; it is not deployed and cannot resolve links until safe public API endpoints exist.

## Go service

The current service is in `server/cmd/gbackup-server` and `server/internal/{httpapi,pairing}`. It exposes versioned HTTPS-capable HTTP endpoints, validates Ed25519 signed challenges/requests, persists only pairing metadata and replay nonces through atomic private JSON writes, and enforces the one-active-peer replacement state machine. Bounded HTTP signal polling relays only offer/answer/ICE JSON; it never accepts media bytes. Replace the JSON state file with a production database before scaling or deploying high-availability instances.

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
PAIRED(A,B) --B creates recovery link--> RECOVERY_LINK(B,A)
RECOVERY_LINK --new identity requests--> RECOVERY_PENDING(A,B,C)
RECOVERY_PENDING --B rejects--> PAIRED(A,B)
RECOVERY_PENDING --B approves--> PAIRED(C,B); A revoked
```

B's termination ends only the relationship; it never deletes local files. A's approval is mandatory for every replacement. The service must not time out or silently take over an active slot.

Primary-device recovery is separate: B can issue a random 256-bit, single-use token with a 1-minute to 24-hour lifetime (default 30 minutes). The service persists only its SHA-256 digest. The new primary must first register a fresh Ed25519 identity, submit an authenticated request, and wait for B's explicit approval. Approval atomically keeps B, transfers the permanent invitation owner, activates the new pairing, and revokes the old primary. Recovery never terminates B's role or invokes the ordinary backup-device replacement flow.

## Manifest and synchronization

B is authoritative for entries it actually holds. Every manifest entry contains a stable media ID, content SHA-256, original filename, MIME type, size, media kind, original/receipt timestamps, sequence/version, favourite metadata, album memberships, and availability/integrity state. A stores its last synchronized sequence and asks for changes after it. Removal/missing content is represented as unavailable/tombstoned metadata, never as an instruction to delete A's original. The current schema documents backup metadata needed for reconstruction, but backup/restore manifests and their transfer are not implemented.

## Main risks

- Public reusable invitation plus automatic initial pairing has a first-claim authorization ambiguity (specified in `SECURITY.md`).
- Verified App Links need a controlled HTTPS domain and Android asset links.
- The Pages site currently has no backend resolver integration: the Go service lacks public read-only invitation/recovery lookup and CORS, while recovery uses a one-time bearer token rather than a public opaque URL ID.
- Network traversal is not guaranteed; TURN hosting and relay bandwidth may be necessary.
- WorkManager is persistent but not immediate; battery/network constraints and vendor policies delay work.
- Local private app files can be removed by uninstall/clear-data; export is necessary.
- Real Android transfer/reboot/battery validation requires configured devices and deployed signaling/TURN services.
- HTTP offer/answer/ICE signaling exists, but Flutter WebRTC peer setup/data transfer and coturn are not implemented.
