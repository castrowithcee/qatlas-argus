package code

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// braceSamples lists the invented sources in testdata/funcs with the functions they hold: name, first and last
// line and complexity. Braces in strings, comments and character literals, closures and lambdas, and
// annotations are in the samples to show that they change nothing.
var braceSamples = map[string]string{
	"sample.js":    "plain 2-11 6, arrow 13-17 2, Cart.constructor 20-22 1, Cart.total 24-34 4, noop 37-37 1",
	"sample.ts":    "Box.area 6-9 3, Box.scale 14-19 2, parse 22-28 2",
	"sample.php":   "Cart.total 7-19 8, Cart.name 21-21 1, helper 24-26 1",
	"Sample.java":  "Sample.toString 6-8 1, Sample.count 10-33 10, Sample.Visitor.visit 36-36 1, Sample.Sample 39-40 1",
	"Sample.kt":    "Cart.total 5-19 8, Cart.make 22-22 1, first 28-33 2",
	"sample.c":     "clamp 7-13 4, main 15-29 6",
	"sample.cpp":   "Cart.Cart 8-8 1, Cart.total 10-17 5, Helper.run 23-26 2",
	"Sample.cs":    "Cart.Total 9-22 8, Cart.Run 24-27 2",
	"sample.rs":    "Cart.total 7-22 8, Cart.fmt 26-28 1, it_works 34-36 2",
	"sample.swift": "Cart.init 6-9 2, Cart.total 12-28 7, helper 32-34 1",
	"sample.sh":    "greet 4-12 5, run-all 14-21 5, cleanup 23-26 2",
}

func describe(fs []Func) string {
	var out []string
	for _, f := range fs {
		out = append(out, fmt.Sprintf("%s %d-%d %d", f.Name, f.Start, f.End, f.Complexity))
	}
	return strings.Join(out, ", ")
}

func TestBraceFindersMeasureTheSamples(t *testing.T) {
	for name, want := range braceSamples {
		src, err := os.ReadFile(filepath.Join("testdata", "funcs", name))
		if err != nil {
			t.Fatal(err)
		}
		find := funcFinders[syntaxFor(name).name]
		if find == nil {
			t.Fatalf("%s: no finder", name)
		}
		got, err := find(name, src)
		if err != nil || describe(got) != want {
			t.Errorf("%s: got %q, %v\nwant %q", name, describe(got), err, want)
		}
	}
}

func TestBraceFindersAreListedAsApproximated(t *testing.T) {
	want := []string{"c", "cpp", "csharp", "java", "javascript", "kotlin", "php", "python", "ruby", "rust", "shell", "swift",
		"typescript"}
	if got := ApproximatedLanguages(); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestBraceFindersRefuseBracesThatDoNotBalance(t *testing.T) {
	for _, src := range []string{"function f() {\n", "}\n"} {
		if _, err := funcFinders["javascript"]("a.js", []byte(src)); err == nil {
			t.Errorf("%q: no error", src)
		}
	}
}

func TestBraceFindersKeepObjectsInParametersInTheHead(t *testing.T) {
	src := "function f({ a, b }) {\n  if (a) { return b; }\n}\n\ndescribe(\"x\", () => {\n  function inner() {}\n});\n"
	got, err := funcFinders["javascript"]("a.js", []byte(src))
	if want := "f 1-3 2, inner 6-6 1"; err != nil || describe(got) != want {
		t.Fatalf("got %q, %v, want %q", describe(got), err, want)
	}
}

func TestAnalyzeFindsFunctionsOfOtherLanguagesAndCheckRulesApply(t *testing.T) {
	branches := strings.Repeat("  if (a) { a = 0; }\n", 15)
	s, p := shop(t, map[string]string{"a.js": "function busy(a) {\n" + branches + "}\n", "b.sh": "ok() {\n  :\n}\n"})
	got := violations(t, s, p)
	if v := got["a.js:busy func-complexity"]; v.Value != 16 || len(got) != 1 {
		t.Fatalf("%+v of %v", v, got)
	}
}
