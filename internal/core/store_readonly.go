package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// ErrSchema is wrapped by OpenStoreReadOnly for a database of another version of qargus.
var ErrSchema = errors.New("the database has the format of another version of qargus")

// MigrateStore brings a database of an earlier version in the data directory dir to the format of this program. It
// creates none.
func MigrateStore(ctx context.Context, dir string) error {
	s, err := OpenStoreReadOnly(ctx, dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case errors.Is(err, ErrSchema):
		s, err = OpenStoreAt(dir)
	}
	if err != nil {
		return err
	}
	return s.Close()
}

type readOnlyDB struct{ db *sql.DB }

func (r readOnlyDB) SQL() *sql.DB { return r.db }
func (r readOnlyDB) Close() error { return r.db.Close() }

// OpenStoreReadOnly opens the database of the data directory dir for reading only: it creates nothing, migrates
// nothing and takes no backup. Without a database the error wraps fs.ErrNotExist.
func OpenStoreReadOnly(ctx context.Context, dir string) (*Store, error) {
	path, err := filepath.Abs(filepath.Join(dir, dbFile))
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	q := url.Values{"mode": {"ro"}, "_pragma": {"busy_timeout(5000)", "query_only(1)"}}
	// Without a write-ahead log nothing is pending, and only "immutable" keeps SQLite from creating one.
	if _, err := os.Stat(path + "-wal"); errors.Is(err, fs.ErrNotExist) {
		q.Set("immutable", "1")
	}
	slash := filepath.ToSlash(path)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash
	}
	slash = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23").Replace(slash)
	db, err := sql.Open("sqlite", "file://"+slash+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	if err := checkSchema(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: readOnlyDB{db}, dir: dir}, nil
}

// checkSchema compares the applied migrations with those of this program; the kit records one row for each.
func checkSchema(ctx context.Context, db *sql.DB) error {
	known, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return err
	}
	var applied int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&applied); err != nil {
		return fmt.Errorf("cannot read the database: %w", err)
	}
	if applied != len(known) {
		return fmt.Errorf("%w (%d of %d steps)", ErrSchema, applied, len(known))
	}
	return nil
}

// CheckRemote asks the remote of the project for its refs, as the watch does, without the SSH agent. It changes
// nothing.
func (s *Store) CheckRemote(ctx context.Context, p Project) error {
	_, err := s.remoteRefs(WithoutSSHAgent(ctx), p)
	return err
}
