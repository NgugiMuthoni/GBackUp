# SQLite schema design

This is the target schema contract. Migrations must be versioned and tested; paths are app-private relative paths, never remote URLs.

## Tables

### `media`

`id TEXT PRIMARY KEY`, `sha256 TEXT NOT NULL`, `original_name TEXT NOT NULL`, `mime_type TEXT NOT NULL`, `kind TEXT NOT NULL CHECK(kind IN ('photo','video'))`, `size_bytes INTEGER NOT NULL`, `created_at INTEGER`, `imported_at INTEGER NOT NULL`, `relative_path TEXT NOT NULL`, `origin TEXT NOT NULL`, `is_favorite INTEGER NOT NULL DEFAULT 0`, `deleted_at INTEGER NULL`, `manifest_sequence INTEGER NULL`.

Indexes: unique `(sha256, deleted_at)` where active; `(created_at DESC)`, `(kind, created_at DESC)`, `(is_favorite, created_at DESC)`.

### `albums`, `album_media`

`albums(id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at INTEGER NOT NULL)`. `album_media(album_id TEXT NOT NULL, media_id TEXT NOT NULL, added_at INTEGER NOT NULL, PRIMARY KEY(album_id, media_id))`; foreign keys cascade only for album membership, not media files on the peer.

### `transfers`

`id TEXT PRIMARY KEY`, `media_id TEXT NOT NULL`, `direction TEXT NOT NULL`, `peer_id TEXT`, `state TEXT NOT NULL`, `bytes_total INTEGER NOT NULL`, `bytes_done INTEGER NOT NULL DEFAULT 0`, `retry_count INTEGER NOT NULL DEFAULT 0`, `next_attempt_at INTEGER`, `last_error TEXT`, `updated_at INTEGER NOT NULL`. Unique idempotency key over `(media_id, direction, peer_id)`.

### `backup_manifest`

`media_id TEXT PRIMARY KEY`, `sha256 TEXT NOT NULL`, `original_name TEXT NOT NULL`, `mime_type TEXT NOT NULL`, `kind TEXT NOT NULL`, `size_bytes INTEGER NOT NULL`, `created_at INTEGER`, `received_at INTEGER NOT NULL`, `sequence INTEGER NOT NULL UNIQUE`, `availability TEXT NOT NULL`, `integrity TEXT NOT NULL`, `relative_path TEXT`, `is_favorite INTEGER NOT NULL DEFAULT 0`.

The stable content ID and original filename/date are retained across primary-device recovery. The manifest is authoritative for what B actually has, not a promise that every requested item is available or intact.

### `backup_manifest_albums`, `backup_manifest_album_media`

`backup_manifest_albums(album_id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at INTEGER NOT NULL)`. `backup_manifest_album_media(album_id TEXT NOT NULL, media_id TEXT NOT NULL, PRIMARY KEY(album_id, media_id))`.

These are snapshots of backed-up organization metadata on B, separate from B's own gallery albums. Restore may recreate available album memberships and favourites on A; it never deletes or changes B's files or manifest.

### `pairings`, `settings`, `restore_jobs`

Pairings store peer public identity, role, state, invitation ID, and timestamps (never private keys). Settings store typed preference values. Restore jobs link stable IDs to transfer state and final local media IDs.

Recovery coordination state is currently held in the Go service's JSON state file, not SQLite: only a SHA-256 digest of each high-entropy, short-lived, single-use token is persisted. Recovery requests capture the proposed device name/ID and require an authenticated approval from B. Approval creates a new primary identity/pairing, transfers the permanent invitation owner, and revokes A's prior identity atomically. Original media and backup manifest data remain on B.

## Invariants

- Hashes are lowercase 64-character SHA-256 hex strings.
- Only a verified file with an available manifest entry is restorable.
- A backup acknowledgment follows staged-file hash verification and atomic commit.
- Deletions are local tombstones and never fan out as destructive commands.
- A restore preserves B's manifest and original file.
- Recovery metadata snapshots must include every supported gallery field needed to reconstruct the backed-up view; local-only settings are not implied to be recoverable.
- Recovery and ordinary backup-device replacement are separate state transitions. Recovery never asks B to terminate its backup role.

The manifest/album tables and media restore flow are design contracts only; they are not implemented in the current app.
