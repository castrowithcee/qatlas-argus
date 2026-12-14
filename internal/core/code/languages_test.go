package code

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestSyntaxForNamesAndExtensions(t *testing.T) {
	for name, want := range map[string]string{
		"Dockerfile": "dockerfile", "sub/Dockerfile": "dockerfile", "Makefile": "make", "GNUmakefile": "make",
		"makefile": "make", "rules.mk": "make", "A.GO": "go", "x.TXT": "text", "data.json": "json",
		"Dockerfile.dev": "", "MAKEFILE": "", "README": "", "image.png": "",
	} {
		got := ""
		if s := syntaxFor(name); s != nil {
			got = s.name
		}
		if got != want {
			t.Errorf("%s: language %q, want %q", name, got, want)
		}
	}
}

func TestEveryLanguageIsKnownToLang(t *testing.T) {
	for _, s := range syntaxes {
		if !slices.Contains(Languages, s.name) {
			t.Errorf("%s missing from Languages", s.name)
		}
	}
	dir := t.TempDir()
	write(t, dir, "a.go", "package a\n")
	for _, l := range Languages {
		if _, err := Analyze(context.Background(), dir, l); err != nil {
			t.Errorf("--lang %s: %v", l, err)
		}
	}
}

func TestTestFiles(t *testing.T) {
	yes := []string{
		"a_test.go", "pkg/a_test.go", "a.test.js", "a.spec.tsx", "src/__tests__/a.js", "src/__tests__/deep/a.ts",
		"test_a.py", "a_test.py", "pkg/test_a.py", "ATest.php", "ATest.java", "ATests.java", "ATest.kt", "ATests.kt",
		"ATest.cs", "ATests.cs", "tests/a.rs", "crate/tests/a.rs", "a_spec.rb", "a_test.rb", "ATests.swift",
		"a_test.c", "test_a.c", "a_test.cpp", "test_a.cc", "a.bats", "a_test.sh",
	}
	no := []string{
		"a.go", "a.js", "a.py", "latest.py", "A.php", "a.java", "ATest.java.txt", "a.rs", "src/a.rs", "mytests/a.rs",
		"a.rb", "ATest.swift", "a_test.txt", "a_test.rb.txt", "tests/a.go", "src/a.test.md", "Makefile",
	}
	for _, n := range yes {
		if s := syntaxFor(n); s == nil || !s.tests.match(n) {
			t.Errorf("%s is a test file", n)
		}
	}
	for _, n := range no {
		if s := syntaxFor(n); s != nil && s.tests.match(n) {
			t.Errorf("%s is no test file", n)
		}
	}
}

func TestPlainFormatsHaveNoComments(t *testing.T) {
	for _, name := range []string{"a.txt", "a.json"} {
		f, ok, err := countFile(strings.NewReader("// x\n/* y */\n# z\n\n"), name, syntaxFor(name))
		if !ok || err != nil || f.Lines != 4 || f.Blank != 1 || f.Code != 0 || f.Comment != 0 || len(f.Blocks) != 0 {
			t.Errorf("%s: %+v", name, f)
		}
		if _, ok := f.Ratio(); ok {
			t.Errorf("%s has a comment share", name)
		}
	}
	f, _, _ := countFile(strings.NewReader("x\n"), "a.bin", syntaxFor("a.bin"))
	if f.Language != Other {
		t.Errorf("unknown file is %q", f.Language)
	}
}

func TestAnalyzeMarksTestFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", "package a\n")
	write(t, dir, "a_test.go", "package a\n")
	write(t, dir, "notes.txt", "x\n")
	r, err := Analyze(context.Background(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range r.Files {
		got[f.Path] = f.Test
	}
	if got["a.go"] || !got["a_test.go"] || got["notes.txt"] {
		t.Fatalf("got %v", got)
	}
}

func TestNestedCommentsAndRawStrings(t *testing.T) {
	cases := []struct {
		name, text    string
		code, comment int
	}{
		{"a.rs", "/* a /* b */ still\ncomment */\ncode\n", 1, 2},
		{"a.rs", "let s = r##\"a \"# /* x\n*/\"##;\n", 2, 0},
		{"a.kt", "/* a /* b */ c */ x\n", 1, 0},
		{"a.cs", "var s = @\"a \"\" /* b\n\";\n", 2, 0},
		{"a.rb", " =begin\n=begin\nx\n=end\n", 1, 3},
		{"a.sql", "select 'it''s -- x'; -- c\n", 1, 0},
	}
	for _, c := range cases {
		f, _, _ := countFile(strings.NewReader(c.text), c.name, syntaxFor(c.name))
		if f.Code != c.code || f.Comment != c.comment {
			t.Errorf("%s %q: code %d comment %d", c.name, c.text, f.Code, f.Comment)
		}
	}
}
