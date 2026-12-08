package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func send(a *App, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, req)
	return rec
}

// admin is a logged-in user who can confirm actions with the passkey.
type admin struct {
	a      *App
	key    *softKey
	cookie *http.Cookie
}

func newAdmin(t *testing.T) admin {
	t.Helper()
	a := newAuthApp(t)
	k, c := enrol(t, a, "editor")
	return admin{a, k, c}
}

// confirmation runs the passkey prompt for one action and returns the signed answer and its cookies.
func (m admin) confirmation(t *testing.T, action, target string) (string, []*http.Cookie) {
	t.Helper()
	begin := send(m.a, "POST", "/api/webauthn/confirm", fmt.Sprintf(`{"action":%q,"target":%q}`, action, target), m.cookie)
	var cookies []*http.Cookie
	for _, c := range begin.Result().Cookies() {
		if c.Name == ceremonyCookie { // the answer also renews the session cookie
			cookies = append(cookies, c)
		}
	}
	return m.key.get(t, options(t, begin)), append(cookies, m.cookie)
}

func (m admin) invite(t *testing.T, name string) *httptest.ResponseRecorder {
	t.Helper()
	signed, cookies := m.confirmation(t, "invite", strings.TrimSpace(name))
	return send(m.a, "POST", "/api/users/invite", fmt.Sprintf(`{"name":%q,"passkey":%s}`, name, signed), cookies...)
}

func (m admin) act(t *testing.T, action string, id int64) *httptest.ResponseRecorder {
	t.Helper()
	signed, cookies := m.confirmation(t, action, fmt.Sprint(id))
	method, path := "POST", fmt.Sprintf("/api/users/%d/%s", id, action)
	if action == "remove" {
		method, path = "DELETE", fmt.Sprintf("/api/users/%d", id)
	}
	return send(m.a, method, path, `{"passkey":`+signed+`}`, cookies...)
}

type userRow struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
	Self  bool   `json:"self"`
}

func (m admin) users(t *testing.T) map[string]userRow {
	t.Helper()
	rec := get(m.a, "/api/users", m.cookie)
	var out struct{ Users []userRow }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); rec.Code != 200 || err != nil {
		t.Fatalf("list: %d %v %s", rec.Code, err, rec.Body)
	}
	rows := map[string]userRow{}
	for _, u := range out.Users {
		rows[u.Name] = u
	}
	return rows
}

func inviteToken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct{ URL string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	token, ok := strings.CutPrefix(out.URL, "http://localhost:8080/einladung#")
	if rec.Code != 200 || !ok {
		t.Fatalf("no link: %d %s", rec.Code, rec.Body)
	}
	return token
}

// person enrols a second user and returns their row, passkey and session.
func (m admin) person(t *testing.T, name string) (userRow, *softKey, *http.Cookie) {
	t.Helper()
	k, c := enrol(t, m.a, name)
	return m.users(t)[name], k, c
}

func TestPasskeyLoginRoundTrip(t *testing.T) {
	a := newAuthApp(t)
	k, _ := enrol(t, a, "rainer")
	if rec := login(t, a, k); rec.Code != 200 || sessionFromResponse(rec) == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestInviteFromTheBrowser(t *testing.T) {
	m := newAdmin(t)
	token := inviteToken(t, m.invite(t, " Rainer "))
	if u, err := m.a.store.peekInvite(bg, token); err != nil || u.Name != "Rainer" {
		t.Fatalf("invite: %+v %v", u, err)
	}
	users := m.users(t)
	if users["Rainer"].State != "invited" || users["Rainer"].Self || users["editor"].State != "active" || !users["editor"].Self {
		t.Fatalf("%+v", users)
	}
	if rec := m.invite(t, "  "); rec.Code != 400 {
		t.Fatalf("empty name: %d", rec.Code)
	}
}

// A stolen session alone must not be enough to change who has access.
func TestAccountActionsNeedAPasskeyConfirmation(t *testing.T) {
	m := newAdmin(t)
	other, otherKey, otherCookie := m.person(t, "other")
	id := fmt.Sprint(other.ID)

	for name, rec := range map[string]*httptest.ResponseRecorder{
		"invite":  send(m.a, "POST", "/api/users/invite", `{"name":"x"}`, m.cookie),
		"remove":  send(m.a, "DELETE", "/api/users/"+id, "", m.cookie),
		"disable": send(m.a, "POST", "/api/users/"+id+"/disable", `{}`, m.cookie),
		"enable":  send(m.a, "POST", "/api/users/"+id+"/enable", `{}`, m.cookie),
		"reset":   send(m.a, "POST", "/api/users/"+id+"/reset", `{}`, m.cookie),
	} {
		if rec.Code != 403 {
			t.Errorf("%s without confirmation: %d %s", name, rec.Code, rec.Body)
		}
	}

	signed, cookies := m.confirmation(t, "disable", id)
	body := `{"passkey":` + signed + `}`
	if rec := send(m.a, "DELETE", "/api/users/"+id, body, cookies...); rec.Code != 403 {
		t.Errorf("confirmation of another action: %d", rec.Code)
	}
	if rec := send(m.a, "POST", "/api/users/"+id+"/disable", body, cookies...); rec.Code != 403 {
		t.Errorf("used confirmation: %d", rec.Code)
	}
	signed, cookies = m.confirmation(t, "invite", "a")
	if rec := send(m.a, "POST", "/api/users/invite", `{"name":"b","passkey":`+signed+`}`, cookies...); rec.Code != 403 {
		t.Errorf("confirmation for another target: %d", rec.Code)
	}
	// The passkey of someone else does not confirm my session.
	thief := admin{m.a, otherKey, m.cookie}
	if rec := thief.invite(t, "x"); rec.Code != 403 {
		t.Errorf("foreign passkey: %d", rec.Code)
	}
	// A confirmation belongs to the session that asked for it.
	signed, cookies = m.confirmation(t, "invite", "x")
	cookies[len(cookies)-1] = otherCookie
	if rec := send(m.a, "POST", "/api/users/invite", `{"name":"x","passkey":`+signed+`}`, cookies...); rec.Code != 403 {
		t.Errorf("another session: %d", rec.Code)
	}
}

func TestDisableAndEnable(t *testing.T) {
	m := newAdmin(t)
	other, key, cookie := m.person(t, "other")
	open, _ := m.a.store.createInvite(bg, "other")

	if rec := m.act(t, "disable", other.ID); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := get(m.a, "/api/users", cookie); rec.Code != 401 {
		t.Errorf("session must end: %d", rec.Code)
	}
	if rec := login(t, m.a, key); rec.Code != 401 {
		t.Errorf("login of a disabled user: %d", rec.Code)
	}
	if _, rec := redeem(t, m.a, open); rec.Code != 400 {
		t.Errorf("link of a disabled user: %d", rec.Code)
	}
	if got := m.users(t)["other"].State; got != "disabled" {
		t.Errorf("state: %s", got)
	}
	if rec := m.act(t, "enable", other.ID); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := login(t, m.a, key); rec.Code != 200 {
		t.Errorf("login after enable: %d %s", rec.Code, rec.Body)
	}
}

// Reset is the way back after a lost or stolen device.
func TestResetPasskey(t *testing.T) {
	m := newAdmin(t)
	other, oldKey, cookie := m.person(t, "other")
	oldLink, _ := m.a.store.createInvite(bg, "other")

	token := inviteToken(t, m.act(t, "reset", other.ID))
	if rec := get(m.a, "/api/users", cookie); rec.Code != 401 {
		t.Errorf("session must end: %d", rec.Code)
	}
	if rec := login(t, m.a, oldKey); rec.Code != 401 {
		t.Errorf("old passkey: %d", rec.Code)
	}
	if _, err := m.a.store.peekInvite(bg, oldLink); !errors.Is(err, ErrInvalidInvite) {
		t.Errorf("old link: %v", err)
	}
	if got := m.users(t)["other"].State; got != "invited" {
		t.Errorf("state: %s", got)
	}
	newKey, rec := redeem(t, m.a, token)
	if rec.Code != 200 || login(t, m.a, newKey).Code != 200 {
		t.Fatalf("new passkey: %d %s", rec.Code, rec.Body)
	}
}

func TestRemoveUserEndsTheirSessionsAndInvites(t *testing.T) {
	m := newAdmin(t)
	other, _, cookie := m.person(t, "other")
	link, _ := m.a.store.createInvite(bg, "other")

	if rec := m.act(t, "remove", other.ID); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := get(m.a, "/api/users", cookie); rec.Code != 401 {
		t.Errorf("session: %d", rec.Code)
	}
	if _, err := m.a.store.peekInvite(bg, link); !errors.Is(err, ErrInvalidInvite) {
		t.Errorf("invite: %v", err)
	}
	if rec := m.act(t, "remove", other.ID); rec.Code != 404 {
		t.Errorf("twice: %d", rec.Code)
	}
}

// Without this rule the last user could close the only way back in.
func TestNobodyCanCloseTheirOwnAccount(t *testing.T) {
	m := newAdmin(t)
	self := m.users(t)["editor"]
	for _, action := range []string{"remove", "disable", "reset"} {
		if rec := m.act(t, action, self.ID); rec.Code != 400 {
			t.Errorf("%s: %d %s", action, rec.Code, rec.Body)
		}
	}
	if m.users(t)["editor"].State != "active" {
		t.Fatal("own account changed")
	}
}

// A link for an existing name would let its holder log in as that person.
func TestInviteFromTheBrowserCannotTakeOverAnAccount(t *testing.T) {
	m := newAdmin(t)
	inviteToken(t, m.invite(t, "Rainer"))
	token := inviteToken(t, m.invite(t, "Rainer")) // a pending user can get a new link
	if _, rec := redeem(t, m.a, token); rec.Code != 200 {
		t.Fatalf("redeem: %d %s", rec.Code, rec.Body)
	}
	rec := m.invite(t, " Rainer ")
	if rec.Code != 409 || strings.Contains(rec.Body.String(), "einladung#") {
		t.Fatalf("other user: %d %s", rec.Code, rec.Body)
	}
	inviteToken(t, m.invite(t, "editor")) // own second device
}

// A second link kept by its creator must die when the person registers with the first one.
func TestRedeemedInviteCancelsTheOtherLinks(t *testing.T) {
	s := newTestStore(t)
	sent, _ := s.createInvite(bg, "Rainer")
	kept, _ := s.createInvite(bg, "Rainer")
	other, _ := s.createInvite(bg, "Till")
	if _, err := s.consumeInvite(bg, sent); err != nil {
		t.Fatal(err)
	}
	if _, err := s.peekInvite(bg, kept); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("kept link: %v", err)
	}
	if _, err := s.peekInvite(bg, other); err != nil {
		t.Fatalf("link of another person: %v", err)
	}
}

func from(a *App, ip, path string) int {
	req := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
	req.Header.Set("CF-Connecting-IP", ip)
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, req)
	return rec.Code
}

func TestLoginIsRateLimitedPerAddress(t *testing.T) {
	a := newAuthApp(t)
	for i := 0; i < authPerMinute; i++ {
		if code := from(a, "198.51.100.1", "/api/webauthn/login/begin"); code != 200 {
			t.Fatalf("call %d: %d", i+1, code)
		}
	}
	for _, path := range []string{"/api/webauthn/login/begin", "/api/webauthn/register/begin", "/api/users/invite"} {
		if code := from(a, "198.51.100.1", path); code != 429 {
			t.Errorf("%s over the limit: %d", path, code)
		}
	}
	if code := from(a, "198.51.100.2", "/api/webauthn/login/begin"); code != 200 {
		t.Errorf("another address: %d", code)
	}
	now := a.store.now().Add(time.Minute)
	a.store.now = func() time.Time { return now }
	if code := from(a, "198.51.100.1", "/api/webauthn/login/begin"); code != 200 {
		t.Errorf("after a minute: %d", code)
	}
}

// The address in the header can be forged, so memory has its own limit.
func TestOpenCeremoniesAreBounded(t *testing.T) {
	c := &ceremonies{}
	for i := 0; i < maxCeremonies+50; i++ {
		c.put(ceremony{kind: "login"})
	}
	if len(c.m) > maxCeremonies {
		t.Fatalf("%d open ceremonies", len(c.m))
	}
}
