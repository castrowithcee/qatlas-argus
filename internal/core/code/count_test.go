package code

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

var sampleCases = []struct {
	file                        string
	lang                        string
	lines, code, comment, blank int
	blocks                      [][2]int
}{
	{"sample.go", "go", 17, 9, 6, 2, [][2]int{{5, 8}, {1, 2}}},
	{"sample.js", "javascript", 13, 6, 6, 1, [][2]int{{10, 12}, {4, 5}, {1, 1}}},
	{"sample.py", "python", 15, 6, 8, 1, [][2]int{{2, 5}, {13, 15}, {10, 10}}},
	{"sample.sh", "shell", 13, 9, 3, 1, [][2]int{{9, 10}, {2, 2}}},
	{"notes.txt", "text", 3, 0, 0, 1, nil},
	{"sample.php", "php", 9, 4, 4, 1, [][2]int{{2, 3}, {6, 7}}},
	{"sample.java", "java", 13, 9, 3, 1, [][2]int{{4, 5}, {1, 1}}},
	{"sample.kt", "kotlin", 7, 5, 2, 0, [][2]int{{1, 2}}},
	{"sample.c", "c", 5, 3, 2, 0, [][2]int{{1, 2}}},
	{"sample.cpp", "cpp", 6, 3, 3, 0, [][2]int{{4, 5}, {1, 1}}},
	{"sample.cs", "csharp", 5, 3, 2, 0, [][2]int{{1, 1}, {5, 5}}},
	{"sample.rs", "rust", 6, 4, 2, 0, [][2]int{{1, 2}}},
	{"sample.rb", "ruby", 7, 3, 4, 0, [][2]int{{2, 5}}},
	{"sample.swift", "swift", 6, 4, 2, 0, [][2]int{{1, 2}}},
	{"sample.sql", "sql", 5, 2, 3, 0, [][2]int{{1, 3}}},
	{"sample.html", "html", 5, 2, 3, 0, [][2]int{{3, 4}, {1, 1}}},
	{"sample.css", "css", 5, 2, 3, 0, [][2]int{{4, 5}, {1, 1}}},
	{"sample.scss", "scss", 4, 2, 2, 0, [][2]int{{1, 1}, {3, 3}}},
	{"sample.yaml", "yaml", 4, 3, 1, 0, [][2]int{{1, 1}}},
	{"sample.toml", "toml", 6, 5, 1, 0, [][2]int{{1, 1}}},
	{"Dockerfile", "dockerfile", 5, 2, 2, 1, [][2]int{{1, 1}, {5, 5}}},
	{"Makefile", "make", 3, 2, 1, 0, [][2]int{{1, 1}}},
	{"sample.md", "markdown", 5, 2, 3, 0, [][2]int{{4, 5}, {2, 2}}},
	{"sample.json", "json", 5, 0, 0, 1, nil},
}

func TestSamples(t *testing.T) {
	for _, c := range sampleCases {
		t.Run(c.file, func(t *testing.T) {
			h, err := os.Open(filepath.Join("testdata", "sample", c.file))
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close()
			f, ok, err := countFile(h, c.file, syntaxFor(c.file))
			if err != nil || !ok {
				t.Fatalf("ok %v, err %v", ok, err)
			}
			if f.Language != c.lang || f.Lines != c.lines || f.Code != c.code || f.Comment != c.comment || f.Blank != c.blank {
				t.Errorf("got %+v", f)
			}
			var got [][2]int
			for _, b := range f.Blocks {
				got = append(got, [2]int{b.Start, b.End})
			}
			if len(got) != len(c.blocks) {
				t.Fatalf("blocks %v, want %v", got, c.blocks)
			}
			for i := range got {
				if got[i] != c.blocks[i] {
					t.Errorf("blocks %v, want %v", got, c.blocks)
				}
			}
		})
	}
}

func TestLineEndsCountAlike(t *testing.T) {
	text := "// a\n\ncode\n// b"
	lf, _, _ := countFile(strings.NewReader(text), "a.go", syntaxFor("a.go"))
	crlf, _, _ := countFile(strings.NewReader(strings.ReplaceAll(text, "\n", "\r\n")), "a.go", syntaxFor("a.go"))
	if lf.Lines != 4 || lf.Comment != 2 || lf.Code != 1 || lf.Blank != 1 {
		t.Fatalf("got %+v", lf)
	}
	if lf.Lines != crlf.Lines || lf.Code != crlf.Code || lf.Comment != crlf.Comment || lf.Blank != crlf.Blank ||
		len(lf.Blocks) != len(crlf.Blocks) {
		t.Fatalf("LF %+v, CRLF %+v", lf, crlf)
	}
}

func TestBinaryAndLongLines(t *testing.T) {
	if _, ok, _ := countFile(strings.NewReader("a\x00b\n"), "a.go", syntaxFor("a.go")); ok {
		t.Fatal("a binary file was counted")
	}
	long := "// " + strings.Repeat("x", 3*maxLineBytes) + "\ncode\n"
	f, ok, err := countFile(strings.NewReader(long), "a.go", syntaxFor("a.go"))
	if !ok || err != nil || f.Lines != 2 || f.Comment != 1 || len(f.Blocks[0].Preview) > 4*previewRunes {
		t.Fatalf("got %+v ok %v err %v", f, ok, err)
	}
}

func TestPreviewIsValidText(t *testing.T) {
	f, _, _ := countFile(strings.NewReader("// bad \xff\xfe byte\n"), "a.go", syntaxFor("a.go"))
	if p := f.Blocks[0].Preview; !strings.Contains(p, "\uFFFD") || !utf8.ValidString(p) {
		t.Fatalf("preview %q", p)
	}
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func paths(r Report) string {
	var out []string
	for _, f := range r.Files {
		out = append(out, f.Path)
	}
	return strings.Join(out, " ")
}

func TestAnalyzeFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", "// one\npackage a\n")
	write(t, dir, "sub/b.py", "x = 1\n")
	write(t, dir, "node_modules/m.js", "x\n")
	write(t, dir, "vendor/v.go", "x\n")
	write(t, dir, "image.png", "\x89PNG\x00\x00")
	r, err := Analyze(context.Background(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if paths(r) != "a.go sub/b.py" || r.Total.Lines != 3 || r.Total.Comment != 1 || len(r.Longest) != 1 {
		t.Fatalf("got %q %+v", paths(r), r.Total)
	}
	py, _ := Analyze(context.Background(), dir, "python")
	if paths(py) != "sub/b.py" {
		t.Fatalf("--lang python: %q", paths(py))
	}
	if _, err := Analyze(context.Background(), dir, "cobol"); err == nil {
		t.Fatal("an unknown language was accepted")
	}
}

func TestSymbolicLinksAreSkipped(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "secret.go", "// secret\n")
	dir := t.TempDir()
	write(t, dir, "a.go", "package a\n")
	if err := os.Symlink(filepath.Join(outside, "secret.go"), filepath.Join(dir, "link.go")); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "dirlink")); err != nil {
		t.Fatal(err)
	}
	r, err := Analyze(context.Background(), dir, "")
	if err != nil || paths(r) != "a.go" {
		t.Fatalf("files %q, err %v", paths(r), err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var out bytes.Buffer
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out.String())
	}
}

func TestGitIgnoredFilesDoNotCount(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write(t, dir, ".gitignore", "ignored.go\nbuild/\n")
	write(t, dir, "a.go", "package a\n")
	write(t, dir, "ignored.go", "package b\n")
	write(t, dir, "build/out.go", "package c\n")
	write(t, dir, "vendor/kept.go", "package d\n") // the folder rules apply without Git only
	r, err := Analyze(context.Background(), dir, "go")
	if err != nil || paths(r) != "a.go vendor/kept.go" {
		t.Fatalf("files %q, err %v", paths(r), err)
	}
}

func TestSortFiles(t *testing.T) {
	fs := []File{{Path: "b", Lines: 5}, {Path: "a", Lines: 5}, {Path: "c", Lines: 9}}
	if err := SortFiles(fs, "lines"); err != nil || fs[0].Path != "c" || fs[1].Path != "a" {
		t.Fatalf("%v %v", fs, err)
	}
	if err := SortFiles(fs, "path"); err != nil || fs[0].Path != "a" {
		t.Fatalf("%v %v", fs, err)
	}
	if SortFiles(fs, "size") == nil {
		t.Fatal("an unknown key was accepted")
	}
}
