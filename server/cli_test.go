package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func cliEnv(dir string) func(string) string {
	return env(map[string]string{"DATA_DIR": dir, "ORIGIN": "http://localhost:8080"})
}

func TestInviteCommandPrintsURL(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := run([]string{"invite", "rainer"}, cliEnv(dir), &out); err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSpace(out.String())
	prefix := "http://localhost:8080/einladung#"
	if !strings.HasPrefix(line, prefix) || len(line) < len(prefix)+20 {
		t.Fatalf("output %q", line)
	}
	// The token works in a fresh store on the same data directory.
	db, err := openDB(filepath.Join(dir, "rahoff.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := newStore(db, &FileStore{root: filepath.Join(dir, "files")})
	if _, err := s.peekInvite(bg, strings.TrimPrefix(line, prefix)); err != nil {
		t.Fatalf("token does not validate: %v", err)
	}
}

func TestRemoveUserCommand(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := run([]string{"invite", "rainer"}, cliEnv(dir), &out); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"remove-user", "rainer"}, cliEnv(dir), &out); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"remove-user", "rainer"}, cliEnv(dir), &out); err == nil {
		t.Fatal("want error for an unknown user")
	}
}

func TestUnknownCommandFails(t *testing.T) {
	if err := run([]string{"frobnicate"}, cliEnv(t.TempDir()), &bytes.Buffer{}); err == nil {
		t.Fatal("want error")
	}
	if err := run([]string{"invite"}, cliEnv(t.TempDir()), &bytes.Buffer{}); err == nil {
		t.Fatal("want error: invite needs a name")
	}
}
