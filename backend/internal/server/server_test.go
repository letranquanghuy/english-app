package server_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/letranquanghuy/english-app/backend/internal/auth"
	"github.com/letranquanghuy/english-app/backend/internal/db"
	"github.com/letranquanghuy/english-app/backend/internal/dictation"
	"github.com/letranquanghuy/english-app/backend/internal/grammar"
	"github.com/letranquanghuy/english-app/backend/internal/server"
	"github.com/letranquanghuy/english-app/backend/internal/vocab"
)

const (
	clientID     = "test-client-id"
	clientSecret = "test-client-secret"
	redirectURL  = "https://api.example.test/api/v1/auth/google/callback"
	appURL       = "https://app.example.test/"
)

// pool is a real Postgres (testcontainers), migrated once and shared by all tests.
var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	code, err := runTests(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}

func runTests(m *testing.M) (int, error) {
	ctx := context.Background()
	ctr, err := postgres.Run(ctx, "postgres:19-alpine", postgres.BasicWaitStrategies())
	defer func() { _ = testcontainers.TerminateContainer(ctr) }()
	if err != nil {
		return 0, fmt.Errorf("start postgres: %w", err)
	}
	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return 0, fmt.Errorf("connection string: %w", err)
	}
	pool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		return 0, fmt.Errorf("create pool: %w", err)
	}
	defer pool.Close()

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()
	migrations, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS("../../db/migrations"))
	if err != nil {
		return 0, fmt.Errorf("goose provider: %w", err)
	}
	if _, err := migrations.Up(ctx); err != nil {
		return 0, fmt.Errorf("migrate: %w", err)
	}
	if err := seedVocab(ctx); err != nil {
		return 0, err
	}
	if err := seedGrammar(ctx); err != nil {
		return 0, err
	}
	if err := seedDictation(ctx); err != nil {
		return 0, err
	}
	return m.Run(), nil
}

// seedVocab loads the real sample content, the same way cmd/seed does.
func seedVocab(ctx context.Context) error {
	f, err := os.Open("../../../content/vocab/sample.json")
	if err != nil {
		return fmt.Errorf("open sample vocab: %w", err)
	}
	defer func() { _ = f.Close() }()
	words, err := vocab.ReadSeedFile(f)
	if err != nil {
		return fmt.Errorf("read sample vocab: %w", err)
	}
	if err := vocab.UpsertWords(ctx, pool, words); err != nil {
		return fmt.Errorf("seed sample vocab: %w", err)
	}
	return nil
}

// seedGrammar loads the real grammar content, the same way cmd/seed does.
func seedGrammar(ctx context.Context) error {
	for _, slug := range grammarTopics {
		f, err := os.Open("../../../content/grammar/" + slug + ".json") //nolint:gosec // fixed test content
		if err != nil {
			return fmt.Errorf("open grammar topic: %w", err)
		}
		topic, err := grammar.ReadSeedFile(f)
		_ = f.Close()
		if err != nil {
			return fmt.Errorf("read grammar topic %s: %w", slug, err)
		}
		if err := grammar.UpsertTopic(ctx, pool, topic); err != nil {
			return fmt.Errorf("seed grammar topic %s: %w", slug, err)
		}
	}
	return nil
}

// seedDictation loads the real dictation content, the same way cmd/seed does.
func seedDictation(ctx context.Context) error {
	f, err := os.Open("../../../content/dictation/sample.json")
	if err != nil {
		return fmt.Errorf("open dictation: %w", err)
	}
	defer func() { _ = f.Close() }()
	items, err := dictation.ReadSeedFile(f)
	if err != nil {
		return fmt.Errorf("read dictation: %w", err)
	}
	if err := dictation.UpsertItems(ctx, pool, items); err != nil {
		return fmt.Errorf("seed dictation: %w", err)
	}
	return nil
}

// testEnv is the API server (over TLS, so Secure cookies work) wired to the
// shared database, a fresh fake Google and a fake clock for scheduling.
type testEnv struct {
	api    *httptest.Server
	google *fakeOIDC
	clock  *fakeClock
}

// fakeClock is the "now" the vocab handler sees. It starts at the real time
// and only moves when a test advances it.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	google := newFakeOIDC(t, clientID, clientSecret, redirectURL)
	authHandler, err := auth.New(t.Context(), auth.Config{
		Issuer:       google.URL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		AppURL:       appURL,
	}, db.New(pool), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	clock := &fakeClock{t: time.Now()}
	h, err := server.New(slog.New(slog.DiscardHandler), pool, authHandler, vocab.New(pool, clock.Now), grammar.New(pool), dictation.New(pool))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	api := httptest.NewTLSServer(h)
	t.Cleanup(api.Close)
	return &testEnv{api: api, google: google, clock: clock}
}

// browser returns a client with a cookie jar that does not follow redirects,
// so each step of the flow can be inspected.
func (e *testEnv) browser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return &http.Client{
		Transport:     e.api.Client().Transport,
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// result is a finished response; do() has already read and closed the body.
type result struct {
	req     string // "METHOD /path", for failure messages
	status  int
	header  http.Header
	cookies []*http.Cookie
	body    []byte
}

func do(t *testing.T, c *http.Client, method, url string, cookies ...*http.Cookie) result {
	t.Helper()
	return doJSON(t, c, method, url, "", cookies...)
}

// doJSON is do with a JSON request body (none if body is "").
func doJSON(t *testing.T, c *http.Client, method, url, body string, cookies ...*http.Cookie) result {
	t.Helper()
	var reqBody io.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, reqBody)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return result{
		req:     method + " " + req.URL.Path,
		status:  resp.StatusCode,
		header:  resp.Header,
		cookies: resp.Cookies(),
		body:    respBody,
	}
}

func wantStatus(t *testing.T, r result, want int) {
	t.Helper()
	if r.status != want {
		t.Fatalf("%s: status = %d, want %d; body = %s", r.req, r.status, want, r.body)
	}
}

func wantErrorCode(t *testing.T, body []byte, want string) {
	t.Helper()
	var e struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(body, &e); err != nil {
		t.Fatalf("decode error body %s: %v", body, err)
	}
	if e.Error.Code != want || e.Error.Message == "" {
		t.Errorf("error = %+v, want code %q with a message", e.Error, want)
	}
}

func cookieNamed(r result, name string) *http.Cookie {
	for _, c := range r.cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func wantSafeCookie(t *testing.T, c *http.Cookie, path string) {
	t.Helper()
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != path {
		t.Errorf("cookie %s: HttpOnly=%v Secure=%v SameSite=%v Path=%q; want HttpOnly, Secure, Lax, Path=%q",
			c.Name, c.HttpOnly, c.Secure, c.SameSite, c.Path, path)
	}
}

// startLogin calls the login endpoint and returns Google's authorization URL.
func (e *testEnv) startLogin(t *testing.T, c *http.Client) string {
	t.Helper()
	resp := do(t, c, http.MethodGet, e.api.URL+"/api/v1/auth/google/login")
	wantStatus(t, resp, http.StatusFound)
	flow := cookieNamed(resp, "oauth_flow")
	if flow == nil {
		t.Fatal("login did not set the oauth_flow cookie")
	}
	wantSafeCookie(t, flow, "/api/v1/auth/google/callback")
	return resp.header.Get("Location")
}

// callback simulates Google redirecting the browser back to the API.
func (e *testEnv) callback(t *testing.T, c *http.Client, params url.Values) result {
	t.Helper()
	return do(t, c, http.MethodGet, e.api.URL+"/api/v1/auth/google/callback?"+params.Encode())
}

func stateOf(t *testing.T, authURL string) string {
	t.Helper()
	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}
	return u.Query().Get("state")
}

// signIn runs the whole flow and returns the session cookie.
func (e *testEnv) signIn(t *testing.T, c *http.Client, claims map[string]any) *http.Cookie {
	t.Helper()
	authURL := e.startLogin(t, c)
	code := e.google.authorize(t, authURL, claims)
	resp := e.callback(t, c, url.Values{"code": {code}, "state": {stateOf(t, authURL)}})
	wantStatus(t, resp, http.StatusFound)
	if got := resp.header.Get("Location"); got != appURL {
		t.Errorf("callback redirect = %q, want %q", got, appURL)
	}
	session := cookieNamed(resp, "session")
	if session == nil || session.Value == "" {
		t.Fatal("callback did not set the session cookie")
	}
	wantSafeCookie(t, session, "/")
	if flow := cookieNamed(resp, "oauth_flow"); flow == nil || flow.MaxAge >= 0 {
		t.Errorf("callback did not clear the oauth_flow cookie: %v", flow)
	}
	return session
}

type meBody struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
}

func (e *testEnv) me(t *testing.T, c *http.Client) meBody {
	t.Helper()
	resp := do(t, c, http.MethodGet, e.api.URL+"/api/v1/me")
	wantStatus(t, resp, http.StatusOK)
	var me meBody
	if err := json.Unmarshal(resp.body, &me); err != nil {
		t.Fatalf("decode /me: %v", err)
	}
	return me
}

func TestHealth(t *testing.T) {
	env := newTestEnv(t)
	resp := do(t, env.api.Client(), http.MethodGet, env.api.URL+"/health")
	wantStatus(t, resp, http.StatusOK)
	if resp.header.Get("X-Request-ID") == "" {
		t.Error("missing X-Request-ID header")
	}
	var got map[string]string
	if err := json.Unmarshal(resp.body, &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got["status"] != "ok" || got["db"] != "ok" {
		t.Errorf("body = %v, want status=ok db=ok", got)
	}
}

func TestGoogleSignInFlow(t *testing.T) {
	env := newTestEnv(t)
	c := env.browser(t)
	sub := "sub-" + t.Name()

	session := env.signIn(t, c, map[string]any{
		"sub": sub, "email": "learner@example.com", "name": "Learner", "picture": "https://example.com/a.png",
	})

	me := env.me(t, c)
	want := meBody{ID: me.ID, Email: "learner@example.com", Name: "Learner", AvatarURL: "https://example.com/a.png"}
	if me != want {
		t.Errorf("/me = %+v, want %+v", me, want)
	}

	// The database stores only the SHA-256 of the session token.
	var stored []byte
	err := pool.QueryRow(t.Context(),
		`SELECT s.token_hash FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.google_sub = $1`, sub,
	).Scan(&stored)
	if err != nil {
		t.Fatalf("read session row: %v", err)
	}
	if sum := sha256.Sum256([]byte(session.Value)); !bytes.Equal(stored, sum[:]) {
		t.Error("sessions.token_hash is not the SHA-256 of the cookie value")
	}

	// Signing in again updates the same user instead of creating another.
	env.signIn(t, c, map[string]any{"sub": sub, "email": "new@example.com", "name": "Renamed"})
	again := env.me(t, c)
	if again.ID != me.ID || again.Name != "Renamed" || again.Email != "new@example.com" {
		t.Errorf("after second sign-in /me = %+v, want id %d with updated name and email", again, me.ID)
	}

	// Logout clears the cookie and deletes the session server-side.
	resp := do(t, c, http.MethodPost, env.api.URL+"/api/v1/auth/logout")
	wantStatus(t, resp, http.StatusNoContent)
	if cleared := cookieNamed(resp, "session"); cleared == nil || cleared.MaxAge >= 0 {
		t.Errorf("logout did not clear the session cookie: %v", cleared)
	}
	resp = do(t, c, http.MethodGet, env.api.URL+"/api/v1/me")
	wantStatus(t, resp, http.StatusUnauthorized)

	// The first session (from the first sign-in) still works until its own logout...
	resp = do(t, env.api.Client(), http.MethodGet, env.api.URL+"/api/v1/me", session)
	wantStatus(t, resp, http.StatusOK)
	resp = do(t, env.api.Client(), http.MethodPost, env.api.URL+"/api/v1/auth/logout", session)
	wantStatus(t, resp, http.StatusNoContent)
	// ...and a logged-out token is rejected even if a client kept it.
	resp = do(t, env.api.Client(), http.MethodGet, env.api.URL+"/api/v1/me", session)
	wantStatus(t, resp, http.StatusUnauthorized)
	wantErrorCode(t, resp.body, "unauthenticated")
}

func TestGoogleCallbackRejects(t *testing.T) {
	env := newTestEnv(t)
	claims := map[string]any{"sub": "sub-" + t.Name(), "email": "x@example.com"}

	tests := []struct {
		name string
		// params builds the callback query from Google's authorization URL.
		params   func(t *testing.T, authURL string) url.Values
		noCookie bool // callback from a browser that never started the login
		wantCode string
	}{
		{
			name: "state mismatch",
			params: func(t *testing.T, authURL string) url.Values {
				return url.Values{"code": {env.google.authorize(t, authURL, claims)}, "state": {"forged"}}
			},
			wantCode: "invalid_state",
		},
		{
			name: "no flow cookie",
			params: func(t *testing.T, authURL string) url.Values {
				return url.Values{"code": {env.google.authorize(t, authURL, claims)}, "state": {stateOf(t, authURL)}}
			},
			noCookie: true,
			wantCode: "invalid_state",
		},
		{
			name: "user denied consent",
			params: func(t *testing.T, authURL string) url.Values {
				return url.Values{"error": {"access_denied"}, "state": {stateOf(t, authURL)}}
			},
			wantCode: "google_error",
		},
		{
			name: "unknown code",
			params: func(t *testing.T, authURL string) url.Values {
				return url.Values{"code": {"bogus"}, "state": {stateOf(t, authURL)}}
			},
			wantCode: "invalid_code",
		},
		{
			name: "nonce mismatch",
			params: func(t *testing.T, authURL string) url.Values {
				replayed := map[string]any{"sub": "sub-nonce", "nonce": "from-another-login"}
				return url.Values{"code": {env.google.authorize(t, authURL, replayed)}, "state": {stateOf(t, authURL)}}
			},
			wantCode: "invalid_nonce",
		},
		{
			name: "missing state (rejected by OpenAPI validation)",
			params: func(t *testing.T, authURL string) url.Values {
				return url.Values{"code": {env.google.authorize(t, authURL, claims)}}
			},
			wantCode: "invalid_request",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := env.browser(t)
			authURL := env.startLogin(t, c)
			if tt.noCookie {
				c = env.browser(t)
			}
			resp := env.callback(t, c, tt.params(t, authURL))
			wantStatus(t, resp, http.StatusBadRequest)
			wantErrorCode(t, resp.body, tt.wantCode)
			if cookieNamed(resp, "session") != nil {
				t.Error("a failed callback must not set a session cookie")
			}
		})
	}
}

func TestAPIErrors(t *testing.T) {
	env := newTestEnv(t)
	tests := []struct {
		name, method, path string
		cookie             *http.Cookie
		wantStatus         int
		wantCode           string
	}{
		{"me without session", http.MethodGet, "/api/v1/me", nil, http.StatusUnauthorized, "unauthenticated"},
		{"me with unknown session", http.MethodGet, "/api/v1/me", &http.Cookie{Name: "session", Value: "nope"}, http.StatusUnauthorized, "unauthenticated"}, //nolint:gosec // request cookie: Secure/HttpOnly only apply to Set-Cookie
		{"unknown route", http.MethodGet, "/api/v1/nope", nil, http.StatusNotFound, "not_found"},
		{"wrong method", http.MethodPost, "/api/v1/me", nil, http.StatusMethodNotAllowed, "method_not_allowed"},
		{"vocab due without session", http.MethodGet, "/api/v1/vocab/due", nil, http.StatusUnauthorized, "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cookies []*http.Cookie
			if tt.cookie != nil {
				cookies = append(cookies, tt.cookie)
			}
			resp := do(t, env.api.Client(), tt.method, env.api.URL+tt.path, cookies...)
			wantStatus(t, resp, tt.wantStatus)
			wantErrorCode(t, resp.body, tt.wantCode)
			if ct := resp.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
		})
	}
}
