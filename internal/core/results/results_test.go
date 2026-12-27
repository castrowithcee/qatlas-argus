package results

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// same hides nothing.
func same(name string) string { return name }

func TestParseJUnitNestedSuites(t *testing.T) {
	f, err := os.Open("testdata/nested.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := ParseJUnit(f, same)
	if err != nil {
		t.Fatal(err)
	}
	if r.Passed != 3 || r.Failed != 2 || r.Skipped != 1 || r.Format != FormatJUnit {
		t.Fatalf("counts %+v", r)
	}
	want := []Failure{{"shop.cart.CartTest", "removes an item"}, {"totals", "rounds up"}}
	if len(r.Failures) != 2 || r.Failures[0] != want[0] || r.Failures[1] != want[1] {
		t.Fatalf("failures %+v, want %+v", r.Failures, want)
	}
}

func TestParseJUnitRefusals(t *testing.T) {
	if _, err := ParseJUnit(strings.NewReader("<testsuite><testcase name="), same); err == nil {
		t.Fatal("broken XML was accepted")
	}
	// The decoder resolves no external entity; it rejects the reference as undefined.
	xxe := `<?xml version="1.0"?><!DOCTYPE x [<!ENTITY e SYSTEM "file:///etc/hostname">]><testsuite><testcase name="&e;"/></testsuite>`
	if _, err := ParseJUnit(strings.NewReader(xxe), same); err == nil {
		t.Fatal("an external entity was accepted")
	}
	big := "<testsuite>" + strings.Repeat(" ", MaxFileSize) + "</testsuite>"
	if _, err := ParseJUnit(strings.NewReader(big), same); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized file: %v", err)
	}
}

func TestParseGoJSON(t *testing.T) {
	f, err := os.Open("testdata/gotest.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := ParseGoJSON(f, same)
	if err != nil {
		t.Fatal(err)
	}
	if r.Passed != 1 || r.Failed != 1 || r.Skipped != 1 || r.Format != FormatGoJSON {
		t.Fatalf("counts %+v", r)
	}
	if len(r.Failures) != 1 || r.Failures[0] != (Failure{"example.test/shop", "TestTotal"}) {
		t.Fatalf("failures %+v", r.Failures)
	}
}

func TestNamesLoseControlCharacters(t *testing.T) {
	var r Result
	r.addFailure("a\x1b[31mb", "c\x07d"+strings.Repeat("x", 300))
	f := r.Failures[0]
	if strings.ContainsAny(f.Suite+f.Name, "\x1b\x07") || len([]rune(f.Name)) > maxName {
		t.Fatalf("not cleaned: %+v", f)
	}
}

func TestCheckPattern(t *testing.T) {
	for _, ok := range []string{"reports/*.xml", "a/b/TEST-*.xml", "out.xml", "./out.xml"} {
		if err := CheckPattern(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", " ", "../x.xml", "a/../../x.xml", "/etc/*.xml", `a\b.xml`, "C:/x.xml", "~/x.xml", "[", "a\x00b"} {
		if err := CheckPattern(bad); !errors.Is(err, ErrPattern) {
			t.Errorf("%q accepted (%v)", bad, err)
		}
	}
}

func write(t *testing.T, dir, name, body string, mod time.Time) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestCollectReadsFilesWrittenDuringTheRun(t *testing.T) {
	dir, now := t.TempDir(), time.Now()
	xml, _ := os.ReadFile("testdata/nested.xml")
	write(t, dir, "reports/new.xml", string(xml), now)
	write(t, dir, "reports/old.xml", string(xml), now.Add(-time.Hour))
	write(t, dir, "reports/bad.xml", "<testsuite", now)
	log := filepath.Join(t.TempDir(), "run.log")
	write(t, filepath.Dir(log), "run.log", "no events\n", now)
	r, problems := Collect(dir, "reports/*.xml", now.Add(-time.Minute), log, same)
	if r.Total() != 6 || len(problems) != 1 || !strings.Contains(problems[0], "bad.xml") {
		t.Fatalf("result %+v, problems %q", r, problems)
	}
}

func TestCollectFallsBackToTheLog(t *testing.T) {
	dir, now := t.TempDir(), time.Now()
	events, _ := os.ReadFile("testdata/gotest.jsonl")
	log := filepath.Join(t.TempDir(), "run.log")
	write(t, filepath.Dir(log), "run.log", string(events), now)
	for _, pattern := range []string{"", "none/*.xml"} {
		if r, _ := Collect(dir, pattern, now, log, same); r.Format != FormatGoJSON || r.Total() != 3 {
			t.Fatalf("pattern %q: %+v", pattern, r)
		}
	}
	if r, _ := Collect(dir, "", now, filepath.Join(dir, "missing.log"), same); r.Total() != 0 {
		t.Fatalf("missing log: %+v", r)
	}
}

func TestCollectNeverLeavesTheProject(t *testing.T) {
	outside, project, now := t.TempDir(), t.TempDir(), time.Now()
	write(t, outside, "secret.xml", `<testsuite><testcase name="x"/></testsuite>`, now)
	if runtime.GOOS != "windows" {
		if err := os.Symlink(outside, filepath.Join(project, "link")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(outside, "secret.xml"), filepath.Join(project, "file.xml")); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"link/*.xml", "file.xml"} {
			if r, _ := Collect(project, p, now.Add(-time.Hour), filepath.Join(project, "no.log"), same); r.Total() != 0 {
				t.Fatalf("%s left the project: %+v", p, r)
			}
		}
	}
	if r, problems := Collect(project, "../*/secret.xml", now, filepath.Join(project, "no.log"), same); r.Total() != 0 || len(problems) == 0 {
		t.Fatalf("pattern with ..: %+v %q", r, problems)
	}
}
