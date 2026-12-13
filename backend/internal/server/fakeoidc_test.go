package server_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

// fakeOIDC is a minimal OpenID provider that stands in for Google in tests:
// discovery, JWKS and a token endpoint that enforces PKCE and signs ID tokens.
type fakeOIDC struct {
	*httptest.Server
	key          *rsa.PrivateKey
	clientID     string
	clientSecret string
	redirectURL  string

	mu     sync.Mutex
	grants map[string]fakeGrant // authorization code → grant
}

type fakeGrant struct {
	challenge string
	claims    map[string]any
}

func newFakeOIDC(t *testing.T, clientID, clientSecret, redirectURL string) *fakeOIDC {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	f := &fakeOIDC{
		key:          key,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		grants:       map[string]fakeGrant{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", f.discovery)
	mux.HandleFunc("GET /jwks", f.jwks)
	mux.HandleFunc("POST /token", f.token)
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

func (f *fakeOIDC) discovery(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                f.URL,
		"authorization_endpoint":                f.URL + "/authorize",
		"token_endpoint":                        f.URL + "/token",
		"jwks_uri":                              f.URL + "/jwks",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
	})
}

func (f *fakeOIDC) jwks(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
		Key: &f.key.PublicKey, KeyID: "test", Algorithm: string(jose.RS256), Use: "sig",
	}}})
}

// authorize plays the part of the user consenting on Google's page. It checks
// the authorization request the way Google would and returns the code Google
// would append to the callback URL. claims become the ID token's claims;
// "nonce" defaults to the nonce from the request.
func (f *fakeOIDC) authorize(t *testing.T, authURL string, claims map[string]any) string {
	t.Helper()
	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}
	if got, want := u.Scheme+"://"+u.Host+u.Path, f.URL+"/authorize"; got != want {
		t.Fatalf("authorization endpoint = %s, want %s", got, want)
	}
	q := u.Query()
	checks := map[string]string{
		"client_id":             f.clientID,
		"redirect_uri":          f.redirectURL,
		"response_type":         "code",
		"code_challenge_method": "S256",
	}
	for k, want := range checks {
		if got := q.Get(k); got != want {
			t.Errorf("auth request %s = %q, want %q", k, got, want)
		}
	}
	if !slices.Contains(strings.Fields(q.Get("scope")), "openid") {
		t.Errorf("auth request scope = %q, want openid", q.Get("scope"))
	}
	for _, k := range []string{"state", "nonce", "code_challenge"} {
		if q.Get(k) == "" {
			t.Errorf("auth request is missing %s", k)
		}
	}

	all := map[string]any{"nonce": q.Get("nonce")}
	for k, v := range claims {
		all[k] = v
	}
	code := rand.Text()
	f.mu.Lock()
	f.grants[code] = fakeGrant{challenge: q.Get("code_challenge"), claims: all}
	f.mu.Unlock()
	return code
}

func (f *fakeOIDC) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		tokenError(w, "invalid_request")
		return
	}
	id, secret, ok := r.BasicAuth()
	if !ok {
		id, secret = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	}
	if id != f.clientID || secret != f.clientSecret {
		tokenError(w, "invalid_client")
		return
	}
	if r.PostForm.Get("grant_type") != "authorization_code" || r.PostForm.Get("redirect_uri") != f.redirectURL {
		tokenError(w, "invalid_request")
		return
	}

	f.mu.Lock()
	code := r.PostForm.Get("code")
	grant, ok := f.grants[code]
	delete(f.grants, code) // codes are single-use
	f.mu.Unlock()
	if !ok {
		tokenError(w, "invalid_grant")
		return
	}
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if base64.RawURLEncoding.EncodeToString(sum[:]) != grant.challenge {
		tokenError(w, "invalid_grant") // PKCE check failed
		return
	}

	now := time.Now()
	claims := map[string]any{
		"iss": f.URL,
		"aud": f.clientID,
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	}
	for k, v := range grant.claims {
		claims[k] = v
	}
	idToken, err := f.sign(claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": "fake-access-token",
		"token_type":   "Bearer",
		"expires_in":   3600,
		"id_token":     idToken,
	})
}

func (f *fakeOIDC) sign(claims map[string]any) (string, error) {
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: f.key, KeyID: "test"}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	jws, err := signer.Sign(payload)
	if err != nil {
		return "", err
	}
	return jws.CompactSerialize()
}

func tokenError(w http.ResponseWriter, code string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": code})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
