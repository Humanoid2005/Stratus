# Functional Requirements

## USER

### Account and API keys
- **FR-U01** A user can create an account with a username, email, mobile number and password; all four are required and the username and email must be unique. The password must be at least 8 characters, at most 72 bytes (bcrypt's limit), and not the username or email; otherwise `400`.
- **FR-U01a** A user can log in with their username or email and password, which starts a session (24 h) held in an `HttpOnly`, `SameSite=Strict` cookie that page scripts cannot read; they can log out to end it.
- **FR-U02** On sign-up, the system creates a personal bucket for the user with the user as `OWNER`.
- **FR-U03** A signed-in user can create an API key for programmatic access after re-entering their password; no API key is ever created automatically.
- **FR-U04** A raw API key is shown only once, at creation; it cannot be retrieved later.
- **FR-U05** A user can list their own API keys (ID, created/revoked dates only, never the key).
- **FR-U06** A user can revoke any of their own API keys; revoked keys are rejected immediately.
- **FR-U07** A user can have at most 10 active API keys.
- **FR-U08** Every storage request must carry credentials: the session cookie (web UI) or `Authorization: Bearer <API key>` (scripts); missing, expired or invalid credentials return `401`. Cookie-authenticated requests that change data must also send `X-Requested-With: cloudstore` (CSRF protection), else `403`.

### Buckets
- **FR-U09** A user can create a bucket with a name of 3–63 chars `[a-z0-9-]`; invalid names return `400`, existing names return `409`.
- **FR-U10** The creator of a bucket becomes its owner and is granted `OWNER` permission.
- **FR-U11** A user can list the buckets they have any permission on.
- **FR-U12** A user can view a bucket's details (object count, used bytes, quota) if they have `READ` or higher.
- **FR-U13** A bucket `OWNER` can delete the bucket only when it is empty; otherwise `409`.
- **FR-U14** A bucket `OWNER` can grant or revoke `READ`, `WRITE` or `OWNER` permission to another user, named by username or email, and can see everyone who has access.
- **FR-U15** Any request on a bucket without the required permission returns `403`.

### Objects
- **FR-U16** A user with `WRITE` can upload an object via `POST /api/v1/objects` (multipart: `file`, optional `metadata` JSON, optional `bucket`); returns `201` with the object ID and details.
- **FR-U17** If `bucket` is omitted on upload, the object is stored in the user's personal bucket.
- **FR-U18** Uploading a name that already exists in the bucket returns `409`, unless the upload asks to replace it (FR-U43).
- **FR-U43** An upload with `replace=true` overwrites the file with the same name: the new file becomes visible and the old one is deleted in one step, keeping the old file's shares and tags (new tags win). The UI asks Replace / Keep both (saves as `name (1).ext`) / Skip, optionally for all conflicts in that upload.
- **FR-U19** Uploads of any binary type are supported, including empty (0-byte) files.
- **FR-U20** Uploads that would exceed the bucket's quota are rejected.
- **FR-U21** A user with `READ` can download an object by ID; the response contains the original bytes with `Content-Type`, `Content-Length`, `Content-Disposition` and `ETag`.
- **FR-U22** A user can download a byte range of an object using the `Range` header.
- **FR-U23** Downloading a non-existent object returns `404`; the client never needs to know worker locations.
- **FR-U24** A user with `WRITE` can delete an object by ID; returns `204`, or `404` if not found.
- **FR-U25** A user with `READ` can list objects (ID, name, size, content type, bucket, created time).
- **FR-U26** Listing supports filters `bucket` and `prefix` and cursor pagination (`limit` default 50, max 1000; `next_cursor`, `has_more`).
- **FR-U35** A user with `WRITE` can create an empty folder, stored as a zero-byte marker object whose name ends in `/`; it stays visible until deleted. A name ending in `/` with content returns `400`.
- **FR-U36** A user with `WRITE` can delete a folder, which deletes its marker, every object whose name starts with the folder's path, and the folder's shares.
- **FR-U37** A user with `WRITE` on a file can rename it or move it to another folder or bucket (needing `WRITE` there too). The object ID, shares and stored chunks stay the same; a taken name returns `409`, and a move that would exceed the target bucket's quota returns `409`.
- **FR-U38** A user with `WRITE` on a folder can rename it or move it (with everything inside) to another folder or bucket where they have `WRITE`. Moving a folder into itself returns `400`; the folder's shares move with it.
- **FR-U41** A user with `READ` on a folder can download it as one zip file that keeps the sub-folder structure (empty folders included).
- **FR-U42** A user can upload a whole folder (picked or dragged in); every file keeps its path inside the folder.

### Metadata
- **FR-U27** A user with `READ` can get an object's metadata (system and custom) without downloading its data.
- **FR-U28** A user with `WRITE` can add or update custom metadata via `PATCH`, without re-uploading the object; returns `404` if not found.
- **FR-U29** Custom metadata must be flat string-to-string key-value pairs; anything else returns `400`.

### Sharing files
- **FR-U31** The uploader of a file or an `OWNER` of its bucket can share that single file with another user (by username or email) as `READ` (view, download) or `WRITE` (also edit tags and delete).
- **FR-U32** A user's permission on a file is the stronger of their bucket permission and their permission on that file.
- **FR-U33** The people who may share a file can list who it is shared with and remove anyone's access; removal takes effect immediately.
- **FR-U34** A user can list the files shared directly with them ("Shared with me"), each with the username of who shared it and when.

### Viewing
- **FR-U44** A user with `READ` can preview images, video, audio, PDFs and text in the browser. The preview uses a signed link valid for 10 minutes (no Authorization header needed), served inline with `Range` support so video can seek.
- **FR-U45** A user can ask for their own permission on a bucket, folder path or file (`GET /access`), so the UI only shows actions they may perform: no upload, rename, move, delete or tag editing without `WRITE`, and no links to folders above a folder shared with them.

### Sharing folders
- **FR-U39** A bucket `OWNER` can share a folder with another user (by username or email) as `READ` or `WRITE`. It covers everything inside, including sub-folders and files added later, without access to the rest of the bucket. They can list who it is shared with and remove access.
- **FR-U40** A user can list the folders shared with them ("Shared with me"), with who shared each one, and open them.

### Errors
- **FR-U30** All error responses are JSON with a meaningful message, using `400, 401, 403, 404, 409, 500, 503` as appropriate.

## ADMIN

- **FR-A01** An initial admin account (username and password) exists when the system starts with no users; it gets an API key only if one is explicitly configured.
- **FR-A02** An admin has no access to user data: like everyone else, they can only list, open, download, preview, change or share files, folders and buckets that were shared with them. Admin views show usage and health, never file names or contents.
- **FR-A03** An admin can list all users.
- **FR-A04** An admin can delete a user; the user's API keys, sessions and shares are removed, and every bucket they created is permanently deleted with all its files and stored chunks (nothing passes to the admin).
- **FR-A05** An admin can revoke any user's API key.
- **FR-A06** An admin can list all buckets with owner, size, file count and quota (no file names or contents) and set or change a bucket's quota.
- **FR-A07** An admin can view system status: workers and their health, used/capacity bytes, and the count of under-replicated chunks.
- **FR-A08** An admin can view a cluster-wide chunk map: where each chunk's copies live and their state, unhealthy chunks first, with objects identified only by a short ID prefix.

## SYSTEM

### Security
- **FR-S01** API keys are random (≥ 32 bytes, prefixed `mdcs_`) and stored only as SHA-256 hashes.
- **FR-S02** Passwords are stored only as bcrypt hashes; login session tokens are random (prefixed `mdcss_`), stored only as SHA-256 hashes, and expire after 24 h.
- **FR-S03** Sign-up, login and API key creation are rate-limited.
- **FR-S04** Internal worker APIs (`/internal/...`) require a shared secret between controller and workers, not user keys.

### Chunking and compression
- **FR-S05** Objects are split into fixed 1 MB chunks of original data in order; the last chunk may be smaller.
- **FR-S06** Each chunk has a unique ID `{object_id}_{idx}` and an index preserving its order.
- **FR-S07** Uploads and downloads are streamed chunk by chunk; whole objects are never held in memory.
- **FR-S08** Each chunk is compressed with zstd and stored compressed only if it saves ≥ 10%; otherwise stored raw.
- **FR-S09** Each chunk records its original size, stored size, codec, original checksum and stored checksum.
- **FR-S10** Content type is taken from the upload, else guessed from file name/bytes, else `application/octet-stream`.

### Upload, delete and consistency
- **FR-S11** An object is created as `PENDING` and becomes `COMPLETE` only after all chunks and replicas are written; only `COMPLETE` objects are visible.
- **FR-S12** An upload fails with `503` if each chunk cannot be written to 2 different workers.
- **FR-S13** `PENDING` objects older than a timeout are cleaned up along with their chunks.
- **FR-S14** On delete, the object is marked `DELETING`, chunks are removed from workers, then the metadata is removed.
- **FR-S15** Metadata changes (complete, delete, PATCH, bucket usage) are done in a single database transaction.
- **FR-S16** `updated_at` is bumped on every change to an object or its custom metadata.
- **FR-S17** Bucket `used_bytes` is updated whenever an object completes or is deleted.

### Replication and placement
- **FR-S18** Each chunk is stored on 2 different workers (replication factor 2).
- **FR-S19** Replicas are placed on the least-loaded alive workers with enough free capacity.
- **FR-S20** A background repair loop detects chunks with fewer than 2 usable replicas and copies them from a healthy replica to another alive worker.
- **FR-S21** If fewer than 2 workers are alive, the system reports chunks as under-replicated and restores them when workers return.
- **FR-S22** Extra replicas beyond 2 (e.g. after a worker rejoins) are trimmed.

### Workers and failure handling
- **FR-S23** A worker registers with the controller on startup with its ID, address and capacity.
- **FR-S24** A worker sends a heartbeat every few seconds; a worker without a heartbeat within the timeout is marked `DEAD`.
- **FR-S25** On re-registration, a worker sends a list of the chunks and versions it holds; the controller reconciles it with its metadata.
- **FR-S26** Replicas with an older version than the chunk are marked `STALE`, deleted and re-replicated.
- **FR-S27** Chunks on a worker that the controller does not know about (orphans) are deleted.
- **FR-S28** Reads fall back to the other replica on any error or timeout, not only when a worker is marked `DEAD`.
- **FR-S29** All internal calls use short connect/read timeouts and are safe to retry.
- **FR-S30** A download returns `503` if any chunk has no reachable valid replica.
- **FR-S31** Writes to a worker that is out of space fail and the controller picks another worker.

### Worker storage
- **FR-S32** A worker stores, returns and deletes chunks by ID, and can list the chunks it holds.
- **FR-S33** A worker writes each chunk to a temp file, syncs and renames it, so partial writes are never visible.
- **FR-S34** A worker stores each chunk's version and rejects writes older than the version it holds.
- **FR-S35** Worker chunk data and controller metadata persist across restarts.

### Data integrity
- **FR-S36** Every chunk read is verified against its checksum; a mismatch or decompression failure marks the replica `CORRUPT`.
- **FR-S37** When a replica is corrupt, the read is served from another valid replica if one exists.
- **FR-S38** Corrupt replicas are repaired by copying from a valid replica.
- **FR-S39** A background scrubber periodically re-checks all stored chunks to detect corruption that has not been read.
- **FR-S40** The whole-object checksum is stored and returned as the `ETag` for client verification.
