package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

type fakeStore struct {
	deliveries int64
	acked []string
	dead []string
	ackErr error
	dlqErr error
}
func (f *fakeStore) Ping(context.Context) error { return nil }
func (f *fakeStore) Enqueue(context.Context, Job) (string, error) { return "1-0", nil }
func (f *fakeStore) EnsureGroup(context.Context) error { return nil }
func (f *fakeStore) ReadGroup(context.Context, string, int64, time.Duration) ([]StreamEntry, error) { return nil, nil }
func (f *fakeStore) AutoClaim(context.Context, string, time.Duration, string, int64) (string, []StreamEntry, error) { return "0-0", nil, nil }
func (f *fakeStore) PendingDeliveries(context.Context, string) (int64, error) { return f.deliveries, nil }
func (f *fakeStore) Ack(_ context.Context, id string) error {
	if f.ackErr != nil { return f.ackErr }
	f.acked = append(f.acked, id)
	return nil
}
func (f *fakeStore) DeadLetter(_ context.Context, entry StreamEntry, _ string, _ int64) error {
	if f.dlqErr != nil { return f.dlqErr }
	f.dead = append(f.dead, entry.ID)
	return nil
}
type fakeHandler struct{ err error }
func (h fakeHandler) Handle(context.Context, Job) error { return h.err }

func testWorker(store *fakeStore, handler JobHandler) *Worker {
	return &Worker{
		Store: store, Handler: handler, Consumer: "test-consumer",
		BatchSize: 5, Block: time.Millisecond, MinIdle: time.Millisecond,
		MaxAttempts: 3, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}
func validEntry() StreamEntry {
	return StreamEntry{ID: "1710000000000-0", Fields: map[string]string{
		"job_id": "job-1", "type": "email", "payload": `{"to":"dev@example.com"}`,
	}}
}

func TestWorkerSuccessAcknowledgesMessage(t *testing.T) {
	store := &fakeStore{deliveries: 1}
	worker := testWorker(store, fakeHandler{})
	if err := worker.process(context.Background(), validEntry()); err != nil { t.Fatal(err) }
	if len(store.acked) != 1 || store.acked[0] != validEntry().ID { t.Fatalf("acked = %v", store.acked) }
	if len(store.dead) != 0 { t.Fatalf("unexpected dead letters: %v", store.dead) }
}
func TestWorkerFailureLeavesMessagePendingBeforeMaxAttempts(t *testing.T) {
	store := &fakeStore{deliveries: 1}
	worker := testWorker(store, fakeHandler{err: errors.New("temporary failure")})
	if err := worker.process(context.Background(), validEntry()); err != nil { t.Fatal(err) }
	if len(store.acked) != 0 || len(store.dead) != 0 { t.Fatalf("message should remain pending; acked=%v dead=%v", store.acked, store.dead) }
}
func TestWorkerMovesFailedMessageToDLQAtMaxAttempts(t *testing.T) {
	store := &fakeStore{deliveries: 3}
	worker := testWorker(store, fakeHandler{err: errors.New("permanent failure")})
	if err := worker.process(context.Background(), validEntry()); err != nil { t.Fatal(err) }
	if len(store.dead) != 1 || len(store.acked) != 1 { t.Fatalf("dead=%v acked=%v; want one of each", store.dead, store.acked) }
}
func TestWorkerDeadLettersInvalidPayload(t *testing.T) {
	store := &fakeStore{deliveries: 1}
	worker := testWorker(store, fakeHandler{})
	entry := validEntry()
	entry.Fields["payload"] = "{not-json"
	if err := worker.process(context.Background(), entry); err != nil { t.Fatal(err) }
	if len(store.dead) != 1 || len(store.acked) != 1 { t.Fatalf("dead=%v acked=%v", store.dead, store.acked) }
}
func TestWorkerDoesNotAckWhenDeadLetterWriteFails(t *testing.T) {
	store := &fakeStore{deliveries: 3, dlqErr: errors.New("Redis unavailable")}
	worker := testWorker(store, fakeHandler{err: errors.New("failure")})
	if err := worker.process(context.Background(), validEntry()); err == nil { t.Fatal("expected DLQ error") }
	if len(store.acked) != 0 { t.Fatalf("message must remain pending if DLQ write failed: %v", store.acked) }
}
func TestWorkerDoesNotAckWhenAckFails(t *testing.T) {
	store := &fakeStore{deliveries: 1, ackErr: errors.New("Redis unavailable")}
	worker := testWorker(store, fakeHandler{})
	if err := worker.process(context.Background(), validEntry()); err == nil { t.Fatal("expected ACK error") }
}
