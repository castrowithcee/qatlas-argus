package runs

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// startCommit starts the recipe of the checkout of req.Commit instead of the project directory. The checkout is
// made for the run and found under its ID; recipes are read from it, so a recipe that only the commit has works.
// With a target branch it is the checkout of the merge; a commit that does not merge gets a run that fails at once.
func startCommit(ctx context.Context, s *core.Store, p core.Project, req Request) (*Handle, error) {
	commit := strings.ToLower(req.Commit)
	return startWith(ctx, s, Run{ProjectID: p.ID, Project: p.Name, Args: req.Args, Commit: commit, Origin: req.Origin, Ref: req.Ref, RepeatOf: req.repeatOf, watched: req.watched}, func(r *Run) (plan, error) {
		dir := s.WorkDir(r.ID)
		merge, err := checkoutFor(ctx, s, p, commit, req, dir)
		if err != nil {
			return plan{}, err
		}
		fail := func(err error) (plan, error) {
			_ = s.RemoveCheckout(context.Background(), p.ID, dir)
			if merge.Conflict != "" {
				err = fmt.Errorf("%w; %s", err, merge.Conflict)
			}
			return plan{}, err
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
		r.TargetBranch, r.TargetCommit = req.TargetBranch, merge.Target
		return plan{dir: dir, argv: argv, conflict: merge.Conflict, repeat: wantsRepeat(p, req)}, nil
	})
}

// checkoutFor makes dir the checkout the request asks for: of the commit, or of its merge with the target branch.
func checkoutFor(ctx context.Context, s *core.Store, p core.Project, commit string, req Request, dir string) (core.Merge, error) {
	if req.TargetBranch == "" {
		return core.Merge{}, s.Checkout(ctx, p, p.Remote, commit, dir)
	}
	return s.CheckoutMerged(ctx, p, p.Remote, commit, core.Target{Branch: req.TargetBranch, Commit: req.TargetCommit}, dir)
}

// failMerge ends a queued run whose commit does not merge with its target branch, without a place in the budget
// as nothing runs. It returns at once like a start; Wait reports the end.
func (h *Handle) failMerge(conflict string) {
	_, _ = fmt.Fprintf(h.log, "qargus: %s\n", conflict)
	h.mu.Lock()
	// exited keeps a cancel out, which could no longer change the end.
	h.exited, h.run.State, h.run.Reason, h.reason = true, Failed, ReasonMergeConflict, ReasonMergeConflict
	h.mu.Unlock()
	go h.finish(Failed)
}
