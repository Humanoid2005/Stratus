# Coordinator

Owns all data and metadata logic:
- chunking, compression and checksums
- replica placement and replication
- reads that fall back to the other copy
- deletes
- worker membership
- background repair, reconciliation, scrubbing and cleanup

It is the only component that talks to PostgreSQL and to the workers. Written in Go with
`pgx` (PostgreSQL), `klauspost/compress/zstd`, `x/crypto/bcrypt` and `google/uuid`.

See [ARCHITECTURE.md](../documentation/ARCHITECTURE.md), [SCHEMA.md](../documentation/SCHEMA.md) and
[IMPLEMENTATION_PLAN.md](../documentation/IMPLEMENTATION_PLAN.md).

## Folder structure

```
cmd/coordinator/main.go          DB connection (with retry), HTTP server, shutdown
migrations/schema.sql            tables + indexes (idempotent, applied at startup)
internal/
  app/app.go                     wires everything; runs background jobs on timers
  config/config.go               settings from environment variables
  controller/                    HTTP handlers (/coord/* for the Request Service, /internal/* for workers)
    account_controller.go        sign-up, login sessions, credential checks, access check, users, API keys
    bucket_controller.go         buckets, quotas, permissions
    object_controller.go         upload, download (streaming, ranges), delete, list, metadata
    cluster_controller.go        worker register/heartbeat, admin status, chunk locations
    sharing_controller.go        who can access a bucket or a single file
    respond.go                   JSON helpers, shared-secret middleware
  service/                       business logic
    user_service, apikey_service, auth_service, bootstrap_service
    bucket_service, permission_service
    object_upload, object_download, object_lifecycle, object_query
    chunk_codec, chunk_fetcher, replica_writer, content_type
    worker_registry, reconciler, repairer, scrubber, cleaner, admin_service
  repository/                    SQL only; Store groups repositories and runs transactions
  client/worker_client.go        HTTP client for workers (timeouts + retries)
  model/                         entities (DB rows) and API payloads
  apperror/, util/               HTTP-aware errors; checksums, keys, cursors, ranges, validation
```

Layers: **controller** → **service** → **repository** / **client**.

## How the requirements are implemented

### Accounts and access
- **Sign-up (FR-U01, FR-U02):** `UserService.SignUp` requires a username, password, email and mobile number (the number is normalised to digits with an optional `+`). It bcrypt-hashes the password (cost 12, FR-S02), then inserts the user and creates `<username>-default` with OWNER permission, all in one transaction. Usernames and emails (case-insensitive) are unique.
- **Login sessions (FR-U01a):** `SessionService.Login` accepts a username or email plus password and stores the SHA-256 of a random `mdcss_` token in `sessions`, expiring after 24 h (`SESSION_TTL_MS`). Logout deletes the row, and the cleanup job removes expired sessions.
- **API keys (FR-U03 to FR-U07, FR-S01):**
  - Keys are never created automatically. A signed-in user creates one with `POST /coord/users/{id}/keys {password}`, and the password is re-checked.
  - A key is 32 random bytes, base64url-encoded with an `mdcs_` prefix, and only its SHA-256 is stored.
  - The user row is locked while counting, which enforces the 10-active-key limit.
  - Revocation sets `revoked_at`, and every request re-checks the key.
- **Auth for the Request Service:**
  - `POST /coord/auth/verify {token}` resolves an API key, or else an unexpired session token, to a user.
  - `GET /coord/access` resolves the target bucket (from the object, the given name, or the personal bucket) and returns the caller's permission on it.
- **Buckets and permissions (FR-U09 to FR-U14, FR-A06):**
  - Creating a bucket also grants OWNER.
  - Only empty, non-personal buckets can be deleted.
  - The last OWNER cannot be removed.
  - Admins can set quotas.
- **Sharing (FR-U14, FR-U31 to FR-U34):** `SharingService` shares buckets (READ/WRITE/OWNER) and single files (READ/WRITE, stored in `object_permissions`) with a user found by username or email. Only admins, a file's uploader or its bucket's owners can share a file. `GET /coord/access` returns the stronger of the bucket and file permission, and `GET /coord/objects?shared=true` lists files shared with the caller.
- **Initial admin (FR-A01):** created at startup if there are no users, from `ADMIN_USERNAME` and `ADMIN_PASSWORD`. The admin logs in like any user. An API key is created only if `ADMIN_API_KEY` is set.

### Upload (FR-U16 to FR-U20, FR-S05 to FR-S12, FR-S15 to FR-S17)
1. Read the first 1 MiB and resolve the content type: the uploaded type, else the file extension, else a guess from the first bytes.
2. Insert the object as `PENDING`. The partial unique index on `(bucket, name)` returns `409` before any data is written.
3. For each 1 MiB piece:
   - SHA-256 the original bytes.
   - Compress with zstd, keeping the result only if it saves at least 10%. Already-compressed types are skipped.
   - SHA-256 the stored bytes and insert the chunk row.
   - `ReplicaWriter` writes the chunk to the 2 least-loaded ALIVE workers with free space, recording each copy as `PENDING` and then `OK`. A failed worker is skipped and another is tried. If fewer than 2 copies succeed, the upload fails with `503`.
4. In one transaction: lock the bucket, re-check the quota, mark the object `COMPLETE`, store the whole-object SHA-256 and the custom metadata, and add to the bucket's `used_bytes`.
5. On any failure, every written copy and row is purged.

### Download (FR-U21 to FR-U23, FR-S28, FR-S30, FR-S36, FR-S37, FR-S40)
- **Before any byte is sent,** `ObjectDownloader.Plan` checks for:
  - a missing object → `404`
  - a bad range → `416`
  - a chunk with no readable copy → `503`
- **For each chunk,** `ChunkFetcher` tries copies in order: OK copies at the current version, ALIVE workers first, least-loaded first.
- **Each read is verified:** the stored checksum, then decompression, then the original checksum.
  - A mismatch marks that copy `CORRUPT` and the next copy is tried.
  - A `404` from a worker removes that copy's row.
- **Response headers:** `Content-Type`, `Content-Length`, `Content-Disposition`, `ETag` (the SHA-256) and `Accept-Ranges`.
- **Range requests** fetch only the overlapping chunks and return `206`.

### Delete (FR-U24, FR-S14)
1. The object is marked `DELETING` and its bytes are released from the quota (one transaction).
2. Every copy is deleted from the workers.
3. The rows are removed; chunks, replicas and metadata cascade.

Copies on unreachable workers become orphans, which are removed when that worker re-registers.

### Background jobs (`app.RunBackground`)
| Job | Interval | Requirement |
|---|---|---|
| Failure detector | 3 s | Workers with no heartbeat for 10 s become `DEAD` (FR-S24) |
| Reconciler | on (re)register | Valid copies become `OK` again; older versions are `STALE` and deleted; unknown chunks (orphans) are deleted; copies the worker no longer has are dropped (FR-S25 to FR-S27) |
| Repair | 10 s | A chunk with fewer than 2 usable copies is copied from a valid copy: corrupt copies on ALIVE workers are overwritten first, then new workers are used. If not enough workers are ALIVE, it stays reported as under-replicated and is retried (FR-S20, FR-S21, FR-S38). Surplus copies above 2 are trimmed from the most-loaded workers (FR-S22) |
| Scrubber | 5 s | Asks workers to re-hash batches of copies, walking all of them in order; mismatches become `CORRUPT` (FR-S39) |
| Cleanup | 60 s | Purges `PENDING` objects older than 30 min and `DELETING` objects older than 5 min (FR-S13) |

## API

`/coord/*` is called by the Request Service and `/internal/*` by workers. Both require the
`X-Internal-Token` header (FR-S04).

| Area | Routes |
|---|---|
| Auth | `POST /coord/auth/verify`, `GET /coord/access?user_id=&bucket=&object_id=&path=` (path = object name or folder path; folder shares covering it count) |
| Users, sessions and keys | `POST/GET /coord/users`, `GET/DELETE /coord/users/{id}`, `POST/DELETE /coord/sessions`, `POST/GET /coord/users/{id}/keys`, `DELETE /coord/users/{id}/keys/{keyId}` |
| Buckets | `GET /coord/buckets`, `PUT/GET/DELETE/PATCH /coord/buckets/{name}`, `PUT/DELETE /coord/buckets/{name}/permissions/{userId}` |
| Sharing | `GET/POST /coord/buckets/{name}/permissions`, `GET/POST /coord/objects/{id}/permissions`, `DELETE /coord/objects/{id}/permissions/{userId}` (actor passed as `acting_user_id`, `acting_role`) |
| Objects | `POST /coord/objects?bucket=&name=&content_type=&uploaded_by=&replace=` (raw body, `X-Object-Metadata` = base64url JSON), `GET /coord/objects`, `GET /coord/objects/{id}/data` (`Range` supported; `inline=true` for previews), `DELETE /coord/objects/{id}`, `GET/PATCH /coord/objects/{id}/metadata` |
| Folders | `POST /coord/objects/{id}/move`, `POST /coord/folders/move`, `DELETE /coord/folders?bucket=&path=`, `GET /coord/folders/archive?bucket=&path=` (zip stream), `GET /coord/folders/shared?user_id=`, `GET/POST /coord/folders/permissions?bucket=&path=`, `DELETE /coord/folders/permissions/{userId}?bucket=&path=` |
| Admin | `GET /coord/admin/status` (workers, total and under-replicated chunks, corrupt/stale copies, objects, bytes), `GET /coord/admin/buckets` (owner, usage, quota, file count), `GET /coord/admin/chunk-map?limit=` (objects as an 8-char ID prefix only), `POST /coord/admin/workers/{id}/decommission` (forget a DEAD worker once all its chunks have 2 healthy copies elsewhere; used by `compose_up.sh` when scaling down) |
| Workers | `POST /internal/workers/register`, `POST /internal/workers/heartbeat` |

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8081` | HTTP port |
| `DB_URL` | `postgres://cloudstore:cloudstore@localhost:5432/cloudstore` | PostgreSQL connection |
| `INTERNAL_TOKEN` | `change-me` | Shared secret with the Request Service and workers |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | `admin` / `admin-password` | Initial admin login |
| `ADMIN_API_KEY` | unset | Optional API key for the initial admin (none if unset) |
| `SESSION_TTL_MS` | `86400000` (24 h) | How long a login session lasts |
| `HEARTBEAT_TIMEOUT_MS` | `10000` | Missed-heartbeat timeout |
| `PENDING_TIMEOUT_MS` | `1800000` | Age at which an unfinished upload is cleaned up |
| `FAILURE_CHECK_MS`, `REPAIR_INTERVAL_MS`, `SCRUB_INTERVAL_MS`, `CLEANUP_INTERVAL_MS` | 3 s, 10 s, 5 s, 60 s | Job intervals |

The replication factor (2), chunk size (1 MiB) and key limit (10) are fixed in `config.go`.

## Run

```bash
go run ./cmd/coordinator
```

```bash
docker build -t mdcs-coordinator .
```

The image is multi-stage: modules are downloaded in a cached layer, a static binary is built, and the
runtime is Alpine with a non-root user. The schema is embedded in the binary and applied at startup.
