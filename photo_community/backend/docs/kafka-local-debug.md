# Kafka Local Debug

Use this guide for local development mode: Docker middleware plus local `go run` API and worker.

## Recommended Startup

Start middleware from `backend/docker-compose.yml`:

```powershell
cd F:/project/demo_project/photo_community/backend
docker compose up -d mysql redis zookeeper kafka
docker compose stop api worker
```

Do not start the root `photo_community/docker-compose.yml` Kafka/Zookeeper at the same time. Running two compose stacks with Kafka/Zookeeper can create port and advertised-listener confusion.

Check Kafka and ensure topics:

```powershell
.\scripts\check-kafka.ps1
```

Start local API:

```powershell
go run ./cmd/api
```

Expected API log:

```text
API listening on :8080 kafka_brokers=127.0.0.1:8924
```

Start local Worker:

```powershell
go run ./cmd/worker
```

Expected Worker logs:

```text
economy worker started kafka_brokers=127.0.0.1:8924 topic=economy_events group_id=photo-economy-consumer
tracking worker started kafka_brokers=127.0.0.1:8924 topic=tracking_events group_id=photo-tracking-consumer
```

## Kafka Addresses

Local `go run` API and Worker:

```text
KAFKA_BROKERS=127.0.0.1:8924
```

Docker internal API and Worker:

```text
KAFKA_BROKERS=kafka:29092
```

Kafka compose listeners:

```text
KAFKA_LISTENERS=PLAINTEXT://0.0.0.0:29092,PLAINTEXT_HOST://0.0.0.0:9092
KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://kafka:29092,PLAINTEXT_HOST://127.0.0.1:8924
```

## Topic Initialization

The diagnostic script creates topics if missing:

```powershell
.\scripts\check-kafka.ps1
```

Or run only topic creation:

```powershell
.\scripts\create-kafka-topics.ps1
```

Topics:

- `economy_events`
- `tracking_events`

Both use:

- partitions: `1`
- replication-factor: `1`

## Trigger Publish And Tracking

Publish a post:

```text
POST /api/v1/posts/:id/publish
```

Send tracking:

```text
POST /api/v1/tracking/events
```

## Logs

Kafka/Zookeeper logs:

```powershell
docker compose logs -f kafka zookeeper
```

Local Worker logs are in the PowerShell window running:

```powershell
go run ./cmd/worker
```

## Common Problems

- Both root compose and backend compose start Kafka/Zookeeper.
- `KAFKA_BROKERS` is still `localhost:9092`.
- `KAFKA_ADVERTISED_LISTENERS` still advertises `localhost:9092`.
- Docker API/Worker incorrectly use `127.0.0.1:8924` instead of `kafka:29092`.
- Topics do not exist or leader is not available yet.
- Kafka has just started and is not ready. Worker consumers should log fetch failures and retry instead of exiting.
