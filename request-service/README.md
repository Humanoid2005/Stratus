# Request Service

The public API (`/api/v1`) that clients call. It handles:
- API-key authentication
- bucket permission checks
- input validation and rate limiting
- streaming uploads and downloads between the client and the Coordinator
- consistent JSON errors

It stores nothing itself and never sees chunks or workers. Built with Spring Boot 4 WebFlux.

See [ARCHITECTURE.md](../documentation/ARCHITECTURE.md) and
[IMPLEMENTATION_PLAN.md](../documentation/IMPLEMENTATION_PLAN.md) (the AUTH sequence and FR-U*).

## Folder structure

```
src/main/java/com/humanoid/cloudstore/
  CloudstoreApplication.java
  config/       RequestServiceProperties (settings), CoordinatorClientConfig (WebClient)
  filter/       BearerAuthFilter: session cookie or Bearer API key → AuthUser on every protected request
  controller/   AuthController, BucketController, ObjectController, SharingController, AdminController
  service/      AccessService (permissions), RateLimitService, MetadataCodec
  client/       CoordinatorClient (JSON calls), CoordinatorObjectClient (streaming upload/download)
  model/        AuthUser, Permission, AccessResult, dto/ request bodies
  exception/    ApiException, CoordinatorException, GlobalErrorHandler
  util/         CoordinatorUri (safe URL building), RequestRules (validation)
```

Layers: **controller** → **service** → **client**. There is no repository layer: the
Coordinator owns all data, so the `client` package plays that role.

## How the requirements are implemented

| Requirement | Implementation |
|---|---|
| FR-U08 credentials on every request | `BearerAuthFilter` runs on all `/api/v1/**` routes except `POST /auth/signup`, `POST /auth/login` and signed preview content. Credentials are the `HttpOnly` session cookie (web UI) or `Authorization: Bearer <API key>` (scripts). Cookie requests that change data also need `X-Requested-With: cloudstore` (CSRF), else `403`. It is checked with `POST /coord/auth/verify`, and the resulting `AuthUser` is stored as a request attribute. Missing, expired or invalid credentials get `401` |
| FR-U01, FR-U01a accounts | Sign-up requires username, password, email and mobile number (validated, `400` otherwise). Passwords: at least 8 characters, at most 72 bytes (bcrypt), not the username or email. Login takes a username or email and sets the session cookie (`HttpOnly; SameSite=Strict; Path=/api`, `Secure` over HTTPS or with `SECURE_COOKIES=true`); the token is never in the response body. Logout ends the session and clears the cookie |
| FR-U03 API keys | Only created when a signed-in user asks, with their password re-checked. Never created automatically |
| FR-U06 revocation is immediate | Keys are never cached; each request is verified |
| FR-U15, FR-A02 permissions | `AccessService` asks `GET /coord/access` for the target bucket and the caller's permission, then enforces `READ < WRITE < OWNER`. Admins bypass the check. A missing bucket or object returns the Coordinator's `404` |
| FR-U16, FR-U17, FR-S07 upload | Multipart `file` (required), `metadata` (JSON, optional) and `bucket` (optional; default is the personal bucket). The file is streamed to the Coordinator as raw bytes, and metadata travels as base64url JSON in `X-Object-Metadata` |
| FR-U21, FR-U22 download | `WebClient.toEntityFlux` streams bytes back. `Range` is forwarded, and the content headers plus `ETag` / `Content-Range` are passed through |
| FR-U26 listing | `bucket`, `prefix`, `cursor` and `limit` (1-1000) are forwarded. Without a bucket, users see only buckets they can read |
| FR-U09, FR-U29 validation | `RequestRules`: username/password, bucket names, limits, and flat string metadata → `400` |
| FR-S03 rate limiting | `RateLimitService`: Bucket4j token buckets per client IP and per username, kept in an expiring Caffeine cache. The default is 10 per minute → `429` |
| FR-U30 errors | `GlobalErrorHandler`: its own errors become `{"error","message"}`, Coordinator errors are relayed unchanged, an unreachable Coordinator gives `503`, and anything else gives `500` |
| FR-S04 shared secret | Every Coordinator call carries `X-Internal-Token` |

## API (`/api/v1`)

| Method | Path | Auth | Purpose |
|---|---|---|---|
| POST | `/auth/signup` | none (rate-limited) | Create an account `{username, email, phone, password}` |
| POST | `/auth/login` | none (rate-limited) | `{login, password}` (login = username or email) → `{token, expires_at, user}` |
| POST | `/auth/logout` | session | End the current session |
| POST | `/auth/keys` | signed in (rate-limited) | Create an API key with `{password}`; shown once |
| GET | `/auth/me` | key | Who am I (used by the UI) |
| GET / DELETE | `/auth/keys`, `/auth/keys/{keyId}` | signed in | List / revoke own keys |
| PUT / GET / DELETE | `/buckets/{name}` | key; DELETE needs OWNER | Create / details / delete |
| GET | `/buckets` | key | Buckets I can access |
| PATCH | `/buckets/{name}` | admin | `{quota_bytes}` (`null` = unlimited) |
| GET / POST | `/buckets/{name}/permissions` | OWNER | List people with access / share `{user, permission}` (user = username or email) |
| PUT / DELETE | `/buckets/{name}/permissions/{userId}` | OWNER | Grant `{permission}` by user ID / revoke |
| GET / POST | `/objects/{id}/permissions` | uploader or bucket OWNER | List who a file is shared with / share it `{user, permission}` (READ or WRITE) |
| DELETE | `/objects/{id}/permissions/{userId}` | uploader or bucket OWNER | Stop sharing the file with that user |
| POST | `/objects` | WRITE | Upload (multipart: `file`, optional `bucket`, `metadata`, `replace=true` to overwrite a file with the same name) → `201` |
| GET | `/objects` | signed in | List (`bucket`, `prefix`, `cursor`, `limit`; `shared=true` for files shared with me) |
| GET | `/objects/{id}` | READ | Download (supports `Range`) |
| DELETE | `/objects/{id}` | WRITE | Delete → `204` |
| GET | `/objects/{id}/preview-link` | READ | `{url, expires_at}`: a signed link valid 10 minutes |
| GET | `/objects/{id}/content?expires=&signature=` | the signature | Shows the file inline (supports `Range`); no Authorization header |
| GET | `/access?bucket=&path=&object_id=` | signed in | My permission there: `{bucket, permission}` |
| POST | `/objects/{id}/move` | WRITE (+ WRITE at the target if the bucket changes) | Rename / move `{bucket?, name?}` |
| POST | `/folders/move` | WRITE at source and target | Rename / move a folder `{bucket, path, target_bucket?, target_path}` |
| DELETE | `/folders?bucket=&path=` | WRITE | Delete the folder and everything in it |
| GET | `/folders/download?bucket=&path=` | READ | Download the folder as a zip |
| GET | `/folders/shared` | signed in | Folders shared with me |
| GET / POST | `/folders/permissions?bucket=&path=` | bucket OWNER | List who a folder is shared with / share it `{user, permission}` (READ or WRITE) |
| DELETE | `/folders/permissions/{userId}?bucket=&path=` | bucket OWNER | Stop sharing the folder |

WRITE and READ above count bucket permissions, folder shares covering the path, and file shares.
| GET / PATCH | `/objects/{id}/metadata` | READ / WRITE | Get / update custom metadata |
| GET / DELETE | `/users`, `/users/{id}`, `/users/{id}/keys/{keyId}` | admin | Manage users and keys |
| GET | `/admin/status`, `/admin/buckets`, `/admin/chunk-map` | admin | Cluster health, bucket usage and quotas, chunk map (no file names or contents) |

Admins have no special access to user data: every data route above checks their permissions like anyone else's (FR-A02).

Example:

```bash
# Create a key on the API keys page in the UI first, then:
curl -H "Authorization: Bearer $KEY" -F file=@photo.jpg -F 'metadata={"album":"trip"}' http://localhost:8080/api/v1/objects
```

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `SERVER_PORT` | `8080` | HTTP port |
| `COORDINATOR_URL` | `http://localhost:8081` | Coordinator base URL |
| `INTERNAL_TOKEN` | `change-me` | Shared secret |
| `AUTH_RATE_LIMIT_PER_MINUTE` | `10` | Sign-up / login / key creation requests per IP and per username |

## Run

```bash
mvn spring-boot:run
```

```bash
docker build -t mdcs-request-service .
```

The image is multi-stage: a Maven stage resolves dependencies in a cached layer and builds the jar,
and the runtime is `eclipse-temurin:21-jre-alpine` with a non-root user.
