package overview

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// Quick is what the database answers without reading any project directory.
type Quick struct {
	Projects []core.Project
	// Running are the runs that run now, the oldest first, those of this machine before those it follows on hosts.
	Running []runs.Run
	// Waiting are the queued runs in the order they get their places, with their Position, then those that wait for the
	// vault, with the reason runs.ReasonVaultLocked and no Position, then those this machine follows on hosts, with
	// their place there.
	Waiting []runs.Run
	// Failed are the recipes whose last run with a verdict failed, the newest end first, those of this machine before
	// those on hosts.
	Failed []Failure
	// Flaky are the tests that turned out flaky within FlakyPeriod, the latest failure first.
	Flaky []runs.Flaky
	// Expiring are the Git accesses whose credentials expire within 14 days or have expired, by name.
	Expiring []core.GitAccess
}

// FlakyPeriod is how long the overview points at a flaky test after its last failure.
const FlakyPeriod = 7 * 24 * time.Hour

// WatchFailed are the watched projects whose last query of the remote failed; their Watch.Error says why.
func (q Quick) WatchFailed() []core.Project {
	var out []core.Project
	for _, p := range q.Projects {
		if p.Watch.On() && p.Watch.Error != "" {
			out = append(out, p)
		}
	}
	return out
}

// Failure is the last run of a recipe, which failed.
type Failure struct {
	Run runs.Run
	// Result is nil when the run has no test result or it could not be read.
	Result *results.Result
}

// Read reads Quick. Runs whose owner has gone are marked lost first, so none of them shows as running.
func Read(ctx context.Context, s *core.Store) (Quick, error) {
	var q Quick
	var err error
	if q.Projects, err = s.Projects(ctx); err != nil {
		return Quick{}, err
	}
	queue, err := runs.Queue(ctx, s)
	if err != nil {
		return Quick{}, err
	}
	onHosts, err := runs.FollowedOnHosts(ctx, s)
	if err != nil {
		return Quick{}, err
	}
	for _, r := range append(queue, onHosts...) {
		if r.State == runs.Queued {
			q.Waiting = append(q.Waiting, r)
		} else {
			q.Running = append(q.Running, r)
		}
	}
	failed, err := runs.LatestFailed(ctx, s)
	if err != nil {
		return Quick{}, err
	}
	failedOnHosts, err := runs.LatestFailedOnHosts(ctx, s)
	if err != nil {
		return Quick{}, err
	}
	for _, r := range append(failed, failedOnHosts...) {
		res, _ := runs.Result(ctx, s, r.ID) // the counts are a plus: a failure shows without them
		q.Failed = append(q.Failed, Failure{Run: r, Result: res})
	}
	if q.Flaky, err = runs.FlakyTests(ctx, s, runs.FlakyFilter{Since: time.Now().Add(-FlakyPeriod)}); err != nil {
		return Quick{}, err
	}
	if q.Expiring, err = s.ExpiringGitAccesses(ctx, time.Now()); err != nil {
		return Quick{}, err
	}
	return q, nil
}

// CodeState is how far the code check of a project came.
type CodeState string

// The states of a code check.
const (
	// CodeChecked: the files were measured; Violations says how many are over their limits.
	CodeChecked CodeState = "checked"
	// CodeMissing: the directory of the project is gone.
	CodeMissing CodeState = "missing"
	// CodeFailed: the check ended with the error in Err, which includes a cancelled context.
	CodeFailed CodeState = "failed"
)

// CodeStatus is the outcome of the code check of one project.
type CodeStatus struct {
	Project    core.Project
	State      CodeState
	Violations int
	Err        string
}

// Check measures the code of the project against its limits, as `code check` does. It never returns an error:
// what went wrong is the state of the project.
func Check(ctx context.Context, s *core.Store, p core.Project) CodeStatus {
	st := CodeStatus{Project: p, State: CodeChecked}
	if info, err := os.Stat(p.Path); err != nil || !info.IsDir() {
		st.State = CodeMissing
		return st
	}
	res, err := code.Check(ctx, s, p)
	switch {
	case errors.Is(err, core.ErrNotFound) && ctx.Err() == nil:
		// The directory went between the look and the read.
		st.State = CodeMissing
	case err != nil:
		st.State, st.Err = CodeFailed, err.Error()
	default:
		st.Violations = len(res.Violations)
	}
	return st
}

// CheckAll checks the projects one after the other and stops at the first cancelled context, leaving the rest
// out. A project that fails does not stop the others.
func CheckAll(ctx context.Context, s *core.Store, projects []core.Project) []CodeStatus {
	var out []CodeStatus
	for _, p := range projects {
		if ctx.Err() != nil {
			break
		}
		out = append(out, Check(ctx, s, p))
	}
	return out
}
