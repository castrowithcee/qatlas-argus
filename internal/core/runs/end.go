package runs

import (
	"context"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// record stores the end of the run and reports it to the status command.
func (h *Handle) record(state State, code *int, res *results.Result) (Run, error) {
	if err := h.store(state, code, res, false); err != nil {
		return h.run, err
	}
	h.reportEnd(h.ended(state, code))
	return getRun(context.Background(), h.s.SQL(), h.run.ID)
}

// store stores the end of the run, and that its repeat is due with repeat. It does not use the context of the
// caller, which a signal may have ended.
func (h *Handle) store(state State, code *int, res *results.Result, repeat bool) error {
	ctx := context.Background()
	h.mu.Lock()
	reason := h.reason
	h.mu.Unlock()
	return h.s.Write(ctx, func(tx core.Tx) error {
		if reason == ReasonServiceStopped {
			if err := giveBack(ctx, tx, h.run.ID); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE runs SET state = ?, ended_at = ?, exit_code = ?, reason = NULLIF(?, ''), repeat_pending = ? WHERE id = ?`,
			string(state), stamp(time.Now()), code, reason, repeat, h.run.ID)
		if err != nil {
			return err
		}
		return saveResult(ctx, tx, h.run.ID, res)
	})
}

// ended is the run as it ends now.
func (h *Handle) ended(state State, code *int) Run {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.run
	r.State, r.ExitCode, r.Ended, r.Reason = state, code, time.Now(), h.reason
	return r
}
