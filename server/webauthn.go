package main

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

const (
	// The __Host- prefix keeps a sibling subdomain from setting the cookie. It needs Secure and Path "/".
	ceremonyCookie = "__Host-rahoff_ceremony"
	// maxCeremonies bounds the memory that unauthenticated callers can use.
	maxCeremonies = 1000
)

type waUser struct {
	User
	creds []webauthn.Credential
}

func (u *waUser) WebAuthnID() []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(u.ID))
	return b
}
func (u *waUser) WebAuthnName() string                       { return u.Name }
func (u *waUser) WebAuthnDisplayName() string                { return u.Name }
func (u *waUser) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (s *Store) loadWAUser(ctx context.Context, id int64) (*waUser, error) {
	u := &waUser{}
	if err := s.db.QueryRowContext(ctx, `SELECT id, name FROM users WHERE id = ? AND disabled = 0`, id).Scan(&u.ID, &u.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT cred_json FROM credentials WHERE user_id = ? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var c webauthn.Credential
		if err := json.Unmarshal([]byte(raw), &c); err != nil {
			return nil, err
		}
		u.creds = append(u.creds, c)
	}
	return u, rows.Err()
}

func (s *Store) addCredential(ctx context.Context, db execer, userID int64, c *webauthn.Credential, name string) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO credentials(user_id, cred_json, name, created_at) VALUES (?, ?, ?, ?)`, userID, string(raw), name, s.now().Unix())
	return err
}

// updateCredential stores the new sign count after a login.
func (s *Store) updateCredential(ctx context.Context, userID int64, c *webauthn.Credential) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, cred_json FROM credentials WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}
	type row struct {
		id  int64
		raw string
	}
	var all []row
	for rows.Next() {
		var r row
		rows.Scan(&r.id, &r.raw)
		all = append(all, r)
	}
	rows.Close()
	for _, r := range all {
		var old webauthn.Credential
		if json.Unmarshal([]byte(r.raw), &old) == nil && string(old.ID) == string(c.ID) {
			raw, _ := json.Marshal(c)
			_, err := s.db.ExecContext(ctx, `UPDATE credentials SET cred_json = ?, last_used_at = ? WHERE id = ?`, string(raw), s.now().Unix(), r.id)
			return err
		}
	}
	return nil
}

type ceremony struct {
	kind    string // register, add, login or confirm
	session webauthn.SessionData
	invite  string
	keyName string
	userID  int64
	// A confirmation is bound to one login session, action and target.
	sessionID      int64
	action, target string
	expires        time.Time
}

type ceremonies struct {
	mu sync.Mutex
	m  map[string]ceremony
}

func (c *ceremonies) put(v ceremony) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]ceremony{}
	}
	now := time.Now()
	for k, e := range c.m {
		if now.After(e.expires) {
			delete(c.m, k)
		}
	}
	for k := range c.m {
		if len(c.m) < maxCeremonies {
			break
		}
		delete(c.m, k)
	}
	tok := newToken()
	v.expires = now.Add(5 * time.Minute)
	c.m[tok] = v
	return tok
}

func (c *ceremonies) take(tok string) (ceremony, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[tok]
	delete(c.m, tok)
	return v, ok && time.Now().Before(v.expires)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func (a *App) startCeremony(w http.ResponseWriter, c ceremony) {
	http.SetCookie(w, &http.Cookie{
		Name: ceremonyCookie, Value: a.ceremonies.put(c), Path: "/", MaxAge: 300,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
}

func (a *App) takeCeremony(r *http.Request, kind string) (ceremony, bool) {
	c, err := r.Cookie(ceremonyCookie)
	if err != nil {
		return ceremony{}, false
	}
	v, ok := a.ceremonies.take(c.Value)
	return v, ok && v.kind == kind
}

func (a *App) registerBegin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token, Name string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		jsonError(w, 400, "bad_request", "Ungültige Anfrage.")
		return
	}
	keyName, ok := passkeyName(w, r, in.Name)
	if !ok {
		return
	}
	inv, err := a.store.peekInvite(r.Context(), in.Token)
	if err != nil {
		a.refused(r)
		jsonError(w, 400, "invalid_invite", "Der Einladungslink ist ungültig oder abgelaufen.")
		return
	}
	user, err := a.store.loadWAUser(r.Context(), inv.ID)
	if err != nil {
		jsonError(w, 500, "internal", "Es ist ein Fehler aufgetreten.")
		return
	}
	creation, session, err := a.wa.BeginRegistration(user,
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithExclusions(webauthn.Credentials(user.creds).CredentialDescriptors()))
	if err != nil {
		jsonError(w, 500, "internal", "Es ist ein Fehler aufgetreten.")
		return
	}
	a.startCeremony(w, ceremony{kind: "register", session: *session, invite: in.Token, userID: inv.ID, keyName: keyName})
	writeJSON(w, 200, creation)
}

func (a *App) registerFinish(w http.ResponseWriter, r *http.Request) {
	c, ok := a.takeCeremony(r, "register")
	if !ok {
		jsonError(w, 400, "no_ceremony", "Die Anmeldung ist abgelaufen. Bitte die Seite neu laden.")
		return
	}
	user, err := a.store.loadWAUser(r.Context(), c.userID)
	if err != nil {
		jsonError(w, 400, "unknown_user", "Der Benutzer existiert nicht mehr.")
		return
	}
	cred, err := a.wa.FinishRegistration(user, c.session, r)
	if err != nil {
		a.refused(r)
		jsonError(w, 400, "registration_failed", "Der Passkey konnte nicht gespeichert werden.")
		return
	}
	// One transaction: a failure leaves the invite usable.
	_, err = a.store.consumeInvite(r.Context(), c.invite, func(tx *sql.Tx) error {
		return a.store.addCredential(r.Context(), tx, c.userID, cred, c.keyName)
	})
	if errors.Is(err, ErrInvalidInvite) {
		a.refused(r)
		jsonError(w, 400, "invalid_invite", "Der Einladungslink ist ungültig oder abgelaufen.")
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	audit("passkey added to %q through an invite link", user.Name)
	a.startSession(w, r, c.userID)
}

func (a *App) startSession(w http.ResponseWriter, r *http.Request, userID int64) {
	tok, _, err := a.store.newSession(r.Context(), userID, deviceLabel(r.UserAgent()))
	if err != nil {
		jsonError(w, 500, "internal", "Es ist ein Fehler aufgetreten.")
		return
	}
	a.setSessionCookie(w, tok)
	writeJSON(w, 200, map[string]any{"ok": true, "redirect": "/"})
}

func (a *App) loginBegin(w http.ResponseWriter, r *http.Request) {
	assertion, session, err := a.wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		jsonError(w, 500, "internal", "Es ist ein Fehler aufgetreten.")
		return
	}
	a.startCeremony(w, ceremony{kind: "login", session: *session})
	writeJSON(w, 200, assertion)
}

func (a *App) loginFinish(w http.ResponseWriter, r *http.Request) {
	c, ok := a.takeCeremony(r, "login")
	if !ok {
		jsonError(w, 400, "no_ceremony", "Die Anmeldung ist abgelaufen. Bitte die Seite neu laden.")
		return
	}
	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		if len(userHandle) != 8 {
			return nil, errors.New("bad user handle")
		}
		return a.store.loadWAUser(r.Context(), int64(binary.BigEndian.Uint64(userHandle)))
	}
	user, cred, err := a.wa.FinishPasskeyLogin(handler, c.session, r)
	if err != nil {
		a.refused(r)
		jsonError(w, 401, "login_failed", "Die Anmeldung ist fehlgeschlagen.")
		return
	}
	if cred.Authenticator.CloneWarning {
		log.Printf("login refused: clone warning for user %v", user.WebAuthnName())
		jsonError(w, 401, "login_failed", "Die Anmeldung ist fehlgeschlagen.")
		return
	}
	u := user.(*waUser)
	if err := a.store.updateCredential(r.Context(), u.ID, cred); err != nil {
		jsonError(w, 500, "internal", "Es ist ein Fehler aufgetreten.")
		return
	}
	a.startSession(w, r, u.ID)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFrom(r.Context())
	if err := a.store.deleteSession(r.Context(), sess.ID); err != nil {
		jsonError(w, 500, "internal", "Es ist ein Fehler aufgetreten.")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// sessionInfo reports the session without renewing it: the page asks for it by itself.
func (a *App) sessionInfo(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookie)
	if err == nil {
		if sess, err := a.store.sessionByToken(r.Context(), c.Value, false); err == nil {
			writeJSON(w, 200, map[string]any{"user": sess.UserName, "expires_at": sess.ExpiresAt.Unix()})
			return
		}
	}
	jsonError(w, 401, "login_required", "Bitte erneut anmelden.")
}

const authPageHTML = `<!doctype html>
<html lang="de"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex"><title>%s</title><link rel="stylesheet" href="/static/auth.css"></head>
<body data-mode="%s"><main><h1>%s</h1><p id="text">%s</p>
%s<p><button id="go" type="button">%s</button></p><p id="msg" role="alert"></p></main>
<script src="/static/auth.js"></script></body></html>`

func (a *App) authPage(w http.ResponseWriter, r *http.Request, mode string) {
	title, text, button := "Anmelden", "Mit dem Passkey anmelden.", "Mit Passkey anmelden"
	field := ""
	if mode == "register" {
		field = fmt.Sprintf(`<p><label for="passkey-name">Name für diesen Passkey</label><input id="passkey-name" type="text" maxlength="%d" value="%s"></p>`,
			maxPasskeyName, html.EscapeString(deviceLabel(r.UserAgent())))
		title, text, button = "Passkey einrichten", "Bitte einen Passkey speichern, zum Beispiel in Bitwarden. Er ersetzt das Passwort.", "Passkey einrichten"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, authPageHTML, title, mode, title, text, field, button)
}
