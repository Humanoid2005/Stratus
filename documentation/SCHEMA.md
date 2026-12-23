# Schema

## users
Accounts that sign up on the platform and use the API.

| Column | Type | Description |
|---|---|---|
| `id` | TEXT, PK | UUID of the user |
| `username` | TEXT, unique | Login name |
| `email` | TEXT, unique (case-insensitive), nullable | Email given at sign-up; can also be used to log in. NULL only for the initial admin |
| `phone` | TEXT, nullable | Mobile number given at sign-up, stored as digits with an optional leading `+` |
| `password_hash` | TEXT | bcrypt hash of the password; checked at login and before creating an API key |
| `role` | TEXT | `ADMIN` or `USER` |
| `personal_bucket` | TEXT, nullable | Bucket created at sign-up; uploads without a bucket go here |
| `created_at` | TIMESTAMP | When the account was created |

## sessions
Web login sessions. The token lives only in the browser's `HttpOnly` session cookie and is sent with every request.

| Column | Type | Description |
|---|---|---|
| `id` | TEXT, PK | UUID of the session |
| `user_id` | TEXT, FK → users.id | Signed-in user |
| `token_hash` | TEXT, unique | SHA-256 of the session token; the raw token is never stored |
| `created_at` | TIMESTAMP | Login time |
| `expires_at` | TIMESTAMP | The session stops working after this (default 24 h); expired rows are cleaned up |

## api_keys
API keys for programmatic access (scripts and tools), sent as `Authorization: Bearer <key>`. A user
has none until they create one themselves on the API keys page.

| Column | Type | Description |
|---|---|---|
| `id` | TEXT, PK | UUID of the key |
| `user_id` | TEXT, FK → users.id | Owner of the key |
| `key_hash` | TEXT, unique | SHA-256 of the key; the raw key is never stored |
| `created_at` | TIMESTAMP | When the key was issued |
| `revoked_at` | TIMESTAMP, nullable | When the key was revoked; NULL means active |

## buckets
Top-level namespace that holds objects. Each user gets a personal bucket at signup.

| Column | Type | Description |
|---|---|---|
| `name` | TEXT, PK | Bucket name, 3–63 chars, `[a-z0-9-]` |
| `owner_id` | TEXT, FK → users.id | User who created the bucket |
| `created_at` | TIMESTAMP | When the bucket was created |
| `quota_bytes` | INTEGER, nullable | Max total size of objects; NULL means unlimited |
| `used_bytes` | INTEGER | Total size of complete objects in the bucket |

## bucket_permissions
Access a user has to a bucket.

| Column | Type | Description |
|---|---|---|
| `bucket` | TEXT, PK, FK → buckets.name | The bucket |
| `user_id` | TEXT, PK, FK → users.id | The user |
| `permission` | TEXT | `READ` (list, download), `WRITE` (+ upload, edit metadata, delete), `OWNER` (+ manage permissions, delete bucket) |

## object_permissions
Access to a single file, shared without giving access to the rest of its bucket.

| Column | Type | Description |
|---|---|---|
| `object_id` | TEXT, PK, FK → objects.id | The shared file (rows are deleted with the file) |
| `user_id` | TEXT, PK, FK → users.id | Who it is shared with (rows are deleted with the user) |
| `permission` | TEXT | `READ` (view, download) or `WRITE` (+ edit tags, delete) |
| `granted_by` | TEXT, FK → users.id, nullable | Who shared it |
| `created_at` | TIMESTAMP | When it was shared |

## folder_permissions
Access to a folder (everything whose name starts with its path, including sub-folders and files added later),
shared without giving access to the rest of its bucket.

| Column | Type | Description |
|---|---|---|
| `bucket` | TEXT, PK, FK → buckets.name | Bucket holding the folder (rows are deleted with the bucket) |
| `path` | TEXT, PK | Folder path ending in `/`, e.g. `docs/reports/`; rewritten when the folder is moved |
| `user_id` | TEXT, PK, FK → users.id | Who it is shared with (rows are deleted with the user) |
| `permission` | TEXT | `READ` (list, view, download) or `WRITE` (+ upload, rename, move, delete inside it) |
| `granted_by` | TEXT, FK → users.id, nullable | Who shared it |
| `created_at` | TIMESTAMP | When it was shared |

A user's effective permission on a file is the strongest of their `bucket_permissions` entry for its
bucket, any `folder_permissions` entry whose path the file's name starts with, and their
`object_permissions` entry for the file.

## objects
One row per stored object, with its system-maintained metadata.

| Column | Type | Description |
|---|---|---|
| `id` | TEXT, PK | UUID; the object ID returned to clients |
| `bucket` | TEXT, FK → buckets.name | Bucket the object belongs to |
| `name` | TEXT | Object name, unique among `COMPLETE` objects in the bucket (a replacement uploads as `PENDING` under the same name); may contain `/` |
| `size` | INTEGER | Original size in bytes |
| `content_type` | TEXT | MIME type, e.g. `image/png` |
| `checksum` | TEXT, nullable | SHA-256 of the whole object; NULL until upload completes |
| `num_chunks` | INTEGER | Number of chunks the object was split into |
| `status` | TEXT | `PENDING` (uploading), `COMPLETE` (visible), `DELETING` (being removed) |
| `uploaded_by` | TEXT, FK → users.id | User who uploaded the object |
| `created_at` | TIMESTAMP | When the object was uploaded |
| `updated_at` | TIMESTAMP | Last change to the object or its metadata |

## object_custom_metadata
User-defined key-value metadata attached to an object.

| Column | Type | Description |
|---|---|---|
| `object_id` | TEXT, PK, FK → objects.id | The object |
| `key` | TEXT, PK | Metadata key |
| `value` | TEXT | Metadata value |

## chunks
1 MB pieces of an object, in order.

| Column | Type | Description |
|---|---|---|
| `id` | TEXT, PK | `{object_id}_{idx}`; also the file name on the worker |
| `object_id` | TEXT, FK → objects.id | Object the chunk belongs to |
| `idx` | INTEGER | 0-based position within the object |
| `version` | INTEGER | Current version of the chunk's content; bumped when its bytes are rewritten |
| `size` | INTEGER | Original size in bytes (≤ 1 MB) |
| `stored_size` | INTEGER | Size on disk after compression |
| `codec` | TEXT | `none` or `zstd` |
| `checksum` | TEXT | SHA-256 of the original bytes |
| `stored_checksum` | TEXT | SHA-256 of the bytes stored on disk |

## workers
Storage nodes registered with the controller.

| Column | Type | Description |
|---|---|---|
| `id` | TEXT, PK | Worker name, e.g. `worker1` |
| `address` | TEXT | Base URL, e.g. `http://worker1:9000` |
| `status` | TEXT | `ALIVE` or `DEAD` |
| `last_heartbeat` | TIMESTAMP, nullable | Time of the last heartbeat received |
| `used_bytes` | INTEGER | Bytes of chunk data stored on the worker |
| `capacity_bytes` | INTEGER, nullable | Total storage the worker reports |

## replicas
Which worker holds a copy of which chunk, and the state of that copy.

| Column | Type | Description |
|---|---|---|
| `chunk_id` | TEXT, PK, FK → chunks.id | The chunk |
| `worker_id` | TEXT, PK, FK → workers.id | Worker holding this copy |
| `version` | INTEGER | Chunk version this copy holds |
| `status` | TEXT | `PENDING` (being written), `OK`, `CORRUPT` (checksum mismatch), `STALE` (older version) |
| `updated_at` | TIMESTAMP | Last status change |
