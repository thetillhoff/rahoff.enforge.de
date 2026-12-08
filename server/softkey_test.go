package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
)

// softKey is a passkey in software, so the tests run the real registration and assertion checks.
type softKey struct {
	key    *ecdsa.PrivateKey
	credID []byte
	handle []byte
	count  uint32
	// presenceOnly signs with a touch and no PIN or fingerprint.
	presenceOnly bool
}

var b64 = base64.RawURLEncoding

type ceremonyOptions struct {
	PublicKey struct {
		Challenge string `json:"challenge"`
		User      struct {
			ID string `json:"id"`
		} `json:"user"`
	} `json:"publicKey"`
}

func clientData(kind, challenge string) []byte {
	raw, _ := json.Marshal(map[string]string{"type": kind, "challenge": challenge, "origin": "http://localhost:8080"})
	return raw
}

func (k *softKey) authData(flags byte) []byte {
	k.count++
	rp := sha256.Sum256([]byte("localhost"))
	d := append(rp[:], flags)
	return binary.BigEndian.AppendUint32(d, k.count)
}

func (k *softKey) credential(response map[string]string) string {
	raw, _ := json.Marshal(map[string]any{"id": b64.EncodeToString(k.credID), "rawId": b64.EncodeToString(k.credID), "type": "public-key", "response": response})
	return string(raw)
}

func (k *softKey) create(t *testing.T, o ceremonyOptions) string {
	t.Helper()
	k.handle, _ = b64.DecodeString(o.PublicKey.User.ID)
	point, err := k.key.PublicKey.Bytes() // 0x04, x, y
	if err != nil {
		t.Fatal(err)
	}
	pub, err := webauthncbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1,
		-2: point[1:33], -3: point[33:]})
	if err != nil {
		t.Fatal(err)
	}
	data := k.authData(0x45) // present, verified, attested data
	data = append(data, make([]byte, 16)...)
	data = binary.BigEndian.AppendUint16(data, uint16(len(k.credID)))
	data = append(append(data, k.credID...), pub...)
	att, err := webauthncbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": data})
	if err != nil {
		t.Fatal(err)
	}
	return k.credential(map[string]string{
		"clientDataJSON":    b64.EncodeToString(clientData("webauthn.create", o.PublicKey.Challenge)),
		"attestationObject": b64.EncodeToString(att),
	})
}

func (k *softKey) get(t *testing.T, o ceremonyOptions) string {
	t.Helper()
	cd := clientData("webauthn.get", o.PublicKey.Challenge)
	flags := byte(0x05) // present and verified
	if k.presenceOnly {
		flags = 0x01
	}
	data := k.authData(flags)
	hash := sha256.Sum256(cd)
	signed := sha256.Sum256(append(append([]byte{}, data...), hash[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, k.key, signed[:])
	if err != nil {
		t.Fatal(err)
	}
	return k.credential(map[string]string{
		"clientDataJSON":    b64.EncodeToString(cd),
		"authenticatorData": b64.EncodeToString(data),
		"signature":         b64.EncodeToString(sig),
		"userHandle":        b64.EncodeToString(k.handle),
	})
}

func newSoftKey(t *testing.T) *softKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 16)
	rand.Read(id)
	return &softKey{key: key, credID: id}
}

func options(t *testing.T, rec *httptest.ResponseRecorder) ceremonyOptions {
	t.Helper()
	var o ceremonyOptions
	if err := json.Unmarshal(rec.Body.Bytes(), &o); rec.Code != 200 || err != nil {
		t.Fatalf("options: %d %s", rec.Code, rec.Body)
	}
	return o
}

func sessionFromResponse(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie && c.Value != "" {
			return c
		}
	}
	return nil
}

// redeem registers a new passkey with an invite token and returns the answer of the finish call.
func redeem(t *testing.T, a *App, token string) (*softKey, *httptest.ResponseRecorder) {
	t.Helper()
	k := newSoftKey(t)
	begin := post(a, "/api/webauthn/register/begin", `{"token":"`+token+`"}`)
	if begin.Code != 200 {
		return k, begin
	}
	return k, post(a, "/api/webauthn/register/finish", k.create(t, options(t, begin)), begin.Result().Cookies()...)
}

// enrol creates a user with a passkey and a session.
func enrol(t *testing.T, a *App, name string) (*softKey, *http.Cookie) {
	t.Helper()
	token, err := a.store.createInvite(bg, name)
	if err != nil {
		t.Fatal(err)
	}
	k, rec := redeem(t, a, token)
	c := sessionFromResponse(rec)
	if rec.Code != 200 || c == nil {
		t.Fatalf("enrol %s: %d %s", name, rec.Code, rec.Body)
	}
	return k, c
}

func login(t *testing.T, a *App, k *softKey) *httptest.ResponseRecorder {
	t.Helper()
	begin := post(a, "/api/webauthn/login/begin", `{}`)
	return post(a, "/api/webauthn/login/finish", k.get(t, options(t, begin)), begin.Result().Cookies()...)
}
