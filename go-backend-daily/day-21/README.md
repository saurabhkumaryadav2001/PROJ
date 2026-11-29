# Day 21 — Redis Caching in Go

Previous: [Day 20 — Database Migrations](../day-20/README.md)

Day 21 builds a runnable Go product API with Redis cache-aside reads, TTL, cache invalidation, same-process singleflight stampede protection, a small RESP2 client, and Redis Lua fixed-window rate limiting.

## Files

- `cacheapi/main.go` — HTTP server, routes, configuration and graceful shutdown.
- `cacheapi/cache.go` — Cache interface, product service, cache-aside flow, invalidation, singleflight, handlers and rate limiter.
- `cacheapi/redis_resp.go` — RESP2 command encoder/parser and Redis commands.
- `cacheapi/repository.go` — In-memory source-of-truth repository for the runnable demo.
- `cacheapi/cache_test.go` — Unit, concurrency, middleware and fake-Redis protocol tests.
- `cacheapi/redis_integration_test.go` — Optional real Redis test (`integration` build tag).
- `compose.yaml` — Redis 7 development service.
- `.env.example` — Local configuration template.

## Run

From the `go-backend-daily` module root:

```bash
docker compose -f day-21/compose.yaml up -d
go test ./day-21/cacheapi
go test -race ./day-21/cacheapi
go vet ./day-21/cacheapi
go test -cover ./day-21/cacheapi
REDIS_ADDR=127.0.0.1:6379 go run ./day-21/cacheapi
```

Try `GET /products/1001` twice to observe cache-aside, then `PUT /products/1001` to update the repository and invalidate the key. `GET /health/cache` checks Redis. The demo repository is in memory; replace it with the PostgreSQL repository from the earlier curriculum for a persistent application.

Optional real Redis test (use a disposable instance):

```bash
REDIS_ADDR=127.0.0.1:6379 go test -tags=integration ./day-21/cacheapi -run TestRedisIntegration -count=1 -v
```

## Important production boundary

The custom RESP2 client opens one TCP connection per command to make the protocol easy to study. It is not a production client. Use a maintained pooled client such as [go-redis](https://github.com/redis/go-redis) for TLS, ACLs, pooling, Sentinel/Cluster, metrics and mature retry handling. Redis is a cache, not the source of truth. The demo fails open on cache/rate-limit errors; choose fail-open or fail-closed per endpoint in production. Local singleflight does not coordinate multiple API replicas.

See the full lesson and exercises in the attached PDF and code ZIP.
