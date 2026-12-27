package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// Flaky is a test that failed in one run and passed in another on the same code.
type Flaky struct {
	ProjectID, Project string
	// Recipe and Runner are the recipe the test ran in and its task runner.
	Recipe, Runner string
	// Test is the test; nil where the failed run names none, so the recipe as a whole counts as flaky.
	Test *results.Failure
	// Count is how many failed runs it was flaky in, and Last the end of the latest of them.
	Count int
	Last  time.Time
	// Failed is that latest run, and Passed the ID of the latest run on the same code that passed.
	Failed Run
	Passed string
}

// FlakyFilter narrows FlakyTests; an empty field matches every run.
type FlakyFilter struct {
	// Project is the name of a project.
	Project string
	// Since leaves out runs that failed before.
	Since time.Time
}

// FlakyTests returns the flaky tests of the registered projects, the latest failure first. It compares only runs
// that are still stored, so a test leaves the list with them.
//
// The code is the same where the commit and the state of the target branch are; the recipe and its arguments have
// to be the same too. A run counts as failed only if its recipe ended with an error itself, not after a time limit
// or a merge conflict. No names of passed tests are stored, so only a run that passed as a whole shows that a
// failure is flaky. Runs in the project directory and runs with unknown arguments are left out, as nobody knows
// whether they ran the same.
func FlakyTests(ctx context.Context, s *core.Store, f FlakyFilter) ([]Flaky, error) {
	project := ""
	if f.Project != "" {
		p, err := s.FindProject(ctx, f.Project)
		if err != nil {
			return nil, err
		}
		project = p.ID
	}
	since := ""
	if !f.Since.IsZero() {
		since = stamp(f.Since)
	}
	failed, err := flakyRuns(ctx, s, project, since)
	if err != nil {
		return nil, err
	}
	type key struct {
		project, runner, recipe string
		named                   bool
		test                    results.Failure
	}
	var out []Flaky
	at := map[key]int{}
	for _, fr := range failed {
		r, err := getRun(ctx, s.SQL(), fr.id)
		if err != nil {
			continue // removed since the list was read
		}
		for _, test := range fr.tests {
			k := key{project: r.ProjectID, runner: r.Runner, recipe: r.Recipe}
			if test != nil {
				k.named, k.test = true, *test
			}
			i, ok := at[k]
			if !ok {
				i, at[k] = len(out), len(out)
				out = append(out, Flaky{ProjectID: r.ProjectID, Project: r.Project, Recipe: r.Recipe, Runner: r.Runner,
					Test: test, Last: r.Ended, Failed: r, Passed: fr.passed})
			}
			out[i].Count++
		}
	}
	return out, nil
}

// flakyRun is a failed run with the run on the same code that passed and the tests that failed, each once; one nil
// test stands for a run that names none.
type flakyRun struct {
	id, passed string
	tests      []*results.Failure
}

// flakyRuns lists the failed runs that have a passed one on the same code, the latest end first.
func flakyRuns(ctx context.Context, s *core.Store, project, since string) ([]flakyRun, error) {
	// julianday for the reason LatestFailed gives. A comparison with unknown arguments, which are NULL, never holds.
	rows, err := s.SQL().QueryContext(ctx, `SELECT id, passed, failures FROM (
		SELECT r.id, r.rowid AS place, julianday(r.ended_at) AS ended, COALESCE(res.failures, '') AS failures, (SELECT g.id FROM runs g
			WHERE g.project_id = r.project_id AND g.commit_id = r.commit_id AND g.target_commit = r.target_commit
			AND g.runner = r.runner AND g.recipe = r.recipe AND g.args = r.args AND g.state = 'passed'
			ORDER BY julianday(g.ended_at) DESC, g.rowid DESC LIMIT 1) AS passed
		FROM runs r JOIN projects p ON p.id = r.project_id LEFT JOIN run_results res ON res.run_id = r.id
		WHERE r.state = 'failed' AND r.exit_code > 0 AND COALESCE(r.reason, '') = '' AND r.commit_id <> ''
			AND (? = '' OR r.project_id = ?) AND (? = '' OR julianday(r.ended_at) >= julianday(?)))
		WHERE passed IS NOT NULL ORDER BY ended DESC, place DESC`, project, project, since, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []flakyRun
	for rows.Next() {
		var r flakyRun
		var failures string
		if err := rows.Scan(&r.id, &r.passed, &failures); err != nil {
			return nil, err
		}
		if r.tests, err = failedTests(failures); err != nil {
			return nil, fmt.Errorf("the failed tests of run %s: %w", r.id, err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// failedTests reads the stored failures of a run and drops repeated names.
func failedTests(stored string) ([]*results.Failure, error) {
	var all []results.Failure
	if stored != "" {
		if err := json.Unmarshal([]byte(stored), &all); err != nil {
			return nil, err
		}
	}
	var out []*results.Failure
	seen := map[results.Failure]bool{}
	for i, f := range all {
		if !seen[f] {
			seen[f] = true
			out = append(out, &all[i])
		}
	}
	if out == nil {
		out = []*results.Failure{nil}
	}
	return out, nil
}
