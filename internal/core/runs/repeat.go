package runs

import (
	"context"
	"errors"
	"fmt"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// A failed run on a commit is repeated once where the project or the request asks for it: as a run of its own that
// queues like any other, on the same code. The process that owns the failed run owns the repeat. It holds the lock
// of the failed run until the repeat has ended and reports the failure to the status command only then, once. The
// column repeat_pending marks the time between, so if the owner goes, another process reports the failure.

// repeat is what a handle keeps for the repeat of its run; the mutex of the handle guards it.
type repeat struct {
	// wanted is fixed at the start of the run.
	wanted bool
	// run is the repeat once it is queued; until then stop ends its preparation.
	run  *Handle
	stop context.CancelFunc
	// cancelled keeps the repeat from starting; reason is recorded with a repeat that is cancelled.
	cancelled bool
	reason    string
}

// cancel cancels the repeat, also one that has not begun; the caller holds the mutex of the handle.
func (r *repeat) cancel(reason string) {
	if r.cancelled {
		return
	}
	r.cancelled, r.reason = true, reason
	switch {
	case r.run != nil:
		r.run.CancelWith(reason)
	case r.stop != nil:
		r.stop()
	}
}

// wantsRepeat reports whether the run of req is repeated when it fails; a repeat never is.
func wantsRepeat(p core.Project, req Request) bool {
	if req.repeatOf != "" {
		return false
	}
	if req.Repeat != nil {
		return *req.Repeat
	}
	return p.RepeatFailed
}

// recordRepeated records the run, whose recipe failed with code, runs it once more and then reports the failure to
// the status command. The result stays that of the first run.
func (h *Handle) recordRepeated(code *int, res *results.Result) (Run, error) {
	if err := h.store(Failed, code, res, true); err != nil {
		return h.run, err
	}
	r := h.ended(Failed, code)
	h.removeDirs()
	rep, err := h.runRepeat()
	switch {
	case err != nil:
		_, _ = fmt.Fprintf(h.log, "qargus: the failed run was not repeated: %v\n", err)
	case rep.State == Passed:
		_, _ = fmt.Fprintf(h.log, "qargus: the repeat %s passed: the failure is probably flaky, the run stays failed\n", rep.ID)
	default:
		_, _ = fmt.Fprintf(h.log, "qargus: the repeat %s ended as %s\n", rep.ID, rep.State)
	}
	r.Repeat, r.RepeatState = rep.ID, rep.State
	if endRepeat(h.s, r.ID) {
		h.reportEnd(r)
	}
	return getRun(context.Background(), h.s.SQL(), r.ID)
}

// runRepeat starts the repeat of the run, on the same state of a target branch, and waits for its end.
func (h *Handle) runRepeat() (Run, error) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	h.mu.Lock()
	h.repeat.stop = stop
	cancelled := h.repeat.cancelled
	h.mu.Unlock()
	if cancelled {
		return Run{}, errors.New("it was cancelled")
	}
	p, ok := projectOf(ctx, h.s, h.run.ProjectID)
	if !ok {
		return Run{}, errors.New("the project was removed")
	}
	rep, err := startCommit(ctx, h.s, p, Request{Recipe: h.run.Recipe, Args: h.run.Args, Commit: h.run.Commit,
		TargetBranch: h.run.TargetBranch, TargetCommit: h.run.TargetCommit, Origin: h.run.Origin, Ref: h.run.Ref, repeatOf: h.run.ID})
	if err != nil {
		return Run{}, err
	}
	h.mu.Lock()
	h.repeat.run = rep
	cancelled, reason := h.repeat.cancelled, h.repeat.reason
	h.mu.Unlock()
	if cancelled {
		rep.CancelWith(reason)
	}
	_, _ = fmt.Fprintf(h.log, "qargus: the recipe failed, so the commit is tested once more as run %s, log %s\n", rep.run.ID, rep.run.Log)
	return rep.Wait()
}

// endRepeat ends the wait of a failed run for its repeat and reports whether this call did, so that only one
// process reports the failure.
func endRepeat(s *core.Store, id string) bool {
	res, err := s.SQL().Exec(`UPDATE runs SET repeat_pending = 0 WHERE id = ? AND repeat_pending = 1`, id)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// settleRepeats reports the failed runs whose owner has gone before it did, as their repeat never ended or was
// marked lost before.
func settleRepeats(ctx context.Context, s *core.Store) error {
	rows, err := s.SQL().QueryContext(ctx, `SELECT id FROM runs WHERE repeat_pending = 1`)
	if err != nil {
		return err
	}
	var gone []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		if ownerGone(lockPath(s, id)) {
			gone = append(gone, id)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, id := range gone {
		if endRepeat(s, id) {
			reportOrphan(s, id)
		}
	}
	return nil
}
