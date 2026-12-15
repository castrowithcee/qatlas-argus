package runs

import (
	"context"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// LatestFailed returns, for each recipe of each project, its latest run that ended with a verdict, but only if
// that verdict is a failure; the newest end first. A verdict is Passed or Failed. A run the user cancelled and a
// run that was lost say nothing about the state of the code, so they are skipped and the run before them
// counts. Runs of a project that was removed are left out. It has no limit, so no failure goes unseen.
func LatestFailed(ctx context.Context, s *core.Store) ([]Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	// julianday reads the stored RFC 3339 times, which do not sort as text once their fractions differ in length.
	return queryRuns(ctx, s, ` WHERE r.id IN (SELECT id FROM (
		SELECT v.id, v.state, ROW_NUMBER() OVER (PARTITION BY v.project_id, v.recipe
			ORDER BY julianday(v.ended_at) DESC, v.rowid DESC) AS n
		FROM runs v JOIN projects q ON q.id = v.project_id WHERE v.state IN ('passed', 'failed'))
		WHERE n = 1 AND state = 'failed')
		ORDER BY julianday(r.ended_at) DESC, r.rowid DESC`)
}
