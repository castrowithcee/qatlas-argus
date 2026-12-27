package retention

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// Kind is a kind of data the clean-up removes.
type Kind string

// The kinds of data, in the order they are reported. A new kind joins this list and the list of steps.
const (
	KindLogs      Kind = "logs"
	KindRuns      Kind = "runs"
	KindMirrors   Kind = "mirrors"
	KindCheckouts Kind = "checkouts"
	KindTemp      Kind = "temp"
	KindCaches    Kind = "caches"
	KindFiles     Kind = "files"
)

// Kinds lists the kinds in the order they are shown.
var Kinds = []Kind{KindLogs, KindRuns, KindMirrors, KindCheckouts, KindTemp, KindCaches, KindFiles}

// Result is what a clean-up removed.
type Result struct {
	// Deleted counts what was removed, by kind; a run counts as one run, and its log as one log.
	Deleted map[Kind]int
	// Bytes is the space that was freed.
	Bytes int64
	// Skipped counts what could not be removed, as a file was still locked; the next clean-up tries again.
	Skipped int
}

// job is one clean-up: the store, the time it counts from, the periods and the result so far.
type job struct {
	s   *core.Store
	now time.Time
	cfg Info
	res Result
}

// steps are the removals a clean-up makes, in order; a step that fails does not stop the others.
var steps = []func(*job, context.Context) error{(*job).runsAndLogs, (*job).hostRuns, (*job).mirrors, (*job).leftovers, (*job).caches, (*job).runFiles}

// protected is the condition for runs that are never removed: runs that wait or run, lost runs whose clean-up
// recipe is still to run, failed runs that wait for their repeat, and the latest run, and the latest ended run, of
// each project, runner, recipe and ref, not counting repeats.
const protected = `r.state IN ('queued', 'running') OR (r.state = 'lost' AND r.cleanup_pending <> '') OR r.repeat_pending = 1 OR r.id IN (
	SELECT id FROM (SELECT v.id, ROW_NUMBER() OVER (PARTITION BY v.project_id, v.runner, v.recipe, COALESCE(v.ref, ''),
		v.state IN ('queued', 'running') ORDER BY julianday(v.started_at) DESC, v.rowid DESC) AS n FROM runs v WHERE v.repeat_of = '') WHERE n = 1)`

// Run cleans up the data of qargus as of now and notes the time. Lost runs are marked first, so a run whose
// process has gone no longer counts as running.
func Run(ctx context.Context, s *core.Store, now time.Time) (Result, error) {
	if err := s.Write(ctx, func(tx core.Tx) error { return setLastRun(ctx, tx, now) }); err != nil {
		return Result{}, err
	}
	return clean(ctx, s, now)
}

// RunDaily is Run unless the last clean-up started less than a day before now; it reports whether it ran. The
// time is noted in the same transaction that checks it, so of several processes only one cleans up.
func RunDaily(ctx context.Context, s *core.Store, now time.Time) (Result, bool, error) {
	due := false
	err := s.Write(ctx, func(tx core.Tx) error {
		last, ok, err := lastRunAt(ctx, tx)
		if err != nil || (ok && now.Sub(last) < 24*time.Hour) {
			return err
		}
		due = true
		return setLastRun(ctx, tx, now)
	})
	if err != nil || !due {
		return Result{}, false, err
	}
	res, err := clean(ctx, s, now)
	return res, true, err
}

// LastRun is when the last clean-up started; ok is false if there was none.
func LastRun(ctx context.Context, s *core.Store) (t time.Time, ok bool, err error) {
	return lastRunAt(ctx, s.SQL())
}

func lastRunAt(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) (time.Time, bool, error) {
	var sec int64
	err := q.QueryRowContext(ctx, `SELECT value FROM retention WHERE name = ?`, lastRun).Scan(&sec)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	return time.Unix(sec, 0), err == nil, err
}

func setLastRun(ctx context.Context, tx core.Tx, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO retention (name, value) VALUES (?, ?)
		ON CONFLICT (name) DO UPDATE SET value = excluded.value`, lastRun, now.Unix())
	return err
}

func clean(ctx context.Context, s *core.Store, now time.Time) (Result, error) {
	if err := runs.MarkLost(ctx, s); err != nil {
		return Result{}, err
	}
	cfg, err := Read(ctx, s)
	if err != nil {
		return Result{}, err
	}
	j := &job{s: s, now: now, cfg: cfg, res: Result{Deleted: map[Kind]int{}}}
	var errs []error
	for _, step := range steps {
		errs = append(errs, step(j, ctx))
	}
	return j.res, errors.Join(errs...)
}
