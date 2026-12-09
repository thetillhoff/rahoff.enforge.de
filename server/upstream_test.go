package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
)

func publicApp(t *testing.T) *App {
	t.Helper()
	a, err := newAppWithStore(Config{Origin: "https://rahoff.example", ContactEmail: "x@y.de", IPHashKey: []byte("k")}, newTestStore(t))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// The values are the shape that the gateway sends: it appends the real sender last.
func TestOnlyCloudflareReachesThePublicSite(t *testing.T) {
	a := publicApp(t)
	for name, tc := range map[string]struct {
		forwarded []string
		path      string
		want      int
	}{
		"through Cloudflare":              {[]string{"198.51.100.77,2001:db8::5,162.159.121.60"}, "/", 200},
		"through Cloudflare, IPv6":        {[]string{"198.51.100.7, 2606:4700:10::1"}, "/", 200},
		"directly":                        {[]string{"188.195.167.231"}, "/", 403},
		"directly with a forged entry":    {[]string{"162.159.121.60,188.195.167.231"}, "/", 403},
		"a second header line is last":    {[]string{"162.159.121.60", "188.195.167.231"}, "/", 403},
		"no header":                       {nil, "/", 403},
		"the health check of the kubelet": {nil, "/healthz", 200},
		"sign-in calls too":               {[]string{"188.195.167.231"}, "/anmelden", 403},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		for _, v := range tc.forwarded {
			req.Header.Add("X-Forwarded-For", v)
		}
		rec := httptest.NewRecorder()
		a.routes().ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: %d, want %d", name, rec.Code, tc.want)
		}
	}
}

func TestALocalOriginNeedsNoProxy(t *testing.T) {
	if rec := get(newAuthApp(t), "/"); rec.Code != 200 {
		t.Fatalf("%d", rec.Code)
	}
}

func TestRemovingAPasskeyEndsItsSignIns(t *testing.T) {
	m := newAdmin(t)
	second := m.addPasskey(t)
	withSecond := sessionFromResponse(login(t, m.a, second))
	withFirst := sessionFromResponse(login(t, m.a, m.key))
	keys := m.account(t).Passkeys
	path := fmt.Sprintf("/api/account/passkeys/%d", keys[1].ID)
	if rec := m.gated(t, "DELETE", path, "passkey.remove", fmt.Sprint(keys[1].ID)); rec.Code != 200 {
		t.Fatalf("remove: %d %s", rec.Code, rec.Body)
	}
	if rec := get(m.a, "/api/account", withSecond); rec.Code != 401 {
		t.Errorf("the sign-in with the removed passkey: %d", rec.Code)
	}
	if rec := get(m.a, "/api/account", withFirst); rec.Code != 200 {
		t.Errorf("a sign-in with the other passkey: %d", rec.Code)
	}
}

func TestTheAccountListsThePasskeyOfThisSignIn(t *testing.T) {
	m := newAdmin(t)
	m.addPasskey(t)
	rec := get(m.a, "/api/account", m.cookie)
	var v struct {
		Passkeys []struct{ Current bool }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Passkeys) != 2 || !v.Passkeys[0].Current || v.Passkeys[1].Current {
		t.Fatalf("%+v", v.Passkeys)
	}
}
