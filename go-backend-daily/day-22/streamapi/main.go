package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	mode := "api"
	if len(os.Args) > 1 { mode = os.Args[1] }

	addr := env("REDIS_ADDR", "127.0.0.1:6379")
	client := NewRedisClient(addr, os.Getenv("REDIS_USERNAME"), os.Getenv("REDIS_PASSWORD"))
	store := NewRedisStreamStore(client,
		env("JOB_STREAM", "go-backend:jobs:v1"),
		env("JOB_GROUP", "job-workers"),
		env("JOB_DLQ", "go-backend:jobs:dead:v1"))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch mode {
	case "api":
		return runAPI(ctx, store)
	case "worker":
		worker := &Worker{
			Store: store, Handler: DemoHandler{}, Consumer: env("CONSUMER_NAME", "worker-1"),
			BatchSize: 10, Block: time.Second, MinIdle: 15 * time.Second, MaxAttempts: 3,
		}
		slog.Info("worker starting", "consumer", worker.Consumer)
		return worker.Run(ctx)
	default:
		return fmt.Errorf("unknown mode %q; use api or worker", mode)
	}
}

func runAPI(ctx context.Context, store StreamStore) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
	})
	mux.HandleFunc("GET /health/redis", func(w http.ResponseWriter, r *http.Request) {
		checkCtx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := store.Ping(checkCtx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "redis unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "redis ready"})
	})
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var request struct {
			Type string `json:"type"`
			Payload json.RawMessage `json:"payload"`
		}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		if strings.TrimSpace(request.Type) == "" || len(request.Payload) == 0 || !json.Valid(request.Payload) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type and valid JSON payload are required"})
			return
		}
		id, err := newID()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not create job id"})
			return
		}
		job := Job{ID: id, Type: request.Type, Payload: string(request.Payload)}
		streamID, err := store.Enqueue(r.Context(), job)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "could not enqueue job"})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id, "stream_id": streamID, "status": "queued"})
	})

	server := &http.Server{
		Addr: ":" + env("PORT", "8080"), Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("job producer API listening", "port", env("PORT", "8080"))
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil { return err }
		return <-serverErr
	}
}

func newID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil { return "", err }
	return hex.EncodeToString(bytes[:]), nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" { return value }
	return fallback
}
