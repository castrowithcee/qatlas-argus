package runs

import (
	"context"
	"errors"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// supersede asks the owners to cancel, with ReasonSuperseded, the waiting runs of the project that the automatic
// runs started for the same ref and recipe on another commit than r, or on the same one merged with another state of
// a target branch, and the running ones where the project is set to. It runs in the transaction that inserts r, so r is never taken for an older run, and a run that another
// process queues at the same time is seen by one of them. Only runs with a ref count: those of older releases,
// manual runs and runs for tags have none.
func supersede(ctx context.Context, tx core.Tx, r Run) error {
	if r.Origin != OriginPoll || r.Ref == "" {
		return nil
	}
	if r.RepeatOf != "" {
		return refuseLateRepeat(ctx, tx, r)
	}
	_, err := tx.ExecContext(ctx, `UPDATE runs SET cancel_requested = 1, cancel_reason = ?
		WHERE project_id = ? AND origin = 'poll' AND ref = ? AND recipe = ? AND (commit_id <> ? OR target_commit <> ?) AND id <> ?
		AND cancel_requested = 0 AND (state = 'queued' OR (state = 'running' AND
			(SELECT watch_cancel_running FROM projects WHERE id = ?) = 1))`,
		ReasonSuperseded, r.ProjectID, r.Ref, r.Recipe, r.Commit, r.TargetCommit, r.ID, r.ProjectID)
	return err
}

// errSuperseded refuses the repeat of a run whose branch has moved on.
var errSuperseded = errors.New("a newer commit of the branch is tested already")

// refuseLateRepeat refuses the repeat r where a newer run would have cancelled it had it waited by then. A repeat
// supersedes nothing itself, as its commit is the older one.
func refuseLateRepeat(ctx context.Context, tx core.Tx, r Run) error {
	var newer int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM runs WHERE project_id = ? AND origin = 'poll' AND ref = ?
		AND recipe = ? AND (commit_id <> ? OR target_commit <> ?) AND repeat_of = ''
		AND rowid > (SELECT rowid FROM runs WHERE id = ?)`,
		r.ProjectID, r.Ref, r.Recipe, r.Commit, r.TargetCommit, r.RepeatOf).Scan(&newer)
	if err == nil && newer > 0 {
		return errSuperseded
	}
	return err
}
