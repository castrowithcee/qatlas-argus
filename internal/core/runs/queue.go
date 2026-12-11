package runs

import (
	"context"
	"database/sql"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// Places are given in the order the runs were queued, which is the order of their rows: rowid grows with each
// insert, and inserts happen in write transactions, so the order holds across processes. A run that has no owner
// any more is marked lost first, so it holds no place.

// ahead counts the queued runs that were queued before the run.
func ahead(ctx context.Context, q rowQuerier, id string) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM runs WHERE state = 'queued'
		AND rowid < (SELECT rowid FROM runs WHERE id = ?)`, id).Scan(&n)
	return n, err
}

// grant gives the queued run a place if the budget has one for it: fewer runs run than allowed, counting the
// runs queued before it, which come first. It returns the place in the queue while the run has to wait, and the
// budget in force when it has a place now. It runs in one write transaction, so two processes never take the
// same place.
func grant(ctx context.Context, tx core.Tx, id string, now time.Time) (b Budget, position int, err error) {
	info, err := readBudget(ctx, tx)
	if err != nil {
		return b, 0, err
	}
	var running int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM runs WHERE state = 'running'`).Scan(&running); err != nil {
		return b, 0, err
	}
	before, err := ahead(ctx, tx, id)
	if err != nil {
		return b, 0, err
	}
	if running+before >= info.MaxRuns {
		return b, before + 1, nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE runs SET state = 'running', started_at = ? WHERE id = ? AND state = 'queued'`,
		stamp(now), id)
	return info.Budget, 0, err
}

// Position returns the place of the run in the queue, 1 for the run that is next, and 0 if it is not queued.
func Position(ctx context.Context, s *core.Store, id string) (int, error) {
	var state string
	if err := s.SQL().QueryRowContext(ctx, `SELECT state FROM runs WHERE id = ?`, id).Scan(&state); err != nil || state != string(Queued) {
		if err == sql.ErrNoRows {
			err = nil
		}
		return 0, err
	}
	n, err := ahead(ctx, s.SQL(), id)
	return n + 1, err
}

// Queue returns the running runs, then the queued runs in the order they get their places, each with its
// position, after the runs whose owner has gone are marked lost.
func Queue(ctx context.Context, s *core.Store) ([]Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	rows, err := s.SQL().QueryContext(ctx, `SELECT id FROM runs WHERE state IN ('running', 'queued')
		ORDER BY state = 'queued', rowid`)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	var out []Run
	place := 0
	for _, id := range ids {
		r, err := getRun(ctx, s.SQL(), id)
		if err != nil {
			continue // ended since the list was read
		}
		if r.State == Queued {
			place++
			r.Position = place
		}
		out = append(out, r)
	}
	return out, nil
}
