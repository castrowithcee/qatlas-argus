package runs

import (
	"context"
	"slices"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// LatestByRecipe returns the latest run of each recipe of the project with the ID, in whatever state, the newest
// first; a queued run has its Position. It may be a run of a part, so its arguments and the open failures of
// LatestFailed belong beside it. The repeat of a failed run does not count, as the failure is the result.
// Recipes of the same name in both task runners count apart.
func LatestByRecipe(ctx context.Context, s *core.Store, projectID string) ([]Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	// julianday for the reason LatestFailed gives.
	last, err := queryRuns(ctx, s, ` WHERE r.id IN (SELECT id FROM (
		SELECT v.id, ROW_NUMBER() OVER (PARTITION BY v.runner, v.recipe
			ORDER BY julianday(v.started_at) DESC, v.rowid DESC) AS n
		FROM runs v WHERE v.project_id = ? AND v.repeat_of = '') WHERE n = 1)
		ORDER BY julianday(r.started_at) DESC, r.rowid DESC`, projectID)
	if err != nil {
		return nil, err
	}
	for i := range last {
		if last[i].State != Queued {
			continue
		}
		if last[i].Position, err = Position(ctx, s, last[i].ID); err != nil {
			return nil, err
		}
	}
	return last, nil
}

// OfRecipe picks the run of a recipe of the task runner from what LatestByRecipe returned.
func OfRecipe(last []Run, runner, recipe string) (Run, bool) {
	i := slices.IndexFunc(last, func(r Run) bool { return r.Runner == runner && r.Recipe == recipe })
	if i < 0 {
		return Run{}, false
	}
	return last[i], true
}
