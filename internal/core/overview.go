package core

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/castrowithcee/qatlas-kit/projectpath"
)

// Overview is a project with what its directory shows right now.
type Overview struct {
	Project
	// Exists is false when the directory has gone since the project was added.
	Exists bool
	// Git is nil when the directory is no Git working tree.
	Git *GitState
	// Runners names the task runners found in the project root: "just" and "make".
	Runners []string
}

// GitState is the checked-out state of a working tree.
type GitState struct {
	// Branch is empty on a detached HEAD.
	Branch string
	// Commit is the abbreviated id of HEAD; empty on a branch without a commit.
	Commit string
}

var runnerFiles = []struct {
	name  string
	files []string
}{
	{"just", []string{"justfile", "Justfile", ".justfile"}},
	{"make", []string{"GNUmakefile", "makefile", "Makefile"}},
}

// Overview reads the state of the project from its directory. It reads files only and runs no code of the
// project, and it reaches no network.
func (p Project) Overview() Overview {
	o := Overview{Project: p}
	if info, err := os.Stat(p.Path); err != nil || !info.IsDir() {
		return o
	}
	o.Exists = true
	root := projectpath.Roots(p.Path)[0]
	o.Git = readGit(root)
	o.Runners = findRunners(p.Path)
	return o
}

// findRunners lists the task runners whose file is in dir.
func findRunners(dir string) []string {
	var out []string
	for _, r := range runnerFiles {
		if runnerFile(dir, r.name) != "" {
			out = append(out, r.name)
		}
	}
	return out
}

// runnerFile is the name of the file of a task runner in dir, "" when there is none. It matches the exact names
// in the listing, so a case-insensitive file system does not report one file twice.
func runnerFile(dir, runner string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	have := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			have[e.Name()] = true
		}
	}
	for _, r := range runnerFiles {
		if r.name != runner {
			continue
		}
		for _, f := range r.files {
			if have[f] {
				return f
			}
		}
	}
	return ""
}

const shortCommit = 7

// readGit reads HEAD from the files under .git, so no git program and none of its configured helpers run.
func readGit(root string) *GitState {
	gitDir := filepath.Join(root, ".git")
	info, err := os.Stat(gitDir)
	if err != nil {
		return nil
	}
	if !info.IsDir() { // linked worktree or submodule: a file that points to the real directory
		line, ok := firstLine(gitDir)
		target, found := strings.CutPrefix(line, "gitdir:")
		if !ok || !found {
			return nil
		}
		gitDir = resolve(root, strings.TrimSpace(target))
	}
	common := gitDir
	if line, ok := firstLine(filepath.Join(gitDir, "commondir")); ok {
		common = resolve(gitDir, line)
	}
	head, ok := firstLine(filepath.Join(gitDir, "HEAD"))
	if !ok {
		return nil
	}
	ref, onBranch := strings.CutPrefix(head, "ref:")
	if !onBranch {
		return &GitState{Commit: abbreviate(head)}
	}
	ref = strings.TrimSpace(ref)
	return &GitState{Branch: strings.TrimPrefix(ref, "refs/heads/"), Commit: abbreviate(resolveRef(gitDir, common, ref))}
}

func resolve(base, target string) string {
	if filepath.IsAbs(target) {
		return filepath.Clean(target)
	}
	return filepath.Join(base, target)
}

func firstLine(name string) (string, bool) {
	b, err := os.ReadFile(name)
	if err != nil {
		return "", false
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(line), true
}

// resolveRef finds the commit of a ref in the loose files, then in packed-refs; a worktree keeps its own
// HEAD but shares the refs of the common directory.
func resolveRef(gitDir, common, ref string) string {
	if strings.Contains(ref, "..") {
		return ""
	}
	for _, d := range []string{gitDir, common} {
		if id, ok := firstLine(filepath.Join(d, filepath.FromSlash(ref))); ok {
			return id
		}
	}
	b, err := os.ReadFile(filepath.Join(common, "packed-refs"))
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if id, name, ok := strings.Cut(l, " "); ok && name == ref {
			return id
		}
	}
	return ""
}

// abbreviate keeps only a hexadecimal id, as the files are data and not trusted.
func abbreviate(id string) string {
	if len(id) < shortCommit || strings.Trim(id, "0123456789abcdef") != "" {
		return ""
	}
	return id[:shortCommit]
}
