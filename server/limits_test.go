package main

import (
	"encoding/binary"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

const home = "203.0.113.50"

// failLogin sends a sign-in with a wrong signature that claims the user of k.
func failLogin(t *testing.T, a *App, k *softKey, address string) int {
	t.Helper()
	begin := attempt(a, address, "/api/webauthn/login/begin", `{}`)
	if begin.Code != 200 {
		return begin.Code
	}
	wrong := newSoftKey(t)
	wrong.credID, wrong.handle = k.credID, k.handle
	req := httptest.NewRequest("POST", "/api/webauthn/login/finish", strings.NewReader(wrong.get(t, options(t, begin))))
	req.Header.Set("CF-Connecting-IP", address)
	for _, c := range begin.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, req)
	return rec.Code
}

func limitApp(t *testing.T) *App {
	a := newAuthApp(t)
	a.cfg.IPHashKey = []byte("test-key")
	return a
}

// signInFrom signs in with k and the given address.
func signInFrom(t *testing.T, a *App, k *softKey, address string) int {
	t.Helper()
	begin := attempt(a, address, "/api/webauthn/login/begin", `{}`)
	if begin.Code != 200 {
		return begin.Code
	}
	req := httptest.NewRequest("POST", "/api/webauthn/login/finish", strings.NewReader(k.get(t, options(t, begin))))
	req.Header.Set("CF-Connecting-IP", address)
	for _, c := range begin.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, req)
	return rec.Code
}

func TestThreeRefusalsBlockOneUserFromOneAddressOnly(t *testing.T) {
	a := limitApp(t)
	anna, _ := enrol(t, a, "Anna")
	ben, _ := enrol(t, a, "Ben")
	// Both signed in from home, so the address as a whole has room for 9.
	if signInFrom(t, a, anna, home) != 200 || signInFrom(t, a, ben, home) != 200 {
		t.Fatal("sign-in from home")
	}
	for i := range 3 {
		if code := failLogin(t, a, anna, home); code != 401 {
			t.Fatalf("attempt %d: %d", i+1, code)
		}
	}
	if code := signInFrom(t, a, anna, home); code != 429 {
		t.Errorf("Anna from home after three refusals: %d", code)
	}
	if code := signInFrom(t, a, ben, home); code != 200 {
		t.Errorf("Ben from home: %d", code)
	}
	if code := signInFrom(t, a, anna, "198.51.100.9"); code != 200 {
		t.Errorf("Anna from elsewhere: %d", code)
	}
}

func TestTheAddressLimitGrowsWithSignedInUsersUpToThirty(t *testing.T) {
	a := limitApp(t)
	for users, want := range map[int]int{0: 3, 1: 6, 2: 9, 9: 30, 20: 30} {
		address := fmt.Sprintf("192.0.2.%d", 100+users)
		for i := range users {
			k, _ := enrol(t, a, fmt.Sprintf("u%d-%d", users, i))
			if code := signInFrom(t, a, k, address); code != 200 {
				t.Fatalf("sign-in %d: %d", i, code)
			}
		}
		refused := 0
		// Every refusal claims another unknown user, so only the address limit applies.
		for ; refused < 40; refused++ {
			unknown := newSoftKey(t)
			unknown.handle = binary.BigEndian.AppendUint64(nil, uint64(1000+refused))
			if failLogin(t, a, unknown, address) == 429 {
				break
			}
		}
		if refused != want {
			t.Errorf("%d signed-in users: %d refusals allowed, want %d", users, refused, want)
		}
	}
}

func TestOneAddressHoldsAtMostTenOpenSignIns(t *testing.T) {
	c := &ceremonies{}
	first := c.put("203.0.113.1", ceremony{kind: "login"})
	other := c.put("203.0.113.2", ceremony{kind: "login"})
	var last string
	for range 10 {
		last = c.put("203.0.113.1", ceremony{kind: "login"})
	}
	if _, ok := c.take(first); ok {
		t.Error("the oldest of eleven is still open")
	}
	if _, ok := c.take(last); !ok {
		t.Error("the newest was dropped")
	}
	if _, ok := c.take(other); !ok {
		t.Error("another address lost its sign-in")
	}
}

func TestTheListOfAddressesIsBounded(t *testing.T) {
	c := &ceremonies{}
	for i := range maxAddresses + 50 {
		c.put(fmt.Sprint(i), ceremony{kind: "login"})
	}
	if len(c.byAddress) > maxAddresses || len(c.m) > maxAddresses {
		t.Fatalf("%d addresses, %d open", len(c.byAddress), len(c.m))
	}
}
