package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/letranquanghuy/english-app/backend/internal/db"
	"github.com/letranquanghuy/english-app/backend/internal/httpx"
)

type userCtxKey struct{}

// UserFromContext returns the user that RequireAuth stored in ctx.
func UserFromContext(ctx context.Context) (db.User, bool) {
	u, ok := ctx.Value(userCtxKey{}).(db.User)
	return u, ok
}

// RequireAuth answers 401 unless the request carries a valid, unexpired
// session, and stores the signed-in user in the request context.
//
// Today the token comes from the session cookie (web). When the mobile app
// arrives, sessionToken will also accept "Authorization: Bearer <token>".
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := sessionToken(r)
		if token == "" {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Sign in required.")
			return
		}
		row, err := h.queries.GetUserBySessionTokenHash(r.Context(), hashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Session expired. Please sign in again.")
			return
		}
		if err != nil {
			h.logger.ErrorContext(r.Context(), "auth: look up session", "err", err,
				"request_id", httpx.RequestID(r.Context()))
			httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal server error")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userCtxKey{}, row.User)))
	})
}

func sessionToken(r *http.Request) string {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
