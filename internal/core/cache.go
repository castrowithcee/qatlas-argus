package core

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// CachesDir is the directory below the data directory that holds one cache directory for each project.
func (s *Store) CachesDir() string { return filepath.Join(s.dir, "cache") }

// CacheDir is the cache directory of the project with the ID, which outlives the runs of the project. The ID
// comes from the database, never from a user's input.
func (s *Store) CacheDir(projectID string) string { return filepath.Join(s.CachesDir(), projectID) }

// MakeCache creates the cache directory of the project, readable only by the user, and notes that a run of the
// project starts at now, which is the time of its last use.
func MakeCache(ctx context.Context, s *Store, projectID string, now time.Time) error {
	if err := os.MkdirAll(s.CacheDir(projectID), 0o700); err != nil {
		return err
	}
	return s.Write(ctx, func(tx Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO cache_use (project_id, used_at) VALUES (?, ?)
			ON CONFLICT (project_id) DO UPDATE SET used_at = excluded.used_at`, projectID, now.Unix())
		return err
	})
}
