# Architecture

## Overview

```
                ┌──────────────┐
                │  UI Client   │
                └──────┬───────┘
                       │ HTTP  /api/v1/*   (Bearer session/key)
                ┌──────▼───────┐
                │   Request    │   auth, validation, permissions,
                │   Service    │   API shape, error mapping
                └──────┬───────┘
                       │ HTTP  /coord/*    (internal secret)
                ┌──────▼───────┐        ┌──────────────┐
                │ Coordinator  │◄──────►│  PostgreSQL  │
                │   Service    │  SQL   │  (metadata)  │
                └──┬───┬───┬───┘        └──────────────┘
      /internal/*  │   │   │   ▲ register / heartbeat
       chunks      │   │   │   │
          ┌────────┘   │   └───┼───────────┐
          ▼            ▼       │           ▼
     ┌─────────┐  ┌─────────┐  │      ┌─────────┐
     │ worker1 │  │ worker2 │ ...     │ worker4 │    Object stores (chunk files)
     └─────────┘  └─────────┘         └─────────┘
```

The client only ever talks to the Request Service. Only the Coordinator talks to PostgreSQL and the
workers. Workers never talk to each other or to the client directly; chunk copies during repair go
through the Coordinator.

Together, the Request Service and Coordinator act as the spec's single "Controller".

## Components

### UI Client
A web UI for sending API requests.
- Create an account (username, email, mobile, password) and log in; create and revoke API keys.
- Create buckets and manage permissions.
- Upload, download, list, delete objects; view and edit metadata.
- Admin views: users, buckets, worker health, chunk locations of an object.
- Never sees the login session token: it is an `HttpOnly` cookie the browser sends by itself. The UI adds `X-Requested-With: cloudstore` to every request (CSRF protection).
  API keys are only for scripts and tools, and only exist if the user creates them.

### Request Service
The public API layer. Stateless; knows nothing about chunks or workers.
- Exposes all client endpoints under `/api/v1/*` (auth, users, keys, buckets, objects, metadata).
- Authenticates the session cookie or a Bearer API key (via the Coordinator) and returns `401` if invalid; sets and clears the session cookie at login and logout.
- Checks the user's permission on the target bucket and returns `403` if insufficient.
- Validates requests (multipart fields, metadata JSON, bucket names, pagination params) → `400`.
- Rate-limits sign-up and password-based key requests.
- Streams upload and download bodies between the client and the Coordinator without buffering.
- Maps Coordinator results to HTTP responses and JSON error messages.

### Coordinator Service
Owns all data and metadata logic.
- **Metadata**: all reads/writes to PostgreSQL (users, keys, buckets, permissions, objects,
  custom metadata, chunks, workers, replicas).
- **Chunking**: splits uploads into 1 MB chunks, computes checksums, compresses with zstd when useful.
- **Placement**: picks 2 different alive, least-loaded workers with free capacity for each chunk.
- **Replication**: writes each chunk to both workers; marks the object `COMPLETE` only when all are written.
- **Reads**: fetches chunks in order from a valid replica, verifies checksums, decompresses,
  falls back to the other replica on error.
- **Deletes**: marks objects `DELETING`, removes chunks from workers, then removes metadata.
- **Worker membership**: handles worker register and heartbeat; marks workers `DEAD` on timeout.
- **Background jobs**: repair, reconciliation, scrubbing, cleanup (see below).

### Workers (Object Stores)
Simple chunk stores; know nothing about objects, buckets or users.
- Store, return, delete and list chunks by ID on local persistent disk.
- Write atomically (temp file → sync → rename) and keep each chunk's version.
- Verify `stored_checksum` when asked and report chunks they hold.
- Register with the Coordinator on startup and send heartbeats.

### PostgreSQL
Stores all tabular data defined in [SCHEMA.md](SCHEMA.md). Accessed only by the Coordinator.
All multi-step metadata changes run in a transaction.

## Interfaces

### Client → Request Service (`/api/v1`)

| Area | Endpoints |
|---|---|
| Auth | `POST /auth/signup`, `POST /auth/login`, `POST /auth/logout`, `GET /auth/me`, `POST/GET /auth/keys`, `DELETE /auth/keys/{key_id}` |
| Users (admin) | `GET /users`, `DELETE /users/{id}`, `DELETE /users/{id}/keys/{key_id}` |
| Buckets | `PUT /buckets/{name}`, `GET /buckets`, `GET /buckets/{name}`, `DELETE /buckets/{name}`, `PATCH /buckets/{name}` (quota, admin) |
| Sharing | `GET/POST /buckets/{name}/permissions`, `DELETE /buckets/{name}/permissions/{user_id}`, `GET/POST /objects/{id}/permissions`, `DELETE /objects/{id}/permissions/{user_id}` |
| Objects | `POST /objects`, `GET /objects` (`?shared=true` for files shared with me), `GET /objects/{id}`, `DELETE /objects/{id}`, `POST /objects/{id}/move`, `GET /objects/{id}/preview-link`, `GET /objects/{id}/content?expires=&signature=` (signed, no bearer) |
| Access | `GET /access?bucket=&path=&object_id=` (my permission, for the UI) |
| Folders | `POST /folders/move`, `DELETE /folders?bucket=&path=`, `GET /folders/download?bucket=&path=` (zip), `GET /folders/shared`, `GET/POST /folders/permissions?bucket=&path=`, `DELETE /folders/permissions/{user_id}?bucket=&path=` |
| Metadata | `GET /objects/{id}/metadata`, `PATCH /objects/{id}/metadata` |
| Admin | `GET /admin/status`, `GET /admin/buckets`, `GET /admin/chunk-map` (no file names or contents) |

### Request Service → Coordinator (`/coord`)
Internal API protected by a shared secret. Mirrors the client operations at the data level:
`auth/verify` (key → user, role, bucket permission), user/key/bucket/permission CRUD,
object upload (streamed), download (streamed, optional range), delete, list, get/patch metadata,
system status.

### Coordinator ↔ Workers (`/internal`)

| Method | Endpoint | Direction | Purpose |
|---|---|---|---|
| POST | `/internal/workers/register` | worker → coordinator | Register with ID, address, capacity, list of held chunks |
| POST | `/internal/workers/heartbeat` | worker → coordinator | Report alive and used bytes |
| PUT | `/internal/chunks/{chunk_id}` | coordinator → worker | Store a chunk (with version and stored checksum) |
| GET | `/internal/chunks/{chunk_id}` | coordinator → worker | Retrieve a chunk |
| DELETE | `/internal/chunks/{chunk_id}` | coordinator → worker | Delete a chunk |
| GET | `/internal/workers/{worker_id}/chunks` | coordinator → worker | List chunks and versions held |
| POST | `/internal/chunks/{chunk_id}/verify` | coordinator → worker | Recompute and compare stored checksum (scrubber) |

## Request flows

### Upload
1. Client → Request Service: `POST /api/v1/objects` with key, file, optional bucket and metadata.
2. Request Service verifies key and `WRITE` permission, validates fields, streams the body to the Coordinator.
3. Coordinator creates the object as `PENDING` (`409` if the name exists, reject if over quota).
4. For each 1 MB chunk: checksum → compress if useful → pick 2 workers → `PUT` to both → record replicas `OK`.
5. Coordinator sets whole-object checksum, `num_chunks`, `COMPLETE`, updates bucket usage (one transaction).
6. Request Service returns `201` with the object ID and details. If any chunk can't get 2 copies → `503`.

### Download
1. Request Service verifies key and `READ` permission on the object's bucket.
2. Coordinator loads chunks in order with their valid replicas on alive workers.
3. For each chunk: `GET` from one replica → verify checksum → decompress → stream to Request Service.
   On error/timeout/mismatch, mark the replica if corrupt and use the other one.
4. Request Service streams to the client with `Content-Type`, `Content-Length`, `Content-Disposition`, `ETag`.
   `404` if not found, `503` if a chunk has no valid replica.

### Metadata get / patch, list
Handled entirely in PostgreSQL by the Coordinator; no worker is contacted.

### Delete
1. Request Service verifies `WRITE` permission.
2. Coordinator marks `DELETING`, sends `DELETE` to each replica's worker, then removes the metadata rows
   and updates bucket usage. Workers that are down keep orphans, removed later by reconciliation.

## Background jobs (Coordinator)

| Job | Purpose |
|---|---|
| Failure detector | Marks workers without a recent heartbeat as `DEAD` |
| Repair loop | Finds chunks with < 2 usable replicas; copies from a valid replica to another alive worker; trims extras above 2 |
| Reconciliation | On worker (re)register, compares its chunk list with metadata: re-marks valid copies `OK`, marks old versions `STALE`, deletes orphans |
| Scrubber | Periodically asks workers to verify stored chunks; marks mismatches `CORRUPT` for repair |
| Pending cleanup | Removes `PENDING` objects (and their chunks) older than a timeout |

## Failure handling

| Failure | Behaviour |
|---|---|
| Worker down | Reads use the other replica; after timeout the worker is `DEAD` and repair restores 2 copies elsewhere |
| Worker returns | Reconciliation restores its valid copies, removes stale/orphan chunks, trims extras |
| Corrupt chunk | Detected on read or by scrubber; read served from the other replica; corrupt copy repaired |
| Fewer than 2 workers alive | Uploads fail with `503`; existing chunks reported under-replicated until workers return |
| Coordinator down | Whole system unavailable (single point of failure, accepted by the spec) |
| Request Service down | API unavailable; no data at risk. Stateless, so it can be restarted or run as multiple instances |
