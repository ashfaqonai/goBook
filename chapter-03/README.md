# Chapter 3 — Workable Go code

Code extracted and completed from `2728_03_reviewed_KB.docx` so every major snippet compiles and runs.

## Layout

| Path | Chapter topic |
|------|----------------|
| `examples/` | Concurrency (`FetchAll`, worker pool, context), domain DI (`UserStore`, `Notifier`), table tests, `httptest`, benchmarks |
| `small-app/` | Layered HTTP demo (`handlers` → `services` → `models`) |
| `medium-service/` | Product API + SQL repository pattern (in-memory by default) |
| `large-service/` | Background email worker, cleanup cron, queue `ConnectQueue` |
| `myapp/` | Composition-root wiring (`config` → repo → service → handler → server) |

## Run

From this `chapter-03/` directory:

```powershell
# Unit tests + benchmarks (examples)
cd examples
go test ./...
go test ./domain -bench=.

# Small layered API (http://localhost:8080/users)
cd ..\small-app
go run ./cmd/api

# Medium product API (http://localhost:8081/products)
cd ..\medium-service
go run ./cmd/api

# Composition-root app (http://localhost:8083/api/v1/users/1)
cd ..\myapp
go run ./cmd/api

# Background worker (Ctrl+C to stop)
cd ..\large-service
go run ./cmd/worker
```

## Notes

- Snippets in the Word file were often split by track-changes; glue types and package wiring were added so examples are runnable.
- Postgres (`lib/pq`) and RabbitMQ (`amqp`) are shown as patterns; defaults use in-memory/stub equivalents so nothing external is required.
- `ProductRepository.GetAll` keeps the chapter’s `QueryContext` / `Scan` SQL exactly for when you point `database.Connect` at a real DB.
