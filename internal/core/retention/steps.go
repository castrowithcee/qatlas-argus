package retention

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

type oldRun struct {
	id, log         string
	logOld, histOld bool
}

// oldRuns are the runs that are not protected and past the period of their log or of their history.
func (j *job) oldRuns(ctx context.Context) ([]oldRun, error) {
	logCut, histCut := stamp(j.now.Add(-j.cfg.LogPeriod())), stamp(j.now.Add(-j.cfg.HistoryPeriod()))
	rows, err := j.s.SQL().QueryContext(ctx, `SELECT r.id, r.log_path,
		julianday(COALESCE(r.ended_at, r.started_at)) < julianday(?), julianday(COALESCE(r.ended_at, r.started_at)) < julianday(?)
		FROM runs r WHERE NOT (`+protected+`)
		AND julianday(COALESCE(r.ended_at, r.started_at)) < julianday(?) ORDER BY r.rowid`,
		logCut, histCut, stamp(j.now.Add(-min(j.cfg.LogPeriod(), j.cfg.HistoryPeriod()))))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []oldRun
	for rows.Next() {
		var r oldRun
		if err := rows.Scan(&r.id, &r.log, &r.logOld, &r.histOld); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// deleteRun removes the row of the run with its results, unless it has become protected since it was listed.
func (j *job) deleteRun(ctx context.Context, id string) (bool, error) {
	gone := false
	err := j.s.Write(ctx, func(tx core.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM runs WHERE id = ? AND state NOT IN ('queued', 'running')
			AND NOT (state = 'lost' AND cleanup_pending <> '') AND repeat_pending = 0`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		gone = true
		_, err = tx.ExecContext(ctx, `DELETE FROM run_results WHERE run_id = ?`, id)
		return err
	})
	if gone {
		j.res.Deleted[KindRuns]++
	}
	return gone, err
}

// runsAndLogs removes the logs, with the files of the runs, and the rows of runs past their periods, and old
// logs that no row names.
func (j *job) runsAndLogs(ctx context.Context) error {
	old, err := j.oldRuns(ctx)
	if err != nil {
		return err
	}
	for _, r := range old {
		if r.histOld {
			if gone, err := j.deleteRun(ctx, r.id); err != nil {
				return err
			} else if !gone {
				continue
			}
		}
		j.remove(KindLogs, r.log)
		j.removeRunFiles(r.id)
	}
	for _, p := range older(filepath.Join(j.s.Dir(), "logs"), "*.log", j.now.Add(-max(j.cfg.LogPeriod(), grace))) {
		var n int
		id := strings.TrimSuffix(filepath.Base(p), ".log")
		if err := j.s.SQL().QueryRowContext(ctx, `SELECT (SELECT count(*) FROM runs WHERE id = ?)
			+ (SELECT count(*) FROM host_runs WHERE id = ?)`, id, id).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			j.remove(KindLogs, p)
		}
	}
	return nil
}

// mirrors removes the mirrors of projects that are no longer registered and have no waiting or running run.
func (j *job) mirrors(ctx context.Context) error {
	paths, _ := filepath.Glob(filepath.Join(j.s.Dir(), "mirrors", "*.git"))
	for _, p := range paths {
		id := strings.TrimSuffix(filepath.Base(p), ".git")
		var n int
		err := j.s.SQL().QueryRowContext(ctx, `SELECT (SELECT count(*) FROM projects WHERE id = ?)
			+ (SELECT count(*) FROM runs WHERE project_id = ? AND state IN ('queued', 'running'))`, id, id).Scan(&n)
		if err != nil {
			return err
		}
		if n == 0 && j.remove(KindMirrors, p) {
			_ = j.s.RemoveOwn(p + ".lock")
		}
	}
	return nil
}

// leftovers removes the checkouts and temporary directories that no waiting or running run, and no lost run
// with its clean-up still to run, owns.
func (j *job) leftovers(ctx context.Context) error {
	rows, err := j.s.SQL().QueryContext(ctx, `SELECT id FROM runs WHERE state IN ('queued', 'running')
		OR (state = 'lost' AND cleanup_pending <> '')`)
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		keep[id] = true
	}
	if err := rows.Close(); err != nil {
		return err
	}
	removed := false
	for _, k := range []struct {
		kind Kind
		dir  string
	}{{KindCheckouts, "work"}, {KindTemp, "tmp"}} {
		for _, p := range older(filepath.Join(j.s.Dir(), k.dir), "*", j.now.Add(-grace)) {
			if !keep[filepath.Base(p)] && j.remove(k.kind, p) && k.kind == KindCheckouts {
				removed = true
			}
		}
	}
	if removed {
		return j.s.PruneMirrors(ctx)
	}
	return nil
}
