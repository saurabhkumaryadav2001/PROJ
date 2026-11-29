//go:build integration

package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestRedisIntegration(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	client := NewRedisClient(addr, os.Getenv("REDIS_PASSWORD"))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		t.Skipf("Redis is not available: %v", err)
	}
	key := "go-backend:day21:test:" + time.Now().Format("20060102150405.000000000")
	if err := client.Set(ctx, key, "hello", 30*time.Second); err != nil {
		t.Fatal(err)
	}
	defer client.Delete(context.Background(), key)
	got, err := client.Get(ctx, key)
	if err != nil || got != "hello" {
		t.Fatalf("GET = %q, %v", got, err)
	}
	count, err := client.IncrementWindow(ctx, key+":rate", time.Minute)
	if err != nil || count != 1 {
		t.Fatalf("INCR window = %d, %v", count, err)
	}
}
