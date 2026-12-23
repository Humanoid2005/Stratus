# nginx

The single public entry point of the Docker Compose stack.

- **Serves the UI:** [Dockerfile](Dockerfile) builds `client/` with Node (multi-stage) and nginx serves the
  resulting `dist/`. Hashed files under `/assets/` are cached for a year; `index.html` is never cached.
- **Proxies the API:** `/api/` goes to `request-service:8080` by its Docker network name. The name is
  re-resolved through Docker's DNS, so a restarted Request Service is found again.
- **Streams:** `client_max_body_size 0` and buffering off, so uploads, downloads, folder zips and video
  previews of any size pass straight through. `X-Forwarded-For` is set, so the Request Service's per-IP
  rate limit sees real client addresses.
- **Health:** `GET /nginx-health` (used by the image's `HEALTHCHECK`).

The Coordinator, workers and PostgreSQL are not exposed; only the Request Service is reachable, and only
through `/api/`.

The build context is the repository root (set in `docker-compose.yml`); `Dockerfile.dockerignore` limits
it to `client/` (without `node_modules`/`dist`) and `nginx/nginx.conf`.
