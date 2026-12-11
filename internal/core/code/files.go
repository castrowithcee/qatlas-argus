package code

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// skippedDirs are left out when the project is no Git working tree.
var skippedDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true}

// listFiles names the candidate files of the project, relative with "/", sorted. In a Git working tree these
// are the tracked and the not ignored untracked files; else every file outside of skippedDirs.
func listFiles(ctx context.Context, dir string) ([]string, error) {
	if names, ok := gitFiles(ctx, dir); ok {
		return names, nil
	}
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil // an unreadable file is left out
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		switch {
		case d.IsDir() && p != dir && skippedDirs[d.Name()]:
			return fs.SkipDir
		case d.Type().IsRegular():
			if rel, err := filepath.Rel(dir, p); err == nil {
				names = append(names, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	sort.Strings(names)
	return names, err
}

// gitFiles asks Git for the file list. Git reads the repository only: no network, no prompt, no file monitor
// program of the repository configuration. ok is false where Git is missing or the directory is no working
// tree.
func gitFiles(ctx context.Context, dir string) (names []string, ok bool) {
	cmd := exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "-C", dir,
		"ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	seen := map[string]bool{}
	for _, n := range strings.Split(string(out), "\x00") {
		if n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names, true
}
