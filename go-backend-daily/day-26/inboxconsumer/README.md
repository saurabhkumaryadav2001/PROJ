# Day 26 — Idempotent Kafka Consumer with SQL Server Inbox

This continues Day 24 (Kafka retry/idempotency) and Day 25 (transactional outbox): now implement the receiving side.

## Run
1. Apply sql/schema.sql to a disposable SQL Server database.
2. Insert a test row: INSERT dbo.Orders(OrderId,CustomerId,Amount,Status) VALUES(77,42,499.50,'Created');
3. Create Kafka topic orders.created.
4. Set SQLSERVER_DSN and KAFKA_BROKERS.
5. Run go mod tidy, then go run .

Expected envelope:
{"event_id":"evt-unique-001","event_type":"OrderCreated","payload":{"order_id":77,"customer_id":42,"amount":499.50}}

## Correct sequence
Fetch message; begin SQL transaction; insert stable EventId into Inbox; apply business update in the same transaction; commit SQL; commit Kafka offset.

The Inbox primary key is the concurrency-safe deduplication gate. SELECT-then-INSERT alone is race-prone. If SQL commits but offset commit fails, redelivery is harmless because EventId already exists.

## Production hardening
The sample duplicate classifier uses text matching as a teaching placeholder. Replace it with typed go-mssqldb error inspection for SQL Server numbers 2601/2627. Never classify arbitrary database errors as duplicates. Invalid events must be published to a durable DLQ before committing the source offset. Add bounded retry/backoff, schema versioning, metrics, tracing, retention, and integration tests.

An Inbox only makes effects in the same SQL transaction idempotent. For remote payment/email APIs, use provider idempotency keys or a separate durable workflow.
