package code

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// lines is a text of n lines.
func lines(n int) string { return strings.Repeat("x\n", n) }

// shop is a store with the invented project "shop" holding the given files.
func shop(t *testing.T, files map[string]string) (*core.Store, core.Project) {
	t.Helper()
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	dir := t.TempDir()
	for name, text := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, name, text)
	}
	p, err := s.AddProject(context.Background(), dir, "shop")
	if err != nil {
		t.Fatal(err)
	}
	return s, p
}

func violations(t *testing.T, s *core.Store, p core.Project) map[string]Violation {
	t.Helper()
	r, err := Check(context.Background(), s, p)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Violation{}
	for _, v := range r.Violations {
		got[v.Path+" "+v.Rule] = v
	}
	return got
}

func TestDefaultsApplyWithoutSettings(t *testing.T) {
	s, p := shop(t, map[string]string{
		"big.go": lines(501), "ok.go": lines(500), "big_test.go": lines(1001), "ok_test.go": lines(1000),
		"big.md": lines(301), "ok.md": lines(300), "big.txt": lines(5000), "a.py": "# c\n# c\n# c\nx = 1\n",
	})
	got := violations(t, s, p)
	want := map[string]Violation{
		"big.go lines-code":      {"big.go", RuleLinesCode, 501, 500, OriginDefault},
		"big_test.go lines-test": {"big_test.go", RuleLinesTest, 1001, 1000, OriginDefault},
		"big.md lines-markdown":  {"big.md", RuleLinesMarkdown, 301, 300, OriginDefault},
	}
	if len(got) != len(want) {
		t.Fatalf("violations %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %+v, want %+v", k, got[k], v)
		}
	}
}

func TestLimitsSetResetAndOff(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(20), "b.txt": lines(20), "c.py": "# a\n# b\n# c\nx = 1\n"})
	ctx := context.Background()
	for _, c := range []struct{ rule, value, file string }{
		{RuleLinesCode, "10", "a.go"}, {RuleLinesOther, "10", "b.txt"}, {RuleCommentRatio, "50", "c.py"}, {RuleCommentBlock, "2", "c.py"},
	} {
		if _, err := SetLimit(ctx, s, p, c.rule, c.value); err != nil {
			t.Fatal(err)
		}
		v, ok := violations(t, s, p)[c.file+" "+c.rule]
		if !ok || v.Origin != OriginProject {
			t.Fatalf("%s %s: %+v", c.rule, c.value, v)
		}
	}
	if l, err := SetLimit(ctx, s, p, RuleLinesCode, "off"); err != nil || l.Settings[0].Limit != Off || l.Settings[0].Origin != OriginProject {
		t.Fatalf("off: %+v, %v", l.Settings[0], err)
	}
	if _, ok := violations(t, s, p)["a.go lines-code"]; ok {
		t.Error("a rule that is off still checks")
	}
	l, err := SetLimit(ctx, s, p, RuleLinesCode, ValueDefault)
	if err != nil || l.Settings[0] != (Setting{RuleLinesCode, 500, OriginDefault}) {
		t.Fatalf("default: %+v, %v", l.Settings[0], err)
	}
	for _, bad := range [][2]string{{"lines-code", "-3"}, {"lines-code", "x"}, {"comment-ratio", "101"}, {"nope", "1"}} {
		if _, err := SetLimit(ctx, s, p, bad[0], bad[1]); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

func TestExceptionNeedsReasonAndLiftsOnlyItsFileAndRule(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(700), "b.go": lines(700), "sub/c.go": lines(700)})
	ctx := context.Background()
	if _, err := AddException(ctx, s, p, "a.go", RuleLinesCode, "800", "  "); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("no reason: %v", err)
	}
	for _, path := range []string{"/abs.go", "../x.go", "a/../b.go", `a\b.go`, "C:/x.go", "./a.go", "", "dir/"} {
		if _, err := AddException(ctx, s, p, path, RuleLinesCode, "800", "why"); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("path %q: %v", path, err)
		}
	}
	if _, err := AddException(ctx, s, p, "a.go", RuleLinesCode, "800", "generated tables"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddException(ctx, s, p, "sub/c.go", RuleLinesCode, "off", "vendored"); err != nil {
		t.Fatal(err)
	}
	got := violations(t, s, p)
	if len(got) != 1 || got["b.go lines-code"].Origin != OriginDefault {
		t.Fatalf("violations %v", got)
	}
	if _, err := AddException(ctx, s, p, "b.go", RuleLinesCode, "600", "grown"); err != nil {
		t.Fatal(err)
	}
	if v := violations(t, s, p)["b.go lines-code"]; v.Origin != OriginException || v.Limit != 600 {
		t.Fatalf("exception below value: %+v", v)
	}
	l, err := RemoveException(ctx, s, p, "b.go", "")
	if err != nil || len(l.Exceptions) != 2 {
		t.Fatalf("remove: %+v, %v", l.Exceptions, err)
	}
	if _, err := RemoveException(ctx, s, p, "b.go", RuleLinesCode); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("remove again: %v", err)
	}
}

func TestPrecedenceExceptionFrozenProjectDefault(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(900)})
	ctx := context.Background()
	check := func(origin Origin, limit Limit) {
		t.Helper()
		if v := violations(t, s, p)["a.go lines-code"]; v.Origin != origin || v.Limit != limit {
			t.Fatalf("got %+v, want %s %d", v, origin, limit)
		}
	}
	check(OriginDefault, 500)
	if _, err := SetLimit(ctx, s, p, RuleLinesCode, "700"); err != nil {
		t.Fatal(err)
	}
	check(OriginProject, 700)
	if _, err := Freeze(ctx, s, p); err != nil {
		t.Fatal(err)
	}
	writeFile(t, p.Path, "a.go", lines(901))
	check(OriginFrozen, 900)
	if _, err := AddException(ctx, s, p, "a.go", RuleLinesCode, "950", "reviewed"); err != nil {
		t.Fatal(err)
	}
	if got := violations(t, s, p); len(got) != 0 {
		t.Fatalf("exception does not beat the frozen entry: %v", got)
	}
}

func TestFrozenEntryAllowsTodayAndFlagsGrowth(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(900), "b.go": lines(50)})
	ctx := context.Background()
	l, err := Freeze(ctx, s, p)
	if err != nil || len(l.Frozen) != 1 || l.Frozen[0] != (Frozen{"a.go", RuleLinesCode, 900}) {
		t.Fatalf("freeze: %+v, %v", l.Frozen, err)
	}
	if got := violations(t, s, p); len(got) != 0 {
		t.Fatalf("frozen file flagged: %v", got)
	}
	writeFile(t, p.Path, "a.go", lines(901))
	if v := violations(t, s, p)["a.go lines-code"]; v.Origin != OriginFrozen || v.Limit != 900 || v.Value != 901 {
		t.Fatalf("growth: %+v", v)
	}
	if _, err := AddException(ctx, s, p, "a.go", RuleLinesCode, "1000", "reviewed"); err != nil {
		t.Fatal(err)
	}
	if got := violations(t, s, p); len(got) != 0 {
		t.Fatalf("exception does not beat the frozen entry: %v", got)
	}
}

func TestFreezeFillsOnlyAnEmptyList(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(900), "b.go": lines(800)})
	ctx := context.Background()
	if _, err := Freeze(ctx, s, p); err != nil {
		t.Fatal(err)
	}
	writeFile(t, p.Path, "c.go", lines(700))
	if _, err := Freeze(ctx, s, p); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("second freeze: %v", err)
	}
	l, _ := ReadLimits(ctx, s, p)
	if len(l.Frozen) != 2 {
		t.Fatalf("frozen %+v", l.Frozen)
	}
}

func TestLowerLowersRemovesAndNeverAdds(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(900), "b.go": lines(800), "c.go": lines(700), "d.go": lines(600)})
	ctx := context.Background()
	if _, err := Freeze(ctx, s, p); err != nil {
		t.Fatal(err)
	}
	writeFile(t, p.Path, "a.go", lines(850)) // shrinks
	writeFile(t, p.Path, "b.go", lines(400)) // fixed
	writeFile(t, p.Path, "c.go", lines(750)) // grew: stays
	if err := os.Remove(filepath.Join(p.Path, "d.go")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, p.Path, "e.go", lines(2000)) // new overrun: not added
	l, n, err := Lower(ctx, s, p)
	if err != nil || n != (Lowered{Lowered: 1, Removed: 2}) {
		t.Fatalf("lower: %+v, %v", n, err)
	}
	want := []Frozen{{"a.go", RuleLinesCode, 850}, {"c.go", RuleLinesCode, 700}}
	if len(l.Frozen) != 2 || l.Frozen[0] != want[0] || l.Frozen[1] != want[1] {
		t.Fatalf("frozen %+v, want %v", l.Frozen, want)
	}
}

func TestExceptionForMissingPathIsANotice(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": "package a\n"})
	ctx := context.Background()
	if _, err := AddException(ctx, s, p, "gone.go", RuleLinesCode, "off", "moved away"); err != nil {
		t.Fatal(err)
	}
	r, err := Check(ctx, s, p)
	if err != nil || len(r.Violations) != 0 || len(r.Notices) != 1 || r.Notices[0].Path != "gone.go" {
		t.Fatalf("result %+v, %v", r, err)
	}
}

func TestLanguagesCountAsProgramming(t *testing.T) {
	for _, lang := range Languages {
		want := lang != "markdown" && lang != "text" && lang != "json"
		if Programming(lang) != want {
			t.Errorf("Programming(%s) = %v", lang, !want)
		}
	}
	if Programming(Other) {
		t.Error("other counts as programming")
	}
}

func TestEveryFileFallsUnderOneLinesRule(t *testing.T) {
	for _, f := range []File{{Language: "go"}, {Language: "go", Test: true}, {Language: "markdown"}, {Language: "json"},
		{Language: Other}, {Language: "yaml"}, {Language: "dockerfile"}} {
		n := 0
		for _, r := range Rules[:4] {
			if _, ok := r.Measure(f); ok {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%+v is under %d lines rules", f, n)
		}
	}
}

func TestProjectRemovalDropsItsEntries(t *testing.T) {
	s, p := shop(t, map[string]string{"a.go": lines(900)})
	ctx := context.Background()
	if _, err := SetLimit(ctx, s, p, RuleLinesCode, "10"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddException(ctx, s, p, "a.go", RuleLinesCode, "off", "why"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SQL().Exec(`INSERT INTO code_frozen (project_id, rule, key, value) VALUES (?, 'lines-code', 'a.go', 9)`, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RemoveProject(ctx, "shop"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.SQL().QueryRow(`SELECT (SELECT count(*) FROM code_limits) + (SELECT count(*) FROM code_exceptions) +
		(SELECT count(*) FROM code_frozen)`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("entries left: %d, %v", n, err)
	}
}
