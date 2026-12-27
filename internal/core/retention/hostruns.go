package retention

import (
	"context"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// latestOnHost is the condition for the latest ended run of each host, project, runner and recipe, which stays as the
// one of this machine does. A run whose result is still due is not among them, so it goes with the history.
const latestOnHost = `h.id IN (SELECT id FROM (SELECT v.id, ROW_NUMBER() OVER (
	PARTITION BY CASE WHEN v.instance <> '' THEN v.instance ELSE v.address END, v.project_id, v.project, v.runner, v.recipe
	ORDER BY julianday(v.started_at) DESC, v.rowid DESC) AS n
	FROM host_runs v WHERE v.state NOT IN ('queued', 'running')) WHERE n = 1)`

// hostRuns removes the logs, with the fetched files, and the rows of the runs on hosts past their periods, except
// those a process follows.
func (j *job) hostRuns(ctx context.Context) error {
	old, err := j.oldHostRuns(ctx)
	if err != nil {
		return err
	}
	for _, r := range old {
		if runs.HostRunFollowed(j.s, r.id) {
			continue
		}
		if r.histOld {
			if err := j.deleteHostRun(ctx, r.id); err != nil {
				return err
			}
		} else if _, err := j.s.SQL().ExecContext(ctx, `UPDATE host_runs SET log_due = 0
			WHERE id = ? AND state NOT IN ('queued', 'running')`, r.id); err != nil {
			return err // else the next contact would fetch the log again
		}
		j.remove(KindLogs, r.log)
		j.removeRunFiles(r.id)
	}
	return nil
}

func (j *job) oldHostRuns(ctx context.Context) ([]oldRun, error) {
	logCut, histCut := stamp(j.now.Add(-j.cfg.LogPeriod())), stamp(j.now.Add(-j.cfg.HistoryPeriod()))
	rows, err := j.s.SQL().QueryContext(ctx, `SELECT id, log_path, last < julianday(?), last < julianday(?)
		FROM (SELECT h.id, h.log_path, julianday(COALESCE(h.ended_at, h.started_at)) AS last FROM host_runs h WHERE NOT (`+latestOnHost+`))
		WHERE last < max(julianday(?), julianday(?)) ORDER BY last`, logCut, histCut, logCut, histCut)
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

func (j *job) deleteHostRun(ctx context.Context, id string) error {
	err := j.s.Write(ctx, func(tx core.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM host_runs WHERE id = ?`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM run_results WHERE run_id = ?`, id)
		return err
	})
	if err == nil {
		j.res.Deleted[KindRuns]++
		_ = j.s.RemoveOwn(runs.HostLock(j.s, id)) // left behind by a process that was killed
		runs.RemoveHostFetchFiles(j.s, id)
	}
	return err
}
