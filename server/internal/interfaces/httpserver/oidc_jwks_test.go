package httpserver

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
)

func TestOIDCCallbackJWKSVerified(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	kid := "test-key"
	jwks := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
		Key:       key.Public(),
		KeyID:     kid,
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}}}

	mux := http.NewServeMux()
	var issuer string
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                 issuer,
			"authorization_endpoint": issuer + "/authorize",
			"token_endpoint":         issuer + "/token",
			"jwks_uri":               issuer + "/jwks",
			"userinfo_endpoint":      issuer + "/userinfo",
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jwks)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("code") != "good" {
			http.Error(w, "bad code", 400)
			return
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", kid))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		now := time.Now()
		raw, err := jwt.Signed(signer).Claims(jwt.Claims{
			Issuer:   issuer,
			Subject:  "sub1",
			Audience: jwt.Audience{"aigw-test"},
			IssuedAt: jwt.NewNumericDate(now),
			Expiry:   jwt.NewNumericDate(now.Add(time.Hour)),
		}).Claims(map[string]any{"email": "jwks@example.com", "name": "JWKS User"}).Serialize()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at",
			"token_type":   "Bearer",
			"expires_in":   3600,
			"id_token":     raw,
		})
	})
	idp := httptest.NewServer(mux)
	defer idp.Close()
	issuer = idp.URL

	cfg := &conf.File{
		Auth: conf.Auth{
			AllowRegister: true,
			OIDC: conf.OIDC{
				Issuer:       issuer,
				ClientID:     "aigw-test",
				ClientSecret: "secret",
				RedirectURL:  "http://localhost/callback",
			},
		},
	}
	users := userstore.NewMemory(cfg)
	store := controlstore.NewMemory(cfg, nil, nil)
	ctrl := control.New(store, nil, cfg.DomainPriceBook())
	ctrl.SetUsers(users)
	srv := New(nil, nil, nil, nil, ctrl, nil)
	o := cfg.Auth.OIDC
	srv.SetOIDC(&o)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/auth/oidc/callback?code=good")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var body map[string]any
		_ = json.NewDecoder(res.Body).Decode(&body)
		t.Fatalf("status %d body=%v", res.StatusCode, body)
	}
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["username"] == nil {
		t.Fatalf("expected session user: %v", out)
	}
}

func TestOIDCRejectsUnsignedClaims(t *testing.T) {
	mux := http.NewServeMux()
	var issuer string
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                 issuer,
			"authorization_endpoint": issuer + "/authorize",
			"token_endpoint":         issuer + "/token",
			"jwks_uri":               issuer + "/jwks",
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"x@y.z"}`))
		fake := "eyJhbGciOiJub25lIn0." + payload + "."
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "id_token": fake})
	})
	idp := httptest.NewServer(mux)
	defer idp.Close()
	issuer = idp.URL

	cfg := &conf.File{Auth: conf.Auth{OIDC: conf.OIDC{Issuer: issuer, ClientID: "c", ClientSecret: "s", RedirectURL: "http://x"}}}
	users := userstore.NewMemory(cfg)
	store := controlstore.NewMemory(cfg, nil, nil)
	ctrl := control.New(store, nil, cfg.DomainPriceBook())
	ctrl.SetUsers(users)
	srv := New(nil, nil, nil, nil, ctrl, nil)
	o := cfg.Auth.OIDC
	srv.SetOIDC(&o)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/auth/oidc/callback?code=x")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode == 200 {
		t.Fatal("expected reject of unverifiable id_token")
	}
}
