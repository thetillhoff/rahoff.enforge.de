package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func openStore(cfg Config) (*Store, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, err
	}
	db, err := openDB(filepath.Join(cfg.DataDir, "rahoff.db"))
	if err != nil {
		return nil, err
	}
	return newStore(db, &FileStore{root: filepath.Join(cfg.DataDir, "files")}), nil
}

// run executes a command. No command means serve.
func run(args []string, getenv func(string) string, stdout io.Writer) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		return serve(cfg)
	case "import":
		store, err := openStore(cfg)
		if err != nil {
			return err
		}
		defer store.db.Close()
		if err := store.importLegacy(context.Background(), legacyContent()); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "imported the content of the old website")
		return nil
	case "invite", "remove-user":
		if len(args) != 2 {
			return fmt.Errorf("usage: rahoff %s <name>", cmd)
		}
		store, err := openStore(cfg)
		if err != nil {
			return err
		}
		defer store.db.Close()
		if cmd == "remove-user" {
			if err := store.removeUser(context.Background(), args[1]); err != nil {
				return fmt.Errorf("remove user %q: %w", args[1], err)
			}
			fmt.Fprintf(stdout, "removed %s\n", args[1])
			return nil
		}
		tok, err := store.createInvite(context.Background(), args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s/einladung/%s\n", cfg.Origin, tok)
		return nil
	}
	return errors.New("unknown command " + cmd + " (serve, invite <name>, remove-user <name>)")
}
