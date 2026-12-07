package main

import (
	"context"
	"errors"
	"net/http"
)

type userInfo struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"` // has a passkey, so the invite was used
	Self   bool   `json:"self"`
}

func (s *Store) users(ctx context.Context) ([]userInfo, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, name, EXISTS(SELECT 1 FROM credentials c WHERE c.user_id = users.id) FROM users ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []userInfo{}
	for rows.Next() {
		var u userInfo
		if err := rows.Scan(&u.ID, &u.Name, &u.Active); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func (a *App) apiUsers(w http.ResponseWriter, r *http.Request, sess Session) {
	list, err := a.store.users(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	for i := range list {
		list[i].Self = list[i].ID == sess.UserID
	}
	writeJSON(w, 200, map[string]any{"users": list})
}

func (a *App) inviteURL(token string) string { return a.cfg.Origin + "/einladung/" + token }

func (a *App) apiInvite(w http.ResponseWriter, r *http.Request, sess Session) {
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	token, err := a.store.invite(r.Context(), in.Name, sess.UserID)
	if errors.Is(err, ErrNameTaken) {
		jsonError(w, 409, "name_taken", "Diesen Namen gibt es schon. Bei verlorenem Passkey bitte die Person entfernen und neu einladen.")
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"url": a.inviteURL(token)})
}

// A user cannot remove themselves, so at least one user always remains.
func (a *App) apiRemoveUser(w http.ResponseWriter, r *http.Request, sess Session) {
	id, ok := idOr404(w, r)
	if !ok {
		return
	}
	if id == sess.UserID {
		jsonError(w, 400, "self", "Das eigene Konto kann nicht entfernt werden.")
		return
	}
	if err := a.store.removeUserByID(r.Context(), id); err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
