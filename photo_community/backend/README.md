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
KAFKA_BROKERS=localhost:9092
```

## Start Mode 1: Local Development

Use Docker only for middleware, then run API and worker with Go:

```powershell
cd F:\project\demo_project\photo_community\backend
docker compose up -d mysql redis kafka zookeeper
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
- MySQL: `3307 -> 3306`
- Redis: `6379`
- Kafka host: `9092`
- Kafka internal broker: `kafka:29092`
- Zookeeper: `2181`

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
