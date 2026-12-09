package storage

import (
	"fmt"
	"os"
	"time"
)

// Store persists a single gzipped world snapshot with its UTC timestamp.
type Store interface {
	Load() (payload []byte, savedAt time.Time, ok bool, err error)
	Save(payload []byte, savedAt time.Time) error
	Name() string
	Close() error
}

// OpenFromEnv selects Turso Cloud SQLite when TURSO_DATABASE_URL is set,
// otherwise uses a local pure-Go SQLite file at DB_PATH (default ./islandsim.db).
func OpenFromEnv() (Store, error) {
	if tursoURL := os.Getenv("TURSO_DATABASE_URL"); tursoURL != "" {
		token := os.Getenv("TURSO_AUTH_TOKEN")
		if token == "" {
			return nil, fmt.Errorf("TURSO_AUTH_TOKEN is required when TURSO_DATABASE_URL is set")
		}
		return NewTursoStore(tursoURL, token)
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "islandsim.db"
	}
	return NewSQLiteStore(dbPath)
}
