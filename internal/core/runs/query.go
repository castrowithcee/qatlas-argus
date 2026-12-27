package runs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// DefaultLimit is how many runs History returns when the filter sets no limit.
const DefaultLimit = 20

// Filter narrows History; an empty field matches every run.
type Filter struct {
	// Project is the name or path of a project.
	Project string
	Recipe  string
	// Limit is the most runs returned; zero or less means DefaultLimit.
	Limit int
}

// ErrLogGone is wrapped by the read of the log of an ended run whose log file is gone: the clean-up removes a log
// after its period. It wraps core.ErrNotFound.
var ErrLogGone = fmt.Errorf("%w: the log was deleted after its retention period, see `qargus retention show`", core.ErrNotFound)

// LogError names why the log of r could not be read: a missing file of an ended run is ErrLogGone, any other
// error stays as it is. A run that waits has no log yet.
func LogError(r Run, err error) error {
	if errors.Is(err, fs.ErrNotExist) && r.State != Queued && r.State != Running {
		return fmt.Errorf("run %s: %w", r.ID, ErrLogGone)
	}
	return err
}

// Active returns the running runs of this machine of all projects, the oldest first; those on hosts are in FollowedOnHosts.
func Active(ctx context.Context, s *core.Store) ([]Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	return queryRuns(ctx, s, ` WHERE r.state = 'running' ORDER BY r.started_at, r.id`)
}

// History returns the runs that match the filter, the newest first, those started on a host among them.
func History(ctx context.Context, s *core.Store, f Filter) ([]Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	if f.Limit <= 0 {
		f.Limit = DefaultLimit
	}
	var p core.Project
	if f.Project != "" {
		var err error
		if p, err = s.FindProject(ctx, f.Project); errors.Is(err, core.ErrNotFound) {
			// The project may be registered on a host only.
			if list, herr := hostHistory(ctx, s, f, p); herr != nil || len(list) > 0 {
				return list, herr
			}
		}
		if err != nil {
			return nil, err
		}
	}
	where, args := ` WHERE 1 = 1`, []any{}
	if p.ID != "" {
		where, args = where+` AND r.project_id = ?`, append(args, p.ID)
	}
	if f.Recipe != "" {
		where, args = where+` AND r.recipe = ?`, append(args, f.Recipe)
	}
	own, err := queryRuns(ctx, s, where+` ORDER BY r.started_at DESC, r.id DESC LIMIT ?`, append(args, f.Limit)...)
	if err != nil {
		return nil, err
	}
	onHosts, err := hostHistory(ctx, s, f, p)
	if err != nil || len(onHosts) == 0 {
		return own, err
	}
	all := append(own, onHosts...)
	slices.SortStableFunc(all, func(a, b Run) int { return b.Started.Compare(a.Started) })
	return all[:min(len(all), f.Limit)], nil
}

func queryRuns(ctx context.Context, s *core.Store, tail string, args ...any) ([]Run, error) {
	rows, err := s.SQL().QueryContext(ctx, selectRun+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Follow writes the log of the run to w from the byte offset from on, as it grows, and returns once the run
// has ended and the whole log is written or ctx ends. It opens the log for reading only and takes no lock, so it
// never blocks the process that writes.
func Follow(ctx context.Context, s *core.Store, id string, from int64, w io.Writer) error {
	r, err := Get(ctx, s, id)
	if err != nil {
		return err
	}
	f, err := os.Open(r.Log)
	if err != nil {
		return LogError(r, fmt.Errorf("the log of run %s: %w", id, err))
	}
	defer f.Close()
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return err
	}
	for {
		// The state is read before the copy, so a run that has ended is copied out completely.
		r, err := Get(ctx, s, id)
		if err != nil {
			return err
		}
		if _, err := io.Copy(w, f); err != nil {
			return err
		}
		if r.State != Running {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollEvery):
		}
	}
}

// Print writes the whole log of the run to w without holding it in memory.
func Print(r Run, w io.Writer) error {
	f, err := os.Open(r.Log)
	if err != nil {
		return LogError(r, fmt.Errorf("the log of run %s: %w", r.ID, err))
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

// WriteLog writes the log of the run to w: the whole log, or with tail > 0 only its last tail lines. With follow
// it then keeps writing what the run adds, as Follow does.
func WriteLog(ctx context.Context, s *core.Store, id string, tail int, follow bool, w io.Writer) error {
	r, err := Get(ctx, s, id)
	if err != nil {
		return err
	}
	var from int64
	switch {
	case tail > 0:
		lines, off, err := TailAt(r.Log, tail)
		if err != nil {
			return LogError(r, err)
		}
		for _, l := range lines {
			if _, err := fmt.Fprintln(w, l); err != nil {
				return err
			}
		}
		from = off
	case follow:
	default:
		return Print(r, w)
	}
	if !follow {
		return nil
	}
	return Follow(ctx, s, id, from, w)
}
