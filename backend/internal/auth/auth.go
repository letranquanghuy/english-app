// Package auth implements Google sign-in (OIDC Authorization Code flow with
// state, nonce and PKCE), server-side sessions and the auth middleware.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/letranquanghuy/english-app/backend/internal/api"
	"github.com/letranquanghuy/english-app/backend/internal/db"
)

// GoogleIssuer is Google's OIDC issuer; its discovery document lists the
// authorization, token and key endpoints.
const GoogleIssuer = "https://accounts.google.com"

const (
	sessionCookieName = "session"
	sessionTTL        = 30 * 24 * time.Hour

	// flowCookieName holds "state.nonce.pkceVerifier" between the login
	// redirect and the callback. It is scoped to the callback path.
	flowCookieName = "oauth_flow"
	flowTTL        = 10 * time.Minute
)

// Config configures the Google sign-in flow.
type Config struct {
	Issuer       string // GoogleIssuer in production; a fake provider in tests.
	ClientID     string
	ClientSecret string
	RedirectURL  string // this API's callback URL, as registered with Google
	AppURL       string // where to send the browser after signing in
}

// Handler serves the auth endpoints of the API and provides RequireAuth.
type Handler struct {
	queries      *db.Queries
	oauth        oauth2.Config
	idTokens     *oidc.IDTokenVerifier
	appURL       string
	callbackPath string
	logger       *slog.Logger
}

// New fetches the provider's OIDC discovery document and returns a Handler.
func New(ctx context.Context, cfg Config, queries *db.Queries, logger *slog.Logger) (*Handler, error) {
	redirect, err := url.Parse(cfg.RedirectURL)
	if err != nil {
		return nil, fmt.Errorf("parse redirect url: %w", err)
	}
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}
	return &Handler{
		queries: queries,
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		idTokens:     provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		appURL:       cfg.AppURL,
		callbackPath: redirect.Path,
		logger:       logger,
	}, nil
}

// GoogleLogin redirects to Google with fresh state, nonce and PKCE challenge,
// and remembers them in the flow cookie.
func (h *Handler) GoogleLogin(_ context.Context, _ api.GoogleLoginRequestObject) (api.GoogleLoginResponseObject, error) {
	state, nonce, verifier := rand.Text(), rand.Text(), oauth2.GenerateVerifier()
	location := h.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	flow := newCookie(flowCookieName, state+"."+nonce+"."+verifier, h.callbackPath, flowTTL)
	return redirect{location: location, cookies: []*http.Cookie{flow}}, nil
}

// GoogleCallback finishes sign-in: check state, exchange the code (with the
// PKCE verifier), verify the ID token and nonce, upsert the user, start a session.
func (h *Handler) GoogleCallback(ctx context.Context, req api.GoogleCallbackRequestObject) (api.GoogleCallbackResponseObject, error) {
	p := req.Params

	state, nonce, verifier, ok := parseFlowCookie(p.OauthFlow)
	if !ok || !equal(state, p.State) {
		return badRequest("invalid_state", "Sign-in expired or did not start here. Please try again."), nil
	}
	if p.Error != nil {
		return badRequest("google_error", "Google sign-in failed: "+*p.Error), nil
	}
	if p.Code == nil {
		return badRequest("missing_code", "Google did not return an authorization code."), nil
	}

	token, err := h.oauth.Exchange(ctx, *p.Code, oauth2.VerifierOption(verifier))
	if err != nil {
		if _, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
			// Google rejected the code: reused, expired, or wrong PKCE verifier.
			h.logger.WarnContext(ctx, "auth: code exchange rejected", "err", err)
			return badRequest("invalid_code", "Sign-in code was rejected. Please try again."), nil
		}
		return nil, fmt.Errorf("exchange code: %w", err)
	}
	rawIDToken, _ := token.Extra("id_token").(string)
	if rawIDToken == "" {
		return nil, errors.New("token response has no id_token")
	}
	// Checks signature, issuer, audience (our client ID) and expiry.
	idToken, err := h.idTokens.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verify id token: %w", err)
	}
	if !equal(idToken.Nonce, nonce) {
		return badRequest("invalid_nonce", "Sign-in response does not match this sign-in. Please try again."), nil
	}
	var claims struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("decode id token claims: %w", err)
	}

	user, err := h.queries.UpsertUserByGoogleSub(ctx, db.UpsertUserByGoogleSubParams{
		GoogleSub: idToken.Subject,
		Email:     claims.Email,
		Name:      claims.Name,
		AvatarURL: claims.Picture,
	})
	if err != nil {
		return nil, fmt.Errorf("upsert user: %w", err)
	}

	sessionToken := rand.Text()
	err = h.queries.CreateSession(ctx, db.CreateSessionParams{
		UserID:    user.ID,
		TokenHash: hashToken(sessionToken),
		ExpiresAt: time.Now().Add(sessionTTL),
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return redirect{location: h.appURL, cookies: []*http.Cookie{
		newCookie(sessionCookieName, sessionToken, "/", sessionTTL),
		newCookie(flowCookieName, "", h.callbackPath, 0), // flow is single-use
	}}, nil
}

// Logout deletes the current session, if any, and clears the cookie.
func (h *Handler) Logout(ctx context.Context, req api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	if token := req.Params.Session; token != nil && *token != "" {
		if err := h.queries.DeleteSessionByTokenHash(ctx, hashToken(*token)); err != nil {
			return nil, fmt.Errorf("delete session: %w", err)
		}
	}
	return loggedOut{cookie: newCookie(sessionCookieName, "", "/", 0)}, nil
}

// GetMe returns the user that RequireAuth put in the context.
func (h *Handler) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	u, ok := UserFromContext(ctx)
	if !ok {
		return api.GetMe401JSONResponse{ErrorJSONResponse: apiError("unauthenticated", "Sign in required.")}, nil
	}
	return api.GetMe200JSONResponse{Id: u.ID, Email: u.Email, Name: u.Name, AvatarUrl: u.AvatarURL}, nil
}

// hashToken is what the sessions table stores instead of the raw token.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func equal(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func parseFlowCookie(v *string) (state, nonce, verifier string, ok bool) {
	if v == nil {
		return "", "", "", false
	}
	parts := strings.Split(*v, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", false
	}
	return parts[0], parts[1], parts[2], true
}

// newCookie returns an HttpOnly, Secure, SameSite=Lax cookie.
// maxAge 0 deletes the cookie.
func newCookie(name, value, path string, maxAge time.Duration) *http.Cookie {
	c := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	if maxAge <= 0 {
		c.MaxAge = -1
	}
	return c
}

func apiError(code, message string) api.ErrorJSONResponse {
	var e api.ErrorJSONResponse
	e.Error.Code = code
	e.Error.Message = message
	return e
}

func badRequest(code, message string) api.GoogleCallback400JSONResponse {
	return api.GoogleCallback400JSONResponse{ErrorJSONResponse: apiError(code, message)}
}

// redirect is a 302 that also sets cookies. The generated api.RedirectResponse
// sets each header once, but the callback must set two cookies.
type redirect struct {
	location string
	cookies  []*http.Cookie
}

func (r redirect) write(w http.ResponseWriter) {
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
}

func (r redirect) VisitGoogleLoginResponse(w http.ResponseWriter) error {
	r.write(w)
	return api.GoogleLogin302Response{Headers: api.RedirectResponseHeaders{Location: r.location}}.VisitGoogleLoginResponse(w)
}

func (r redirect) VisitGoogleCallbackResponse(w http.ResponseWriter) error {
	r.write(w)
	return api.GoogleCallback302Response{Headers: api.RedirectResponseHeaders{Location: r.location}}.VisitGoogleCallbackResponse(w)
}

// loggedOut is a 204 that clears the session cookie.
type loggedOut struct{ cookie *http.Cookie }

func (l loggedOut) VisitLogoutResponse(w http.ResponseWriter) error {
	http.SetCookie(w, l.cookie)
	return api.Logout204Response{}.VisitLogoutResponse(w)
}
