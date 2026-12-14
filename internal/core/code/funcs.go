package code

import (
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

// maxFuncSource bounds how much of a file a function finder reads; a larger file gets no functions.
const maxFuncSource = 8 << 20

// Func is one function or method of a source file.
type Func struct {
	// Path is the file, relative to the project with "/".
	Path string
	// Name is the function, "Type.Method" for a method where the language has them.
	Name string
	// Start and End are the first and last line, counted from 1; Start is the declaration, not its comment.
	Start, End int
	// Complexity counts like gocyclo: 1 plus the branches of the function.
	Complexity int
}

// Lines is the length of the function.
func (f Func) Lines() int { return f.End - f.Start + 1 }

// Key names the function in limits and exceptions: "<path>:<name>".
func (f Func) Key() string { return f.Path + ":" + f.Name }

// funcFinder finds the functions in the source of a file. An error means the file could not be parsed; the
// file then has no functions and keeps its other numbers.
type funcFinder func(path string, src []byte) ([]Func, error)

// funcFinders is where a language gets its function detection: add the name of the language, as in
// Languages, with its finder. A language without an entry has no functions.
var funcFinders = map[string]funcFinder{
	"go":     goFuncs,
	"python": pythonFuncs,
	"ruby":   rubyFuncs,
}

// ApproximatedLanguages are the languages whose functions come from a scan of words and braces, not from a
// parser, so their lengths and complexities are approximations. Every entry of funcFinders but Go is one; the
// help of `code show` and `code check` takes the list from here.
func ApproximatedLanguages() []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(funcFinders)), func(l string) bool { return l == "go" })
}

// findFuncs reads the file again, as the line count does not keep the text, and fills in its functions. The
// reason a file has none is kept in FuncErr.
func findFuncs(h *os.File, f *File) {
	find := funcFinders[f.Language]
	if find == nil {
		return
	}
	if _, err := h.Seek(0, io.SeekStart); err != nil {
		f.FuncErr = err.Error()
		return
	}
	src, err := io.ReadAll(io.LimitReader(h, maxFuncSource+1))
	if err == nil && len(src) > maxFuncSource {
		f.FuncErr = "the file is too large to parse"
		return
	}
	if err == nil {
		f.Funcs, err = find(f.Path, src)
	}
	if err != nil {
		f.Funcs, f.FuncErr = nil, firstLine(err.Error())
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.ToValidUTF8(line, "�")
}

// sortLongest orders functions longest first, keeping the order of the files among equals.
func sortLongest(fs []Func) {
	slices.SortStableFunc(fs, func(a, b Func) int { return b.Lines() - a.Lines() })
}
