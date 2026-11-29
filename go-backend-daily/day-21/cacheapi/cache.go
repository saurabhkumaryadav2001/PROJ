package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrCacheMiss         = errors.New("cache: key not found")
	ErrNotFound          = errors.New("product: not found")
	ErrCacheInvalidation = errors.New("cache invalidation failed")
)

// Cache is the small set of Redis operations required by this application.
// Keeping an interface makes the service easy to test without a Redis server.
type Cache interface {
	Ping(ctx context.Context) error
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	IncrementWindow(ctx context.Context, key string, ttl time.Duration) (int64, error)
}

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type ProductRepository interface {
	Get(ctx context.Context, id string) (Product, error)
	Update(ctx context.Context, product Product) error
}

type ProductService struct {
	repo    ProductRepository
	cache   Cache
	ttl     time.Duration
	flights flightGroup
}

func NewProductService(repo ProductRepository, cache Cache, ttl time.Duration) *ProductService {
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	return &ProductService{repo: repo, cache: cache, ttl: ttl}
}

func productCacheKey(id string) string { return "go-backend:product:v1:" + id }

// GetProduct implements cache-aside: read cache, load the source of truth on a
// miss, then populate the cache. Cache failures are fail-open for this example.
func (s *ProductService) GetProduct(ctx context.Context, id string) (Product, error) {
	if strings.TrimSpace(id) == "" {
		return Product{}, errors.New("product id is required")
	}
	key := productCacheKey(id)
	if s.cache != nil {
		if product, err := s.readCached(ctx, key); err == nil {
			return product, nil
		}
	}

	return s.flights.Do(ctx, key, func() (Product, error) {
		// Another request may have filled the cache while this request waited.
		if s.cache != nil {
			if product, err := s.readCached(ctx, key); err == nil {
				return product, nil
			}
		}

		product, err := s.repo.Get(ctx, id)
		if err != nil {
			return Product{}, err
		}
		if s.cache != nil {
			if encoded, marshalErr := json.Marshal(product); marshalErr == nil {
				// A cache write failure must not turn a successful source read into
				// an application failure. The next request can try the cache again.
				_ = s.cache.Set(ctx, key, string(encoded), ttlWithJitter(s.ttl))
			}
		}
		return product, nil
	})
}

func (s *ProductService) readCached(ctx context.Context, key string) (Product, error) {
	raw, err := s.cache.Get(ctx, key)
	if err != nil {
		return Product{}, err
	}
	var product Product
	if err := json.Unmarshal([]byte(raw), &product); err != nil {
		// Corrupt cache entries are treated as misses. Delete is best effort.
		_ = s.cache.Delete(ctx, key)
		return Product{}, err
	}
	return product, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, product Product) error {
	if strings.TrimSpace(product.ID) == "" {
		return errors.New("product id is required")
	}
	if err := s.repo.Update(ctx, product); err != nil {
		return err
	}
	if s.cache != nil {
		// Write the database first, then invalidate. If invalidation fails, the
		// old value may remain until TTL; production systems may use an outbox,
		// versioned keys, or reliable invalidation events for stronger guarantees.
		if err := s.cache.Delete(ctx, productCacheKey(product.ID)); err != nil {
			return fmt.Errorf("%w: product was updated but stale cache may remain until TTL: %v", ErrCacheInvalidation, err)
		}
	}
	return nil
}

func ttlWithJitter(base time.Duration) time.Duration {
	// Spread expirations by adding 0–10% jitter. This reduces synchronized
	// expiry across many keys; it does not replace stampede protection.
	if base <= 0 {
		return base
	}
	return base + time.Duration(time.Now().UnixNano()%int64(base/10+1))
}

type flightCall struct {
	done chan struct{}
	item Product
	err  error
}

type flightGroup struct {
	mu    sync.Mutex
	calls map[string]*flightCall
}

// Do coalesces concurrent misses for the same key inside one API process.
// It is not a distributed lock: separate replicas have separate flightGroups.
func (g *flightGroup) Do(ctx context.Context, key string, fn func() (Product, error)) (Product, error) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*flightCall)
	}
	if existing, ok := g.calls[key]; ok {
		g.mu.Unlock()
		select {
		case <-existing.done:
			return existing.item, existing.err
		case <-ctx.Done():
			return Product{}, ctx.Err()
		}
	}
	call := &flightCall{done: make(chan struct{})}
	g.calls[key] = call
	g.mu.Unlock()

	call.item, call.err = fn()
	g.mu.Lock()
	delete(g.calls, key)
	close(call.done)
	g.mu.Unlock()
	return call.item, call.err
}

type ProductHandler struct{ service *ProductService }

func (h ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	product, err := h.service.GetProduct(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load product"})
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (h ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	var product Product
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&product); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	product.ID = r.PathValue("id")
	if strings.TrimSpace(product.Name) == "" || product.Price < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required and price cannot be negative"})
		return
	}
	if err := h.service.UpdateProduct(r.Context(), product); err != nil {
		if errors.Is(err, ErrCacheInvalidation) {
			w.Header().Set("Warning", `199 - "cache invalidation failed; stale data may remain until TTL"`)
			writeJSON(w, http.StatusOK, product)
			return
		}
		if errors.Is(err, ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not update product"})
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// RateLimitMiddleware uses a Redis Lua script via IncrementWindow. Redis runs
// INCR and the first-request PEXPIRE atomically, avoiding an INCR/EXPIRE race.
// This demo fails open if Redis is unavailable; sensitive endpoints may need
// a deliberate fail-closed policy instead.
func RateLimitMiddleware(cache Cache, limit int64, window time.Duration, next http.Handler) http.Handler {
	if limit <= 0 || window <= 0 || cache == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/health/") {
			next.ServeHTTP(w, r)
			return
		}
		ip := clientIP(r)
		bucket := time.Now().UnixNano() / window.Nanoseconds()
		key := "go-backend:rate:v1:" + ip + ":" + strconv.FormatInt(bucket, 10)
		remainingTTL := time.Duration((bucket+1)*window.Nanoseconds() - time.Now().UnixNano())
		if remainingTTL <= 0 {
			remainingTTL = window
		}
		count, err := cache.IncrementWindow(r.Context(), key, remainingTTL)
		if err != nil {
			w.Header().Set("X-RateLimit-Status", "unavailable")
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(limit, 10))
		remaining := limit - count
		if remaining < 0 {
			remaining = 0
		}
		w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		if count > limit {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	// Do not trust X-Forwarded-For unless a trusted reverse proxy has sanitized it.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || host == "" {
		return r.RemoteAddr
	}
	return host
}
