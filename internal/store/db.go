// Package store is the app's SQLite persistence layer: app-owned metadata,
// settings, operation history, and a last-known cache of Upstash Box runtime
// state. Upstash Box remains the source of truth for runtime state; nothing
// here is authoritative for whether a box exists, and no secrets are stored.
package store

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrations embed.FS

const (
	// EnvDBPath overrides the default database location (~/.gobox.db).
	EnvDBPath = "GO_BOX_DB"

	defaultBusyTimeoutMS = 5000
)

// DefaultPath returns the database location: the GO_BOX_DB override when set,
// otherwise ~/.gobox.db.
func DefaultPath() (string, error) {
	if p := os.Getenv(EnvDBPath); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("store: resolving home directory: %w", err)
	}
	return filepath.Join(home, ".gobox.db"), nil
}

// Store wraps a single-writer SQLite connection. Methods may be called from
// any goroutine; serialization is enforced by MaxOpenConns(1).
type Store struct {
	db *sql.DB
}

// New opens (creating if needed) the database at path, enables WAL mode, and
// applies any pending migrations. Callers must Close the returned Store.
func New(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("store: creating database directory: %w", err)
		}
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("store: opening %s: %w", path, err)
	}
	// Single writer: WAL tolerates concurrent readers, but one connection
	// keeps mattn/go-sqlite3 free of SQLITE_BUSY surprises.
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		fmt.Sprintf("PRAGMA busy_timeout=%d;", defaultBusyTimeoutMS),
		"PRAGMA synchronous=NORMAL;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("store: applying %q: %w", pragma, err)
		}
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close releases the underlying database handle.
func (s *Store) Close() error {
	return s.db.Close()
}

// migrate applies embedded forward-only migrations in filename order,
// recording each applied version in schema_migrations. Convention: never edit
// an applied migration file; add a new numbered file instead.
func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("store: creating schema_migrations: %w", err)
	}
	entries, err := fs.ReadDir(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("store: reading embedded migrations: %w", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var applied int
		err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, name).Scan(&applied)
		if err != nil {
			return fmt.Errorf("store: checking migration %s: %w", name, err)
		}
		if applied > 0 {
			continue
		}
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("store: reading migration %s: %w", name, err)
		}
		if _, err := db.Exec(string(body)); err != nil {
			return fmt.Errorf("store: applying migration %s: %w", name, err)
		}
		_, err = db.Exec(
			`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`,
			name, time.Now().UTC().Format(time.RFC3339),
		)
		if err != nil {
			return fmt.Errorf("store: recording migration %s: %w", name, err)
		}
	}
	return nil
}
