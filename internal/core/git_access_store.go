package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// GitAccessChange names the settings of a Git access to change; a nil field stays as it is.
type GitAccessChange struct {
	Name, Comment, Server          *string
	Paths                          *[]string
	Helper, Address, User, Expires *string
	// Source changes with the helper on its own: a helper means GitSourceHelper, and GitSourceVault drops the helper.
	Source *GitSource
}

func (a *GitAccess) apply(c GitAccessChange) {
	for _, set := range []struct{ value, to *string }{{c.Name, &a.Name}, {c.Comment, &a.Comment}, {c.Server, &a.Server},
		{c.Helper, &a.Helper}, {c.Address, &a.Address}, {c.User, &a.User}, {c.Expires, &a.Expires}} {
		if set.value != nil {
			*set.to = *set.value
		}
	}
	if c.Paths != nil {
		a.Paths = *c.Paths
	}
	switch {
	case c.Source != nil:
		if a.Source = *c.Source; a.Source == GitSourceVault && c.Helper == nil {
			a.Helper = ""
		}
	case c.Helper != nil && *c.Helper != "":
		a.Source = GitSourceHelper
	}
}

// GitAccessAfter is the access with the ID or name as the change would leave it, or refuses the change as
// ChangeGitAccess and AddGitAccess do. Nothing is stored. An empty ref stands for a new access.
func (s *Store) GitAccessAfter(ctx context.Context, ref string, c GitAccessChange) (GitAccess, error) {
	var a GitAccess
	if ref != "" {
		var err error
		if a, err = s.FindGitAccess(ctx, ref); err != nil {
			return GitAccess{}, err
		}
	}
	before := a
	a.apply(c)
	if err := a.normalize(); err != nil {
		return GitAccess{}, err
	}
	if s.gitTokens == nil && (before.Source == GitSourceVault || a.Source == GitSourceVault) {
		return GitAccess{}, errNoGitTokens
	}
	return a, checkNameFree(ctx, s.SQL(), a)
}

// AddGitAccess stores a new access with the settings of a; it gets its ID here. A value that is refused comes
// back as a SettingError. For an access with its token in the vault, vault.AddGitAccess stores both.
func (s *Store) AddGitAccess(ctx context.Context, a GitAccess) (GitAccess, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return GitAccess{}, err
	}
	a.ID, a.CreatedAt = hex.EncodeToString(id[:]), time.Now().UTC().Truncate(time.Second)
	if err := a.normalize(); err != nil {
		return GitAccess{}, err
	}
	if a.Source == GitSourceVault && s.gitTokens == nil {
		return GitAccess{}, errNoGitTokens
	}
	return a, s.Write(ctx, func(tx Tx) error { return writeGitAccess(ctx, tx, a) })
}

// ChangeGitAccess changes the access with the ID or name. Its ID and the projects it is assigned to stay. A change that
// does not go with its token in the vault is refused; vault.ChangeGitAccess changes both.
func (s *Store) ChangeGitAccess(ctx context.Context, ref string, c GitAccessChange) (GitAccess, error) {
	var a GitAccess
	err := s.Write(ctx, func(tx Tx) error {
		var err error
		if a, err = findGitAccess(ctx, tx, ref); err != nil {
			return err
		}
		before := a
		a.apply(c)
		if err = a.normalize(); err != nil {
			return err
		}
		if err = s.checkTokenChange(before, a); err != nil {
			return err
		}
		return writeGitAccess(ctx, tx, a)
	})
	if err != nil {
		return GitAccess{}, err
	}
	return a, nil
}

func checkNameFree(ctx context.Context, q querier, a GitAccess) error {
	all, err := queryGitAccesses(ctx, q)
	if err != nil {
		return err
	}
	for _, e := range all {
		if e.ID != a.ID && strings.EqualFold(e.Name, a.Name) {
			return refuse(GitAccessName, fmt.Errorf("%w: a Git access named %q exists", ErrExists, e.Name))
		}
	}
	return nil
}

// writeGitAccess stores the normalized access under its ID, new or not.
func writeGitAccess(ctx context.Context, tx Tx, a GitAccess) error {
	if err := checkNameFree(ctx, tx, a); err != nil {
		return err
	}
	paths, err := json.Marshal(append([]string{}, a.Paths...))
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO git_accesses (id, name, comment, server, paths, helper, address, username, expires, created_at, source)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, comment = excluded.comment, server = excluded.server, paths = excluded.paths,
			helper = excluded.helper, address = excluded.address, username = excluded.username, expires = excluded.expires, source = excluded.source`,
		a.ID, a.Name, a.Comment, a.Server, string(paths), a.Helper, a.Address, a.User, a.Expires, a.CreatedAt.Format(time.RFC3339), string(a.Source))
	return err
}

// RemoveGitAccess drops the access with the ID or name and takes it off the projects it is assigned to. It
// returns the projects that used it until now, assigned or found by their remote; GitAccessProjects tells them
// before. An access whose token is still in the vault is refused; vault.RemoveGitAccess removes both.
func (s *Store) RemoveGitAccess(ctx context.Context, ref string) (GitAccess, []Project, error) {
	a, err := s.FindGitAccess(ctx, ref)
	if err != nil {
		return GitAccess{}, nil, err
	}
	if err := s.checkTokenGone(a); err != nil {
		return GitAccess{}, nil, err
	}
	used, err := s.GitAccessProjects(ctx, a.ID)
	if err != nil {
		return GitAccess{}, nil, err
	}
	return a, used, s.Write(ctx, func(tx Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE projects SET git_access = '' WHERE git_access = ?`, a.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM git_accesses WHERE id = ?`, a.ID)
		return err
	})
}

// GitAccesses lists the accesses by name.
func (s *Store) GitAccesses(ctx context.Context) ([]GitAccess, error) {
	return queryGitAccesses(ctx, s.SQL())
}

// FindGitAccess returns the access with the ID or, regardless of case, the name; the ID goes first. An unknown
// one wraps ErrNotFound.
func (s *Store) FindGitAccess(ctx context.Context, ref string) (GitAccess, error) {
	return findGitAccess(ctx, s.SQL(), ref)
}

func findGitAccess(ctx context.Context, q querier, ref string) (GitAccess, error) {
	all, err := queryGitAccesses(ctx, q)
	if err != nil {
		return GitAccess{}, err
	}
	for _, a := range all {
		// No name looks like an ID, so one pass is enough.
		if strings.EqualFold(a.ID, ref) || strings.EqualFold(a.Name, ref) {
			return a, nil
		}
	}
	return GitAccess{}, fmt.Errorf("%w: no Git access with the ID or name %q", ErrNotFound, ref)
}

func queryGitAccesses(ctx context.Context, q querier) ([]GitAccess, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name, comment, server, paths, helper, address, username, expires, created_at, source
		FROM git_accesses ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GitAccess
	for rows.Next() {
		var a GitAccess
		var paths, created string
		if err := rows.Scan(&a.ID, &a.Name, &a.Comment, &a.Server, &paths, &a.Helper, &a.Address, &a.User, &a.Expires, &created, &a.Source); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(paths), &a.Paths); err != nil {
			return nil, fmt.Errorf("the stored paths of the Git access %q: %w", a.Name, err)
		}
		a.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, a)
	}
	return out, rows.Err()
}

// ExpiringGitAccesses are the accesses that expire within 14 days or have expired, by name.
func (s *Store) ExpiringGitAccesses(ctx context.Context, now time.Time) ([]GitAccess, error) {
	all, err := s.GitAccesses(ctx)
	if err != nil {
		return nil, err
	}
	var out []GitAccess
	for _, a := range all {
		if a.Expiring(now) {
			out = append(out, a)
		}
	}
	return out, nil
}

// SetGitAccess assigns the access with the ID or name to the project; an empty ref takes the assignment off, so
// that the remote decides again. An access of another server is stored too, but never used: GitAccessFor says so.
func (s *Store) SetGitAccess(ctx context.Context, name, ref string) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setGitAccess(ctx, tx, ref) })
}

func (p *Project) setGitAccess(ctx context.Context, tx Tx, ref string) error {
	id := ""
	if ref = strings.TrimSpace(ref); ref != "" {
		a, err := findGitAccess(ctx, tx, ref)
		if err != nil {
			return refuse(SettingGitAccess, err)
		}
		id = a.ID
	}
	p.GitAccess = id
	_, err := tx.ExecContext(ctx, `UPDATE projects SET git_access = ? WHERE id = ?`, id, p.ID)
	return err
}
