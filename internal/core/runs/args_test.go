package runs

import (
	"context"
	"reflect"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// endWith records an ended run of the recipe suite of shop; args is the stored form, empty for unknown.
func endWith(t *testing.T, s *core.Store, id, state, at, args string) {
	t.Helper()
	insertRun(t, s, id, "shop", "suite", state, at, "/x")
	if _, err := s.SQL().Exec(`UPDATE runs SET ended_at = started_at, args = NULLIF(?, '') WHERE id = ?`, args, id); err != nil {
		t.Fatal(err)
	}
}

// TestOpenFailures checks when a failure is gone: after a pass with the same arguments or without any.
func TestOpenFailures(t *testing.T) {
	const none, part, other, unknown = `[]`, `["part"]`, `["other"]`, ``
	type run struct{ state, args string }
	for name, c := range map[string]struct {
		runs []run
		want string
	}{
		"pass of a part after a failure of the whole": {[]run{{"failed", none}, {"passed", part}}, "a"},
		"pass of the whole after a failure of a part": {[]run{{"failed", part}, {"passed", none}}, ""},
		"pass with the same arguments":                {[]run{{"failed", part}, {"passed", part}}, ""},
		"pass with other arguments":                   {[]run{{"failed", part}, {"passed", other}}, "a"},
		"failure after the pass of the whole":         {[]run{{"passed", none}, {"failed", part}}, "b"},
		"failure of the whole and of a part":          {[]run{{"failed", none}, {"failed", part}}, "b,a"},
		"failure with unknown arguments":              {[]run{{"failed", unknown}, {"passed", part}}, "a"},
		"unknown failure, pass of the whole":          {[]run{{"failed", unknown}, {"passed", none}}, ""},
		"both unknown, as before arguments were kept": {[]run{{"failed", unknown}, {"passed", unknown}}, ""},
		"unknown pass after a failure of the whole":   {[]run{{"failed", none}, {"passed", unknown}}, "a"},
		"cancelled run of the whole":                  {[]run{{"failed", part}, {"cancelled", none}}, "a"},
	} {
		t.Run(name, func(t *testing.T) {
			s := openStore(t)
			for i, r := range c.runs {
				endWith(t, s, string(rune('a'+i)), r.state, "2026-01-02T00:00:0"+string(rune('1'+i))+"Z", r.args)
			}
			got, err := LatestFailed(context.Background(), s)
			if err != nil || ids(got) != c.want {
				t.Fatalf("got %q, want %q, err %v", ids(got), c.want, err)
			}
			if own := FailedOf(got, "shop", "just", "suite"); ids(own) != c.want || len(FailedOf(got, "shop", "make", "suite")) != 0 {
				t.Fatalf("of the recipe: %q", ids(own))
			}
		})
	}
}

func TestStartKeepsTheArguments(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "green:\n\t@echo ok\n")
	for _, args := range [][]string{{}, {"V=a b", "W=<"}} {
		r, _ := runToEnd(t, s, "green", args...)
		last, err := LatestByRecipe(context.Background(), s, r.ProjectID)
		if !reflect.DeepEqual(r.Args, args) || err != nil || !reflect.DeepEqual(last[0].Args, args) {
			t.Errorf("run %q, last %v, want %q, err %v", r.Args, last, args, err)
		}
	}
	endWith(t, s, "old", "passed", "2026-01-02T00:00:01Z", "")
	if r, err := Get(context.Background(), s, "old"); err != nil || r.Args != nil {
		t.Errorf("unknown arguments: %q, err %v", r.Args, err)
	}
}

func TestArgsText(t *testing.T) {
	for want, args := range map[string][]string{
		"":                     {},
		"a -v":                 {"a", "-v"},
		"'a b' '' '(unknown)'": {"a b", "", "(unknown)"},
		`'it'"'"'s'`:           {"it's"},
	} {
		if got := ArgsText(args); got != want {
			t.Errorf("%q: got %s, want %s", args, got, want)
		}
	}
}
