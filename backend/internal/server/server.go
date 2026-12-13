// Package server wires routes and middleware into a single http.Handler.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/letranquanghuy/english-app/backend/internal/httpx"
)

// Pinger is the part of the database pool the health check needs.
type Pinger interface {
	Ping(ctx context.Context) error
}

// New returns the root handler with all routes and middleware.
func New(logger *slog.Logger, db Pinger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(logger, db))

	// Outermost first: request ID → logging → panic recovery → routes.
	var h http.Handler = mux
	h = httpx.Recover(logger)(h)
	h = httpx.LogRequests(logger)(h)
	h = httpx.WithRequestID(h)
	return h
}

func health(logger *slog.Logger, db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			logger.ErrorContext(ctx, "health: db ping failed", "err", err)
			httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error", "db": "down"})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": "ok"})
	}
}
