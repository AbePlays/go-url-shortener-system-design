package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/AbePlays/go-url-shortener-system-design/internal/api"
	"github.com/AbePlays/go-url-shortener-system-design/internal/cache"
	"github.com/AbePlays/go-url-shortener-system-design/internal/limiter"
	"github.com/AbePlays/go-url-shortener-system-design/internal/store"
)

func TestRouteRateLimitingWhenRedisIsDown(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:1",
		MaxRetries:  -1,
		DialTimeout: 50 * time.Millisecond,
	})
	t.Cleanup(func() { _ = client.Close() })

	limiters, err := limiter.New(client)
	if err != nil {
		t.Fatal(err)
	}

	// No database is needed: link creation is denied before touching the store,
	// and the redirect cache fails on the dead Redis before any DB query.
	urlStore := store.New(nil, cache.New(client))
	mux := newMux(api.New(urlStore, "http://localhost:8080"), limiters)

	form := url.Values{"url": {"https://example.com"}}
	closedCases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"api shorten", http.MethodPost, "/api/shorten", `{"url":"https://example.com"}`},
		{"form shorten", http.MethodPost, "/shorten", form.Encode()},
	}

	for _, tc := range closedCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.name == "form shorten" {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			req.RemoteAddr = "1.2.3.4:5678"
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("status = %d, want 429", rec.Code)
			}
			if rec.Header().Get("Retry-After") == "" {
				t.Fatal("expected Retry-After header")
			}
			if rec.Header().Get("X-RateLimit-Limit") == "" {
				t.Fatal("expected rate limit headers")
			}
			if rec.Header().Get("X-RateLimit-Fallback") != "" {
				t.Fatal("fail-closed deny must not set fallback header")
			}
		})
	}

	t.Run("redirect fails open", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
		req.RemoteAddr = "1.2.3.4:5678"
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("redirect must not be denied while Redis is down; got 429")
		}
		if rec.Header().Get("X-RateLimit-Fallback") != "true" {
			t.Fatalf("expected fallback header on redirect, got %v", rec.Header())
		}
	})
}
