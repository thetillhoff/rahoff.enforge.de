package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileStore is the directory that holds photo files. Every file also has a row in `files`.
type FileStore struct {
	root string
}

func (fs *FileStore) abs(rel string) (string, error) {
	clean := filepath.Clean(rel)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid file path %q", rel)
	}
	return filepath.Join(fs.root, clean), nil
}

// write stores r atomically: a reader never sees a half-written file.
func (fs *FileStore) write(rel string, r io.Reader) error {
	path, err := fs.abs(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// reserveFile records a file before it is written, so a crash leaves a row and never an unknown file.
func (s *Store) reserveFile(ctx context.Context, tx *sql.Tx, photoID int64, width int, rel string) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO files(photo_id, path, width, state, created_at) VALUES (?, ?, ?, 'pending', ?)`,
		photoID, rel, width, s.now().Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) markReady(ctx context.Context, fileID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE files SET state = 'ready' WHERE id = ?`, fileID)
	return err
}

func (s *Store) markFilesDeleting(ctx context.Context, tx *sql.Tx, photoIDs []int64) error {
	for _, id := range photoIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE files SET state = 'deleting' WHERE photo_id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}

// purgeFiles removes every file in state `deleting`, then its row. A missing file is skipped with a log line.
func (s *Store) purgeFiles(ctx context.Context) (removed, missing int, err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, path FROM files WHERE state = 'deleting'`)
	if err != nil {
		return 0, 0, err
	}
	type entry struct {
		id   int64
		path string
	}
	var entries []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.id, &e.path); err != nil {
			rows.Close()
			return 0, 0, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, 0, err
	}
	rows.Close()
	for _, e := range entries {
		path, err := s.files.abs(e.path)
		if err != nil {
			return removed, missing, err
		}
		switch err := os.Remove(path); {
		case err == nil:
			removed++
		case errors.Is(err, os.ErrNotExist):
			missing++
			log.Printf("purge: file already missing: %s", e.path)
		default:
			return removed, missing, err
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM files WHERE id = ?`, e.id); err != nil {
			return removed, missing, err
		}
	}
	return removed, missing, nil
}

// purgeStalePending removes rows of uploads that never finished.
func (s *Store) purgeStalePending(ctx context.Context, olderThan time.Duration) error {
	cutoff := s.now().Add(-olderThan).Unix()
	if _, err := s.db.ExecContext(ctx,
		`UPDATE files SET state = 'deleting' WHERE state = 'pending' AND created_at < ?`, cutoff); err != nil {
		return err
	}
	_, _, err := s.purgeFiles(ctx)
	return err
}

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }
