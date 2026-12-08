package main

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func attempt(a *App, address, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("CF-Connecting-IP", address)
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, req)
	return rec
}

func TestThreeRefusedAttemptsBlockOneAddressForTenMinutes(t *testing.T) {
	a := newAuthApp(t)
	a.failures.limit = 3
	now := time.Now().Truncate(failureWindow)
	a.store.now = func() time.Time { return now }
	bad := func(address string) int {
		return attempt(a, address, "/api/webauthn/register/begin", `{"token":"wrong"}`).Code
	}
	for _, address := range []string{"203.0.113.7", "2001:db8:1:2::1"} {
		for i := range 3 {
			if code := bad(address); code != 400 {
				t.Fatalf("%s attempt %d: %d", address, i+1, code)
			}
		}
		if code := bad(address); code != 429 {
			t.Errorf("%s fourth attempt: %d", address, code)
		}
	}
	if code := bad("2001:db8:1:2:ffff::9"); code != 429 {
		t.Errorf("another address of the same /64: %d", code)
	}
	if code := bad("2001:db8:1:3::1"); code != 400 {
		t.Errorf("another network: %d", code)
	}
	if code := bad("203.0.113.8"); code != 400 {
		t.Errorf("another IPv4 address: %d", code)
	}
	now = now.Add(failureWindow)
	if code := bad("203.0.113.7"); code != 400 {
		t.Errorf("after ten minutes: %d", code)
	}
}

func TestSuccessfulSignInsAreNotCountedAsAttempts(t *testing.T) {
	a := newAuthApp(t)
	a.failures.limit = 3
	k, _ := enrol(t, a, "editor")
	for i := range 6 {
		if rec := login(t, a, k); rec.Code != 200 {
			t.Fatalf("sign-in %d: %d %s", i+1, rec.Code, rec.Body)
		}
	}
}

func TestAPINOrFingerprintIsRequired(t *testing.T) {
	a := newAuthApp(t)
	k, c := enrol(t, a, "editor")
	token, _ := a.store.createInvite(bg, "other")
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"sign-in":  post(a, "/api/webauthn/login/begin", `{}`),
		"register": post(a, "/api/webauthn/register/begin", `{"token":"`+token+`"}`),
		"confirm":  send(a, "POST", "/api/webauthn/confirm", `{"action":"x","target":""}`, c),
	} {
		if !strings.Contains(rec.Body.String(), `"userVerification":"required"`) {
			t.Errorf("%s: %s", name, rec.Body)
		}
	}
	k.presenceOnly = true
	if rec := login(t, a, k); rec.Code != 401 {
		t.Errorf("sign-in without user verification: %d", rec.Code)
	}
}

func TestCookiesCarryTheHostPrefix(t *testing.T) {
	a := newAuthApp(t)
	begin := post(a, "/api/webauthn/login/begin", `{}`)
	token, _ := a.store.createInvite(bg, "editor")
	_, done := redeem(t, a, token)
	for _, c := range append(begin.Result().Cookies(), done.Result().Cookies()...) {
		if !strings.HasPrefix(c.Name, "__Host-") || !c.Secure || c.Path != "/" || c.Domain != "" || !c.HttpOnly {
			t.Errorf("cookie %+v", c)
		}
	}
}

func TestTheFirstPasskeyGetsTheChosenName(t *testing.T) {
	a := newAuthApp(t)
	token, _ := a.store.createInvite(bg, "editor")
	k := newSoftKey(t)
	begin := post(a, "/api/webauthn/register/begin", `{"token":"`+token+`","name":"  Werkstatt   Tablet "}`)
	done := post(a, "/api/webauthn/register/finish", k.create(t, options(t, begin)), begin.Result().Cookies()...)
	m := admin{a, k, sessionFromResponse(done)}
	if got := m.account(t).Passkeys[0].Name; got != "Werkstatt Tablet" {
		t.Errorf("name %q", got)
	}
	page := get(a, "/einladung")
	if !strings.Contains(page.Body.String(), `id="passkey-name"`) {
		t.Error("the setup page asks for no name")
	}
	long := post(a, "/api/webauthn/register/begin", `{"token":"`+token+`","name":"`+strings.Repeat("a", 61)+`"}`)
	if long.Code != 400 {
		t.Errorf("a name of 61 characters: %d", long.Code)
	}
}

func TestAnInviteForTheOwnNameIsRefused(t *testing.T) {
	m := newAdmin(t)
	rec := m.invite(t, "EDITOR")
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "Mein Konto") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestUserNamesHaveAtMostFortyCharacters(t *testing.T) {
	m := newAdmin(t)
	if rec := m.invite(t, strings.Repeat("ä", 40)); rec.Code != 200 {
		t.Errorf("40 characters: %d %s", rec.Code, rec.Body)
	}
	if rec := m.invite(t, strings.Repeat("ä", 41)); rec.Code != 400 {
		t.Errorf("41 characters: %d", rec.Code)
	}
	if _, err := m.a.store.createInvite(bg, strings.Repeat("a", 41)); err == nil {
		t.Error("the command line accepts 41 characters")
	}
}

func TestViewsCountTheIPVersion(t *testing.T) {
	a := newAuthApp(t)
	for _, address := range []string{"203.0.113.7", "2001:db8::1", "2001:db8::2", "::ffff:203.0.113.9"} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("CF-Connecting-IP", address)
		req.Header.Set("User-Agent", "Mozilla/5.0 Firefox/150")
		a.routes().ServeHTTP(httptest.NewRecorder(), req)
	}
	rep, err := a.store.statsReport(bg, 7)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(rep.IPVersions); got != "[{IPv4 2} {IPv6 2}]" {
		t.Errorf("versions: %s", got)
	}
}

func TestADraftBelongsToOneSignIn(t *testing.T) {
	m := newAdmin(t)
	first := get(m.a, "/", m.cookie).Body.String()
	second := get(m.a, "/", sessionFromResponse(login(t, m.a, m.key))).Body.String()
	key := func(page string) string {
		_, rest, _ := strings.Cut(page, `data-session="`)
		v, _, _ := strings.Cut(rest, `"`)
		return v
	}
	if key(first) == "" || key(first) == key(second) {
		t.Errorf("draft keys %q and %q", key(first), key(second))
	}
}

// The header can be forged by a caller who bypasses the proxy: only an address becomes a key.
func TestAForgedAddressHeaderIsNotStored(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("CF-Connecting-IP", strings.Repeat("x", 100000))
	if got := clientIP(req); got != "192.0.2.1" {
		t.Errorf("key of %d characters", len(got))
	}
}
