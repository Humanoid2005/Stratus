# Implementation Plan

For each functional requirement in [FRD.md](FRD.md): **when** it is triggered, and the sequence of
tasks — **who** does it, **what** they do, **how**, and **why**.

**Actors**

| Actor | Stands for | What it is |
|---|---|---|
| UI | UI client | Web interface users send requests from |
| RS | Request Service | Public API layer (`/api/v1`): checks API keys and permissions, validates requests, passes uploads and downloads through |
| CO | Coordinator Service | All data and metadata logic (`/coord`, `/internal`): chunking, compression, replication, repair, worker heartbeats |
| PG | PostgreSQL | Database holding all tables from [SCHEMA.md](SCHEMA.md) |
| W | Worker | Storage node that keeps chunk files on disk (worker1–worker4) |

`A → B` means A sends a request to B (e.g. `CO → PG` is the Coordinator running a database query).

**Other abbreviations**

| Short form | Stands for |
|---|---|
| FR | Functional requirement: `FR-U` user, `FR-A` admin, `FR-S` system |
| RF | Replication factor: number of copies kept of each chunk (2) |
| PK / FK | Primary key / foreign key |
| AUTH | The shared API-key check sequence defined below |
| CSPRNG | Cryptographically secure random number generator |

**Common sequence — authenticated request** (referred to below as *AUTH*):

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Read API key | Parse `Authorization: Bearer <key>` | Identify the caller |
| 2 | RS → CO | Verify key | `POST /coord/auth/verify {key, bucket?}` | Only CO talks to PG |
| 3 | CO → PG | Look up key, user, permission | SHA-256(key) → `api_keys` (not revoked) ⨝ `users` ⟕ `bucket_permissions` | Resolve identity and access in one query |
| 4 | CO → RS | Return `{user_id, role, permission}` or invalid | JSON | RS decides 401/403 |
| 5 | RS | Enforce | Invalid → `401`; insufficient permission → `403` (admins included, FR-A02) | Reject before any data work |

## Build order

1. PG schema and CO database layer.
2. Worker chunk API (FR-S32–S35).
3. Worker register/heartbeat and CO failure detector (FR-S23, S24).
4. CO upload/download/delete with chunking, compression, replication (FR-S05–S19, S28–S31).
5. Integrity: verify on read, scrubber, repair (FR-S20–S22, S25–S27, S36–S40).
6. Users, keys, auth, buckets, permissions (FR-U01–U15, FR-S01–S04, FR-A01–A06).
7. RS public API, validation, error mapping (FR-U16–U30).
8. Admin status views (FR-A07, A08) and UI.

---

## USER

### FR-U01 — Create account
**When:** UI calls `POST /api/v1/auth/signup {username, email, phone, password}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Rate-limit and validate | FR-S03; username, password, email and mobile number present and well-formed, else `400` | Block abuse and bad input early |
| 2 | RS → CO | Create user | `POST /coord/users` | CO owns PG |
| 3 | CO | Validate again, normalise phone | Strip spaces/dashes; 7-15 digits with optional `+` | Final guard |
| 4 | CO | Hash password | bcrypt cost 12 (FR-S02) | Never store plaintext |
| 5 | CO → PG | Insert user, role `USER` | In one transaction with FR-U02 | User and bucket exist together or not at all |
| 6 | CO → PG | Unique username and email | Unique constraint violation → `409` | One account per username / email |
| 7 | RS → UI | Respond | `201 {user_id, username, email, phone, ...}` | UI then logs in (FR-U01a) |

### FR-U01a — Log in / log out
**When:** UI calls `POST /api/v1/auth/login {login, password}` or `POST /api/v1/auth/logout`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Rate-limit | FR-S03 | Slow down password guessing |
| 2 | RS → CO | Start session | `POST /coord/sessions` | CO owns PG |
| 3 | CO → PG | Find user and check password | `login` matches username or email (case-insensitive); bcrypt verify; fail → `401` | Prove identity |
| 4 | CO → PG | Store session | Random `mdcss_` token; insert SHA-256 hash with `expires_at = now + 24h` | Raw token never persisted |
| 5 | RS → UI | Set cookie | `Set-Cookie: mdcs_session=<token>; HttpOnly; SameSite=Strict; Path=/api; Max-Age=<until expiry>` (+ `Secure` over HTTPS or with `SECURE_COOKIES=true`); body `201 {expires_at, user}` without the token | Injected scripts cannot steal the session; other sites cannot send it |
| 6 | RS → CO | Log out | Token from the cookie (or Bearer); `DELETE /coord/sessions {token}` deletes the row; response clears the cookie (`Max-Age=0`) | Token stops working at once |

### FR-U02 — Personal bucket on sign-up
**When:** During FR-U01 step 4.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Derive bucket name | `{username}-default`, sanitised to `[a-z0-9-]` | Default target for uploads (FR-U17) |
| 2 | CO → PG | Insert bucket | `buckets(owner_id = user)` | Record ownership |
| 3 | CO → PG | Grant `OWNER` | Insert into `bucket_permissions` | Owner gets full access |

### FR-U03 — Create an API key (signed in)
**When:** User clicks "Create key" on the API keys page: `POST /api/v1/auth/keys {password}` with their session.
No API key is ever created automatically.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH + rate-limit | Session (or key) required; FR-S03 | Only the account owner creates keys |
| 2 | RS → CO | Request key | `POST /coord/users/{id}/keys {password}` | CO owns PG |
| 3 | CO → PG | Re-check password | bcrypt verify; wrong → `400` | Confirms it is really the user |
| 4 | CO → PG | Check key limit | FR-U07 | Bound active keys |
| 5 | CO | Generate key | FR-S01 | Unguessable credential |
| 6 | CO → PG | Store hash | Insert `api_keys(key_hash)` | Raw key never persisted |
| 7 | RS → UI | Return raw key once | `201 {key_id, api_key, created_at}` | FR-U04 |

### FR-U04 — Raw key shown once
**When:** Any key creation (FR-U03, or FR-A01 when an admin key is configured).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Return raw key only in the creation response | Raw key exists only in memory for that response | A leaked database cannot reveal keys |
| 2 | CO | Never return `key_hash` or raw key elsewhere | Key listing selects only `id, created_at, revoked_at` | Keys cannot be retrieved later |

### FR-U05 — List own keys
**When:** UI calls `GET /api/v1/auth/keys`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH | Key only, no bucket | Identify user |
| 2 | CO → PG | List keys | `SELECT id, created_at, revoked_at FROM api_keys WHERE user_id = ?` | Show key history without secrets |
| 3 | RS → UI | Respond | `200 [..]` | |

### FR-U06 — Revoke own key
**When:** UI calls `DELETE /api/v1/auth/keys/{key_id}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH | | Identify user |
| 2 | CO → PG | Revoke | `UPDATE api_keys SET revoked_at = now() WHERE id = ? AND user_id = ?`; 0 rows → `404` | User can only revoke own keys |
| 3 | CO | Take effect immediately | AUTH query filters `revoked_at IS NULL`; no key caching | Compromised keys stop working at once |
| 4 | RS → UI | Respond | `204` | |

### FR-U07 — Max 10 active keys
**When:** FR-U03 step 4.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Count active keys | `COUNT(*) WHERE user_id = ? AND revoked_at IS NULL`, in the same transaction as insert | Avoid races exceeding the limit |
| 2 | CO | Enforce | ≥ 10 → `409` with message | Limit exposure from many live keys |

### FR-U08 — Bearer credentials required
**When:** Every request except sign-up, login and signed preview content. Credentials are the session
cookie (web UI) or `Authorization: Bearer <API key>` (scripts); `POST /coord/auth/verify {token}` checks API
keys first, then unexpired sessions.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Middleware runs AUTH on all protected routes | Single shared middleware; Bearer header first, else the `mdcs_session` cookie | No route can forget auth |
| 2 | RS | CSRF check | Cookie-authenticated `POST/PUT/PATCH/DELETE` without `X-Requested-With: cloudstore` → `403`; Bearer requests are exempt (browsers never add them by themselves) | A forged form on another site cannot act as the user |
| 3 | RS | Missing/invalid/revoked → `401` | JSON error (FR-U30) | Unauthenticated callers get nothing |

### FR-U09 — Create bucket
**When:** UI calls `PUT /api/v1/buckets/{name}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH | | Identify creator |
| 2 | RS | Validate name | Regex `^[a-z0-9-]{3,63}$`, else `400` | Consistent, URL-safe names |
| 3 | CO → PG | Insert bucket + `OWNER` permission | One transaction (FR-U10); PK violation → `409` | Names are unique |
| 4 | RS → UI | Respond | `201 {bucket}` | |

### FR-U10 — Creator becomes owner
**When:** FR-U09 step 3.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Set `buckets.owner_id` | Caller's user ID | Record who owns it |
| 2 | CO → PG | Insert `bucket_permissions(OWNER)` | Same transaction | Owner can manage it immediately |

### FR-U11 — List my buckets
**When:** UI calls `GET /api/v1/buckets`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH | | |
| 2 | CO → PG | Query | `buckets ⨝ bucket_permissions WHERE user_id = ?` (admins too) | Everyone sees only buckets they can access |
| 3 | RS → UI | Respond | `200 [{name, permission, used_bytes, quota_bytes}]` | |

### FR-U12 — Bucket details
**When:** UI calls `GET /api/v1/buckets/{name}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH with bucket, require `READ` | | |
| 2 | CO → PG | Load bucket + count `COMPLETE` objects | Not found → `404` | Show usage |
| 3 | RS → UI | Respond | `200 {name, owner, object_count, used_bytes, quota_bytes, created_at}` | |

### FR-U13 — Delete empty bucket
**When:** UI calls `DELETE /api/v1/buckets/{name}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH with bucket, require `OWNER` | | Only owners delete buckets |
| 2 | CO → PG | Check empty | Any object row in bucket (any status) → `409` | Never orphan objects |
| 3 | CO → PG | Delete bucket | Cascades `bucket_permissions` | |
| 4 | RS → UI | Respond | `204` | |

### FR-U14 — Grant/revoke permission
**When:** UI calls `PUT` or `DELETE /api/v1/buckets/{name}/permissions/{user_id}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH with bucket, require `OWNER`; validate permission value | Else `403` / `400` | |
| 2 | CO → PG | Check target user exists | Else `404` | |
| 3 | CO → PG | Upsert or delete permission row | `INSERT .. ON CONFLICT DO UPDATE` / `DELETE` | Share buckets with others |
| 4 | CO | Protect last owner | Revoking/downgrading the only `OWNER` → `409` | Bucket always has a manager |
| 5 | RS → UI | Respond | `200` / `204` | |

### FR-U15 — 403 on insufficient permission
**When:** AUTH step 5 on every bucket-scoped request.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Each route declares required level | `READ` < `WRITE` < `OWNER` | Single source of access rules |
| 2 | RS | Compare and reject | Below required → `403`, whatever the role | Enforce bucket access |
| 3 | RS | Object routes by ID | CO first resolves object → bucket, then checks | Object IDs don't carry the bucket |

### FR-U16 — Upload object
**When:** UI calls `POST /api/v1/objects` (multipart).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH with target bucket (FR-U17), require `WRITE` | | |
| 2 | RS | Validate | `file` present; `metadata` parses as flat JSON (FR-U29); else `400` | |
| 3 | RS → CO | Stream upload | Forward file stream + name, content type, bucket, metadata, user | RS stays stateless, no buffering (FR-S07) |
| 4 | CO | Store | FR-S11 → S05–S10 → S18–S19 → S11 (complete) | Chunk, compress, replicate |
| 5 | CO → PG | Insert custom metadata | Same transaction as completion | Object and metadata appear together |
| 6 | RS → UI | Respond | `201 {object_id, name, bucket, size, content_type, checksum, num_chunks, created_at}` | |

### FR-U17 — Default to personal bucket
**When:** FR-U16 step 1 with no `bucket` field.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS → CO | Resolve user's personal bucket | Look up bucket created in FR-U02 | Spec's upload has no bucket field |
| 2 | RS | Continue with that bucket | AUTH permission check as normal | |

### FR-U18 — Duplicate name → 409
**When:** FR-S11 step 1 (inserting the `PENDING` row).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Insert object | Partial unique index on `(bucket, name)` excluding `DELETING` | Atomic check, no race |
| 2 | CO | Map violation | → `409` before any chunk is written | No wasted work |

### FR-U19 — Any binary, including empty
**When:** FR-U16.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Treat body as opaque bytes | No parsing of content | Store any file type |
| 2 | CO | Empty file | 0 chunks, `num_chunks = 0`, checksum of empty input, straight to `COMPLETE` | Valid object with no data |
| 3 | CO | Empty download | Return `200` with empty body | |

### FR-U20 — Quota enforcement
**When:** FR-U16, before and during chunking.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Pre-check | If `Content-Length` known and `used_bytes + size > quota_bytes` → `409` | Fail fast |
| 2 | CO | Running check | Abort when streamed bytes exceed remaining quota; clean up as FR-S13 | Size may be unknown up front |
| 3 | CO → PG | Final check | Re-check in completion transaction with row lock on bucket | Concurrent uploads can't overshoot |

### FR-U21 — Download object
**When:** UI calls `GET /api/v1/objects/{id}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `READ` on object's bucket | | |
| 2 | RS → CO | Request stream | `GET /coord/objects/{id}/data` | |
| 3 | CO → PG | Load object (`COMPLETE`) and chunks ordered by `idx` with usable replicas | Else `404` | |
| 4 | CO → W | Fetch each chunk | FR-S28, S36–S37 | Survive failures and corruption |
| 5 | CO | Decompress per `codec`, stream in order | FR-S07 | |
| 6 | RS → UI | Stream with headers | `Content-Type`, `Content-Length` (= `size`), `Content-Disposition: attachment; filename=".."`, `ETag` (FR-S40) | Client gets the original file |

### FR-U22 — Range download
**When:** FR-U21 with a `Range: bytes=a-b` header.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Parse range | Invalid/unsatisfiable → `416` | |
| 2 | CO | Map to chunks | first = `a / 1MB`, last = `b / 1MB` | Fetch only needed chunks |
| 3 | CO | Trim | Slice first/last chunk after decompression | Exact bytes |
| 4 | RS → UI | Respond | `206` with `Content-Range` | Video seek / resume |

### FR-U23 — 404 and location transparency
**When:** FR-U21, U24, U27, U28.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Object missing or not `COMPLETE` | → `404` | Hidden objects don't exist to clients |
| 2 | RS | Never expose worker IDs/addresses in client responses | Except admin routes (FR-A08) | Client is independent of storage layout |

### FR-U24 — Delete object
**When:** UI calls `DELETE /api/v1/objects/{id}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `WRITE` on object's bucket | | |
| 2 | CO | Delete | FR-S14 | |
| 3 | RS → UI | Respond | `204`, or `404` if missing / already `DELETING` | |

### FR-U25 — List objects
**When:** UI calls `GET /api/v1/objects`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH; if `bucket` given require `READ` | | |
| 2 | CO → PG | Query `COMPLETE` objects | Without `bucket`: only buckets the user can read (admins too) | Users see only what they may read |
| 3 | RS → UI | Respond | `200 {items:[{object_id, name, size, content_type, bucket, created_at}], ..}` | |

### FR-U26 — Filters and pagination
**When:** FR-U25 with query params.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Validate | `limit` 1–1000 (default 50), cursor decodes, else `400` | |
| 2 | CO → PG | Filter | `bucket = ?`, `name LIKE prefix%` (escape `%`/`_`) | Folder-style browsing |
| 3 | CO → PG | Keyset page | `(created_at, id) > cursor ORDER BY created_at, id LIMIT limit+1` | Stable, fast pages |
| 4 | CO | Build cursor | base64(`created_at|id`) of last item; `has_more` from the extra row | |

### FR-U27 — Get metadata
**When:** UI calls `GET /api/v1/objects/{id}/metadata`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `READ` | | |
| 2 | CO → PG | Load object + `object_custom_metadata` | No worker contacted | Cheap metadata access |
| 3 | RS → UI | Respond | `200 {object_id, name, bucket, size, content_type, checksum, num_chunks, created_at, updated_at, uploaded_by, custom:{..}}` | |

### FR-U28 — Patch metadata
**When:** UI calls `PATCH /api/v1/objects/{id}/metadata {k: v, ..}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `WRITE`; validate body (FR-U29) | | |
| 2 | CO → PG | Upsert pairs, bump `updated_at` | One transaction (FR-S15, S16); missing → `404` | No re-upload needed |
| 3 | RS → UI | Respond | `200` with full metadata | |

### FR-U29 — Flat string metadata
**When:** FR-U16 step 2, FR-U28 step 1.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Validate | JSON object; every value is a string; key non-empty; sensible length limits | Keeps metadata simple and indexable |
| 2 | RS | Reject otherwise | `400` naming the bad key | |

### FR-U30 — JSON errors
**When:** Any failure.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Raise typed errors | `NotFound`, `Conflict`, `Unavailable`, `Invalid` with message | One vocabulary across services |
| 2 | RS | Map to status | → `404/409/503/400`; auth → `401/403`; anything else → `500` | Consistent client contract |
| 3 | RS | Body | `{"error": "<code>", "message": "<text>"}`; no stack traces | Meaningful, safe messages |

---

### FR-U31 — Share a file
**When:** UI calls `POST /api/v1/objects/{id}/permissions {user, permission}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH; validate | `user` present, `permission` is READ or WRITE, else `400` | Fail fast |
| 2 | RS → CO | Share | `POST /coord/objects/{id}/permissions?acting_user_id=&acting_role=` | CO owns PG |
| 3 | CO → PG | Check the actor may share | `objects.uploaded_by` = actor, or actor is `OWNER` of the bucket; else `403` (admins too) | Only owners decide who sees a file |
| 4 | CO → PG | Resolve target | `users` by username or case-insensitive email; none → `404`; self → `400` | Share by name people know |
| 5 | CO → PG | Upsert | `object_permissions(object_id, user_id, permission, granted_by)` | Re-sharing changes the level |

### FR-U32 — Effective file permission
**When:** AUTH for any object route (`GET /coord/access?object_id=`).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Bucket permission | `bucket_permissions` for the object's bucket | Bucket-wide access |
| 2 | CO → PG | File permission | `object_permissions` for the object | Single-file access |
| 3 | CO | Combine | Stronger of the two | Sharing a file never reduces bucket access |
| 4 | RS | Enforce | READ for download/metadata, WRITE for tags/delete; else `403` | |

### FR-U33 — List and remove file shares
**When:** `GET /api/v1/objects/{id}/permissions`, `DELETE /api/v1/objects/{id}/permissions/{userId}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Same actor check as FR-U31 | `403` otherwise; the UI hides the panel | Share lists are private |
| 2 | CO → PG | List | `object_permissions ⨝ users` (username, email, permission) | Show who has access |
| 3 | CO → PG | Remove | Delete the row; 0 rows → `404` | Checked on every request, so it is immediate |

### FR-U34 — Shared with me
**When:** UI calls `GET /api/v1/objects?shared=true`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | List | `COMPLETE` objects joined to the caller's `object_permissions` rows, plus `users.username` of `granted_by` as `shared_by` and the grant time as `shared_at`; same keyset pagination as FR-U26 | Files shared individually, and who shared them |
| 2 | UI | Show | "Shared by" column with the sharer's name; a deleted sharer shows as "Deleted user" | The user knows where each file came from |

### FR-U35 — Create folder
**When:** UI "New folder" in a bucket.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | UI | Ask for a name | In-app dialog; `/` removed from the name | Browser pop-ups can be blocked |
| 2 | UI → RS → CO | Upload marker | FR-U16 with an empty body and name `<prefix><name>/`; CO rejects a `/`-ending name with content (`400`) | Keeps the folder visible while empty, like S3 consoles |
| 3 | UI | Show | Markers become folder cards but are not counted or listed as files anywhere | A marker is not a file |

### FR-U36 — Delete folder
**When:** `DELETE /api/v1/folders?bucket=&path=` (UI: Delete in the folder's info panel).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | UI | Confirm | Dialog says how many files are inside | Deleting a folder deletes its contents |
| 2 | RS → CO | Check | `GET /coord/access?bucket=&path=` needs `WRITE` (bucket or a folder share covering the path) | Folder sharers with WRITE can delete inside their folder |
| 3 | CO | Delete each object | FR-U24 for every `COMPLETE` object (and marker) whose name starts with the path (`starts_with(name, path)`) | Folders are only name prefixes |
| 4 | CO → PG | Remove shares | `DELETE FROM folder_permissions WHERE starts_with(path, $path)` | No shares on folders that no longer exist |

### FR-U37 — Rename or move a file
**When:** `POST /api/v1/objects/{id}/move {bucket?, name?}` (UI: Rename / Move in the file's info panel).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS → CO | Check | `WRITE` on the object; if the bucket changes, also `WRITE` at `(bucket, name)` | You cannot move a file somewhere you cannot write |
| 2 | CO → PG | Move | In one transaction: lock the object row, check the target bucket quota, move `used_bytes` between buckets, `UPDATE objects SET bucket, name` | Atomic; unique violation → `409` |
| 3 | — | Chunks untouched | Chunk IDs are `{object_id}_{idx}` | A rename never copies data |

### FR-U38 — Rename or move a folder
**When:** `POST /api/v1/folders/move {bucket, path, target_bucket?, target_path}` (UI: Rename / Move in the folder's info panel; the Move dialog picks a bucket and folder).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS → CO | Check | `WRITE` at the source path and at the target path | Same rule as files |
| 2 | CO | Validate | Paths normalised to end in `/`; target inside the source → `400` | A folder cannot contain itself |
| 3 | CO → PG | Move | One transaction: quota check, `UPDATE objects SET bucket = $tb, name = $to \|\| substr(name, len($from)+1)` for `COMPLETE` objects under the path, then the same rewrite on `folder_permissions` | All or nothing; name clash → `409` |

### FR-U39 — Share a folder
**When:** `GET/POST /api/v1/folders/permissions?bucket=&path=`, `DELETE /api/v1/folders/permissions/{userId}?bucket=&path=`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Check sharer | Bucket `OWNER` only (a folder has no uploader) | Only owners give out parts of their bucket |
| 2 | CO → PG | Store | Upsert `folder_permissions (bucket, path, user_id, permission, granted_by)`; READ or WRITE only | Same rules as file shares |
| 3 | CO | Enforce | `/coord/access` takes `path` (object name or folder path) and returns the strongest of bucket, covering folder shares (`starts_with(path_checked, share.path)`) and file share | Upload, list, download, move and delete all go through it |

### FR-U40 — Shared folders in "Shared with me"
**When:** `GET /api/v1/folders/shared`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | List | `folder_permissions` for the caller with `users.username` of `granted_by` | Shows where each folder came from |
| 2 | UI | Open | Folder card opens the bucket page at that path; the side panel shows the folder, not the bucket | The user may have no access to the rest of the bucket |

### FR-U41 — Download a folder as zip
**When:** `GET /api/v1/folders/download?bucket=&path=`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS → CO | Check | `READ` at the path | Folder sharers can download their folder |
| 2 | CO | Plan | List objects under the path; plan every file's download (FR-U21) before sending headers | 404/503 arrive as proper statuses, not a broken zip |
| 3 | CO | Stream | `archive/zip` straight into the response; entries named `<folder>/<rest of name>`; markers become directory entries; already-compressed types are stored, others deflated | No temp files; RS streams it through like a download |

### FR-U42 — Upload a folder
**When:** UI "Upload folder" button or a folder dropped on the page.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | UI | Collect | Picker: `<input webkitdirectory>` gives `webkitRelativePath`; drop: walk `webkitGetAsEntry()` directories | Keeps each file's path inside the folder |
| 2 | UI → RS → CO | Upload | FR-U16 per file with name `<current folder><relative path>` | Folders are name prefixes, so nothing else is needed |

### FR-U43 — Replace on upload
**When:** UI upload finds the name taken, or a client sends the multipart part `replace=true`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | UI | Check and ask | `GET /objects?bucket=&prefix=<name>` before uploading; if taken: Replace / Keep both / Skip (+ "apply to all"); Keep both picks the first free `name (n).ext` | Avoids sending a large file only to get 409 |
| 2 | CO | Allow the same name | Unique index only covers `COMPLETE` objects, so the replacement uploads as `PENDING` under the same name; without `replace` a taken name is still `409` before any chunk is written | The old file stays readable during the upload |
| 3 | CO → PG | Swap | In the completion transaction: lock the old object, copy its `object_permissions`, merge its tags under the new ones, mark it `DELETING`, release its bytes, then complete the new one | Readers see the old or the new file, never neither |
| 4 | CO → W | Purge old | FR-S14 purge of the old object's chunks; the cleanup job retries if this fails | Frees disk space |

### FR-U44 — Preview
**When:** UI double-click / Preview on a file the browser can show.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Sign | `GET /objects/{id}/preview-link` (needs `READ`) returns `/objects/{id}/content?expires=&signature=`; signature = HMAC-SHA256 over `id:expires` keyed by the internal token | `<img>`, `<video>` and PDF frames cannot send the Authorization header |
| 2 | RS | Serve | `content` skips bearer auth, checks the signature and expiry (`403` otherwise) and streams FR-U21 with `inline=true` and any `Range` header | Video seeks with `206` responses |
| 3 | UI | Show | Image / video / audio element, PDF in an iframe, text (≤ 2 MB) fetched into a `<pre>`; anything else offers Download | One viewer for common types |

### FR-U45 — Permission-aware UI
**When:** Bucket page, file and folder panels, file lists.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS → CO | Report | `GET /access?bucket=&path=&object_id=` returns `{bucket, permission}` from `/coord/access` (bucket, folder and file shares; no admin exception) | Same rule the server enforces |
| 2 | UI | Hide | Upload / New folder / drop target only with `WRITE` on the open folder; Rename / Move / Delete / tag form only with `WRITE` on that file or folder; list delete buttons from bucket permission (or the file share on "Shared with me") | No buttons that can only fail |
| 3 | UI | Breadcrumbs | Each crumb is a link only if `/access` says it is readable | Someone with a shared folder cannot open its parents |

## ADMIN

### FR-A01 — Initial admin
**When:** CO starts.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Check if any user exists | `SELECT 1 FROM users LIMIT 1` | Run only on first start |
| 2 | CO → PG | Create admin user + personal bucket | Username/password from CO configuration; role `ADMIN`; no email/phone needed | Someone must be able to administer |
| 3 | CO → PG | Store admin key hash, only if `ADMIN_API_KEY` is set | FR-S01 | Optional key for scripts; the admin normally logs in like everyone else |

### FR-A02 — Admins cannot see user data
**When:** Every data request.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Same permission check as any user | `AccessService` has no role exception; `/access` reports the admin's real permission | Only people given access see data |
| 2 | CO | No admin branches in listing or sharing | Bucket and object lists use the caller's permissions; sharing needs uploader or bucket `OWNER` | Admin cannot list, open or grant themselves access |
| 3 | RS + CO | Admin-only routes return no contents | `/admin/status`, `/admin/buckets`, `/admin/chunk-map`, users and keys | Operate the system without reading it |

### FR-A03 — List users
**When:** UI calls `GET /api/v1/users`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `ADMIN` | Else `403` | |
| 2 | CO → PG | Query users with key counts | Paginated like FR-U26 | Manage accounts |

### FR-A04 — Delete user
**When:** UI calls `DELETE /api/v1/users/{id}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `ADMIN`; cannot delete self | | Keep an admin around |
| 2 | CO | Delete owned data | For each bucket with `owner_id` = user: FR-S14 purge of every object (chunks on workers, then rows), then delete the bucket | The admin must not inherit user data; unreachable copies become orphans cleaned later |
| 3 | CO → PG | Delete user | Cascades `api_keys`, `sessions`, `bucket_permissions`, `object_permissions`, `folder_permissions` | Access revoked at once; files they uploaded to other people's buckets stay with those buckets |

### FR-A05 — Revoke any key
**When:** UI calls `DELETE /api/v1/users/{id}/keys/{key_id}`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `ADMIN` | | |
| 2 | CO → PG | Same as FR-U06 step 2 without the own-user restriction | | Respond to leaked keys |

### FR-A06 — List buckets, set quota
**When:** `GET /api/v1/admin/buckets`; `PATCH /api/v1/buckets/{name} {quota_bytes}` (UI: admin Buckets page).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `ADMIN` | | |
| 2 | CO → PG | List all buckets | Name, owner username, `used_bytes`, `quota_bytes`, count of `COMPLETE` non-marker objects; no names or contents | Quota management without seeing data |
| 3 | CO → PG | Update `quota_bytes` | `NULL` = unlimited; may be below current usage (blocks new uploads only) | Control storage use |

### FR-A07 — System status
**When:** UI calls `GET /api/v1/admin/status`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `ADMIN` | | |
| 2 | CO → PG | Workers | `id, status, last_heartbeat, used_bytes, capacity_bytes` | See failures |
| 3 | CO → PG | Replica health | Under-replicated count (repair query); counts of `CORRUPT`, `STALE` replicas | See whether RF=2 holds |
| 4 | RS → UI | Respond | `200 {workers:[..], under_replicated, corrupt, stale, objects, total_bytes}` | |

### FR-A08 — Chunk map
**When:** UI calls `GET /api/v1/admin/chunk-map?limit=200` (Cluster page, refreshed with the status).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | AUTH, require `ADMIN` | | |
| 2 | CO → PG | Pick chunks | Chunks of `COMPLETE` objects; those with fewer than RF healthy copies on live workers first, then newest | Failures are visible at the top during a demo |
| 3 | CO → PG | Copies | `replicas ⨝ workers WHERE chunk_id = ANY(...)` | Where each copy lives |
| 4 | RS → UI | Respond | `[{object_ref, idx, size, stored_size, codec, version, replicas:[...]}]`; `object_ref` = first 8 chars of the object ID | Shows distribution without revealing names |

---

## SYSTEM

### FR-S01 — API key generation and storage
**When:** FR-U03, FR-A01.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Generate | CSPRNG 32 bytes → base62/base64url, prefix `mdcs_` | Unguessable; prefix makes leaks recognisable |
| 2 | CO | Hash | SHA-256 hex | Fast lookup; random keys don't need slow hashing |
| 3 | CO → PG | Store only hash | `api_keys.key_hash` (unique) | DB leak doesn't expose keys |

### FR-S02 — Password hashing
**When:** FR-U01, FR-A01; verified in FR-U03.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Hash | bcrypt (cost ≥ 12) or argon2id | Resist brute force on human passwords |
| 2 | CO | Verify | Library constant-time verify | Avoid timing leaks |

### FR-S03 — Rate limiting
**When:** FR-U01, FR-U01a (login), FR-U03.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Count attempts | In-memory token bucket per client IP and per username | Stop password guessing / mass sign-ups |
| 2 | RS | Reject over limit | `429` JSON error | |

### FR-S04 — Internal shared secret
**When:** Every RS → CO and CO ↔ W call.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | Sender | Attach secret | `X-Internal-Token` header | |
| 2 | Receiver | Check | Constant-time compare; mismatch → `401` | Only system components can reach internal APIs |

### FR-S05 — 1 MB chunking
**When:** FR-U16.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Read stream in 1 MiB (1,048,576 B) pieces | Fill buffer until full or stream ends | Fixed chunk size per spec |
| 2 | CO | Last piece may be shorter | Emit when stream ends | |
| 3 | CO | Update whole-object SHA-256 and size as bytes pass | Incremental hasher | FR-S40 without re-reading |

### FR-S06 — Chunk IDs and order
**When:** FR-S05, per piece.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Assign `idx` 0,1,2.. and `id = {object_id}_{idx}` | | Unique, ordered, readable |
| 2 | CO → PG | Insert `chunks` row | `UNIQUE(object_id, idx)` | Reassemble by `ORDER BY idx` |

### FR-S07 — Streaming
**When:** FR-U16, FR-U21.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Pipe request/response bodies to/from CO | Streaming HTTP client/server, no full read | RS memory stays constant |
| 2 | CO | Process one chunk at a time (small bounded window for parallelism) | Async generator / bounded queue | Large files don't exhaust memory |

### FR-S08 — Adaptive compression
**When:** FR-S05, per chunk.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Skip known-compressed types | `image/jpeg`, `image/png`, `video/*`, `audio/*` (except wav), zip/gzip | Save CPU |
| 2 | CO | Otherwise compress | zstd level 3 | Fast, good ratio |
| 3 | CO | Keep if ≥ 10% smaller | Else store raw, `codec = none` | Never pay for no gain |

### FR-S09 — Chunk fields
**When:** FR-S08, per chunk.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Compute `checksum` | SHA-256 of original bytes | End-to-end integrity |
| 2 | CO | Compute `stored_checksum`, `stored_size` | SHA-256 / length of bytes sent to W | Workers verify without decompressing |
| 3 | CO → PG | Record `size`, `codec`, both checksums, `version = 1` | Insert into `chunks` | |

### FR-S10 — Content type
**When:** FR-U16, before chunking.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | RS | Use multipart part's `Content-Type` if set and not generic | | Client knows best |
| 2 | CO | Else guess | Extension mapping, then magic bytes of first chunk | |
| 3 | CO | Else default | `application/octet-stream` | Always have a valid type |

### FR-S11 — PENDING → COMPLETE
**When:** FR-U16.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Insert object `PENDING` | Before any chunk is written | Track in-progress uploads |
| 2 | CO | Write all chunks and replicas | FR-S05–S09, S18 | |
| 3 | CO → PG | Complete | One transaction: set `size`, `checksum`, `num_chunks`, `status = COMPLETE`, custom metadata, bucket `used_bytes` (FR-S15, S17) | Object appears all at once |
| 4 | CO | All reads/lists filter `status = COMPLETE` | | Half-written objects never visible |

### FR-S12 — 503 when 2 copies impossible
**When:** FR-S18, per chunk.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Retry failed replica write on another worker | FR-S19 excluding tried workers | Tolerate single failures |
| 2 | CO | No 2 distinct successes | Abort upload → `503`; cleanup as FR-S13 | Never accept data below RF=2 |

### FR-S13 — Stale PENDING cleanup
**When:** Background job every minute; also immediately on upload abort.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Find `PENDING` older than timeout (e.g. 30 min) | `created_at < now() - timeout` | Uploads that crashed or were abandoned |
| 2 | CO → W | Delete their chunks | `DELETE /internal/chunks/{id}` for each replica | Free space |
| 3 | CO → PG | Delete object row | Cascades chunks/replicas | |

### FR-S14 — Delete sequence
**When:** FR-U24.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Mark `DELETING`, subtract `used_bytes`, bump `updated_at` | One transaction | Object disappears immediately |
| 2 | CO → W | Delete every replica | Parallel `DELETE /internal/chunks/{id}`; ignore failures | Free space |
| 3 | CO → PG | Delete object row | Cascades | Unreachable workers' copies become orphans (FR-S27) |

### FR-S15 — Transactions
**When:** Every multi-row metadata change.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Wrap in DB transaction | Complete, delete, PATCH, bucket usage, sign-up, bucket create, key create | No partial metadata |
| 2 | CO → PG | Lock rows that are read-then-written | `SELECT .. FOR UPDATE` on bucket for quota/usage | Correct under concurrency |

### FR-S16 — updated_at
**When:** FR-U28, FR-S11, FR-S14.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Set `updated_at = now()` in the same statement/transaction | | Spec's "last modified time" |

### FR-S17 — Bucket used_bytes
**When:** FR-S11 step 3, FR-S14 step 1.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | `used_bytes += size` on complete, `-= size` on delete | In the same transaction | Accurate quotas |

### FR-S18 — Replication factor 2
**When:** FR-S05, per chunk.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Choose 2 workers | FR-S19 | |
| 2 | CO → PG | Insert 2 `replicas` rows `PENDING` | | Track in-flight writes |
| 3 | CO → W | Write to both in parallel | `PUT /internal/chunks/{id}` with body, `version`, `stored_checksum` | Survive one worker failure |
| 4 | CO → PG | Mark each `OK` on success | | Only verified writes count |

### FR-S19 — Placement
**When:** FR-S18, FR-S20.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Candidates | `ALIVE` workers not already holding the chunk, with `capacity - used ≥ stored_size` | Different workers, enough space |
| 2 | CO | Rank | Ascending `used_bytes` (in-memory, updated as writes happen) | Even distribution |
| 3 | CO | Pick top N | Fewer than needed → caller handles (FR-S12, S21) | |

### FR-S20 — Repair loop
**When:** Background job every ~10 s; also triggered by worker `DEAD`, `CORRUPT`, `STALE` events.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Find chunks with < 2 usable replicas | Usable = `OK`, current version, worker `ALIVE` | Detect lost redundancy |
| 2 | CO → W | Read from a usable replica | `GET /internal/chunks/{id}`, verify `stored_checksum` | Copy only good data |
| 3 | CO | Pick target | FR-S19 | |
| 4 | CO → W | Write to target | `PUT /internal/chunks/{id}` | Restore RF=2 |
| 5 | CO → PG | Upsert replica `OK`; drop rows for `CORRUPT`/`STALE` copies once replaced | | Metadata matches reality |

### FR-S21 — Fewer than 2 workers alive
**When:** FR-S20 finds no target.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Leave chunk under-replicated; log and count it | Reported in FR-A07 | Visible, not silent |
| 2 | CO | Retry on next loop | Worker `ALIVE` again triggers loop | Restore when possible |

### FR-S22 — Trim extras
**When:** Repair loop, after FR-S25 reconciliation.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Find chunks with > 2 usable replicas | | Rejoined worker plus repaired copy |
| 2 | CO | Choose extras | Keep the 2 on least-loaded workers | |
| 3 | CO → W, PG | Delete extra copy, then its row | | Save space, keep RF exact |

### FR-S23 — Worker registration
**When:** W starts.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W | Scan local chunk directory | Build `[(chunk_id, version)]`; compute `used_bytes`, disk capacity | Report what survived |
| 2 | W → CO | Register | `POST /internal/workers/register {id, address, capacity, used, chunks}`; retry with backoff until accepted | CO may start later |
| 3 | CO → PG | Upsert worker `ALIVE`, `last_heartbeat = now()` | | Worker usable for placement |
| 4 | CO | Reconcile | FR-S25 | |

### FR-S24 — Heartbeat and failure detection
**When:** W every 3 s; CO checker every 3 s.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W → CO | Heartbeat | Background task: `POST /internal/workers/heartbeat {id, used_bytes}` | Prove liveness |
| 2 | CO → PG | Update `last_heartbeat`, `used_bytes` | Unknown worker → reply "re-register"; W re-runs FR-S23 | CO restart doesn't lose workers |
| 3 | CO | Failure detector | `ALIVE` and `now - last_heartbeat > 10 s` → `DEAD` | Notice stopped workers |
| 4 | CO | Trigger repair | FR-S20 | Restore RF=2 |

### FR-S25 — Reconciliation on rejoin
**When:** FR-S23 step 4.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Compare reported list with `replicas` and `chunks` | Per chunk | Know what's real |
| 2 | CO | Known chunk, current version | Mark/insert replica `OK` (stored checksum verified lazily by scrubber) | Reuse surviving data |
| 3 | CO | Known chunk, older version | FR-S26 | |
| 4 | CO | Unknown chunk | FR-S27 | |
| 5 | CO | Replica row exists but chunk not reported | Delete replica row | Data lost on that worker |
| 6 | CO | Trigger repair loop | FR-S20, S22 | Fix counts |

### FR-S26 — Stale versions
**When:** FR-S25 step 3.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Mark replica `STALE` | | Never serve old data |
| 2 | CO → W | Delete stale copy | `DELETE /internal/chunks/{id}` | |
| 3 | CO | Re-replicate | FR-S20 | |

### FR-S27 — Orphans
**When:** FR-S25 step 4.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Chunk ID not in `chunks` (object deleted/aborted while worker was down) | | |
| 2 | CO → W | Delete it | `DELETE /internal/chunks/{id}` | Reclaim space |

### FR-S28 — Read fallback
**When:** FR-U21, FR-S20 step 2.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Order replicas | `ALIVE` first, least-loaded first | |
| 2 | CO → W | Try first; on connect error, timeout, 5xx, 404 or checksum failure → next | | Worker may be dead before CO notices |
| 3 | CO | Record | Errors count toward marking worker suspect; 404 removes replica row; mismatch → FR-S36 | Keep metadata accurate |

### FR-S29 — Timeouts and idempotency
**When:** Every CO ↔ W and RS → CO call.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO, RS | Timeouts | Connect ~1 s, read ~5 s per chunk | Stopped workers don't hang requests |
| 2 | W | Idempotent chunk ops | `PUT` same id+version overwrites identically; `DELETE` missing → `204` | Retries are safe |
| 3 | CO | Bounded retries | Max 2 per worker, then next worker | |

### FR-S30 — 503 when no valid replica
**When:** FR-S28 exhausts all replicas.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Before streaming: check every chunk has ≥ 1 usable replica | Fail early with `503` | Avoid a truncated response |
| 2 | CO | Mid-stream failure | Abort the connection | Client sees an incomplete download, not corrupt data |

### FR-S31 — Out of space
**When:** FR-S18 / FR-S20 write.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W | Detect | Disk write error / free space < chunk size → `507` | |
| 2 | CO | Retry on another worker | FR-S19 excluding it; refresh its `used_bytes` | Keep uploads working |

### FR-S32 — Worker chunk API
**When:** CO calls `/internal/chunks/*`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W | `PUT /internal/chunks/{id}` | Verify body against `stored_checksum` header, then FR-S33/S34 | Reject transfer corruption |
| 2 | W | `GET /internal/chunks/{id}` | Stream file; `404` if absent; send version header | |
| 3 | W | `DELETE /internal/chunks/{id}` | Remove file + version file | |
| 4 | W | `GET /internal/workers/{id}/chunks` | List `(chunk_id, version, size)` | Reconciliation, admin |
| 5 | W | `POST /internal/chunks/{id}/verify` | Re-hash file, compare to stored checksum | Scrubber |

### FR-S33 — Atomic writes
**When:** FR-S32 step 1.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W | Write to `{id}.tmp` | | |
| 2 | W | `fsync` file | | Survive crash |
| 3 | W | Rename to `{id}`, `fsync` directory | Atomic rename | Readers never see partial chunks |
| 4 | W | On startup delete leftover `.tmp` files | | Clean interrupted writes |

### FR-S34 — Version check on write
**When:** FR-S32 step 1.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W | Read current version | Sidecar `{id}.meta` (`version`, `stored_checksum`) | |
| 2 | W | Incoming version < current → `409` | | Late retries can't overwrite newer data |
| 3 | W | Write data, then sidecar | Same atomic pattern | |

### FR-S35 — Persistence
**When:** Always.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | W | Keep chunks in a configured data directory | Path from config | Survive worker restarts |
| 2 | CO | Keep all metadata in PG; no in-memory-only state that can't be rebuilt | In-memory caches (worker load) rebuilt from PG/heartbeats | Survive CO restarts |

### FR-S36 — Verify on read
**When:** FR-S28 per chunk fetched.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Check `stored_checksum` of received bytes | SHA-256 | Detect disk/transfer corruption |
| 2 | CO | Decompress, check `checksum` | Decompression error = corruption | End-to-end guarantee |
| 3 | CO → PG | On failure mark replica `CORRUPT` | | Exclude it from reads, queue repair |

### FR-S37 — Serve from valid replica
**When:** FR-S36 failure.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Fetch same chunk from next usable replica | FR-S28 | Client never gets corrupt data |
| 2 | CO | None valid | FR-S30 | |

### FR-S38 — Repair corrupt replicas
**When:** Replica marked `CORRUPT`.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Trigger repair loop | FR-S20 | |
| 2 | CO → W | Overwrite corrupt copy with good bytes on the same worker if it is `ALIVE`, else place elsewhere | `PUT` with same version | Restore RF=2 |
| 3 | CO → PG | Mark `OK` after successful write | | |

### FR-S39 — Scrubber
**When:** Background job, slow cycle (e.g. a batch of chunks every few seconds).

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO → PG | Pick next batch of `OK` replicas on `ALIVE` workers | Round-robin by chunk id | Cover all data over time |
| 2 | CO → W | Verify | `POST /internal/chunks/{id}/verify` | Worker hashes locally, no transfer |
| 3 | CO → PG | Mismatch / missing → `CORRUPT` / remove row | Then FR-S38 | Catch corruption nobody has read |

### FR-S40 — Object checksum and ETag
**When:** FR-S11 complete; FR-U21 download.

| # | Who | What | How | Why |
|---|---|---|---|---|
| 1 | CO | Compute SHA-256 of whole object while chunking | FR-S05 step 3 | No second pass |
| 2 | CO → PG | Store in `objects.checksum` | Completion transaction | |
| 3 | RS | Return as `ETag` | `ETag: "<checksum>"` on download and metadata | Client can verify the file |
