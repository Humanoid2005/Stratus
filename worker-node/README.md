# Worker Node

A storage node. It keeps chunk files on its local persistent disk and knows nothing about
objects, buckets or users — only chunk IDs. Written in Go (standard library only).

See [ARCHITECTURE.md](../documentation/ARCHITECTURE.md) for where it fits and
[IMPLEMENTATION_PLAN.md](../documentation/IMPLEMENTATION_PLAN.md) for the full task sequences.

## Folder structure

```
cmd/worker/main.go                       wiring + HTTP server + graceful shutdown
internal/
  config/config.go                       settings from environment variables
  controller/chunk_controller.go         HTTP routes of the internal chunk API
  controller/respond.go                  JSON helpers, shared-secret middleware
  service/chunk_service.go               store / read / delete / verify / inventory rules
  service/registration_service.go        register + heartbeat loop
  repository/chunk_file_repository.go    files on disk: atomic writes, sidecars, disk space
  model/model.go                         data types and JSON payloads
  apperror/apperror.go                   errors that carry an HTTP status
```

Layers: **controller** (HTTP) → **service** (rules) → **repository** (disk).

## How the requirements are implemented

| Requirement | Implementation |
|---|---|
| FR-S32 store/return/delete/list chunks | `ChunkController` routes → `ChunkService` → `ChunkFileRepository` |
| FR-S33 atomic writes | `atomicWrite`: write `<id>.tmp`, `fsync`, rename, then `fsync` the directory. Leftover `.tmp` files are removed at startup |
| FR-S34 versions | Each chunk has a sidecar `<id>.meta` = `version:stored_checksum`. A `PUT` with an older version returns `409`. Equal versions overwrite, which is how a corrupt copy is repaired |
| FR-S35 persistence | Chunks live in `WORKER_DATA_DIR` (a Docker volume) |
| FR-S23 register | On start, and whenever the Coordinator answers 404/409, the worker posts its ID, address, capacity, used bytes and full chunk inventory |
| FR-S24 heartbeat | Every `HEARTBEAT_INTERVAL_MS` (3 s) it posts used and capacity bytes |
| FR-S31 out of space | Writes beyond the capacity limit or the disk's free space (minus a 16 MB margin) return `507` |
| FR-S39 scrubbing support | `POST /internal/chunks/{id}/verify?expected=` re-hashes the file and reports `exists` / `valid` |
| FR-S04 shared secret | Every `/internal/*` request must carry `X-Internal-Token` |
| Integrity on write | A `PUT` body must match its `X-Stored-Checksum` header, or it is rejected with `400` |

## API (internal, called by the Coordinator)

| Method | Path | Purpose |
|---|---|---|
| PUT | `/internal/chunks/{id}` | Store bytes. Headers: `X-Chunk-Version`, `X-Stored-Checksum` |
| GET | `/internal/chunks/{id}` | Return bytes, with an `X-Chunk-Version` header |
| DELETE | `/internal/chunks/{id}` | Delete (idempotent) |
| POST | `/internal/chunks/{id}/verify?expected=<sha256>` | Re-hash the file on disk |
| GET | `/internal/workers/{workerId}/chunks` | Inventory: `[{chunk_id, version, size}]` |
| GET | `/health` | Liveness |

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `WORKER_ID` | `worker1` | Unique worker name |
| `PORT` | `9000` | HTTP port |
| `WORKER_ADDRESS` | `http://localhost:$PORT` | URL the Coordinator uses to reach this worker |
| `WORKER_DATA_DIR` | `./data` (`/data` in Docker) | Where chunks are stored |
| `COORDINATOR_URL` | `http://localhost:8081` | Coordinator base URL |
| `INTERNAL_TOKEN` | `change-me` | Shared secret |
| `HEARTBEAT_INTERVAL_MS` | `3000` | Heartbeat period |
| `WORKER_CAPACITY_BYTES` | `0` (= disk size) | Optional storage limit to advertise |

## Run

```bash
go run ./cmd/worker
```

```bash
docker build -t mdcs-worker .
```

```bash
docker run --name worker1 -e WORKER_ID=worker1 -e WORKER_ADDRESS=http://worker1:9000 -e COORDINATOR_URL=http://coordinator:8081 -e INTERNAL_TOKEN=change-me -v worker1-data:/data mdcs-worker
```

The image is multi-stage: Go compiles a static binary, and the runtime is Alpine with a non-root
user and `/data` declared as a volume.
