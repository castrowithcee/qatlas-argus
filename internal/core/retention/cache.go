package retention

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// busy reports whether the project has a run that waits or runs.
func busy(ctx context.Context, s *core.Store, projectID string) (bool, error) {
	var n int
	err := s.SQL().QueryRowContext(ctx, `SELECT count(*) FROM runs WHERE project_id = ? AND state IN ('queued', 'running')`,
		projectID).Scan(&n)
	return n > 0, err
}

// caches removes the cache of a project that no run has used for the period, and that of a project that is no
// longer registered, unless the project has a run that waits or runs. A cache without a recorded use counts from
// the time its directory was last changed.
func (j *job) caches(ctx context.Context) error {
	cutoff := j.now.Add(-j.cfg.CachePeriod())
	dirs, _ := filepath.Glob(filepath.Join(j.s.CachesDir(), "*"))
	for _, p := range dirs {
		id := filepath.Base(p)
		var registered int
		var used *int64
		err := j.s.SQL().QueryRowContext(ctx, `SELECT (SELECT count(*) FROM projects WHERE id = ?),
			(SELECT used_at FROM cache_use WHERE project_id = ?)`, id, id).Scan(&registered, &used)
		if err != nil {
			return err
		}
		last := time.Time{}
		if used != nil {
			last = time.Unix(*used, 0)
		} else if info, err := os.Lstat(p); err == nil {
			last = info.ModTime()
		}
		if registered > 0 && !last.Before(cutoff) {
			continue
		}
		if b, err := busy(ctx, j.s, id); err != nil {
			return err
		} else if b {
			continue
		}
		if j.remove(KindCaches, p) {
			if _, err := j.s.SQL().ExecContext(ctx, `DELETE FROM cache_use WHERE project_id = ?`, id); err != nil {
				return err
			}
		}
	}
	return nil
}

// ClearCache empties the cache directory of the named project and returns what it removed. It refuses while a
// run of the project waits or runs. Only entries inside the cache directory of the project are removed, and a
// link is removed itself, never followed.
func ClearCache(ctx context.Context, s *core.Store, project string) (Result, error) {
	p, err := s.FindProject(ctx, project)
	if err != nil {
		return Result{}, err
	}
	if b, err := busy(ctx, s, p.ID); err != nil {
		return Result{}, err
	} else if b {
		return Result{}, fmt.Errorf("%w: project %q has a run that waits or runs, so its cache stays", core.ErrInvalid, p.Name)
	}
	j := &job{s: s, res: Result{Deleted: map[Kind]int{}}}
	entries, _ := os.ReadDir(s.CacheDir(p.ID))
	for _, e := range entries {
		j.remove(KindCaches, filepath.Join(s.CacheDir(p.ID), e.Name()))
	}
	// An emptied cache counts once, whatever the number of its entries.
	j.res.Deleted[KindCaches] = min(j.res.Deleted[KindCaches], 1)
	if j.res.Skipped > 0 {
		return j.res, fmt.Errorf("%d entries of the cache could not be removed", j.res.Skipped)
	}
	return j.res, nil
}
