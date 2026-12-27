package core

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxWatchError caps the stored message of a failed query.
const maxWatchError = 600

// remoteRefs lists the branches and tags of the remote of the project with the commit each points at (an
// annotated tag with the commit it names). Git's answer is data from outside: a line whose ID is not a full
// hexadecimal commit ID, or whose ref name has a control character or starts with "-" after its prefix, is
// dropped.
func (s *Store) remoteRefs(ctx context.Context, p Project) (map[string]string, error) {
	out, err := s.listRemote(ctx, p)
	if err != nil {
		return nil, err
	}
	refs, peeled := map[string]string{}, map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		id, ref, ok := strings.Cut(line, "\t")
		if !ok || !commitID.MatchString(id) || !usableRef(ref) {
			continue
		}
		if base, found := strings.CutSuffix(ref, "^{}"); found {
			peeled[base] = id
		} else {
			refs[ref] = id
		}
	}
	for ref, id := range peeled {
		if _, ok := refs[ref]; ok {
			refs[ref] = id
		}
	}
	return refs, nil
}

// listRemote is the answer of "git ls-remote", through the Git access for the remote when there is one.
func (s *Store) listRemote(ctx context.Context, p Project) (string, error) {
	raw := rawRemoteURL(ctx, p)
	if raw == "" {
		return "", fmt.Errorf("the project has no remote %q", p.RemoteName())
	}
	var out string
	access, err := s.accessFor(ctx, p, p.RemoteName())
	switch {
	case err != nil:
	case access.State != GitAccessNone:
		out, err = s.accessRefs(ctx, access.Access, access.URL)
	default:
		if out, err = gitRemote(ctx, p.Path, p.Path, "ls-remote", "--", p.RemoteName(), "refs/heads/*", "refs/tags/*"); err != nil {
			err = errors.New(remoteReason(ctx, p, p.RemoteName(), raw, err))
		}
	}
	if err != nil {
		return "", fmt.Errorf("cannot list the refs of remote %q: %w", p.RemoteName(), err)
	}
	return out, nil
}

func usableRef(ref string) bool {
	name, ok := strings.CutPrefix(ref, "refs/heads/")
	if !ok {
		if name, ok = strings.CutPrefix(ref, "refs/tags/"); !ok {
			return false
		}
	}
	return name != "" && !strings.HasPrefix(name, "-") && utf8.ValidString(name) &&
		strings.IndexFunc(name, unicode.IsControl) < 0
}

func (s *Store) loadSeen(ctx context.Context, p Project) (seeded bool, seen map[string]string, err error) {
	if err = s.SQL().QueryRowContext(ctx, `SELECT watch_seeded FROM projects WHERE id = ?`, p.ID).Scan(&seeded); err != nil {
		return false, nil, err
	}
	rows, err := s.SQL().QueryContext(ctx, `SELECT ref, commit_id FROM watch_seen WHERE project_id = ?`, p.ID)
	if err != nil {
		return false, nil, err
	}
	defer rows.Close()
	seen = map[string]string{}
	for rows.Next() {
		var ref, id string
		if err = rows.Scan(&ref, &id); err != nil {
			return false, nil, err
		}
		seen[ref] = id
	}
	return seeded, seen, rows.Err()
}

// noteRef remembers the commit of a ref, or forgets the ref for an empty commit.
func (s *Store) noteRef(ctx context.Context, p Project, ref, id string) error {
	return s.Write(ctx, func(tx Tx) error {
		if id == "" {
			_, err := tx.ExecContext(ctx, `DELETE FROM watch_seen WHERE project_id = ? AND ref = ?`, p.ID, ref)
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO watch_seen (project_id, ref, commit_id) VALUES (?, ?, ?)
			ON CONFLICT (project_id, ref) DO UPDATE SET commit_id = excluded.commit_id`, p.ID, ref, id)
		return err
	})
}

func (s *Store) setWatchError(ctx context.Context, p Project, msg string) error {
	msg = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, msg)
	if r := []rune(msg); len(r) > maxWatchError {
		msg = string(r[:maxWatchError])
	}
	return s.Write(ctx, func(tx Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE projects SET watch_error = ? WHERE id = ?`, msg, p.ID)
		return err
	})
}

// seed notes the matching refs as the first state, without a run.
func (s *Store) seed(ctx context.Context, p Project, matched map[string]string) error {
	return s.Write(ctx, func(tx Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM watch_seen WHERE project_id = ?`, p.ID); err != nil {
			return err
		}
		for ref, id := range matched {
			if _, err := tx.ExecContext(ctx, `INSERT INTO watch_seen (project_id, ref, commit_id) VALUES (?, ?, ?)`,
				p.ID, ref, id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE projects SET watch_seeded = 1, watch_error = '' WHERE id = ?`, p.ID)
		return err
	})
}

// PollRemote asks the remote of the named project for its branches and tags once and calls start for the
// commit of every matching ref that is new or changed since the last query (a force-push counts), with the recipe
// and the target branch (see WatchRule.TargetFor) of the first rule that matches the ref, and at most once per
// commit, recipe and target in one query. A change of a target branch starts nothing for other refs. The first
// query after the patterns were set only notes the refs. A failure of the remote, or of start, is stored as the
// message of the project and does not stop the query; PollRemote returns an error only when the store fails. The
// next successful query clears the message.
//
// A ref is noted before start is called, so a crash between the two skips one run and never starts one twice.
// A start that fails with ErrInvalid keeps the note, since the same commit would fail again. Any other failure,
// such as a fetch that broke off, and any failure after ctx ended take the note back so that the next query
// tries again.
func (s *Store) PollRemote(ctx context.Context, name string, start func(ref, commit, recipe, target string) error) error {
	p, err := s.FindProject(ctx, name)
	if err != nil || !p.Watch.On() {
		return err
	}
	refs, err := s.remoteRefs(ctx, p)
	if err != nil {
		return s.setWatchError(ctx, p, err.Error())
	}
	matched := map[string]string{}
	for ref, id := range refs {
		if _, ok := p.Watch.RuleFor(ref); ok {
			matched[ref] = id
		}
	}
	seeded, seen, err := s.loadSeen(ctx, p)
	if err != nil {
		return err
	}
	if !seeded {
		return s.seed(ctx, p, matched)
	}
	changed, err := s.settle(ctx, p, matched, seen)
	if err != nil {
		return err
	}
	failures, err := s.startChanged(ctx, p, changed, refs, seen, start)
	if err != nil {
		return err
	}
	return s.setWatchError(ctx, p, strings.Join(failures, "; "))
}

// settle forgets the refs that are gone and returns the matching refs with a new commit, in order.
func (s *Store) settle(ctx context.Context, p Project, matched, seen map[string]string) ([]string, error) {
	for ref := range seen {
		if _, ok := matched[ref]; !ok {
			if err := s.noteRef(ctx, p, ref, ""); err != nil {
				return nil, err
			}
		}
	}
	var changed []string
	for ref, id := range matched {
		if seen[ref] != id {
			changed = append(changed, ref)
		}
	}
	sort.Strings(changed)
	return changed, nil
}

// startChanged notes each changed ref and calls start for its commit; it returns what failed.
func (s *Store) startChanged(ctx context.Context, p Project, changed []string, refs, seen map[string]string,
	start func(ref, commit, recipe, target string) error) ([]string, error) {
	var failures []string
	started := map[[3]string]bool{}
	for _, ref := range changed {
		id := refs[ref]
		if err := s.noteRef(ctx, p, ref, id); err != nil {
			return nil, err
		}
		rule, _ := p.Watch.RuleFor(ref)
		target := rule.TargetFor(ref)
		code := [3]string{id, rule.Recipe, target}
		if refs["refs/heads/"+target] == id { // merging changes nothing, so it is the same code as without
			code[2] = ""
		}
		if started[code] {
			continue
		}
		started[code] = true
		if serr := start(ref, id, rule.Recipe, target); serr != nil {
			failures = append(failures, fmt.Sprintf("cannot start a run for %s: %v", ref, serr))
			// A git that the end of ctx killed can look like an invalid request.
			if ctx.Err() != nil || !errors.Is(serr, ErrInvalid) {
				if err := s.noteRef(context.WithoutCancel(ctx), p, ref, seen[ref]); err != nil {
					return nil, err
				}
			}
		}
	}
	return failures, nil
}
