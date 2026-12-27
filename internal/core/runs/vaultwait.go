package runs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// An automatic run whose project needs values of a locked vault is queued with ReasonVaultLocked. While it has that
// reason it takes no place in the queue. Once the vault is open it gets its values, keeps them whatever the vault does
// afterwards, and waits for a place in the order in which it was queued.

// vaultEvery is how often a run that waits for the vault asks it; tests shorten it.
var vaultEvery = 5 * time.Second

// startValues returns the values for a new run. For an automatic run a locked vault is no error but the reason to wait,
// except for a repeat, as the failure is reported only after it.
func startValues(ctx context.Context, s *core.Store, r *Run) ([]vault.Value, error) {
	values, err := projectValues(ctx, s, r.ProjectID, r.Project)
	if r.Origin == OriginPoll && r.RepeatOf == "" && errors.Is(err, vault.ErrLocked) {
		r.Reason = ReasonVaultLocked
		return nil, nil
	}
	return values, err
}

// awaitValues reports whether the run still waits for the vault, after asking it if it is time to. It never asks for a
// run that has its values, as each answer of an open vault restarts the time until the vault locks.
func (h *Handle) awaitValues(ctx context.Context) (bool, error) {
	if h.Run().Reason != ReasonVaultLocked {
		return false, nil
	}
	if time.Since(h.asked) < vaultEvery {
		return true, nil
	}
	values, err := projectValues(ctx, h.s, h.run.ProjectID, h.run.Project)
	h.asked = time.Now()
	if errors.Is(err, vault.ErrLocked) {
		return true, nil
	}
	h.mu.Lock()
	if h.cancelling {
		h.mu.Unlock()
		return true, nil
	}
	h.run.Reason = ""
	if err != nil {
		h.reason = ReasonVaultFailed
	}
	h.mu.Unlock()
	if err != nil {
		_, _ = fmt.Fprintf(h.log, "qargus: the run did not start: %v\n", err)
		return false, err
	}
	h.values = values
	h.log.mask.Store(maskOf(values))
	return false, h.s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE runs SET reason = NULL WHERE id = ?`, h.run.ID)
		return err
	})
}

// CancelVaultWait is CancelWith for a run that waits for the vault; any other run goes on.
func (h *Handle) CancelVaultWait(reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.run.Reason == ReasonVaultLocked {
		h.cancelLocked(reason)
	}
}

// giveBack lets the next query of the remote find the commit of the run again, if the run still waits for the vault and
// nobody asked for its cancel. Nothing changes where the ref has a newer commit by now. It runs in the transaction that
// ends the run because its owner stopped or is gone, before that end is written.
func giveBack(ctx context.Context, tx core.Tx, id string) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM watch_seen WHERE (project_id, ref, commit_id) IN
		(SELECT project_id, watched_ref, commit_id FROM runs
			WHERE id = ? AND state = 'queued' AND reason = ? AND cancel_requested = 0)`, id, ReasonVaultLocked)
	return err
}
