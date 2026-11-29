package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeCache struct {
	mu       sync.Mutex
	values   map[string]string
	counts   map[string]int64
	getErr   error
	setErr   error
	delErr   error
	incErr   error
	setCalls int
}

func newFakeCache() *fakeCache {
	return &fakeCache{values: make(map[string]string), counts: make(map[string]int64)}
}
func (f *fakeCache) Ping(context.Context) error { return nil }
func (f *fakeCache) Get(_ context.Context, key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getErr != nil {
		return "", f.getErr
	}
	value, ok := f.values[key]
	if !ok {
		return "", ErrCacheMiss
	}
	return value, nil
}
func (f *fakeCache) Set(_ context.Context, key, value string, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.setCalls++
	if f.setErr != nil {
		return f.setErr
	}
	f.values[key] = value
	return nil
}
func (f *fakeCache) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.delErr != nil {
		return f.delErr
	}
	delete(f.values, key)
	return nil
}
func (f *fakeCache) IncrementWindow(_ context.Context, key string, _ time.Duration) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.incErr != nil {
		return 0, f.incErr
	}
	f.counts[key]++
	return f.counts[key], nil
}

type countingRepo struct {
	calls   atomic.Int64
	delay   time.Duration
	product Product
}

func (r *countingRepo) Get(ctx context.Context, id string) (Product, error) {
	r.calls.Add(1)
	if r.delay > 0 {
		select {
		case <-time.After(r.delay):
		case <-ctx.Done():
			return Product{}, ctx.Err()
		}
	}
	if id != r.product.ID {
		return Product{}, ErrNotFound
	}
	return r.product, nil
}
func (r *countingRepo) Update(_ context.Context, p Product) error {
	if p.ID != r.product.ID {
		return ErrNotFound
	}
	r.product = p
	return nil
}

func TestCacheAsideMissThenHit(t *testing.T) {
	cache := newFakeCache()
	repo := &countingRepo{product: Product{ID: "1", Name: "Keyboard", Price: 10}}
	service := NewProductService(repo, cache, time.Minute)
	first, err := service.GetProduct(context.Background(), "1")
	if err != nil || first.Name != "Keyboard" {
		t.Fatalf("first = %#v, %v", first, err)
	}
	second, err := service.GetProduct(context.Background(), "1")
	if err != nil || second.Name != "Keyboard" {
		t.Fatalf("second = %#v, %v", second, err)
	}
	if got := repo.calls.Load(); got != 1 {
		t.Fatalf("repository calls = %d, want 1", got)
	}
}

func TestUpdateInvalidatesCache(t *testing.T) {
	cache := newFakeCache()
	repo := &countingRepo{product: Product{ID: "1", Name: "Old", Price: 10}}
	service := NewProductService(repo, cache, time.Minute)
	if _, err := service.GetProduct(context.Background(), "1"); err != nil {
		t.Fatal(err)
	}
	updated := Product{ID: "1", Name: "New", Price: 12}
	if err := service.UpdateProduct(context.Background(), updated); err != nil {
		t.Fatal(err)
	}
	got, err := service.GetProduct(context.Background(), "1")
	if err != nil || got.Name != "New" {
		t.Fatalf("got %#v, %v", got, err)
	}
	if repo.calls.Load() != 2 {
		t.Fatalf("repository calls = %d, want 2", repo.calls.Load())
	}
}

func TestCacheFailureFallsBackToRepository(t *testing.T) {
	cache := newFakeCache()
	cache.getErr = errors.New("redis unavailable")
	cache.setErr = errors.New("redis unavailable")
	repo := &countingRepo{product: Product{ID: "1", Name: "Source of truth"}}
	service := NewProductService(repo, cache, time.Minute)
	got, err := service.GetProduct(context.Background(), "1")
	if err != nil || got.Name != "Source of truth" {
		t.Fatalf("got %#v, %v", got, err)
	}
}

func TestSingleflightCoalescesConcurrentMisses(t *testing.T) {
	cache := newFakeCache()
	repo := &countingRepo{product: Product{ID: "1", Name: "Keyboard"}, delay: 40 * time.Millisecond}
	service := NewProductService(repo, cache, time.Minute)
	const callers = 25
	var wg sync.WaitGroup
	wg.Add(callers)
	errs := make(chan error, callers)
	for i := 0; i < callers; i++ {
		go func() { defer wg.Done(); _, err := service.GetProduct(context.Background(), "1"); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := repo.calls.Load(); got != 1 {
		t.Fatalf("repository calls = %d, want 1", got)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	cache := newFakeCache()
	called := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called++; w.WriteHeader(http.StatusOK) })
	handler := RateLimitMiddleware(cache, 2, time.Minute, next)
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if i < 2 && res.Code != http.StatusOK {
			t.Fatalf("request %d status %d", i, res.Code)
		}
		if i == 2 && res.Code != http.StatusTooManyRequests {
			t.Fatalf("third status %d", res.Code)
		}
	}
	if called != 2 {
		t.Fatalf("next called %d times, want 2", called)
	}
}

func TestRateLimitFailsOpenWhenCacheUnavailable(t *testing.T) {
	cache := newFakeCache()
	cache.incErr = errors.New("redis down")
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true; w.WriteHeader(http.StatusNoContent) })
	handler := RateLimitMiddleware(cache, 1, time.Minute, next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.0.2.20:1234"
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if !called || res.Code != http.StatusNoContent {
		t.Fatalf("fail-open request: called=%v status=%d", called, res.Code)
	}
	if res.Header().Get("X-RateLimit-Status") != "unavailable" {
		t.Fatalf("missing unavailable header: %v", res.Header())
	}
}

func TestUpdateReportsCacheInvalidationFailure(t *testing.T) {
	cache := newFakeCache()
	cache.delErr = errors.New("redis unavailable")
	repo := &countingRepo{product: Product{ID: "1", Name: "Old"}}
	service := NewProductService(repo, cache, time.Minute)
	err := service.UpdateProduct(context.Background(), Product{ID: "1", Name: "New"})
	if err == nil || !errors.Is(err, ErrCacheInvalidation) || !strings.Contains(err.Error(), "cache invalidation failed") {
		t.Fatalf("expected invalidation error, got %v", err)
	}
	if repo.product.Name != "New" {
		t.Fatalf("repository update did not persist: %#v", repo.product)
	}
}

func TestRESPParser(t *testing.T) {
	cases := []struct {
		name, input string
		want        any
		wantErr     bool
	}{
		{"simple", "+PONG\r\n", "PONG", false},
		{"integer", ":42\r\n", int64(42), false},
		{"bulk", "$5\r\nhello\r\n", "hello", false},
		{"null bulk", "$-1\r\n", nil, false},
		{"array", "*2\r\n$3\r\nGET\r\n$1\r\nk\r\n", []any{"GET", "k"}, false},
		{"server error", "-ERR bad\r\n", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readRESP(bufio.NewReader(strings.NewReader(tc.input)))
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v", err)
			}
			if !tc.wantErr && fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestRedisClientAgainstTinyFakeServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	values := map[string]string{}
	var mu sync.Mutex
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				reader := bufio.NewReader(c)
				writer := bufio.NewWriter(c)
				command, err := readRESP(reader)
				if err != nil {
					return
				}
				partsAny, ok := command.([]any)
				if !ok {
					return
				}
				parts := make([]string, len(partsAny))
				for i, item := range partsAny {
					parts[i], _ = item.(string)
				}
				if len(parts) == 0 {
					return
				}
				mu.Lock()
				defer mu.Unlock()
				switch strings.ToUpper(parts[0]) {
				case "PING":
					_, _ = writer.WriteString("+PONG\r\n")
				case "SET":
					values[parts[1]] = parts[2]
					_, _ = writer.WriteString("+OK\r\n")
				case "GET":
					value, ok := values[parts[1]]
					if !ok {
						_, _ = writer.WriteString("$-1\r\n")
					} else {
						_, _ = fmt.Fprintf(writer, "$%d\r\n%s\r\n", len(value), value)
					}
				case "DEL":
					delete(values, parts[1])
					_, _ = writer.WriteString(":1\r\n")
				case "EVAL":
					_, _ = writer.WriteString(":7\r\n")
				default:
					_, _ = writer.WriteString("-ERR unsupported\r\n")
				}
				_ = writer.Flush()
			}(conn)
		}
	}()
	client := NewRedisClient(listener.Addr().String(), "")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}
	value, err := client.Get(ctx, "k")
	if err != nil || value != "v" {
		t.Fatalf("GET = %q, %v", value, err)
	}
	if _, err := client.IncrementWindow(ctx, "rate", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := client.Delete(ctx, "k"); err != nil {
		t.Fatal(err)
	}
}
