package code

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// Commit is a recorded commit of a project with the sums of its files.
type Commit struct {
	ID          string
	CommittedAt time.Time
	// Subject is the first line of the commit message. It is not trustworthy.
	Subject    string
	RecordedAt time.Time
	Total      Totals
}

// Recorded is the result of Record.
type Recorded struct {
	Commit Commit
	// New is false when the commit was recorded before and nothing was stored.
	New bool
}

// Record stores the measures of the commit the project stands on, once per commit. The working tree must be
// clean, so the files on disk are the files of the commit; it is only read.
func Record(ctx context.Context, s *core.Store, p core.Project) (Recorded, error) {
	before, err := currentHead(ctx, p.Path)
	if err != nil {
		return Recorded{}, err
	}
	if c, err := findCommit(ctx, s.SQL(), p.ID, before.id); err == nil {
		return Recorded{Commit: c}, nil
	}
	r, err := Analyze(ctx, p.Path, "")
	if err != nil {
		return Recorded{}, err
	}
	// A change while the files were read would make the numbers belong to no commit.
	if after, err := currentHead(ctx, p.Path); err != nil || after.id != before.id {
		return Recorded{}, fmt.Errorf("%w: the working tree of %q changed while it was read", core.ErrInvalid, p.Path)
	}
	c := Commit{ID: before.id, CommittedAt: before.committed, Subject: before.subject, RecordedAt: time.Now().UTC(), Total: r.Total}
	res := Recorded{Commit: c}
	err = s.Write(ctx, func(tx core.Tx) error {
		if _, err := findCommit(ctx, tx, p.ID, c.ID); err == nil {
			return nil // another process recorded it meanwhile
		}
		res.New = true
		return insertCommit(ctx, tx, p.ID, c, r.Files)
	})
	return res, err
}

func insertCommit(ctx context.Context, tx core.Tx, project string, c Commit, files []File) error {
	t := c.Total
	if _, err := tx.ExecContext(ctx, `INSERT INTO code_commits (project_id, commit_id, committed_at, subject, recorded_at,
		files, lines, code, comment, blank) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, project, c.ID, stamp(c.CommittedAt), c.Subject,
		stamp(c.RecordedAt), t.Files, t.Lines, t.Code, t.Comment, t.Blank); err != nil {
		return err
	}
	for _, f := range files {
		if _, err := tx.ExecContext(ctx, `INSERT INTO code_files (project_id, commit_id, path, language, lines, code, comment, blank)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, project, c.ID, f.Path, f.Language, f.Lines, f.Code, f.Comment, f.Blank); err != nil {
			return err
		}
	}
	return nil
}

func stamp(t time.Time) string { return t.Format(time.RFC3339) }

// reader is what both the store handle and a write transaction offer for reads.
type reader interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

const commitColumns = `commit_id, committed_at, subject, recorded_at, files, lines, code, comment, blank`

func scanCommits(rows *sql.Rows) ([]Commit, error) {
	defer rows.Close()
	var out []Commit
	for rows.Next() {
		var c Commit
		var committed, recorded string
		t := &c.Total
		if err := rows.Scan(&c.ID, &committed, &c.Subject, &recorded, &t.Files, &t.Lines, &t.Code, &t.Comment, &t.Blank); err != nil {
			return nil, err
		}
		c.CommittedAt, _ = time.Parse(time.RFC3339, committed)
		c.RecordedAt, _ = time.Parse(time.RFC3339, recorded)
		out = append(out, c)
	}
	return out, rows.Err()
}

// findCommit reads one recorded commit by its full ID.
func findCommit(ctx context.Context, q reader, project, id string) (Commit, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+commitColumns+` FROM code_commits WHERE project_id = ? AND commit_id = ?`, project, id)
	if err != nil {
		return Commit{}, err
	}
	cs, err := scanCommits(rows)
	if err != nil {
		return Commit{}, err
	}
	if len(cs) == 0 {
		return Commit{}, fmt.Errorf("%w: commit %s is not recorded", core.ErrNotFound, id)
	}
	return cs[0], nil
}

// History lists the recorded commits of the project, the newest commit first. limit 0 lists all.
func History(ctx context.Context, s *core.Store, p core.Project, limit int) ([]Commit, error) {
	if limit < 0 {
		return nil, fmt.Errorf("%w: the limit must be 0 or more", core.ErrInvalid)
	}
	if limit == 0 {
		limit = -1 // SQLite: no limit
	}
	rows, err := s.SQL().QueryContext(ctx, `SELECT `+commitColumns+` FROM code_commits WHERE project_id = ?
		ORDER BY committed_at DESC, recorded_at DESC, commit_id LIMIT ?`, p.ID, limit)
	if err != nil {
		return nil, err
	}
	return scanCommits(rows)
}
