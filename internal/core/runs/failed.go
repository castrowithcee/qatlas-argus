package runs

import (
	"context"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// LatestFailed returns the open failures of all projects, the newest end first. For each recipe of each project
// and each list of arguments it looks at the latest run that ended with a verdict. It is an open failure if that
// verdict is Failed and the recipe has not passed without arguments since, which by custom runs everything. So a
// pass of a part never hides the failure of the whole. Runs with unknown arguments count as one list of their
// own.
//
// A verdict is Passed or Failed. A run the user cancelled and a run that was lost say nothing about the state of
// the code, so they are skipped and the run before them counts. The repeat of a failed run is skipped too: the
// failure stays open even if the repeat passed. Runs of a project that was removed are left out.
// It has no limit, so no failure goes unseen.
func LatestFailed(ctx context.Context, s *core.Store) ([]Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	// julianday reads the stored RFC 3339 times, which do not sort as text once their fractions differ in length.
	// PARTITION BY puts the NULL of unknown arguments in one group.
	return queryRuns(ctx, s, ` WHERE r.id IN (SELECT id FROM (
		SELECT id, state, place,
			ROW_NUMBER() OVER (PARTITION BY project_id, recipe, args ORDER BY place DESC) AS n,
			MAX(CASE WHEN state = 'passed' AND args = ? THEN place ELSE 0 END) OVER (PARTITION BY project_id, recipe) AS whole
		FROM (SELECT v.id, v.project_id, v.recipe, v.args, v.state,
				ROW_NUMBER() OVER (PARTITION BY v.project_id, v.recipe ORDER BY julianday(v.ended_at), v.rowid) AS place
			FROM runs v JOIN projects q ON q.id = v.project_id WHERE v.state IN ('passed', 'failed') AND v.repeat_of = ''))
		WHERE n = 1 AND state = 'failed' AND place > whole)
		ORDER BY julianday(r.ended_at) DESC, r.rowid DESC`, noArgs)
}

// FailedOf picks the open failures of a recipe of the task runner from what LatestFailed returned.
func FailedOf(failed []Run, projectID, runner, recipe string) []Run {
	var out []Run
	for _, r := range failed {
		if r.ProjectID == projectID && r.Runner == runner && r.Recipe == recipe {
			out = append(out, r)
		}
	}
	return out
}
