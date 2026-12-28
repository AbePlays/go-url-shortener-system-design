package main

import (
	"net/http"

	ratelimit "github.com/AbePlays/go-rate-limiter-system-design/ratelimit"
	"github.com/AbePlays/go-url-shortener-system-design/internal/api"
	"github.com/AbePlays/go-url-shortener-system-design/internal/limiter"
)

func newMux(h *api.Handler, limiters *ratelimit.PolicySet) *http.ServeMux {
	mux := http.NewServeMux()

	// Frontend Routes
	mux.HandleFunc("GET /{$}", h.IndexWebHandler)
	mux.HandleFunc("GET /about", h.AboutWebHandler)
	mux.HandleFunc("GET /links", h.LinksWebHandler)

	// BFF Routes
	mux.Handle("POST /shorten", api.LoggingMiddleware(ratelimit.PolicyMiddlewareWithKey(limiters, "api", limiter.IPKey, http.HandlerFunc(h.ShortenFormHandler))))

	// Backend Routes
	mux.Handle("POST /api/shorten", api.LoggingMiddleware(ratelimit.PolicyMiddlewareWithKey(limiters, "api", limiter.IPKey, http.HandlerFunc(h.ShortenHandler))))
	mux.Handle("GET /{code}", api.LoggingMiddleware(ratelimit.PolicyMiddlewareWithKey(limiters, "redirects", limiter.IPKey, http.HandlerFunc(h.RedirectHandler))))

	return mux
}
