package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

type JobHandler interface {
	Handle(context.Context, Job) error
}

type Worker struct {
	Store       StreamStore
	Handler     JobHandler
	Consumer    string
	BatchSize   int64
	Block       time.Duration
	MinIdle     time.Duration
	MaxAttempts int64
	Logger      *slog.Logger
}

func (w *Worker) defaults() {
	if w.BatchSize <= 0 { w.BatchSize = 10 }
	if w.Block <= 0 { w.Block = time.Second }
	if w.MinIdle <= 0 { w.MinIdle = 15 * time.Second }
	if w.MaxAttempts <= 0 { w.MaxAttempts = 3 }
	if w.Logger == nil { w.Logger = slog.Default() }
	if w.Consumer == "" { w.Consumer = "worker-1" }
}

func (w *Worker) Run(ctx context.Context) error {
	w.defaults()
	if w.Store == nil || w.Handler == nil {
		return errors.New("worker requires a store and handler")
	}
	if err := w.Store.EnsureGroup(ctx); err != nil {
		return err
	}

	claimCursor := "0-0"
	for {
		if err := ctx.Err(); err != nil { return err }

		nextCursor, reclaimed, err := w.Store.AutoClaim(ctx, w.Consumer, w.MinIdle, claimCursor, w.BatchSize)
		if err != nil && ctx.Err() == nil {
			w.Logger.Error("reclaim pending messages failed", "error", err)
		} else {
			if nextCursor == "" || nextCursor == "0-0" {
				claimCursor = "0-0"
			} else {
				claimCursor = nextCursor
			}
			for _, entry := range reclaimed {
				if err := w.process(ctx, entry); err != nil {
					w.Logger.Error("process reclaimed message failed", "stream_id", entry.ID, "error", err)
				}
			}
		}

		entries, err := w.Store.ReadGroup(ctx, w.Consumer, w.BatchSize, w.Block)
		if err != nil {
			if ctx.Err() != nil { return ctx.Err() }
			w.Logger.Error("read stream failed", "error", err)
			if !sleepContext(ctx, time.Second) { return ctx.Err() }
			continue
		}
		for _, entry := range entries {
			if err := w.process(ctx, entry); err != nil {
				w.Logger.Error("process message failed", "stream_id", entry.ID, "error", err)
			}
		}
	}
}

func (w *Worker) process(ctx context.Context, entry StreamEntry) error {
	attempts, err := w.Store.PendingDeliveries(ctx, entry.ID)
	if err != nil { return err }

	job := Job{ID: entry.Fields["job_id"], Type: entry.Fields["type"], Payload: entry.Fields["payload"]}
	if job.ID == "" || job.Type == "" {
		if err := w.Store.DeadLetter(ctx, entry, "missing job_id or type", attempts); err != nil { return err }
		return w.Store.Ack(ctx, entry.ID)
	}
	if !json.Valid([]byte(job.Payload)) {
		if err := w.Store.DeadLetter(ctx, entry, "payload is not valid JSON", attempts); err != nil { return err }
		return w.Store.Ack(ctx, entry.ID)
	}

	if err := w.Handler.Handle(ctx, job); err != nil {
		w.Logger.Warn("job handler failed; message remains pending",
			"job_id", job.ID, "attempt", attempts, "max_attempts", w.MaxAttempts, "error", err)
		if attempts < w.MaxAttempts { return nil }
		if dlqErr := w.Store.DeadLetter(ctx, entry, err.Error(), attempts); dlqErr != nil { return dlqErr }
		return w.Store.Ack(ctx, entry.ID)
	}
	return w.Store.Ack(ctx, entry.ID)
}

func sleepContext(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C: return true
	case <-ctx.Done(): return false
	}
}

// DemoHandler simulates a business operation. A payload such as {"fail":true}
// deliberately fails so retry and DLQ behavior can be observed. This is not
// durable idempotency; production handlers need a database uniqueness key.
type DemoHandler struct { Logger *slog.Logger }

func (h DemoHandler) Handle(ctx context.Context, job Job) error {
	if err := ctx.Err(); err != nil { return err }
	var payload struct { Fail bool `json:"fail"` }
	if err := json.Unmarshal([]byte(job.Payload), &payload); err != nil { return err }
	if payload.Fail { return errors.New("simulated temporary downstream failure") }
	logger := h.Logger
	if logger == nil { logger = slog.Default() }
	logger.Info("job completed", "job_id", job.ID, "type", job.Type)
	return nil
}
