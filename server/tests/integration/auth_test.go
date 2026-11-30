package integration_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

// IT-AUTH-01
func TestITAuthLoginRegister(t *testing.T) {
	h := startHarness(t, "http://example.invalid", nil, nil)
	res, err := http.Post(h.URL+"/api/auth/register", "application/json",
		bytes.NewBufferString(`{"username":"carol","password":"secret12","display_name":"C"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("register %d %s", res.StatusCode, b)
	}
	_ = login(t, h.URL, "carol", "secret12")

	res2, err := http.Post(h.URL+"/api/auth/login", "application/json",
		bytes.NewBufferString(`{"username":"carol","password":"wrong"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 401 {
		t.Fatalf("want 401 got %d", res2.StatusCode)
	}
}

// IT-AUTH-02
func TestITEmailVerifyAndOIDCDev(t *testing.T) {
	h := startHarness(t, "http://example.invalid", nil, func(cfg *conf.File) {
		cfg.Auth.RequireEmailVerify = true
		cfg.Auth.ExposeVerifyToken = true
		cfg.Auth.OIDC = conf.OIDC{
			Issuer: "https://idp.example", ClientID: "cli", RedirectURL: "http://localhost/cb",
			AllowDevBypass: true,
		}
	})

	res, err := http.Post(h.URL+"/api/auth/register", "application/json",
		bytes.NewBufferString(`{"username":"dave","password":"secret12","display_name":"D"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body["pending_verification"] != true {
		t.Fatalf("%v", body)
	}
	tok := body["verify_token"].(string)

	resLogin, _ := http.Post(h.URL+"/api/auth/login", "application/json",
		bytes.NewBufferString(`{"username":"dave","password":"secret12"}`))
	defer resLogin.Body.Close()
	if resLogin.StatusCode != 403 {
		t.Fatalf("pending login want 403 got %d", resLogin.StatusCode)
	}

	resV, err := http.Get(h.URL + "/api/auth/verify?token=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	defer resV.Body.Close()
	if resV.StatusCode != 200 {
		t.Fatalf("verify %d", resV.StatusCode)
	}
	_ = login(t, h.URL, "dave", "secret12")

	resOIDC, err := http.Get(h.URL + "/api/auth/oidc/callback?code=dev&email=sso@example.com&name=SSO")
	if err != nil {
		t.Fatal(err)
	}
	defer resOIDC.Body.Close()
	if resOIDC.StatusCode != 200 {
		b, _ := io.ReadAll(resOIDC.Body)
		t.Fatalf("oidc %d %s", resOIDC.StatusCode, b)
	}
}
