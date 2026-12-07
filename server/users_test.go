package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func del(a *App, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest("DELETE", path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, req)
	return rec
}

type userRow struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Self   bool   `json:"self"`
}

func listUsers(t *testing.T, a *App, c *http.Cookie) map[string]userRow {
	t.Helper()
	rec := get(a, "/api/users", c)
	var out struct{ Users []userRow }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); rec.Code != 200 || err != nil {
		t.Fatalf("list: %d %v %s", rec.Code, err, rec.Body)
	}
	m := map[string]userRow{}
	for _, u := range out.Users {
		m[u.Name] = u
	}
	return m
}

func TestUsersNeedLogin(t *testing.T) {
	a := newAuthApp(t)
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"list":   get(a, "/api/users"),
		"invite": post(a, "/api/users/invite", `{"name":"x"}`),
		"remove": del(a, "/api/users/1"),
	} {
		if rec.Code != 401 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	if rec := get(a, "/bearbeiten/benutzer"); rec.Code != 303 {
		t.Errorf("page: %d", rec.Code)
	}
}

func TestInviteFromTheBrowser(t *testing.T) {
	a := newAuthApp(t)
	c := editorCookie(t, a)
	rec := post(a, "/api/users/invite", `{"name":" Rainer "}`, c)
	var out struct{ URL string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	tok, ok := strings.CutPrefix(out.URL, "http://localhost:8080/einladung/")
	if rec.Code != 200 || !ok {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if u, err := a.store.peekInvite(bg, tok); err != nil || u.Name != "Rainer" {
		t.Fatalf("invite: %+v %v", u, err)
	}
	users := listUsers(t, a, c)
	if users["Rainer"].Active || users["Rainer"].Self || !users["editor"].Self {
		t.Fatalf("%+v", users)
	}
	if rec := post(a, "/api/users/invite", `{"name":"  "}`, c); rec.Code != 400 {
		t.Fatalf("empty name: %d", rec.Code)
	}
}

func TestUserWithPasskeyIsActive(t *testing.T) {
	a := newAuthApp(t)
	c := editorCookie(t, a)
	id := listUsers(t, a, c)["editor"].ID
	if _, err := a.store.db.Exec(`INSERT INTO credentials(user_id, cred_json, created_at) VALUES (?, '{}', 0)`, id); err != nil {
		t.Fatal(err)
	}
	if !listUsers(t, a, c)["editor"].Active {
		t.Fatal("a user with a passkey must be active")
	}
}

func TestRemoveUserEndsTheirSessionsAndInvites(t *testing.T) {
	a := newAuthApp(t)
	c := editorCookie(t, a)
	tok, _ := a.store.createInvite(bg, "other")
	other, _ := a.store.peekInvite(bg, tok)
	session, _, _ := a.store.newSession(bg, other.ID)

	if rec := del(a, fmt.Sprintf("/api/users/%d", other.ID), c); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if _, err := a.store.sessionByToken(bg, session, false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("session: %v", err)
	}
	if _, err := a.store.peekInvite(bg, tok); !errors.Is(err, ErrInvalidInvite) {
		t.Fatalf("invite: %v", err)
	}
	if rec := del(a, fmt.Sprintf("/api/users/%d", other.ID), c); rec.Code != 404 {
		t.Fatalf("twice: %d", rec.Code)
	}
}

// Without this rule the last user could remove the only way back in.
func TestUserCannotRemoveThemselves(t *testing.T) {
	a := newAuthApp(t)
	c := editorCookie(t, a)
	self := listUsers(t, a, c)["editor"]
	rec := del(a, fmt.Sprintf("/api/users/%d", self.ID), c)
	if rec.Code != 400 || len(listUsers(t, a, c)) != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// A link for an existing name would let its holder log in as that person.
func TestInviteFromTheBrowserCannotTakeOverAnAccount(t *testing.T) {
	a := newAuthApp(t)
	c := editorCookie(t, a)
	post(a, "/api/users/invite", `{"name":"Rainer"}`, c)
	if rec := post(a, "/api/users/invite", `{"name":"Rainer"}`, c); rec.Code != 200 {
		t.Fatalf("new link for a pending user: %d %s", rec.Code, rec.Body)
	}
	if _, err := a.store.db.Exec(`INSERT INTO credentials(user_id, cred_json, created_at) SELECT id, '{}', 0 FROM users WHERE name = 'Rainer'`); err != nil {
		t.Fatal(err)
	}
	rec := post(a, "/api/users/invite", `{"name":" Rainer "}`, c)
	if rec.Code != 409 || strings.Contains(rec.Body.String(), "einladung/") {
		t.Fatalf("other user: %d %s", rec.Code, rec.Body)
	}
	if rec := post(a, "/api/users/invite", `{"name":"editor"}`, c); rec.Code != 200 {
		t.Fatalf("own second device: %d %s", rec.Code, rec.Body)
	}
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
