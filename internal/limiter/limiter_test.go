package limiter_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	ratelimit "github.com/AbePlays/go-rate-limiter-system-design/ratelimit"

	"github.com/AbePlays/go-url-shortener-system-design/internal/limiter"
)

func deadClient(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:1",
		MaxRetries:  -1,
		DialTimeout: 50 * time.Millisecond,
	})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestNewRejectsNilClient(t *testing.T) {
	if _, err := limiter.New(nil); err == nil {
		t.Fatal("expected error for nil redis client")
	}
}

func TestDefaultFailureModesWhenRedisIsDown(t *testing.T) {
	set, err := limiter.New(deadClient(t))
	if err != nil {
		t.Fatal(err)
	}

	// redirects defaults to fail-open so redirects survive a Redis outage.
	d, _, ok := set.Allow("redirects", "1.2.3.4", "1.2.3.4")
	if !ok {
		t.Fatal("redirects policy not registered")
	}
	if !d.Allowed || !d.Fallback {
		t.Fatalf("redirects on dead Redis = %+v, want fallback allow", d)
	}

	// api (link creation) defaults to fail-closed.
	d, _, ok = set.Allow("api", "1.2.3.4", "1.2.3.4")
	if !ok {
		t.Fatal("api policy not registered")
	}
	if d.Allowed || d.Fallback {
		t.Fatalf("api on dead Redis = %+v, want fail-closed deny", d)
	}
}

func TestMiddlewareDeniesWithTooManyRequestsWhenRedisIsDown(t *testing.T) {
	set, err := limiter.New(deadClient(t))
	if err != nil {
		t.Fatal(err)
	}

	nextCalled := false
	handler := ratelimit.PolicyMiddlewareWithKey(set, "api", limiter.IPKey, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
	req.RemoteAddr = "1.2.3.4:5678"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if nextCalled {
		t.Fatal("next handler must not run when denied")
	}
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
	if rec.Header().Get("X-RateLimit-Limit") == "" {
		t.Fatal("expected rate limit headers")
	}
}
