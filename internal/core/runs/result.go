package runs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// collect reads the result of the ended run. The project may be gone or have no pattern; then only the log is
// read. What could not be read goes to the end of the log, where `qargus test log` shows it; the result keeps the
// rest. It returns nil when the run has no test result.
func (h *Handle) collect(dir string) *results.Result {
	var pattern string
	err := h.s.SQL().QueryRow(`SELECT junit_pattern FROM projects WHERE id = ?`, h.run.ProjectID).Scan(&pattern)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	res, problems := results.Collect(dir, pattern, h.run.Started, h.run.Log, h.log.mask.Load().Apply)
	for _, p := range problems {
		_, _ = fmt.Fprintf(h.log, "qargus: test result: %s\n", p)
	}
	if res.Total() == 0 {
		return nil
	}
	return &res
}

// saveResult stores the result of a run in the transaction that records its end.
func saveResult(ctx context.Context, tx core.Tx, id string, res *results.Result) error {
	if res == nil {
		return nil
	}
	failures, err := json.Marshal(res.Failures)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO run_results (run_id, passed, failed, skipped, format, failures)
		VALUES (?, ?, ?, ?, ?, ?)`, id, res.Passed, res.Failed, res.Skipped, res.Format, string(failures))
	return err
}

// Result returns what was read of the tests of the run, or nil when the run has none: no format was found, the
// run is still running or it was lost.
func Result(ctx context.Context, s *core.Store, id string) (*results.Result, error) {
	if _, err := Get(ctx, s, id); err != nil {
		return nil, err
	}
	var res results.Result
	var failures string
	err := s.SQL().QueryRowContext(ctx, `SELECT passed, failed, skipped, format, failures FROM run_results WHERE run_id = ?`, id).
		Scan(&res.Passed, &res.Failed, &res.Skipped, &res.Format, &failures)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &res, json.Unmarshal([]byte(failures), &res.Failures)
}
