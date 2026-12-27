package results

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/projectpath"
)

// ErrPattern is wrapped by a search pattern that is not allowed.
var ErrPattern = errors.New("invalid search pattern")

// CheckPattern accepts a pattern for JUnit files: "/" separates the parts on every system, each part may use
// the wildcards * ? and [...], and the pattern stays inside the project, so no absolute path, drive, backslash
// or ".." part.
func CheckPattern(p string) error {
	bad := func(why string) error { return fmt.Errorf("%w %q: %s", ErrPattern, p, why) }
	switch {
	case strings.TrimSpace(p) == "":
		return bad("it is empty")
	case strings.ContainsAny(p, "\\:") || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "~"):
		return bad("it must be relative to the project and use / as separator")
	case strings.ContainsFunc(p, func(r rune) bool { return r < ' ' || r == 0x7f }):
		return bad("it holds a control character")
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return bad("it leaves the project")
		}
	}
	if _, err := path.Match(p, ""); err != nil {
		return bad(err.Error())
	}
	return nil
}

// Collect reads the result of a run that ended: the JUnit files that match pattern in dir and were written since
// the run started, or, where they hold no test, the `go test -json` events in the log. Without a pattern only
// the log is read. A file that cannot be read is skipped and named in problems; the result keeps the rest. Every name
// passes through hide before it is shortened or changed, so that no part of a secret stays in it.
func Collect(dir, pattern string, since time.Time, logPath string, hide func(string) string) (res Result, problems []string) {
	if pattern != "" {
		res, problems = collectJUnit(dir, pattern, since, hide)
	}
	if res.Total() > 0 {
		return res, problems
	}
	f, err := os.Open(logPath)
	if err != nil {
		return res, append(problems, fmt.Sprintf("the log could not be read: %v", err))
	}
	defer f.Close()
	goRes, err := ParseGoJSON(f, hide)
	if err != nil {
		problems = append(problems, "the log: "+err.Error())
	}
	return goRes, problems
}

// mtimeSlack covers file systems that store a coarse modification time.
const mtimeSlack = 2 * time.Second

func collectJUnit(dir, pattern string, since time.Time, hide func(string) string) (res Result, problems []string) {
	if err := CheckPattern(pattern); err != nil {
		return res, []string{err.Error()}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return res, []string{err.Error()}
	}
	defer root.Close()
	// The file system of the root never follows a link out of the project.
	fsys := root.FS()
	names, err := fs.Glob(fsys, pattern)
	if err != nil {
		return res, []string{err.Error()}
	}
	files := 0
	for _, name := range names {
		info, err := fs.Stat(fsys, name)
		// The root already refuses a way out; the check of the kit is a second, lexical line.
		if err != nil || !projectpath.Within(filepath.Join(dir, filepath.FromSlash(name)), dir) || !info.Mode().IsRegular() || info.ModTime().Before(since.Add(-mtimeSlack)) {
			continue
		}
		if files++; files > MaxFiles {
			problems = append(problems, fmt.Sprintf("more than %d result files; the rest is ignored", MaxFiles))
			break
		}
		part, err := parseFile(fsys, name, hide)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", clean(hide(name)), err))
			continue
		}
		res.merge(part)
	}
	return res, problems
}

func parseFile(fsys fs.FS, name string, hide func(string) string) (Result, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return Result{}, err
	}
	defer f.Close()
	return ParseJUnit(f, hide)
}
