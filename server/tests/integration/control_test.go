package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// IT-CONTROL-01
func TestITChannelAliasCRUD(t *testing.T) {
	h := startHarness(t, "http://example.invalid", nil, nil)
	tok := login(t, h.URL, "admin", "admin-demo")

	res := doJSON(t, http.MethodPost, h.URL+"/api/admin/channels", tok,
		`{"id":"c2","name":"Two","provider":"openai","base_url":"http://y","api_key":"s","weight":1,"enabled":true}`)
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("create channel %d", res.StatusCode)
	}

	res2 := doJSON(t, http.MethodPost, h.URL+"/api/admin/model-aliases", tok,
		`{"alias":"gpt-x","channel_ids":["c1","c2"],"description":"x"}`)
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("alias %d", res2.StatusCode)
	}

	res3 := doJSON(t, http.MethodDelete, h.URL+"/api/admin/model-aliases/gpt-x", tok, "")
	defer res3.Body.Close()
	if res3.StatusCode != 200 {
		t.Fatalf("del alias %d", res3.StatusCode)
	}

	res4 := doJSON(t, http.MethodDelete, h.URL+"/api/admin/channels/c2", tok, "")
	defer res4.Body.Close()
	if res4.StatusCode != 200 {
		t.Fatalf("del channel %d", res4.StatusCode)
	}
}

// IT-CONTROL-02
func TestITWalletRedeem(t *testing.T) {
	h := startHarness(t, "http://example.invalid", nil, nil)
	admin := login(t, h.URL, "admin", "admin-demo")
	res := doJSON(t, http.MethodPost, h.URL+"/api/admin/redeem-codes", admin,
		`{"amount_micro":2000000,"count":1,"currency":"USD"}`)
	defer res.Body.Close()
	if res.StatusCode != 201 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("codes %d %s", res.StatusCode, b)
	}
	var codes []map[string]any
	_ = json.NewDecoder(res.Body).Decode(&codes)
	code := codes[0]["code"].(string)

	user := login(t, h.URL, "tenant", "tenant-demo")
	res2 := doJSON(t, http.MethodPost, h.URL+"/api/tenant/wallet/redeem", user, `{"code":"`+code+`"}`)
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		b, _ := io.ReadAll(res2.Body)
		t.Fatalf("redeem %d %s", res2.StatusCode, b)
	}
	u, _ := h.Users.GetByUsername("tenant")
	if u.BalanceMicro < 2_000_000 {
		t.Fatalf("balance=%d want at least +2e6 from redeem", u.BalanceMicro)
	}
}

// IT-CONTROL-03
func TestITMetrics(t *testing.T) {
	h := startHarness(t, "http://example.invalid", nil, nil)
	res, err := http.Get(h.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%d", res.StatusCode)
	}
	b, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(b), "aigw_") && !strings.Contains(string(b), "go_") {
		t.Fatalf("unexpected metrics body prefix len=%d", len(b))
	}
}
