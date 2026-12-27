package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-kit/projectpath"
)

// The kinds of failure a caller tells apart; every error of the project operations wraps one of them.
var (
	ErrInvalid  = errors.New("invalid request")
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("already exists")
)

// Project is a directory the person works on.
type Project struct {
	ID        string
	Name      string
	Path      string
	CreatedAt time.Time
	// JUnit is the pattern of the JUnit XML files of the project, relative to its directory; empty means none.
	JUnit string
	// Remote is the remote commits of the project are tested from; empty means DefaultRemote.
	Remote string
	// StatusCommand is the program that gets the state of every run on a commit; empty means none.
	StatusCommand string
	// StatusQueued makes the status command also get the state queued, when a run on a commit is queued.
	StatusQueued bool
	// Watch holds the settings for runs started automatically from the remote.
	Watch Watch
	// Ports is how many TCP ports on 127.0.0.1 each run gets as QARGUS_PORT_1 and on; 0 means none.
	Ports int
	// CleanupRecipe is the recipe of the project that runs after each of its runs, whatever its end; empty means
	// none.
	CleanupRecipe string
	// RepeatFailed repeats a failed run on a commit once, to show whether the failure is flaky.
	RepeatFailed bool
	// GitAccess is the ID of the Git access assigned to the project; empty lets its remote decide.
	GitAccess string
	// Offload is where the project deviates from the offload setting of this machine.
	Offload ProjectOffload
}

// caseFold reports whether paths differ only by case on this system's usual file systems.
var caseFold = runtime.GOOS == "windows" || runtime.GOOS == "darwin"

func samePath(a, b string) bool {
	if caseFold {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// CanonicalDir turns a typed path into the absolute path with symbolic links resolved. The path must name an
// existing directory.
func CanonicalDir(entry string) (string, error) {
	entry, err := projectpath.Expand(strings.TrimSpace(entry))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if entry == "" {
		return "", fmt.Errorf("%w: the path is empty", ErrInvalid)
	}
	dir := projectpath.Canonical(entry)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("%w: %q is not an existing directory", ErrInvalid, entry)
	}
	return dir, nil
}

func validName(name string) error {
	if strings.TrimSpace(name) == "" || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 ||
		strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%w: %q is not a usable project name", ErrInvalid, name)
	}
	return nil
}

// AddProject registers the directory at entry. An empty name becomes the name of the directory. Nothing is
// written into the directory.
func (s *Store) AddProject(ctx context.Context, entry, name string) (Project, error) {
	dir, err := CanonicalDir(entry)
	if err != nil {
		return Project{}, err
	}
	if name == "" {
		name = filepath.Base(dir)
	}
	if err := validName(name); err != nil {
		return Project{}, fmt.Errorf("%w (use --name)", err)
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Project{}, err
	}
	p := Project{ID: hex.EncodeToString(id[:]), Name: name, Path: dir, CreatedAt: time.Now().UTC().Truncate(time.Second)}
	err = s.Write(ctx, func(tx Tx) error {
		existing, err := queryProjects(ctx, tx)
		if err != nil {
			return err
		}
		for _, e := range existing {
			if samePath(e.Path, dir) {
				return fmt.Errorf("%w: %q is already the project %q", ErrExists, dir, e.Name)
			}
			if strings.EqualFold(e.Name, name) {
				return fmt.Errorf("%w: a project named %q exists at %q (use --name)", ErrExists, e.Name, e.Path)
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO projects (id, name, path, created_at) VALUES (?, ?, ?, ?)`,
			p.ID, p.Name, p.Path, p.CreatedAt.Format(time.RFC3339))
		return err
	})
	return p, err
}

// RemoveProject drops the entry of the project; its files stay untouched.
func (s *Store) RemoveProject(ctx context.Context, name string) (Project, error) {
	var p Project
	err := s.Write(ctx, func(tx Tx) error {
		var err error
		if p, err = findProject(ctx, tx, name); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM watch_seen WHERE project_id = ?`, p.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, p.ID)
		return err
	})
	return p, err
}

// Projects lists the projects by name.
func (s *Store) Projects(ctx context.Context) ([]Project, error) {
	return queryProjects(ctx, s.db.SQL())
}

// FindProject returns the project with the name; case does not matter, as names are unique without it.
func (s *Store) FindProject(ctx context.Context, name string) (Project, error) {
	return findProject(ctx, s.db.SQL(), name)
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func findProject(ctx context.Context, q querier, name string) (Project, error) {
	all, err := queryProjects(ctx, q)
	if err != nil {
		return Project{}, err
	}
	for _, p := range all {
		if strings.EqualFold(p.Name, name) {
			return p, nil
		}
	}
	return Project{}, fmt.Errorf("%w: %s", ErrNotFound, UnknownProject(name))
}

// UnknownProject is the message about a name no project has. A client of the service knows by it that a host does
// not have the project, unlike other things that are not found there.
func UnknownProject(name string) string { return fmt.Sprintf("no project named %q", name) }

func queryProjects(ctx context.Context, q querier) ([]Project, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name, path, created_at, junit_pattern, remote, status_command,
		status_queued, watch_rules, watch_interval, watch_error, port_count, watch_cancel_running, cleanup_recipe, git_access,
		repeat_failed, offload_patterns, offload_order FROM projects ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var created string
		var rules string
		var patterns, order sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &p.Path, &created, &p.JUnit, &p.Remote, &p.StatusCommand,
			&p.StatusQueued, &rules, &p.Watch.Interval, &p.Watch.Error, &p.Ports, &p.Watch.CancelRunning, &p.CleanupRecipe, &p.GitAccess,
			&p.RepeatFailed, &patterns, &order); err != nil {
			return nil, err
		}
		if p.Watch.Rules, err = decodeRules(rules); err != nil {
			return nil, err
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339, created)
		p.Offload = ProjectOffload{split(patterns), split(order)}
		out = append(out, p)
	}
	return out, rows.Err()
}
