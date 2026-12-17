package runs

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// startCommit starts the recipe of the checkout of req.Commit instead of the project directory. The checkout is
// made for the run and found under its ID; recipes are read from it, so a recipe that only the commit has works.
func startCommit(ctx context.Context, s *core.Store, p core.Project, req Request) (*Handle, error) {
	commit := strings.ToLower(req.Commit)
	return startWith(ctx, s, Run{ProjectID: p.ID, Project: p.Name, Args: req.Args, Commit: commit, Origin: req.Origin, Ref: req.Ref}, func(r *Run) (string, []string, error) {
		dir := s.WorkDir(r.ID)
		if err := s.Checkout(ctx, p, p.Remote, commit, dir); err != nil {
			return "", nil, err
		}
		fail := func(err error) (string, []string, error) {
			_ = s.RemoveCheckout(context.Background(), p.ID, dir)
			return "", nil, err
		}
		q := p
		q.Path = dir
		rec, err := findRecipe(ctx, q, req.Recipe)
		if err != nil {
			return fail(fmt.Errorf("%w (commit %s)", err, commit))
		}
		argv, err := recipeArgv(rec, req.Args)
		if err != nil {
			return fail(err)
		}
		r.Recipe, r.Runner = rec.Name, rec.Source
		return dir, argv, nil
	})
}
