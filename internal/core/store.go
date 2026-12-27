package core

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

// DataDirEnv replaces the data directory, for tests and scenarios.
const DataDirEnv = "QARGUS_DATA_DIR"

const dbFile = "argus.db"

//go:embed migrations/*.sql
var migrationFiles embed.FS

// DataDir returns the directory that holds all qargus state: $QARGUS_DATA_DIR or ~/.qatlas/argus.
func DataDir() (string, error) {
	if d := os.Getenv(DataDirEnv); d != "" {
		return filepath.Abs(d)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".qatlas", "argus"), nil
}

// database is what a Store needs of its database: the kit's, or a read-only handle.
type database interface {
	SQL() *sql.DB
	Close() error
}

// Store is the open qargus database.
type Store struct {
	db        database
	dir       string
	gitTokens GitTokens
}

// OpenStore opens the database in DataDir and applies pending migrations. The directory is created 0700 and the
// kit creates the file (0600) and backs the database up before it migrates.
func OpenStore() (*Store, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, err
	}
	return OpenStoreAt(dir)
}

// OpenStoreAt is OpenStore for the data directory dir.
func OpenStoreAt(dir string) (*Store, error) {
	// The kit's own mkdir fails with EEXIST when two first calls race, so create the directory here.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	migrations, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	db, err := sqlite.Open(filepath.Join(dir, dbFile), sqlite.Options{Migrations: migrations, Label: "qargus"})
	if err != nil {
		return nil, err
	}
	return &Store{db: db, dir: dir}, nil
}

// Dir is the data directory the store lives in; other state of qargus, such as logs, goes beside it.
func (s *Store) Dir() string { return s.dir }

// SQL returns the underlying handle for reads.
func (s *Store) SQL() *sql.DB { return s.db.SQL() }

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Tx is the part of a write transaction that callers use.
type Tx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Write runs fn in a BEGIN IMMEDIATE transaction and commits when fn returns nil. Taking the write lock up
// front lets a transaction that reads first wait for other processes instead of failing with SQLITE_BUSY.
func (s *Store) Write(ctx context.Context, fn func(Tx) error) (err error) {
	conn, err := s.db.SQL().Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			// Roll back on a context that survives a cancelled ctx.
			_, rbErr := conn.ExecContext(context.WithoutCancel(ctx), "ROLLBACK")
			err = errors.Join(err, rbErr)
		}
	}()
	if err = fn(conn); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}
