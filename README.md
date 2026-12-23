# Stratus: Mini Distributed Cloud Object Store

A small object store, built from scratch, that works like a cloud drive. Files are split into 1 MB chunks,
and each chunk is stored on two different storage nodes. When a node dies or a chunk gets corrupted, the
system repairs itself while users keep working.

![Bucket browser with folder sharing](documentation/screenshots/bucket.png)

## Features

**Storage engine**
- 1 MB chunks, each kept on 2 different workers; new copies go to the least-loaded workers
- zstd compression, kept only when it saves at least 10%; already-compressed types are skipped
- SHA-256 checksums; a background scrubber finds corrupt copies and repairs them from the healthy copy
- Failure detection by heartbeat: a worker silent for 10 s is marked DEAD and its chunks are re-copied
- Adding and removing workers, with safe one-at-a-time draining when scaling down

**Files and sharing**
- Drive-style UI: buckets, folders (including empty ones), search, drag-and-drop file and folder upload
- Rename and move files and folders (across buckets too), download a folder as a zip
- Upload an existing name and choose Replace, Keep both or Skip; a replaced file keeps its shares and tags
- Previews for images, video (with seeking), audio, PDFs and text
- Share buckets, folders or single files with READ / WRITE (and OWNER for buckets), by username or email
- Custom metadata (tags), quotas, byte-range downloads, cursor pagination

**Security and privacy**
- Login sessions in an `HttpOnly`, `SameSite=Strict` cookie with CSRF protection; API keys for scripts
- bcrypt passwords; tokens and keys stored only as SHA-256 hashes; rate-limited login and sign-up
- Admins manage the system but **cannot see user data**; buttons only appear when you have the permission

## Roles

| Role | Can do |
|---|---|
| **User** | Sign up, upload, browse, preview, share, rename and move, create API keys |
| **Admin** | Watch cluster health and the chunk map, manage users and keys, set bucket quotas; no access to files unless shared |
| **System** | Heartbeats, failure detection, re-replication, scrubbing, orphan and stale-copy cleanup |

## Screenshots

| | |
|---|---|
| ![Home](documentation/screenshots/home.png) **Home:** storage by file type, buckets, recent uploads | ![Preview](documentation/screenshots/preview.png) **Preview:** images, video, audio, PDF and text in the browser |
| ![Shared with me](documentation/screenshots/shared.png) **Shared with me:** folders and files, and who shared them | ![Cluster](documentation/screenshots/cluster.png) **Cluster (admin):** replication health, workers, live chunk map |

## Architecture

```mermaid
flowchart LR
  B[Browser] -->|:8080| N[nginx<br/>UI + /api proxy]
  N --> R[Request Service<br/>auth, permissions, streaming]
  R --> C[Coordinator<br/>metadata, chunking, repair]
  C --> P[(PostgreSQL)]
  C <-->|chunks, heartbeats| W1[worker1]
  C <--> W2[worker2]
  C <--> W3[worker3]
  C <--> W4[worker…N]
```

Only nginx is reachable from outside. Every service talks to the others over the Docker network by name.
More detail in [ARCHITECTURE.md](documentation/ARCHITECTURE.md).

## Tech stack

| Part | Technology |
|---|---|
| Client | React 19, TypeScript, Vite, Tailwind CSS 4, lucide icons |
| Request Service | Java 21, Spring Boot 4 (WebFlux), Bucket4j rate limiting |
| Coordinator | Go, PostgreSQL 17 (pgx), zstd, bcrypt |
| Worker node | Go, chunk files on disk with atomic writes |
| Deployment | Docker Compose, nginx, multi-stage Dockerfiles |

## Run it

You need Docker with the Compose plugin.

```bash
./compose_up.sh
```

This creates `.env` with random secrets on the first run, generates `worker1`…`worker4` (each with its own
volume), builds everything and starts it. Open **http://localhost:8080**, then log in as `admin` (the
password is `ADMIN_PASSWORD` in `.env`) or create an account.

**Failure demo:**

```bash
docker stop worker2
```

On the admin Cluster page, worker2 turns DEAD within about 10 s and its chunks get new copies on the other
workers. Bring it back with `docker start worker2`.

**More or fewer workers:**

```bash
./compose_up.sh 6
```

This saves `WORKER_COUNT=6` in `.env`. Scaling down drains workers one at a time, so no chunk loses both copies.

**Stop:** `docker compose down` keeps all data; adding `-v` deletes it.

### Development without containers

```bash
./local-setup/start_all.sh
```

This runs PostgreSQL in Docker and everything else natively, with hot reload at http://localhost:5173. It
needs Go, Java 21, Maven and Node. See [local-setup](local-setup/README.md).

All settings, for both ways of running, live in one `.env` at the root; [.env.example](.env.example) lists
them.

## Project layout

| Folder | What it is |
|---|---|
| [client](client/README.md) | React UI |
| [request-service](request-service/README.md) | Public REST API (`/api/v1`) |
| [coordinator](coordinator/README.md) | Metadata, placement, replication, repair |
| [worker-node](worker-node/README.md) | Storage node |
| [nginx](nginx/README.md) | Public entry point for Docker |
| [local-setup](local-setup/README.md) | Scripts to run everything without containers |
| [documentation](documentation) | [Requirements](documentation/FRD.md), [schema](documentation/SCHEMA.md), [architecture](documentation/ARCHITECTURE.md), [implementation plan](documentation/IMPLEMENTATION_PLAN.md) |
