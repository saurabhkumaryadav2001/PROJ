# Go Backend Daily Learning

Sequential daily curriculum from fundamentals to production backend.

- Day 01: Go foundations, packages, main, variables, types, zero values, constants, fmt
- Day 02: Functions, parameters, return values, scope, errors
- Day 03: Control flow, if/else, for/range, switch, break/continue
- Day 04: Arrays, slices, maps
- Day 05: Structs, methods, pointers ([lesson](day-05/README.md), [code](day-05/structs/main.go), [exercises](day-05/exercises/solutions.go))
- Day 06: Interfaces, implicit satisfaction, interface values, type assertions/switches, typed nil, composition, dependency inversion ([lesson](day-06/README.md), [code](day-06/interfaces/main.go), [exercises](day-06/exercises/solutions.go))
- Day 07: Error handling patterns, sentinel errors, custom errors, wrapping, errors.Is/errors.As, domain-to-HTTP mapping ([lesson](day-07/README.md), [code](day-07/errors/main.go), [exercises](day-07/exercises/solutions.go))
- Day 08: Packages, modules, dependency management ([lesson](day-08/README.md), [API main](day-08/shop/cmd/api/main.go), [catalog](day-08/shop/internal/catalog/catalog.go), [HTTP adapter](day-08/shop/internal/httpapi/handler.go), [exercise](day-08/exercises/demo/main.go))
- Day 09: JSON & File I/O ([lesson](day-09/README.md), [runnable example](day-09/jsonio/main.go), [tests](day-09/jsonio/main_test.go), [sample data](day-09/jsonio/data/products.json))
- Day 10: HTTP server and REST APIs ([lesson](day-10/README.md), [runnable REST API](day-10/restapi/main.go), [tests](day-10/restapi/main_test.go))
- Day 11: Middleware, routing, request validation ([lesson](day-11/README.md), [server](day-11/middlewareapi/main.go), [middleware](day-11/middlewareapi/middleware.go), [handlers](day-11/middlewareapi/handlers.go), [tests](day-11/middlewareapi/main_test.go))
- Day 12: PostgreSQL, database/sql, connection pooling and SQL transactions ([lesson](day-12/README.md), [API](day-12/postgresapi/main.go), [database pool](day-12/postgresapi/db.go), [driver registration](day-12/postgresapi/driver_postgres.go), [repository and transaction](day-12/postgresapi/repository.go), [migration](day-12/postgresapi/migrations/001_create_products_and_orders.sql), [tests](day-12/postgresapi/main_test.go))
- Day 13: Context, cancellation, timeouts, request propagation, bounded cancellable workers and graceful shutdown ([lesson](day-13/README.md), [server](day-13/contextapi/main.go), [middleware](day-13/contextapi/context.go), [handlers](day-13/contextapi/handlers.go), [worker pool](day-13/contextapi/work.go), [tests](day-13/contextapi/main_test.go))
- **Day 14: Goroutines, channels, select, WaitGroup, Mutex/RWMutex, fan-out/fan-in, backpressure and bounded worker pools** ([lesson](day-14/README.md), [server](day-14/concurrencyapi/main.go), [worker pool](day-14/concurrencyapi/pool.go), [race-safe metrics](day-14/concurrencyapi/metrics.go), [HTTP handlers](day-14/concurrencyapi/handlers.go), [tests](day-14/concurrencyapi/main_test.go))
- **Day 15: Testing Go backends — table-driven tests, subtests, httptest, fakes, PostgreSQL integration tests, coverage, fuzzing and benchmarks** ([lesson](day-15/README.md), [API](day-15/testingapi/main.go), [service](day-15/testingapi/product.go), [repositories](day-15/testingapi/repository.go), [HTTP handlers](day-15/testingapi/handler.go), [service tests](day-15/testingapi/service_test.go), [HTTP tests](day-15/testingapi/handler_test.go), [PostgreSQL integration test](day-15/testingapi/postgres_integration_test.go))
- **Day 16: Docker, multi-stage builds, typed environment configuration, structured JSON logs, health/readiness probes, container security, Compose, networking and graceful shutdown** ([lesson](day-16/README.md), [Dockerfile](day-16/Dockerfile), [Compose](day-16/compose.yaml), [configuration](day-16/runtimeapi/config.go), [server](day-16/runtimeapi/main.go), [handlers](day-16/runtimeapi/handlers.go), [tests](day-16/runtimeapi/config_test.go))
- **Day 17: Observability — structured JSON logs, Prometheus counters/gauges/histograms, bounded route labels, W3C Trace Context propagation, spans, Prometheus/Grafana and PromQL** ([lesson](day-17/README.md), [API](day-17/observabilityapi/main.go), [metrics](day-17/observabilityapi/metrics.go), [tracing](day-17/observabilityapi/trace.go), [middleware](day-17/observabilityapi/middleware.go), [tests](day-17/observabilityapi/observability_test.go), [Compose](day-17/compose.yaml))
- **Day 18: Authentication & Authorization — PBKDF2 password hashing, HS256 JWT access tokens, opaque refresh-token rotation, Bearer middleware and RBAC** ([lesson](day-18/README.md), [auth core](day-18/authapi/core.go), [HTTP API](day-18/authapi/api.go), [tests](day-18/authapi/auth_test.go), [PostgreSQL schema](day-18/migrations/001_auth_tables.sql))
- **Day 19: PostgreSQL-backed authentication — `database/sql`, pgx, connection pooling, parameterized SQL, unique-email constraints, transactions, `SELECT FOR UPDATE`, refresh-token rotation and replay detection** ([lesson](day-19/README.md), [PostgreSQL repository excerpt](day-19/authapi/postgres_store.go), [migration](day-19/migrations/001_auth_tables.sql); complete modular project and tests are attached with the lesson)
- **Day 20: Database migrations, integration testing and production hardening — immutable versioned SQL, embedded migrations, migration ledger, SHA-256 drift detection, PostgreSQL advisory locks, transactional application, unit/integration tests and expand-and-contract deployment** ([lesson](day-20/README.md), [migration runner](day-20/migrationapi/migrations.go), [database pool](day-20/migrationapi/db.go), [tests](day-20/migrationapi/migrations_test.go), [PostgreSQL integration test](day-20/migrationapi/postgres_integration_test.go), [SQL migrations](day-20/migrationapi/migrations/))
- **Day 21: Redis caching in Go — cache-aside, TTL, cache invalidation, singleflight stampede protection, RESP2, Redis Lua fixed-window rate limiting and cache observability** ([lesson](day-21/README.md), [API](day-21/cacheapi/main.go), [cache service](day-21/cacheapi/cache.go), [Redis RESP client](day-21/cacheapi/redis_resp.go), [repository](day-21/cacheapi/repository.go), [tests](day-21/cacheapi/cache_test.go), [Redis integration test](day-21/cacheapi/redis_integration_test.go), [Compose](day-21/compose.yaml))

- **Day 22: Redis Streams and reliable background jobs — producers, consumer groups, XREADGROUP, PEL, XACK, XAUTOCLAIM recovery, at-least-once delivery, bounded retries, dead-letter streams and idempotent handlers** ([lesson](day-22/README.md), [producer API](day-22/streamapi/main.go), [RESP2 client](day-22/streamapi/redis.go), [stream repository](day-22/streamapi/stream.go), [worker](day-22/streamapi/worker.go), [tests](day-22/streamapi/worker_test.go), [Redis integration test](day-22/streamapi/redis_integration_test.go), [Compose](day-22/compose.yaml))

## Day 17 quick start

The API uses only the Go standard library:

~~~bash
go test ./day-17/observabilityapi
go test -race ./day-17/observabilityapi
go vet ./day-17/observabilityapi
go test -cover ./day-17/observabilityapi
go run ./day-17/observabilityapi
~~~

Run the local Prometheus/Grafana stack (set GRAFANA_ADMIN_PASSWORD first):

~~~bash
docker compose -f day-17/compose.yaml up --build -d
docker compose -f day-17/compose.yaml logs -f
docker compose -f day-17/compose.yaml down
~~~

Complete each day's exercises before moving to the next.

## Day 12 quick start

The PostgreSQL driver is pinned in go.mod and registered through the postgres build tag. Download it, apply the migration, set DATABASE_URL, then run:

~~~bash
go mod download github.com/jackc/pgx/v5
psql "$DATABASE_URL" -f day-12/postgresapi/migrations/001_create_products_and_orders.sql
go run -tags postgres ./day-12/postgresapi
~~~

Handler tests run with a fake repository and do not require a live database:

~~~bash
go test ./day-12/postgresapi
go test -race ./day-12/postgresapi
go vet ./day-12/postgresapi
~~~

## Day 13 quick start

Day 13 uses only the standard library:

~~~bash
go run ./day-13/contextapi
go test ./day-13/contextapi
go test -race ./day-13/contextapi
go vet ./day-13/contextapi
~~~

## Day 14 quick start

Day 14 uses only the standard library. Configure the worker count and bounded queue, then run:

~~~bash
WORKERS=4 QUEUE_SIZE=8 go run ./day-14/concurrencyapi
go test ./day-14/concurrencyapi
go test -race ./day-14/concurrencyapi
go vet ./day-14/concurrencyapi
go build -o ./bin/concurrency-api ./day-14/concurrencyapi
~~~

PowerShell:

~~~powershell
$env:WORKERS = "4"
$env:QUEUE_SIZE = "8"
go run ./day-14/concurrencyapi
~~~


## Day 15 quick start

The runnable API uses an in-memory repository and the standard library:

~~~bash
go run ./day-15/testingapi
go test ./day-15/testingapi
go test -race ./day-15/testingapi
go vet ./day-15/testingapi
go test -cover ./day-15/testingapi
go test -bench=BenchmarkProductServiceCreate -benchmem ./day-15/testingapi
go test -fuzz=FuzzParseProductID -fuzztime=10s ./day-15/testingapi
~~~

The optional PostgreSQL integration test uses the existing pgx module dependency and is excluded from the default test run:

~~~bash
go mod download github.com/jackc/pgx/v5
TEST_DATABASE_URL="postgres://user:password@localhost:5432/testdb?sslmode=disable" go test -tags="integration pgx" ./day-15/testingapi -run TestPostgresRepositoryIntegration -v
~~~


## Day 16 quick start

Day 16 uses the Go standard library for the application. Run locally:

~~~bash
go test ./day-16/runtimeapi
go test -race ./day-16/runtimeapi
go vet ./day-16/runtimeapi
go run ./day-16/runtimeapi
~~~

Build and run the multi-stage container from the module root:

~~~bash
docker build -f day-16/Dockerfile -t go-runtime-api:day16 .
docker run --rm -p 8080:8080 go-runtime-api:day16
~~~

Or use Compose:

~~~bash
docker compose --env-file day-16/.env.example -f day-16/compose.yaml up --build -d
docker compose --env-file day-16/.env.example -f day-16/compose.yaml logs -f api
docker compose --env-file day-16/.env.example -f day-16/compose.yaml down
~~~


## Day 18 quick start

Day 18 reuses the root Go module and uses the standard library:

~~~bash
gofmt -w day-18/authapi/*.go
go test ./day-18/authapi
go test -race ./day-18/authapi
go vet ./day-18/authapi
go test -cover ./day-18/authapi
go run ./day-18/authapi
~~~

The app exposes registration, login, refresh-token rotation, GET /api/me and an admin-only GET /api/admin/users endpoint. See [Day 18 README](day-18/README.md) for curl examples, security boundaries and exercises.


## Day 19 quick start

The Day 19 lesson and PostgreSQL repository/schema excerpts are committed here. The complete modular Go API, tests, Dockerfile and Compose configuration are provided in the accompanying Day 19 code ZIP. Extract it into this module root, apply `day-19/migrations/001_auth_tables.sql`, download the existing pgx dependency, set `DATABASE_URL` and a unique 32-byte-or-longer `JWT_SECRET`, then run:

~~~bash
go test ./day-19/authapi
go test -race ./day-19/authapi
go vet ./day-19/authapi
go run -tags pgx ./day-19/authapi
~~~


## Day 20 quick start

Day 20 uses the existing pgx v5.7.2 module dependency. Unit tests use a fake SQL driver and require no live database:

~~~bash
go test ./day-20/migrationapi
go test -race ./day-20/migrationapi
go vet ./day-20/migrationapi
go test -cover ./day-20/migrationapi
~~~

Apply migrations and inspect the ledger using a disposable PostgreSQL database:

~~~bash
go mod download github.com/jackc/pgx/v5
go run -tags pgx ./day-20/migrationapi up
go run -tags pgx ./day-20/migrationapi status
~~~

Optional PostgreSQL integration test (TEST_DATABASE_URL must point to a disposable test database):

~~~bash
go test -tags="integration pgx" ./day-20/migrationapi -run TestPostgresMigrationRunnerIsIdempotentAndDetectsDrift -count=1 -v
~~~


## Day 21 quick start

Start Redis with Compose:

~~~bash
docker compose -f day-21/compose.yaml up -d
~~~

From the module root, run the tests and API:

~~~bash
go test ./day-21/cacheapi
go test -race ./day-21/cacheapi
go vet ./day-21/cacheapi
go test -cover ./day-21/cacheapi
REDIS_ADDR=127.0.0.1:6379 go run ./day-21/cacheapi
~~~

Try `GET /products/1001` twice to observe cache-aside, then `PUT /products/1001` to update the source repository and invalidate the key. The sample repository is in memory; Redis is a cache, not the source of truth. The custom RESP2 client is for learning; use a maintained pooled Redis client in production.

Optional real Redis integration test (use a disposable Redis instance):

~~~bash
REDIS_ADDR=127.0.0.1:6379 go test -tags=integration ./day-21/cacheapi -run TestRedisIntegration -count=1 -v
~~~


## Day 22 quick start

Start Redis and run the tests from the module root:

    docker compose -f day-22/compose.yaml up -d
    go test ./day-22/streamapi
    go test -race ./day-22/streamapi
    go vet ./day-22/streamapi

Start the producer API and a worker in separate terminals:

    REDIS_ADDR=127.0.0.1:6379 go run ./day-22/streamapi api
    REDIS_ADDR=127.0.0.1:6379 CONSUMER_NAME=worker-1 go run ./day-22/streamapi worker

Enqueue a job:

    curl -X POST http://localhost:8080/jobs -H "Content-Type: application/json" -d '{"type":"email","payload":{"to":"user@example.com"}}'

The optional Redis integration test requires a disposable Redis instance:

    REDIS_ADDR=127.0.0.1:6379 go test -tags=integration ./day-22/streamapi -run TestRedisStreamsIntegration -count=1 -v
- **Day 26: Idempotent Kafka consumer with SQL Server Inbox — stable EventId deduplication, unique constraints, atomic inbox/business transactions, safe offset commits and redelivery recovery** ([lesson](day-26/inboxconsumer/README.md), [consumer](day-26/inboxconsumer/main.go), [SQL schema](day-26/inboxconsumer/sql/schema.sql))

- **Day 27: Reliable event-driven microservices — transactional Outbox + Inbox together, relay crash window, duplicate publication, idempotent consumer effects and end-to-end failure recovery** ([lesson and runnable demo](day-27/eventflow/README.md), [pipeline](day-27/eventflow/pipeline.go), [tests](day-27/eventflow/pipeline_test.go))

- **Day 28: Saga Pattern — distributed workflows, orchestration vs choreography, compensating transactions, reverse-order rollback, idempotency, durable recovery and manual-intervention states** ([lesson and runnable Go project](day-28/saga/README.md), [orchestrator](day-28/saga/main.go), [tests](day-28/saga/main_test.go))
