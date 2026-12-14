// Package server wires routes and middleware into a single http.Handler.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/letranquanghuy/english-app/backend/internal/api"
	"github.com/letranquanghuy/english-app/backend/internal/auth"
	"github.com/letranquanghuy/english-app/backend/internal/dictation"
	"github.com/letranquanghuy/english-app/backend/internal/grammar"
	"github.com/letranquanghuy/english-app/backend/internal/httpx"
	"github.com/letranquanghuy/english-app/backend/internal/vocab"
)

// Pinger is the part of the database pool the health check needs.
type Pinger interface {
	Ping(ctx context.Context) error
}

// apiHandler implements api.StrictServerInterface by embedding one handler
// per feature; a new feature is added here. The aliases
// give each embedded field its own name (all the types are called Handler).
type apiHandler struct {
	*authAPI
	*vocabAPI
	*grammarAPI
	*dictationAPI
}

type (
	authAPI      = auth.Handler
	vocabAPI     = vocab.Handler
	grammarAPI   = grammar.Handler
	dictationAPI = dictation.Handler
)

// New returns the root handler with all routes and middleware.
func New(logger *slog.Logger, db Pinger, authHandler *auth.Handler, vocabHandler *vocab.Handler, grammarHandler *grammar.Handler, dictationHandler *dictation.Handler) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load openapi spec: %w", err)
	}
	spec.Servers = nil // match routes by path only, whatever the host

	badRequest := func(w http.ResponseWriter, _ *http.Request, err error) {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
	}
	strict := api.NewStrictHandlerWithOptions(apiHandler{authHandler, vocabHandler, grammarHandler, dictationHandler}, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: badRequest,
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			internalError(logger, w, r, err)
		},
	})
	routes := api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:       http.NewServeMux(),
		Middlewares:      []api.MiddlewareFunc{requireAuthWhereSpecSays(spec, authHandler.RequireAuth)},
		ErrorHandlerFunc: badRequest,
	})
	validate := nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
		// Authentication is done by RequireAuth, which also loads the user.
		Options:              openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		ErrorHandlerWithOpts: validationError(logger),
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(logger, db))
	mux.Handle("/api/v1/", validate(routes))

	// Outermost first: request ID → logging → panic recovery → routes.
	var h http.Handler = mux
	h = httpx.Recover(logger)(h)
	h = httpx.LogRequests(logger)(h)
	h = httpx.WithRequestID(h)
	return h, nil
}

// requireAuthWhereSpecSays applies requireAuth to every operation that
// declares `security` in the spec, so the spec decides what is protected.
// It runs inside the router, where r.Pattern is "METHOD /path".
func requireAuthWhereSpecSays(spec *openapi3.T, requireAuth api.MiddlewareFunc) api.MiddlewareFunc {
	secured := map[string]bool{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			security := spec.Security
			if op.Security != nil {
				security = *op.Security
			}
			if len(security) > 0 {
				secured[method+" "+path] = true
			}
		}
	}
	return func(next http.Handler) http.Handler {
		protected := requireAuth(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if secured[r.Pattern] {
				protected.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// validationError turns kin-openapi validation failures into API errors.
func validationError(logger *slog.Logger) nethttpmiddleware.ErrorHandlerWithOpts {
	return func(_ context.Context, err error, w http.ResponseWriter, r *http.Request, opts nethttpmiddleware.ErrorHandlerOpts) {
		switch {
		case errors.Is(err, routers.ErrMethodNotAllowed):
			httpx.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		case opts.StatusCode == http.StatusNotFound:
			httpx.WriteError(w, http.StatusNotFound, "not_found", "not found")
		case opts.StatusCode == http.StatusBadRequest:
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		default:
			internalError(logger, w, r, err)
		}
	}
}

func internalError(logger *slog.Logger, w http.ResponseWriter, r *http.Request, err error) {
	logger.ErrorContext(r.Context(), "request failed", "err", err,
		"request_id", httpx.RequestID(r.Context()))
	httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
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
