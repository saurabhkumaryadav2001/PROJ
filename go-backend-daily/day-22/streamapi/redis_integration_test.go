//go:build integration

package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRedisStreamsIntegration(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" { addr = "127.0.0.1:6379" }
	client := NewRedisClient(addr, os.Getenv("REDIS_USERNAME"), os.Getenv("REDIS_PASSWORD"))
	client.Timeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store := NewRedisStreamStore(client,
		"go-backend:day22:test:"+time.Now().Format("20060102150405.000000000"),
		"test-group", "go-backend:day22:dlq:test")
	if err := store.Ping(ctx); err != nil { t.Skipf("Redis is not available: %v", err) }
	if err := store.EnsureGroup(ctx); err != nil { t.Fatal(err) }
	job := Job{ID: "integration-job", Type: "test", Payload: `{"ok":true}`}
	if _, err := store.Enqueue(ctx, job); err != nil { t.Fatal(err) }
	entries, err := store.ReadGroup(ctx, "integration-consumer", 1, time.Second)
	if err != nil { t.Fatal(err) }
	if len(entries) != 1 { t.Fatalf("got %d entries, want 1", len(entries)) }
	attempts, err := store.PendingDeliveries(ctx, entries[0].ID)
	if err != nil || attempts != 1 { t.Fatalf("deliveries=%d err=%v", attempts, err) }
	if err := store.Ack(ctx, entries[0].ID); err != nil { t.Fatal(err) }
}
