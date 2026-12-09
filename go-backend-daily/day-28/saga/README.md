# Day 28 — Saga Pattern: Distributed Transactions and Compensation

## Goal
Coordinate a business workflow across independent services without one database transaction spanning all services.

## Run
```bash
go test ./...
go test -race ./...
go vet ./...
go run .
```

## Scenario
Reserve inventory -> charge payment -> confirm order. If payment fails after inventory reservation, release the reservation. If a later step fails, compensate completed steps in reverse order.

## Orchestration vs choreography
- Orchestration: one coordinator sends commands and reacts to results; useful for branching workflows and visibility.
- Choreography: services react to events without a central coordinator; loosely coupled but harder to inspect globally.

## Production semantics
- A Saga is not an ACID transaction across services.
- Compensation is a new business action, not a time machine.
- Commands and compensations must be idempotent using stable workflow/step IDs.
- Persist workflow state; this in-memory example loses state on process crash.
- Use timeouts, bounded retries with jitter, durable step records, an outbox for emitted commands/events, and operator-visible compensation failures.
- An ambiguous timeout does not prove the remote action failed. Query by idempotency key or retry the same idempotent command.

## State model
PENDING -> RUNNING -> COMPLETED
RUNNING -> COMPENSATING -> COMPENSATED
COMPENSATING -> MANUAL_INTERVENTION when compensation repeatedly fails.

## Exercises
1. Add WorkflowID to every step and use it as an idempotency key.
2. Add per-step context timeouts.
3. Persist current step and state in SQL Server.
4. Add retry with exponential backoff and jitter.
5. Add shipping and cancellation compensation.
6. Explain why compensation runs in reverse order.

## Solution guidance
Use durable saga_instances and saga_steps tables. Persist command intent before calling a remote service. Reuse stable idempotency keys. Record result and next state transactionally. Resume RUNNING or COMPENSATING workflows after restart.
