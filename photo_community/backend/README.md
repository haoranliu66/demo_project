# Photo Community Backend

Go + Gin backend for a photography creator community. The project currently includes user authentication, content publishing, ABAC permission checks, Kafka-based economy settlement, tracking events, Redis rate limiting, and Redis cache-aside reads.

## Tech Stack

- Go
- Gin
- MySQL with `database/sql`
- Redis
- Kafka and Zookeeper
- JWT
- bcrypt
- `segmentio/kafka-go`

No GORM is used.

## Directory Structure

```text
cmd/
  api/        HTTP API entry
  worker/     Kafka consumer worker entry
internal/
  cache/      Redis client, cache keys, cache store
  config/     .env configuration loader
  domain/     Business entities and rules
  handler/    HTTP handlers
  kafka/      Kafka producers and consumers
  middleware/ Gin middleware
  repository/ database access and cache wrappers
  response/   unified JSON response
  server/     router wiring
  service/    business services
migrations/   versioned SQL migrations
docs/         OpenAPI, smoke tests, integration docs
scripts/      local helper scripts
```

## Local Configuration

Copy or edit `.env`.

Current local values:

```text
HTTP_ADDR=:8080
MYSQL_HOST=localhost
MYSQL_PORT=3307
REDIS_ADDR=localhost:6379
KAFKA_BROKERS=127.0.0.1:8924
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

## Start Mode 1: Local Development

Use Docker only for middleware, then run API and worker with Go:

```powershell
cd F:\project\demo_project\photo_community\backend
docker compose up -d mysql redis kafka zookeeper
docker compose stop api worker
go run .\cmd\api
```

Open another PowerShell window:

```powershell
cd F:\project\demo_project\photo_community\backend
go run .\cmd\worker
```

Run smoke test:

```powershell
.\scripts\smoke-api.ps1 -BaseUrl http://localhost:8080
```

Do not start the root `photo_community/docker-compose.yml` Kafka/Zookeeper at the same time as `backend/docker-compose.yml`. Use only the backend compose stack for local middleware during this mode.

Kafka diagnostics:

```powershell
.\scripts\check-kafka.ps1
```

More details:

```text
docs/kafka-local-debug.md
```

Frontend in this mode should use Vite dev proxy:

```text
frontend/.env.development
VITE_API_BASE_URL=/api/v1
```

Vite serves `http://127.0.0.1:5173` and proxies `/api` to `http://localhost:8080`.
The browser sees same-origin `/api/v1/...` requests during local development.

## Start Mode 2: Full Docker

Run the complete backend stack in Docker:

```powershell
cd F:\project\demo_project\photo_community\backend
docker compose up -d --build
```

Health check:

```powershell
Invoke-RestMethod http://localhost:8081/healthz
```

Run smoke test:

```powershell
.\scripts\smoke-api.ps1 -BaseUrl http://localhost:8081
```

View logs:

```powershell
docker compose logs -f api
docker compose logs -f worker
```

Or use helper scripts:

```powershell
.\scripts\docker-up.ps1
.\scripts\logs.ps1
.\scripts\docker-down.ps1
```

Common ports:

- API local Go run: `.env HTTP_ADDR`, currently `8080`
- API full Docker: host `8081 -> container 8080`
- Frontend Vite dev server: `5173`
- MySQL: `3307 -> 3306`
- Redis: `6379`
- Kafka host: `8924`
- Kafka internal broker: `kafka:29092`
- Zookeeper: `2181`

## CORS

The backend includes a CORS middleware for browser-based frontend development.

Allowed origins are controlled by:

```text
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

If `CORS_ALLOWED_ORIGINS` is empty, dev defaults allow:

- `http://localhost:5173`
- `http://127.0.0.1:5173`

Allowed methods:

- `GET`
- `POST`
- `PUT`
- `DELETE`
- `OPTIONS`

Allowed request headers:

- `Authorization`
- `Content-Type`
- `X-Trace-ID`
- `X-User-Geo`
- `X-Geo-Code`
- `X-Device-ID`

Exposed response headers:

- `X-Trace-ID`

`OPTIONS` preflight requests return HTTP `204` before JWT, ABAC, rate limit, or business handlers.

## Migration

The API and worker run migrations automatically on startup:

```powershell
go run .\cmd\api
go run .\cmd\worker
```

There is also a migrate command entry under `cmd/migrate` if manual migration is needed.

## Docker Image

```powershell
cd F:\project\demo_project\photo_community\backend
docker build .
```

The multi-stage Dockerfile builds two binaries:

- `/app/api`
- `/app/worker`

Default `CMD` runs `/app/api`; docker-compose overrides `command` for API and worker separately.

`.env` is excluded by `.dockerignore` and is not copied into the image.

The worker consumes:

- `economy_events`
- `tracking_events`

## API Docs

OpenAPI document:

```text
docs/openapi.yaml
```

You can open it with:

- VSCode OpenAPI extension
- Apifox
- Postman
- Swagger Editor

Postman/Apifox collection:

```text
docs/api-collection.json
```

Error code reference:

```text
docs/error-codes.md
```

Frontend integration guide:

```text
docs/frontend-integration.md
```

## Smoke Test Script

The script default base URL is `http://localhost:8081` as a frontend-friendly default. The current `.env` uses `:8080`, so pass `-BaseUrl` locally:

```powershell
cd F:\project\demo_project\photo_community\backend
.\scripts\smoke-api.ps1 -BaseUrl http://localhost:8080
```

The script tests:

- `/healthz`
- register
- login
- users/me
- create post
- publish post
- public posts
- post detail
- tracking/events

It does not clean database data.

## Response Contract

All responses use:

```json
{
  "code": 0,
  "msg": "success",
  "data": {},
  "trace_id": "req_xxx"
}
```

Health and tracking endpoints return `20000`; older business success responses may still return `0`. Frontend should treat HTTP 2xx plus `code` `0` or `20000` as success.

All int64 IDs and points fields are serialized as strings.

Points are stored in cents:

- `"10000"` means `100.00`
- `"5000"` means `50.00`
- `"200"` means `2.00`
