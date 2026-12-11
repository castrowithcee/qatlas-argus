package code

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The states of a file between two commits.
const (
	StatusNew     = "new"
	StatusRemoved = "removed"
	StatusChanged = "changed"
)

// FileChange is a file that differs between two commits. From is empty for a new file, To for a removed one.
type FileChange struct {
	Path     string
	Status   string
	From, To File
}

// Delta is To minus From for the four counts.
func (c FileChange) Delta() File {
	return File{Path: c.Path, Lines: c.To.Lines - c.From.Lines, Code: c.To.Code - c.From.Code,
		Comment: c.To.Comment - c.From.Comment, Blank: c.To.Blank - c.From.Blank}
}

// Comparison is the difference of two recorded commits, files ordered by path.
type Comparison struct {
	From, To Commit
	Changes  []FileChange
}

// Diff compares two recorded commits of the project. A commit is its full ID or a unique prefix of at least
// four hexadecimal digits. Files with the same counts and language are left out.
func Diff(ctx context.Context, s *core.Store, p core.Project, from, to string) (Comparison, error) {
	var c Comparison
	var err error
	if c.From, err = resolveCommit(ctx, s, p.ID, from); err != nil {
		return c, err
	}
	if c.To, err = resolveCommit(ctx, s, p.ID, to); err != nil {
		return c, err
	}
	a, err := commitFiles(ctx, s, p.ID, c.From.ID)
	if err != nil {
		return c, err
	}
	b, err := commitFiles(ctx, s, p.ID, c.To.ID)
	if err != nil {
		return c, err
	}
	was, now := byPath(a), byPath(b)
	paths := slices.Sorted(maps.Keys(was))
	for p := range now {
		if _, ok := was[p]; !ok {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	for _, path := range paths {
		x, hadA := was[path]
		y, hadB := now[path]
		ch := FileChange{Path: path, Status: StatusChanged, From: x, To: y}
		switch {
		case !hadA:
			ch.Status = StatusNew
		case !hadB:
			ch.Status = StatusRemoved
		case x.Language == y.Language && x.Lines == y.Lines && x.Code == y.Code && x.Comment == y.Comment && x.Blank == y.Blank:
			continue
		}
		c.Changes = append(c.Changes, ch)
	}
	return c, nil
}

func byPath(files []File) map[string]File {
	m := make(map[string]File, len(files))
	for _, f := range files {
		m[f.Path] = f
	}
	return m
}

// resolveCommit finds the recorded commit that a typed ID names.
func resolveCommit(ctx context.Context, s *core.Store, project, ref string) (Commit, error) {
	ref = strings.ToLower(strings.TrimSpace(ref))
	if len(ref) < 4 || len(ref) > 64 || strings.Trim(ref, "0123456789abcdef") != "" {
		return Commit{}, fmt.Errorf("%w: %q is no commit ID; give at least four hexadecimal digits", core.ErrInvalid, ref)
	}
	rows, err := s.SQL().QueryContext(ctx, `SELECT `+commitColumns+` FROM code_commits
		WHERE project_id = ? AND substr(commit_id, 1, ?) = ? LIMIT 2`, project, len(ref), ref)
	if err != nil {
		return Commit{}, err
	}
	cs, err := scanCommits(rows)
	switch {
	case err != nil:
		return Commit{}, err
	case len(cs) == 0:
		return Commit{}, fmt.Errorf("%w: commit %s is not recorded; record it with `qargus code <project> --record`", core.ErrNotFound, ref)
	case len(cs) > 1:
		return Commit{}, fmt.Errorf("%w: %s names more than one recorded commit", core.ErrInvalid, ref)
	}
	return cs[0], nil
}

// commitFiles reads the recorded files of a commit, ordered by path.
func commitFiles(ctx context.Context, s *core.Store, project, commit string) ([]File, error) {
	rows, err := s.SQL().QueryContext(ctx, `SELECT path, language, lines, code, comment, blank FROM code_files
		WHERE project_id = ? AND commit_id = ? ORDER BY path`, project, commit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []File
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.Path, &f.Language, &f.Lines, &f.Code, &f.Comment, &f.Blank); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
