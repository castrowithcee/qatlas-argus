package runs

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// Poll queries the remote of the project once (see core.Store.PollRemote) and starts, with origin
// poll, the recipe of the first matching rule on the commit of every new or changed matching ref, merged with
// the target branch of the rule if it has one. It returns the handles of the runs it started, which this process owns. A failing remote is stored as the message of the project, not
// returned; the error is a failure of the store.
func Poll(ctx context.Context, s *core.Store, project string) ([]*Handle, error) {
	p, err := s.FindProject(ctx, project)
	if err != nil {
		return nil, err
	}
	var started []*Handle
	err = s.PollRemote(ctx, p.Name, func(ref, commit, recipe, target string) error {
		watched := ref
		// Only a branch supersedes older runs; a new tag makes none of them pointless.
		if !strings.HasPrefix(ref, "refs/heads/") {
			ref = ""
		}
		h, err := Start(ctx, s, Request{Project: p.Name, Recipe: recipe, Commit: commit, TargetBranch: target, Origin: OriginPoll, Ref: ref, watched: watched})
		if err != nil {
			if errors.Is(err, ErrNoRecipe) {
				return fmt.Errorf("%w: %v", core.ErrInvalid, err)
			}
			return err
		}
		started = append(started, h)
		return nil
	})
	return started, err
}

// giveBack lets the next query of the remote find the commit of an automatic run again, if the run still waits, for the
// vault or for a place, or got its place but no process yet, and nobody asked for its cancel. Nothing changes where the
// ref has a newer commit by now. It runs in the transaction that ends the run because its owner stopped or is gone,
// before that end is written.
func giveBack(ctx context.Context, tx core.Tx, id string) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM watch_seen WHERE (project_id, ref, commit_id) IN
		(SELECT project_id, watched_ref, commit_id FROM runs
			WHERE id = ? AND (state = 'queued' OR (state = 'running' AND pid IS NULL)) AND cancel_requested = 0)`, id)
	return err
}
