package runs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/fileretry"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

const selectHostRun = `SELECT h.id, h.host, h.address, h.instance, h.host_run, h.project_id, COALESCE(p.name, h.project), h.recipe,
	h.runner, h.args, h.commit_id, h.target_branch, h.target_commit, h.started_at, COALESCE(h.ended_at, ''), h.exit_code,
	h.state, h.position, h.reason, h.notice, h.repeat_run, h.repeat_state, h.variables, h.log_path, h.log_due,
	h.host_files, h.host_bytes, h.host_removed, h.host_removed_bytes, h.files_fetched, h.files_omitted, h.files_gone
	FROM host_runs h LEFT JOIN projects p ON p.id = h.project_id`

// scanHostRun reads a row of selectHostRun with the state as it is stored.
func scanHostRun(row interface{ Scan(...any) error }) (Run, error) {
	r := Run{Origin: OriginManual}
	var started, ended, args, variables string
	var code sql.NullInt64
	if err := row.Scan(&r.ID, &r.Host, &r.HostAddress, &r.HostInstance, &r.HostRun, &r.ProjectID, &r.Project, &r.Recipe,
		&r.Runner, &args, &r.Commit, &r.TargetBranch, &r.TargetCommit, &started, &ended, &code,
		&r.State, &r.Position, &r.Reason, &r.Notice, &r.Repeat, &r.RepeatState, &variables, &r.Log, &r.LogDue,
		&r.HostFiles.Count, &r.HostFiles.Bytes, &r.HostFiles.Removed, &r.HostFiles.RemovedBytes, &r.HostFiles.Fetched,
		&r.HostFiles.Omitted, &r.HostFiles.Gone); err != nil {
		return Run{}, err
	}
	r.Started, _ = time.Parse(time.RFC3339Nano, started)
	if ended != "" {
		r.Ended, _ = time.Parse(time.RFC3339Nano, ended)
	}
	if code.Valid {
		c := int(code.Int64)
		r.ExitCode = &c
	}
	if err := json.Unmarshal([]byte(args), &r.Args); err != nil {
		return Run{}, fmt.Errorf("the arguments of run %s: %w", r.ID, err)
	}
	var err error
	if r.Variables, err = decodeVariables(variables); err != nil {
		return Run{}, fmt.Errorf("the variables of run %s: %w", r.ID, err)
	}
	return r, nil
}

// derivePending gives an open entry that no process follows the state Pending.
func derivePending(s *core.Store, r Run) Run {
	// Files fetched before and removed here since are not fetched any more.
	r.HostFiles.Fetched = r.HostFiles.Fetched && (r.HostFiles.Count == r.HostFiles.Omitted || s.HasRunFiles(r.ID))
	if (r.State == Queued || r.State == Running) && !HostRunFollowed(s, r.ID) {
		r.State, r.Position = Pending, 0
	}
	return r
}

// HostRunFollowed reports whether a process of this machine follows the run of the entry.
func HostRunFollowed(s *core.Store, id string) bool { return !ownerGone(HostLock(s, id)) }

func getHostRun(ctx context.Context, s *core.Store, id string) (Run, error) {
	r, err := scanHostRun(s.SQL().QueryRowContext(ctx, selectHostRun+` WHERE h.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, fmt.Errorf("%w: no run %q", ErrNoRun, id)
	}
	return derivePending(s, r), err
}

func queryHostRuns(ctx context.Context, s *core.Store, tail string, args ...any) ([]Run, error) {
	rows, err := s.SQL().QueryContext(ctx, selectHostRun+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		r, err := scanHostRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, derivePending(s, r))
	}
	return out, rows.Err()
}

// hostHistory is History for the runs on hosts. p is the project of the filter where it is registered here; an entry
// from before that has only its name.
func hostHistory(ctx context.Context, s *core.Store, f Filter, p core.Project) ([]Run, error) {
	where, args := ` WHERE 1 = 1`, []any{}
	if f.Project != "" {
		where, args = where+` AND (h.project_id = ? AND h.project_id <> '' OR h.project_id = '' AND h.project = ? COLLATE NOCASE)`,
			append(args, p.ID, f.Project)
	}
	if f.Recipe != "" {
		where, args = where+` AND h.recipe = ?`, append(args, f.Recipe)
	}
	return queryHostRuns(ctx, s, where+` ORDER BY h.started_at DESC, h.id DESC LIMIT ?`, append(args, f.Limit)...)
}

// HistoryOnHost are the runs this machine started on the host h, the newest first, at most limit.
func HistoryOnHost(ctx context.Context, s *core.Store, h core.Host, limit int) ([]Run, error) {
	return queryHostRuns(ctx, s, ` WHERE h.host = ? COLLATE NOCASE OR h.address = ? ORDER BY h.started_at DESC, h.id DESC LIMIT ?`,
		h.Name, h.Address, limit)
}

// OwesResult reports whether a result or a part of a log that the host h can still send is due. It asks only the entries
// here; which service answers at h is for the contact to tell.
func OwesResult(ctx context.Context, s *core.Store, h core.Host) (bool, error) {
	list, err := queryHostRuns(ctx, s, ` WHERE (h.host = ? COLLATE NOCASE OR h.address = ?) AND h.instance <> ''
		AND (h.state IN ('queued', 'running') OR h.log_due = 1)`, h.Name, h.Address)
	return slices.ContainsFunc(list, Run.Due), err
}

// FollowedOnHosts are the waiting and running runs on hosts that a process of this machine follows, the oldest first.
// Whether one that nothing follows still goes on only its host knows, so it is Pending and not among them.
func FollowedOnHosts(ctx context.Context, s *core.Store) ([]Run, error) {
	list, err := queryHostRuns(ctx, s, ` WHERE h.state IN ('queued', 'running') ORDER BY h.started_at, h.id`)
	return slices.DeleteFunc(list, func(r Run) bool { return r.State == Pending }), err
}

// DueOnHost are the entries whose result or whole log is still due from the host with the ID instance, the oldest
// first. The ID, not name or address, decides: another host may have those by now.
func DueOnHost(ctx context.Context, s *core.Store, instance string) ([]Run, error) {
	if instance == "" {
		return nil, nil
	}
	list, err := queryHostRuns(ctx, s, ` WHERE h.instance = ? AND (h.state IN ('queued', 'running') OR h.log_due = 1)
		ORDER BY h.started_at, h.id`, instance)
	return slices.DeleteFunc(list, func(r Run) bool { return !r.Due() }), err
}

// Due reports whether the result or a part of the log is still to be fetched from the host of the run.
func (r Run) Due() bool {
	return r.State == Pending || r.LogDue && r.State != Queued && r.State != Running
}

// LatestFailedOnHosts is LatestFailed for the runs on hosts. Each host counts apart, and apart from this machine, as
// they may hold other states of the project. Failures on a host that is not registered any more are left out.
func LatestFailedOnHosts(ctx context.Context, s *core.Store) ([]Run, error) {
	return queryHostRuns(ctx, s, ` WHERE h.id IN (SELECT id FROM (
		SELECT id, state, place,
			ROW_NUMBER() OVER (PARTITION BY place_of, project, recipe, args ORDER BY place DESC) AS n,
			MAX(CASE WHEN state = 'passed' AND args = ? THEN place ELSE 0 END) OVER (PARTITION BY place_of, project, recipe) AS whole
		FROM (SELECT v.id, v.recipe, v.args, v.state, COALESCE(q.name, v.project) AS project,
				CASE WHEN v.instance <> '' THEN v.instance ELSE v.address END AS place_of,
				ROW_NUMBER() OVER (ORDER BY julianday(v.ended_at), v.rowid) AS place
			FROM host_runs v LEFT JOIN projects q ON q.id = v.project_id
			WHERE v.state IN ('passed', 'failed') AND (v.project_id = '' OR q.id IS NOT NULL)
				AND EXISTS (SELECT 1 FROM hosts o WHERE o.name = v.host OR o.address = v.address)))
		WHERE n = 1 AND state = 'failed' AND place > whole)
		ORDER BY julianday(h.ended_at) DESC, h.rowid DESC`, noArgs)
}

func insertHostRun(ctx context.Context, s *core.Store, r Run, asked time.Time) error {
	return s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO host_runs (id, host, address, instance, host_run, project_id, project, recipe, runner,
			args, commit_id, target_branch, target_commit, created_at, started_at, state, position, log_path)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, r.ID, r.Host, r.HostAddress, r.HostInstance, r.HostRun,
			r.ProjectID, r.Project, r.Recipe, r.Runner, encodeArgs(r.Args), r.Commit, r.TargetBranch, r.TargetCommit,
			stamp(asked), stamp(r.Started), string(r.State), r.Position, r.Log)
		return err
	})
}

// endHostRun stores the end of the run of the entry unless it has one already.
func endHostRun(ctx context.Context, s *core.Store, id string, sent Run, res *results.Result, logDue bool) error {
	sent, err := checkSent(sent)
	if err != nil {
		return err
	}
	if sent.State == Queued || sent.State == Running {
		return fmt.Errorf("%w: the host sent the end of a run that goes on", core.ErrInvalid)
	}
	err = s.Write(ctx, func(tx core.Tx) error {
		old, err := scanHostRun(tx.QueryRowContext(ctx, selectHostRun+` WHERE h.id = ?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: no run %q", ErrNoRun, id)
		}
		if err != nil || old.State != Queued && old.State != Running {
			return err
		}
		if sent.ID != old.HostRun || sent.Recipe != old.Recipe || !strings.EqualFold(sent.Commit, old.Commit) {
			return errOtherRun
		}
		started, ended := hostTimes(old, sent, time.Now())
		if sent.Runner == "" {
			sent.Runner = old.Runner
		}
		_, err = tx.ExecContext(ctx, `UPDATE host_runs SET state = ?, position = 0, started_at = ?, ended_at = ?, exit_code = ?, reason = ?,
			notice = ?, runner = ?, target_commit = ?, repeat_run = ?, repeat_state = ?, variables = ?, log_due = ?,
			host_files = ?, host_bytes = ?, host_removed = ?, host_removed_bytes = ? WHERE id = ?`,
			string(sent.State), stamp(started), stamp(ended), sent.ExitCode, sent.Reason, sent.Notice, sent.Runner, sent.TargetCommit,
			sent.Repeat, string(sent.RepeatState), encodeVariables(sent.Variables), logDue,
			sent.SentFiles, sent.SentBytes, sent.FilesRemoved, sent.FilesRemovedBytes, id)
		if err != nil {
			return err
		}
		return saveResult(ctx, tx, id, res)
	})
	return err
}

// hostTimes are the start and end of a run in the clock of this machine: the duration is that of the host, the start
// the one seen here, or for a run whose start was not seen that of the host as far as it can be true.
func hostTimes(old, sent Run, now time.Time) (started, ended time.Time) {
	took := max(sent.Ended.Sub(sent.Started), 0)
	if sent.Ended.IsZero() {
		took = 0
	}
	started = old.Started
	if old.State == Queued {
		started = between(sent.Started, old.Started, now.Add(-took))
	}
	return started, between(started.Add(took), started, now)
}

// changeHostRun runs an UPDATE and reports whether it matched.
func changeHostRun(ctx context.Context, s *core.Store, query string, args ...any) (bool, error) {
	var n int64
	err := s.Write(ctx, func(tx core.Tx) error {
		res, err := tx.ExecContext(ctx, query, args...)
		if err == nil {
			n, err = res.RowsAffected()
		}
		return err
	})
	return err == nil && n > 0, err
}

// renameLog puts the log at from in the place of the one at to, which on Windows somebody may be reading.
func renameLog(from, to string) error {
	return fileretry.Do(func() error { return os.Rename(from, to) }, fileretry.Options{Transient: fileretry.Transient})
}
