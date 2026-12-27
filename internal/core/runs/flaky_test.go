package runs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// flakyNames gives each flaky test as "recipe/suite/name count failed-run passed-run", in the order of the list.
func flakyNames(t *testing.T, s *core.Store, f FlakyFilter) string {
	t.Helper()
	list, err := FlakyTests(context.Background(), s, f)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, x := range list {
		name := "-/-"
		if x.Test != nil {
			name = x.Test.Suite + "/" + x.Test.Name
		}
		if !x.Last.Equal(x.Failed.Ended) || x.Project != x.Failed.Project {
			t.Errorf("entry %+v", x)
		}
		out = append(out, fmt.Sprintf("%s/%s %dx %s %s", x.Recipe, name, x.Count, x.Failed.ID, x.Passed))
	}
	return strings.Join(out, ", ")
}

// past adds invented runs, each ending a second after the one before.
type past struct {
	t  *testing.T
	s  *core.Store
	at time.Time
}

// add records an ended run of shop on the commit with the names of its failed tests; set overwrites columns.
func (p *past) add(id, commit string, state State, failed []string, set ...string) {
	p.t.Helper()
	p.at = p.at.Add(time.Second)
	insertRun(p.t, p.s, id, "shop", "check", string(state), stamp(p.at), "/x")
	code := 0
	if state == Failed {
		code = 1
	}
	if _, err := p.s.SQL().Exec(`UPDATE runs SET ended_at = started_at, exit_code = ?, commit_id = ?, args = '[]' WHERE id = ?`, code, commit, id); err != nil {
		p.t.Fatal(err)
	}
	for _, change := range set {
		if _, err := p.s.SQL().Exec(`UPDATE runs SET `+change+` WHERE id = ?`, id); err != nil {
			p.t.Fatal(err)
		}
	}
	if failed == nil {
		return
	}
	var tests []results.Failure
	for _, name := range failed {
		tests = append(tests, results.Failure{Suite: "shop", Name: name})
	}
	b, _ := json.Marshal(tests)
	if _, err := p.s.SQL().Exec(`INSERT INTO run_results (run_id, passed, failed, skipped, format, failures) VALUES (?, 5, ?, 0, 'junit', ?)`,
		id, len(tests), string(b)); err != nil {
		p.t.Fatal(err)
	}
}

func newPast(t *testing.T) *past {
	return &past{t: t, s: openStore(t), at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func TestFlakyTestsFailedAndPassedOnTheSameCode(t *testing.T) {
	p := newPast(t)
	p.add("a1", "c1", Failed, []string{"pays", "pays", "adds"})
	p.add("a2", "c1", Passed, []string{})
	p.add("b1", "c2", Passed, []string{})
	p.add("b2", "c2", Failed, []string{"pays"})
	// Failed on every run of its commit, though the commit before passed.
	p.add("d1", "c3", Failed, []string{"broken"})
	p.add("d2", "c3", Failed, []string{"other"})
	if got, want := flakyNames(t, p.s, FlakyFilter{Project: "shop"}), "check/shop/pays 2x b2 b1, check/shop/adds 1x a1 a2"; got != want {
		t.Errorf("flaky %q, want %q", got, want)
	}
	// Without names the recipe counts, next to the tests of another run.
	p.add("e1", "c4", Failed, nil)
	p.add("e2", "c4", Failed, []string{})
	p.add("e3", "c4", Passed, nil)
	if got, want := flakyNames(t, p.s, FlakyFilter{}), "check/-/- 2x e2 e3, check/shop/pays 2x b2 b1, check/shop/adds 1x a1 a2"; got != want {
		t.Errorf("flaky %q, want %q", got, want)
	}
	if got, want := flakyNames(t, p.s, FlakyFilter{Since: time.Date(2026, 1, 1, 0, 0, 4, 0, time.UTC)}), "check/-/- 2x e2 e3, check/shop/pays 1x b2 b1"; got != want {
		t.Errorf("since: %q, want %q", got, want)
	}
	if _, err := FlakyTests(context.Background(), p.s, FlakyFilter{Project: "nope"}); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("unknown project: %v", err)
	}
	// Either run gone takes the entry with it.
	for _, id := range []string{"a1", "b1"} {
		if _, err := p.s.SQL().Exec(`DELETE FROM runs WHERE id = ?`, id); err != nil {
			t.Fatal(err)
		}
	}
	if got := flakyNames(t, p.s, FlakyFilter{}); got != "check/-/- 2x e2 e3" {
		t.Errorf("after the clean-up: %q", got)
	}
}

func TestOnlyRunsOfTheSameCodeAreCompared(t *testing.T) {
	for name, c := range map[string]struct {
		commit        string
		failed, extra string
	}{
		"another target":       {"c", "target_commit = 't1'", "target_commit = 't2'"},
		"no target":            {"c", "target_commit = 't1'", "ref = NULL"},
		"other arguments":      {"c", `args = '["-v"]'`, "ref = NULL"},
		"unknown arguments":    {"c", "args = NULL", "args = NULL"},
		"another recipe":       {"c", "recipe = 'lint'", "ref = NULL"},
		"another runner":       {"c", "runner = 'make'", "ref = NULL"},
		"no commit":            {"", "ref = NULL", "ref = NULL"},
		"a time limit":         {"c", "reason = 'timeout'", "ref = NULL"},
		"a merge conflict":     {"c", "reason = 'merge-conflict', exit_code = NULL", "ref = NULL"},
		"a run without a code": {"c", "exit_code = NULL", "ref = NULL"},
		"a cancelled run":      {"c", "ref = NULL", "state = 'cancelled'"},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPast(t)
			p.add("a", c.commit, Failed, []string{"pays"}, c.failed)
			p.add("b", c.commit, Passed, nil, c.extra)
			if got := flakyNames(t, p.s, FlakyFilter{}); got != "" {
				t.Errorf("flaky %q", got)
			}
		})
	}
	p := newPast(t)
	p.add("a", "c", Failed, []string{"pays"}, "target_commit = 't1'", `args = '["-v"]'`)
	p.add("b", "c", Passed, nil, "target_commit = 't1'", `args = '["-v"]'`)
	if got := flakyNames(t, p.s, FlakyFilter{}); got != "check/shop/pays 1x a b" {
		t.Errorf("the same code: %q", got)
	}
}
