# Local setup

Scripts that build and run the whole system on your machine:
- PostgreSQL in Docker
- the coordinator
- 4 workers
- the request service
- the UI

Run them from the project root.

## Requirements

Docker, Go 1.27+, Java 21, Node 20+, `curl`.

## Commands

| Command | What it does |
|---|---|
| `./local-setup/start_all.sh` | Starts PostgreSQL, builds the Go binaries (and the request service jar / UI dependencies if they changed), then starts every service, waiting for each to answer before starting the next. Running it again only starts what is not already running |
| `./local-setup/close_all.sh` | Stops every service and the database container. Data is kept |
| `./local-setup/close_all.sh --keep-db` | Stops the services but leaves PostgreSQL running |
| `./local-setup/close_all.sh --purge` | Also deletes the database, worker data and logs, for a fresh start |
| `./local-setup/status.sh` | Shows what is running and where |
| `./local-setup/worker.sh stop 2` | Stops worker2, for the failure demo (the local `docker stop worker2`) |
| `./local-setup/worker.sh start 2` | Starts worker2 again |

```bash
./local-setup/start_all.sh
```

Then open **http://localhost:5173** and log in as the admin (`ADMIN_USERNAME` / `ADMIN_PASSWORD` from `.env`), or create an
account. To call the API with curl, create an API key on the **API keys** page first.

## Ports and defaults

| Service | Address |
|---|---|
| UI | http://localhost:5173 |
| Request service (API) | http://localhost:8080/api/v1 |
| Coordinator | http://localhost:8081 |
| Workers 1-4 | http://localhost:9001 … 9004 |
| PostgreSQL | localhost:5432 (container `cloudstore-db`, volume `cloudstore-db-data`) |

Shared settings come from the root `.env` (the same file Docker Compose uses; template `.env.example`):
`INTERNAL_TOKEN`, `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB`, `ADMIN_USERNAME` / `ADMIN_PASSWORD`,
`WORKER_COUNT` (also used by `compose_up.sh`) and the timing settings. On every start the local database's password is updated to match `.env`.

Any of them, plus these local-only ones, can be overridden with an environment variable:
- `DB_PORT`, `COORDINATOR_PORT`, `REQUEST_PORT`, `CLIENT_PORT`
- `WORKER_BASE_PORT`

For example, if port 5432 is already taken:

```bash
DB_PORT=55432 ./local-setup/start_all.sh
```

The admin user is only created the first time, when the database is empty. If you change
`ADMIN_USERNAME` or `ADMIN_PASSWORD` later, run `close_all.sh --purge` first.

## Where things go

Everything is in `local-setup/.run/`:

| Path | Contents |
|---|---|
| `.run/logs/<service>.log` | Output of each service. Look here if a service fails to start |
| `.run/data/workerN/chunks` | Each worker's chunk files. Corrupt one by hand to demo integrity checks |
| `.run/pids/` | Process IDs used by `close_all.sh` and `worker.sh` |
| `.run/bin/` | Compiled coordinator and worker binaries |

## Notes

- Each service runs in its own process group, so stopping it also stops its children (npm → Vite).
- Send API calls from `curl` to the request service on **:8080**, not through the UI on :5173. The Vite dev
  proxy cannot handle the `Expect: 100-continue` header that curl adds to large uploads. Browsers never send
  that header, so the UI is unaffected.
- Demo: corrupting a stored chunk.

  ```bash
  printf 'garbage' | dd of=local-setup/.run/data/worker1/chunks/<chunk_id> bs=1 seek=100 conv=notrunc
  ```

  Then download the object, or wait for the scrubber, and watch the Cluster page.
