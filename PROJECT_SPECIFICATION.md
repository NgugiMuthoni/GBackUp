# GBackUp project specification

## Product

GBackUp is an independent Android gallery designed to keep original media on-device and back it up to one paired Android device. It is not a cloud photo service: a server may coordinate identities and connections but must not persist media.

## Roles and essential behavior

- Phone A imports and manages its local originals and automatically queues newly imported items for backup.
- Phone B stores independent backup copies, browses its manifest, and retains files after restore or unpairing.
- B-originated media is sent to A only after B explicitly chooses it.
- Both galleries remain usable offline. Transfers queue and resume when operating-system scheduling and a connection permit.
- Restoring is an explicit user action; verified files are restored without deleting B's backup.
- Exact duplicate detection is based on SHA-256. Similarity must never trigger automatic deletion.

## Gallery and settings

Provide photos, albums, videos, backup, and settings navigation; import, browse, search/filter, select, share/export/delete with confirmation, media details, themes (system/light/dark), video playback preference, Wi-Fi-only and automatic-backup settings, device/pairing status, and storage usage. Local actions must not depend on network availability.

## Pairing contract

Initial pairing has one active backup slot. A permanent invitation identifier locates A but is not a credential. Replacement requests cannot disrupt the current pair: B rejects or terminates its old pair, then A explicitly approves the replacement. No timeout or silent takeover is allowed.

The initial-pairing requirements conflict: automatic acceptance without A approval cannot both authenticate A's intent and guarantee that possession of a reusable public link is insufficient for access. Until an out-of-band confirmation protocol is agreed, treat first claim as a documented security risk; never allow a claim to displace an existing pair.

## Primary-device recovery

Primary-device recovery uses a separate B-issued, cryptographically random, single-use, expiring link. Opening the link is insufficient to recover: the replacement installation must register a fresh device identity, submit an authenticated request, and wait for explicit approval on the paired backup device. Approval changes the primary identity and revokes the old one while retaining B as the same backup device; it does not use or terminate the normal backup-replacement path. B's manifest should preserve stable media IDs, original names/dates, available integrity/availability, favourites, and album membership. Restore must be user-selected or explicit-all, resumable, SHA-256 verified, idempotent, and must never mutate B's copies.

The Go service now implements the secure recovery-link/request/approval state transition. Flutter linking, recovery UI actions, manifest browsing, and media restore are not implemented; therefore the full recovery acceptance criteria are not yet met.

## Reliability and integrity

Persist media metadata and transfer state; calculate and verify SHA-256; make retries idempotent; support chunked/resumable transfer; apply exponential retry backoff; use WorkManager constraints and foreground execution only where Android permits. Report delayed/unavailable states honestly. Deletion on either device is independent.

## Acceptance status

See `PROGRESS.md` for feature implementation and validation status. This specification describes target behavior; it is not evidence that every target has been implemented.
