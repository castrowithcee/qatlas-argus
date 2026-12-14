package code

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// Totals are the sums over the files of a report.
type Totals struct {
	Files, Lines, Code, Comment, Blank int
}

// Ratio is the share of comment lines in the lines that are no blank; false when no line has detection.
func (t Totals) Ratio() (float64, bool) {
	if t.Code+t.Comment == 0 {
		return 0, false
	}
	return float64(t.Comment) / float64(t.Code+t.Comment), true
}

// Report is the result for a project.
type Report struct {
	Files []File
	Total Totals
	// Longest are the longest comment blocks of all files, longest first.
	Longest []Block
	// LongestFuncs are the functions of all files, longest first.
	LongestFuncs []Func
}

// Analyze measures the files of the directory dir. lang limits it to one of Languages or Other; empty takes
// all. Files are read once, line by line, and never changed; symbolic links are skipped, so no file outside of
// the project is read.
func Analyze(ctx context.Context, dir, lang string) (Report, error) {
	if lang != "" && lang != Other && !slices.Contains(Languages, lang) {
		return Report{}, fmt.Errorf("%w: unknown language %q, want one of %s, %s", core.ErrInvalid, lang,
			strings.Join(Languages, ", "), Other)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return Report{}, fmt.Errorf("%w: %q is not an existing directory", core.ErrNotFound, dir)
	}
	names, err := listFiles(ctx, dir)
	if err != nil {
		return Report{}, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()
	var r Report
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		syn := syntaxFor(name)
		if !wanted(syn, lang) {
			continue
		}
		f, ok := readFile(root, name, syn)
		if !ok {
			continue
		}
		r.Files = append(r.Files, f)
		r.Total.add(f)
		r.Longest = append(r.Longest, f.Blocks...)
		r.LongestFuncs = append(r.LongestFuncs, f.Funcs...)
	}
	sortLongest(r.LongestFuncs)
	slices.SortStableFunc(r.Longest, func(a, b Block) int { return b.Lines() - a.Lines() })
	return r, nil
}

func (t *Totals) add(f File) {
	t.Files++
	t.Lines += f.Lines
	t.Code += f.Code
	t.Comment += f.Comment
	t.Blank += f.Blank
}

// wanted reports whether a file of this syntax is in the language the caller asked for; empty asks for all.
func wanted(syn *syntax, lang string) bool {
	switch {
	case lang == "":
		return true
	case syn == nil:
		return lang == Other
	}
	return syn.name == lang
}

// readFile counts one regular file below root; os.Root refuses a path that leaves the project. ok is false for
// anything that is no regular text file or cannot be read.
func readFile(root *os.Root, name string, syn *syntax) (File, bool) {
	local := filepath.FromSlash(name)
	if !filepath.IsLocal(local) {
		return File{}, false
	}
	if info, err := root.Lstat(local); err != nil || !info.Mode().IsRegular() {
		return File{}, false
	}
	h, err := root.Open(local)
	if err != nil {
		return File{}, false
	}
	defer h.Close()
	f, ok, err := countFile(h, strings.ToValidUTF8(name, "�"), syn)
	if ok && err == nil {
		findFuncs(h, &f)
	}
	return f, ok && err == nil
}

// SortKeys are the names SortFiles accepts.
var SortKeys = []string{"path", "lines", "code", "comment", "blank", "ratio"}

// SortFiles orders files by a key: path ascending, every number descending, with the path as tie-break.
func SortFiles(files []File, key string) error {
	num := map[string]func(File) float64{
		"lines":   func(f File) float64 { return float64(f.Lines) },
		"code":    func(f File) float64 { return float64(f.Code) },
		"comment": func(f File) float64 { return float64(f.Comment) },
		"blank":   func(f File) float64 { return float64(f.Blank) },
		"ratio":   func(f File) float64 { r, _ := f.Ratio(); return r },
	}[key]
	if num == nil && key != "path" {
		return fmt.Errorf("%w: unknown sort key %q, want one of %s", core.ErrInvalid, key, strings.Join(SortKeys, ", "))
	}
	slices.SortStableFunc(files, func(a, b File) int {
		if num != nil {
			if d := num(b) - num(a); d != 0 {
				return int(d / abs(d))
			}
		}
		return strings.Compare(a.Path, b.Path)
	})
	return nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
