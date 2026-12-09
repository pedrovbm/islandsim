package storage

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db   *sql.DB
	path string
}

func NewSQLiteStore(path string) (*SQLiteStore, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	const schema = `
	CREATE TABLE IF NOT EXISTS snapshots (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		saved_at INTEGER NOT NULL,
		payload TEXT NOT NULL
	);`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return &SQLiteStore{db: db, path: path}, nil
}

func (s *SQLiteStore) Name() string {
	return "sqlite:" + s.path
}

func (s *SQLiteStore) Load() ([]byte, time.Time, bool, error) {
	var savedUnix int64
	var encoded string
	err := s.db.QueryRow(`SELECT saved_at, payload FROM snapshots WHERE id = 1`).Scan(&savedUnix, &encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	if err != nil {
		return nil, time.Time{}, false, err
	}

	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("decode snapshot: %w", err)
	}
	return raw, time.Unix(savedUnix, 0).UTC(), true, nil
}

func (s *SQLiteStore) Save(payload []byte, savedAt time.Time) error {
	encoded := base64.StdEncoding.EncodeToString(payload)
	const query = `
	INSERT INTO snapshots (id, saved_at, payload)
	VALUES (1, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		saved_at = excluded.saved_at,
		payload = excluded.payload;`
	_, err := s.db.Exec(query, savedAt.UTC().Unix(), encoded)
	return err
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
