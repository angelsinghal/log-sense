# LogSense

AI-powered backend observability and incident summarizer in Go.

## Current status

All endpoints are implemented and tested. AI summarization is active with an **OpenAI → Gemini fallback chain**. The project is ready for Railway deployment.

| Endpoint | Method | Status |
|---|---|---|
| `/health` | GET | Done |
| `/api/v1/ingest` | POST | Done |
| `/api/v1/incidents` | GET | Done |
| `/api/v1/incidents/:id` | GET | Done |
| `/api/v1/metrics` | GET | Done |
| `/api/v1/incidents/:id/resolve` | POST | Done |

## AI stack

| Priority | Provider | Model | Role |
|---|---|---|---|
| Primary | OpenAI | GPT-4o-mini | First attempt for every incident summary |
| Fallback | Google Gemini | Gemini 2.5 Flash Lite | Automatic retry when OpenAI fails or is unavailable |

The worker calls `FallbackSummarizer` after creating an incident. OpenAI is tried first; on any error, Gemini is called automatically. The resulting summary is stored in `incidents.ai_summary`.

## Architecture

```mermaid
flowchart LR
    Client -->|POST /ingest| API[Gin API]
    API -->|RPUSH| Redis[(Redis Queue)]
    Worker[Background Worker] -->|DrainEvents| Redis
    Worker -->|BulkInsertLogEvents| PG[(PostgreSQL)]
    Worker -->|InsertLogMetric| PG
    Worker -->|detect anomaly| PG
    Worker -->|InsertIncident| PG
    Worker --> Summarizer[FallbackSummarizer]
    Summarizer -->|primary| OpenAI[OpenAI GPT-4o-mini]
    Summarizer -->|fallback| Gemini[Gemini 2.5 Flash Lite]
    Summarizer -->|UpdateIncidentSummary| PG
    Client -->|GET /incidents /metrics| API
    API --> PG
```

## Project structure

```
logsense/
├── cmd/server/main.go              # Entry point — wires PG, Redis, AI, worker, HTTP
├── internal/
│   ├── api/
│   │   ├── handler.go              # HTTP handlers (ingest, incidents, metrics, health)
│   │   └── router.go               # Gin router setup (/api/v1/*)
│   ├── worker/
│   │   └── worker.go               # Ticker loop: drain → persist → aggregate → anomaly → summarize
│   ├── db/
│   │   ├── postgres.go             # PG connection pool
│   │   ├── redis.go                # Redis queue client
│   │   └── queries.go              # All PostgreSQL query functions
│   ├── ai/
│   │   ├── summarizer.go           # Summarizer interface
│   │   ├── openai.go               # OpenAI GPT-4o-mini client (primary provider)
│   │   ├── gemini.go               # Gemini 2.5 Flash Lite client (fallback provider)
│   │   └── fallback.go             # FallbackSummarizer — primary→fallback chain wrapper
│   └── models/
│       └── models.go               # Shared Go structs (LogEvent, Incident, LogMetric, etc.)
├── migrations/001_init.sql         # DB schema
├── docker-compose.yml
├── Dockerfile
└── .env.example
```

## Key design decisions

### Summarizer interface

All AI providers implement a single interface:

```go
type Summarizer interface {
    SummarizeIncident(ctx context.Context, rawContext string) (string, error)
}
```

The worker depends on `Summarizer`, not a concrete provider. That keeps anomaly detection and HTTP handlers free of provider-specific logic.

### Compile-time interface checks

Each provider asserts it satisfies the interface at compile time:

```go
var _ Summarizer = (*OpenAIClient)(nil)
var _ Summarizer = (*GeminiClient)(nil)
var _ Summarizer = (*FallbackSummarizer)(nil)
```

If a provider's method signature drifts, the build fails immediately instead of surfacing as a runtime error in production.

### Why FallbackSummarizer wraps providers (not if/else in the worker)

`FallbackSummarizer` owns the retry chain: try OpenAI, on failure try Gemini. The worker only calls `Summarizer.SummarizeIncident` — it does not know which provider succeeded.

Benefits:

- **Single responsibility** — worker handles metrics and incidents; AI package handles provider selection
- **Easy to extend** — add a third provider by updating `internal/ai`, not the worker
- **Testable** — inject a mock `Summarizer` in worker tests without stubbing HTTP calls
- **No sprawl** — avoids growing if/else blocks in `worker.go` as providers are added

## Day plan

| Day | Focus | Status |
|---|---|---|
| Day 1 | Project structure, DB schema, Docker Compose, `/health` | Done |
| Day 2 | `POST /ingest`, worker pipeline, DB queries, anomaly detection | Done |
| Day 3 | `GET /incidents`, `GET /incidents/:id`, `GET /metrics`, `POST /incidents/:id/resolve` | Done |
| Day 4 | AI summarization — OpenAI primary, Gemini fallback, `Summarizer` interface | **Done** |
| Day 5 | Railway deployment | Pending |

## Environment variables

Copy `.env.example` to `.env` and fill in values:

```bash
PORT=8080
DATABASE_URL=postgres://logsense:logsense@localhost:5432/logsense?sslmode=disable
REDIS_URL=redis://localhost:6379/0
OPENAI_API_KEY=          # Primary AI provider (GPT-4o-mini)
GEMINI_API_KEY=          # Fallback AI provider (Gemini 2.5 Flash Lite)
```

At least one of `OPENAI_API_KEY` or `GEMINI_API_KEY` must be set for AI summarization to run.

## Quick start

```bash
docker compose up -d
go run ./cmd/server
```

```bash
curl http://localhost:8080/health
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -d '{"service_name":"payment-service","level":"error","message":"timeout","latency_ms":1200,"status_code":500}'
curl http://localhost:8080/api/v1/incidents
curl http://localhost:8080/api/v1/metrics
```
