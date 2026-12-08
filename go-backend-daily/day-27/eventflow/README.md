# Day 27 — Reliable Event-Driven Microservices: Outbox + Inbox

## Goal
Connect Day 25's producer-side Transactional Outbox and Day 26's consumer-side Inbox.

## Run
From this directory:
```bash
go test ./...
go test -race ./...
go vet ./...
go run .
```

This standard-library demonstration uses an in-memory Store and Broker so it runs without SQL Server or Kafka. It deliberately simulates a relay crash after broker publication. Retrying publishes the same stable EventID again; the consumer Inbox makes the duplicate harmless.

## End-to-end sequence
1. Producer writes business data and Outbox event in one SQL transaction.
2. Relay claims pending rows using a lease and publishes to Kafka.
3. After broker acknowledgement, relay conditionally marks the row Published.
4. Consumer fetches without committing its offset.
5. Consumer inserts EventId into Inbox (unique key) and applies its local business effect in one SQL transaction.
6. Consumer commits SQL, then commits the Kafka offset.

## Guarantees and limits
- Outbox preserves the intent to publish with the business commit.
- Inbox prevents repeating a database business effect on redelivery.
- Combined, they provide reliable at-least-once delivery with idempotent database effects, not magical exactly-once execution across arbitrary systems.
- External calls (email/payment APIs) need their own idempotency key or durable workflow.
- This is an executable architecture model, not a production SQL Server/Kafka adapter. The mutex represents atomic transaction boundaries. Replace it with SQL transactions, unique constraints, row leasing, broker acknowledgements and offset commits.
- Production relay needs ClaimId/LeaseUntil, bounded retries, backoff, DLQ, metrics, tracing, schema versions and retention.

## Exercises and solution guidance
1. Publish the same event three times. Keep EventID stable; Inbox records it once.
2. Add event types. Validate and route to handlers; keep Inbox insert and local update in one transaction.
3. Add retry count and dead-letter state. Retain poison payloads and alert after the limit.
4. Explain why SELECT-then-INSERT is unsafe. Concurrent consumers can both observe absence; unique constraint is the final guard.
5. If SQL commits but Kafka offset commit fails, Kafka redelivers; Inbox skips the repeated effect.
