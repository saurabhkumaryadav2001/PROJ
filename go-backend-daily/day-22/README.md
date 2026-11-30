# Day 22 — Redis Streams, Consumer Groups & Reliable Background Jobs

Previous: [Day 21 — Redis Caching](../day-21/README.md)

## What you will build

A Go producer API and a separately running worker using Redis Streams. The project demonstrates XADD, consumer groups, XREADGROUP, XACK, the Pending Entries List, XAUTOCLAIM, bounded retries and a dead-letter stream.

## Architecture

- Producer API: accepts POST /jobs and appends a job with XADD.
- Stream: durable ordered entries.
- Consumer group: distributes new entries among worker consumers.
- PEL: tracks delivered but unacknowledged entries.
- Worker: handles a job and sends XACK only after success.
- Recovery: XAUTOCLAIM transfers sufficiently idle pending entries.
- DLQ: repeated failures are copied to a separate stream before the original is acknowledged.

## Redis commands

    XGROUP CREATE go-backend:jobs:v1 job-workers 0 MKSTREAM
    XADD go-backend:jobs:v1 * job_id job-123 type email payload '{"to":"user@example.com"}'
    XREADGROUP GROUP job-workers worker-1 COUNT 10 BLOCK 1000 STREAMS go-backend:jobs:v1 >
    XACK go-backend:jobs:v1 job-workers 1710000000000-0
    XAUTOCLAIM go-backend:jobs:v1 job-workers worker-2 15000 0-0 COUNT 10
    XPENDING go-backend:jobs:v1 job-workers

## Run from the go-backend-daily module root

Start Redis:

    docker compose -f day-22/compose.yaml up -d

Run checks:

    go test ./day-22/streamapi
    go test -race ./day-22/streamapi
    go vet ./day-22/streamapi
    go test -cover ./day-22/streamapi

Start producer API:

    REDIS_ADDR=127.0.0.1:6379 go run ./day-22/streamapi api

Start worker in another terminal:

    REDIS_ADDR=127.0.0.1:6379 CONSUMER_NAME=worker-1 go run ./day-22/streamapi worker

Enqueue a successful job:

    curl -X POST http://localhost:8080/jobs -H "Content-Type: application/json" -d '{"type":"email","payload":{"to":"user@example.com"}}'

Enqueue a deliberately failing job:

    curl -X POST http://localhost:8080/jobs -H "Content-Type: application/json" -d '{"type":"email","payload":{"fail":true}}'

For a faster retry demo, temporarily reduce MinIdle in main.go to two seconds.

Inspect the pending list and DLQ:

    redis-cli XPENDING go-backend:jobs:v1 job-workers
    redis-cli XRANGE go-backend:jobs:dead:v1 - +

Optional real Redis integration test (use a disposable Redis instance):

    REDIS_ADDR=127.0.0.1:6379 go test -tags=integration ./day-22/streamapi -run TestRedisStreamsIntegration -count=1 -v

## Delivery semantics

Redis Streams consumer groups provide at-least-once processing when unacknowledged messages are reclaimed. They do not guarantee exactly-once side effects. A worker can complete a payment or email call and crash before XACK, so the job can be delivered again. Production handlers must be idempotent.

Use a durable processed_jobs table with a unique job_id and perform the deduplication insert plus the business update in one database transaction. For external providers, pass a stable idempotency key when supported.

## Retry and DLQ

This worker allows three handler attempts. Failed entries remain pending. XAUTOCLAIM transfers them after MinIdle and increments the delivery count. After the third handler failure, the worker writes a DLQ record and then ACKs the original. If the DLQ write fails, it does not ACK the original. Invalid JSON or missing job metadata is dead-lettered immediately.

The DLQ write and XACK are separate Redis commands, so a crash between them can create duplicate DLQ records. DLQ consumers should deduplicate using source_stream and source_id.

## Important production boundaries

- XAUTOCLAIM requires Redis 6.2+; Compose uses Redis 7.
- Set MinIdle longer than normal processing time. Too small a value can cause a healthy slow worker's message to be claimed by another worker.
- The teaching RESP2 client opens one TCP connection per command. Use a maintained pooled client such as go-redis in production.
- The sample handler is a demonstration, not durable idempotency.
- Use bounded worker concurrency, downstream timeouts, private networking, ACLs and TLS where required.
- Monitor consumer lag, pending count, oldest pending idle time, retries and DLQ size.
- Plan stream retention carefully; trimming must not remove entries still needed by consumer groups.
- Use a transactional outbox when a database transaction must reliably publish an event.

## Exercises

1. Add a priority field and route urgent jobs to a separate stream.
2. Implement exponential retry delay using a sorted-set scheduler or delayed stream.
3. Add scheduled_at and a scheduler that moves due jobs into the main stream.
4. Add maximum payload size validation to the producer.
5. Implement PostgreSQL transactional idempotency with a unique processed_jobs.job_id.
6. Add bounded-cardinality metrics for enqueued, completed, retried and dead-lettered jobs.
7. Build an authenticated and audited DLQ replay command.
8. Test worker restart by reading without ACK and reclaiming from another consumer.

## Interview questions

- Redis Streams vs Pub/Sub: Pub/Sub is fire-and-forget; Streams persist entries and support consumer groups and pending recovery.
- Consumer group: a group that distributes entries and tracks unacknowledged deliveries.
- PEL: Pending Entries List, containing delivered but not acknowledged messages.
- XREADGROUP with >: reads messages never delivered to a consumer in that group.
- XAUTOCLAIM: transfers sufficiently idle pending messages to another consumer.
- XACK: acknowledges a successfully processed message.
- DLQ: separate stream for poison or repeatedly failing messages.
- Exactly once: not guaranteed for external side effects; design for at-least-once and idempotency.
- Why DLQ before ACK: if DLQ write fails, the original remains pending.
- Crash recovery: unacknowledged entries remain in the PEL and can be reclaimed.

## Real backend use cases

HRMS offer-letter and payslip emails; transport breakdown alerts; E-way bill portal retries; e-commerce invoice generation; SaaS report exports and tenant provisioning.

## Next lesson

Day 23 — Kafka fundamentals and Go event-driven architecture: brokers, topics, partitions, offsets, consumer groups, ordering, delivery semantics, retries and Redis Streams vs Kafka.
