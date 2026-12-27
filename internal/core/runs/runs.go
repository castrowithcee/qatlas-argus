// Package runs starts a recipe of a project as a test run, writes its output to a log, records its result and
// ends its whole process tree when it is cancelled.
//
// A run belongs to the process that started it. That process holds the lock file of the run until it has
// recorded the result, so a running run whose lock is free has lost its owner. Another process cancels a run by
// asking its owner through the database; only the owner signals the processes, as only it knows they are still
// the ones it started.
package runs

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// State is the state of a run.
type State string

// The states of a run; every state but Queued, Running and Pending is final.
const (
	// Queued: the run waits for a place under the budget of the machine.
	Queued    State = "queued"
	Running   State = "running"
	Passed    State = "passed"
	Failed    State = "failed"
	Cancelled State = "cancelled"
	// Lost: the process that owned the run ended before it recorded the result.
	Lost State = "lost"
	// Pending: the result of a run on a host is still due, as nothing here follows the run any more. It is never stored.
	Pending State = "pending"
)

// ErrNoRun is wrapped by the lookup of an unknown run; it wraps core.ErrNotFound.
var ErrNoRun = fmt.Errorf("%w", core.ErrNotFound)

// ErrNotRunning is wrapped by a cancel of a run that has already ended.
var ErrNotRunning = errors.New("not running")

// Run is one start of a recipe.
type Run struct {
	ID        string
	ProjectID string
	// Project is the name of the project; empty when the project was removed since.
	Project string
	Recipe  string
	// Args are the arguments handed to the recipe: empty for none, nil where they are unknown because the run was
	// recorded before they were kept.
	Args []string
	// Runner is the task runner: "just" or "make".
	Runner string
	// Started is the time the run began; while it is queued, the time it was queued.
	Started time.Time
	// Ended is zero while the run is running.
	Ended time.Time
	// ExitCode is nil while the run is running and when its process ended without one, such as by a signal.
	ExitCode *int
	State    State
	// PID is the process the runner was started as; on Linux and macOS also the id of its process group.
	PID int
	Log string
	// Position is the place in the queue, 1 for the run that is next; 0 unless the run is queued, and 0 for one that
	// waits for the vault, which takes no place.
	Position int
	// Host is the name of the host the run was started on from this machine, empty for a run of this machine. HostRun is
	// its ID there, HostAddress the address it was started over and HostInstance the ID the host named itself with, empty
	// for an older one. For such a run ID and Log are those of this machine, Repeat is an ID of the host, and Project is
	// also set where the project is not registered here.
	Host, HostRun, HostAddress, HostInstance string
	// LogDue is set as long as the log of a run on a host may lack a part.
	LogDue bool
	// Reason is a stable code, ReasonVaultLocked for a queued run that waits for the vault, and for a lost one that
	// did. Otherwise it is why a run failed or was cancelled: ReasonTimeout for one that ran into its time limit,
	// ReasonServiceStopped for one whose service stopped, ReasonSuperseded for one a newer commit replaced,
	// ReasonMergeConflict for one whose commit does not merge with its target branch, ReasonVaultFailed for one that
	// did not get its values, ReasonUnknownOnHost for a lost one its host no longer knows; empty otherwise.
	Reason string
	// Commit is the full ID of the commit the run tested in a checkout of its own; empty for a run in the
	// project directory.
	Commit string
	// TargetBranch is the branch of the remote the commit was merged with before the test, and TargetCommit the
	// full ID of the commit of that branch it was merged with; the result holds for that state only. Both are
	// empty for a run on the commit alone.
	TargetBranch, TargetCommit string
	// Origin is OriginManual for a run somebody asked for and OriginPoll for one the service started because a
	// watched ref got a new commit.
	Origin string
	// Ref is the full name of the branch, such as refs/heads/main, a run of the automatic runs was started for;
	// empty for every other run.
	Ref string
	// Variables are the names of the variables of the vault the run got, nil for none and before it started. Their
	// values are stored nowhere.
	Variables []string
	// RepeatOf is the ID of the failed run this run repeats; empty for every other run. That run may be deleted.
	RepeatOf string
	// Repeat is the ID of the run that repeated this failed one, and RepeatState its state; both are empty for a run
	// that was not repeated. State and ExitCode stay those of the failure: a repeat that passed only shows that it is
	// probably flaky.
	Repeat      string
	RepeatState State
	// FilesRemoved and FilesRemovedBytes are the files the size limit removed from the folder of the run.
	FilesRemoved      int
	FilesRemovedBytes int64
	// SentFiles and SentBytes are what a host said the folder of the run holds; only set for a run it sent.
	SentFiles int
	SentBytes int64
	// HostFiles is what is known of the files of a run on a host; only set for an entry of this machine.
	HostFiles HostFilesState
	// repeatPending is set from the end of a failed run until its repeat has ended too.
	repeatPending bool
	// Notice is a stable code, NoticeLimitsUnavailable for a run whose limits of CPU and memory could not be
	// enforced, NoticeStatusCommandFailed for a failed status command; empty otherwise, and the first one that
	// arises stays. NoticeText gives its English text.
	Notice string
	// watched is the branch or tag an automatic run is for; it is only stored, not read.
	watched string
}

// The origins of a run.
const (
	OriginManual = "manual"
	OriginPoll   = "poll"
)

// NoticeLimitsUnavailable is the notice of a run that has limits of CPU and memory the system cannot enforce.
const NoticeLimitsUnavailable = "limits-unavailable"

// NoticeStatusCommandFailed is the notice of a run on a commit whose status command failed or ran into its time
// limit; the log of the run has what it printed. The run itself is not changed by it.
const NoticeStatusCommandFailed = "status-command-failed"

// NoticeCleanupFailed is the notice of a run whose cleanup recipe failed, ran into its time limit or could not
// start; the log of the run has what it printed. The run itself is not changed by it.
const NoticeCleanupFailed = "cleanup-failed"

// NoticeText is the English text of a notice code; an unknown code stands for itself.
func NoticeText(code string) string {
	switch code {
	case NoticeLimitsUnavailable:
		return "the limits of CPU and memory could not be enforced for this run"
	case NoticeStatusCommandFailed:
		return "the status command of the project failed or ran into its time limit"
	case NoticeCleanupFailed:
		return "the cleanup recipe of the project failed or ran into its time limit"
	}
	return code
}

// ReasonTimeout is the reason of a run that was ended because it ran longer than the budget allows.
const ReasonTimeout = "timeout"

// ReasonSuperseded is the reason of a run that was cancelled because the automatic runs started a run on a
// newer commit of the same branch and recipe.
const ReasonSuperseded = "superseded"

// ReasonServiceStopped is the reason of a run that was cancelled because the service that owned it stopped.
const ReasonServiceStopped = "service-stopped"

// ReasonMergeConflict is the reason of a run that failed without a start because its commit does not merge with its
// target branch; the log names the files.
const ReasonMergeConflict = "merge-conflict"

// ReasonVaultLocked is the reason of an automatic run that waits until the vault with the values of its project is open.
const ReasonVaultLocked = "vault-locked"

// ReasonVaultFailed is the reason of an automatic run that waited for the vault and then failed without a start because
// it could not get its values; the log says why.
const ReasonVaultFailed = "vault-failed"

// ReasonUnknownOnHost is the reason of a lost run whose host no longer knew it when its result was asked for.
const ReasonUnknownOnHost = "unknown-on-host"

// AwaitsVault reports whether the run is queued because the vault with its values is locked.
func (r Run) AwaitsVault() bool { return r.State == Queued && r.Reason == ReasonVaultLocked }

// Duration is the time from the start to the end, or to now while the run is running. It is 0, for unknown, while the
// result is due.
func (r Run) Duration(now time.Time) time.Duration {
	if r.State == Pending {
		return 0
	}
	end := r.Ended
	if end.IsZero() {
		end = now
	}
	return end.Sub(r.Started)
}

// stamp is the stored form of a time; it keeps fractions of a second for the duration.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

const selectRun = `SELECT r.id, r.project_id, COALESCE(p.name, ''), r.recipe, r.runner, r.started_at,
	COALESCE(r.ended_at, ''), r.exit_code, r.state, COALESCE(r.pid, 0), r.log_path,
	COALESCE(r.reason, ''), COALESCE(r.notice, ''), r.commit_id, r.origin, r.args, COALESCE(r.ref, ''), r.target_branch, r.target_commit,
	r.variables, r.repeat_of, r.repeat_pending, COALESCE(again.id, ''), COALESCE(again.state, ''), r.files_removed, r.files_removed_bytes
	FROM runs r LEFT JOIN projects p ON p.id = r.project_id LEFT JOIN runs again ON again.repeat_of = r.id`

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getRun(ctx context.Context, q rowQuerier, id string) (Run, error) {
	r, err := scanRun(q.QueryRowContext(ctx, selectRun+` WHERE r.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, fmt.Errorf("%w: no run %q", ErrNoRun, id)
	}
	return r, err
}

// scanRun reads a row of selectRun.
func scanRun(row interface{ Scan(...any) error }) (Run, error) {
	var r Run
	var started, ended string
	var code sql.NullInt64
	var args sql.NullString
	var variables string
	if err := row.Scan(&r.ID, &r.ProjectID, &r.Project, &r.Recipe, &r.Runner, &started, &ended, &code, &r.State,
		&r.PID, &r.Log, &r.Reason, &r.Notice, &r.Commit, &r.Origin, &args, &r.Ref,
		&r.TargetBranch, &r.TargetCommit, &variables, &r.RepeatOf, &r.repeatPending, &r.Repeat, &r.RepeatState,
		&r.FilesRemoved, &r.FilesRemovedBytes); err != nil {
		return Run{}, err
	}
	r.Started, _ = time.Parse(time.RFC3339Nano, started)
	if ended != "" {
		r.Ended, _ = time.Parse(time.RFC3339Nano, ended)
	}
	if args.Valid {
		if err := json.Unmarshal([]byte(args.String), &r.Args); err != nil {
			return Run{}, fmt.Errorf("the arguments of run %s: %w", r.ID, err)
		}
	}
	var err error
	if r.Variables, err = decodeVariables(variables); err != nil {
		return Run{}, fmt.Errorf("the variables of run %s: %w", r.ID, err)
	}
	if code.Valid {
		c := int(code.Int64)
		r.ExitCode = &c
	}
	return r, nil
}

// Get returns the run with the id, also one this machine started on a host, after the runs whose owner has gone are
// marked lost.
func Get(ctx context.Context, s *core.Store, id string) (Run, error) {
	r, err := GetOwn(ctx, s, id)
	if errors.Is(err, ErrNoRun) {
		if hr, herr := getHostRun(ctx, s, id); !errors.Is(herr, ErrNoRun) {
			return hr, herr
		}
	}
	return r, err
}

// GetOwn is Get for the runs of this machine only.
func GetOwn(ctx context.Context, s *core.Store, id string) (Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return Run{}, err
	}
	return getRun(ctx, s.SQL(), id)
}

// Settled reports whether the run of this machine has ended, with its repeat, and nothing writes to its log any more.
func Settled(s *core.Store, r Run) bool { return !r.open() && ownerGone(lockPath(s, r.ID)) }

func lockPath(s *core.Store, id string) string { return filepath.Join(s.Dir(), "runs", id+".lock") }

// MarkLost sets every queued or running run whose owner has ended to Lost; it gives up its place in the queue. The
// commit of an automatic one that still waited is given back, so the next query starts it again. It also ends the wait
// of a failed run for its repeat where the owner has ended.
func MarkLost(ctx context.Context, s *core.Store) error {
	if err := markLost(ctx, s); err != nil {
		return err
	}
	return settleRepeats(ctx, s)
}

// markRun marks one run lost and reports whether it was not already.
func markRun(ctx context.Context, tx core.Tx, id, now string) (bool, error) {
	if err := giveBack(ctx, tx, id); err != nil {
		return false, err
	}
	// A run that never had a place started nothing, so only a running one gets its cleanup noted.
	res, err := tx.ExecContext(ctx, `UPDATE runs SET state = 'lost', ended_at = ?, cleanup_pending = CASE WHEN state = 'running'
		THEN COALESCE((SELECT cleanup_recipe FROM projects WHERE id = runs.project_id), '') ELSE '' END
		WHERE id = ? AND state IN ('queued', 'running')`, now, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func markLost(ctx context.Context, s *core.Store) error {
	rows, err := s.SQL().QueryContext(ctx, `SELECT id, project_id FROM runs WHERE state IN ('queued', 'running')`)
	if err != nil {
		return err
	}
	var lost []string
	projects := map[string]string{}
	for rows.Next() {
		var id, project string
		if err := rows.Scan(&id, &project); err != nil {
			rows.Close()
			return err
		}
		if ownerGone(lockPath(s, id)) {
			lost = append(lost, id)
			projects[id] = project
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(lost) == 0 {
		return err
	}
	now := stamp(time.Now())
	var marked []string // those this process marked; another one may have been first
	err = s.Write(ctx, func(tx core.Tx) error {
		marked = marked[:0]
		for _, id := range lost {
			ok, err := markRun(ctx, tx, id, now)
			if err != nil {
				return err
			}
			if ok {
				marked = append(marked, id)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	// The checkout of a lost run is the only trace of it besides the row; a run without one has no directory. A
	// run with a cleanup pending keeps both: the cleanup needs them, and it is never started from here, as
	// reading commands mark runs lost too.
	for _, id := range marked {
		if cleanupPending(ctx, s, id) != "" {
			continue
		}
		_ = removeTmp(s, id)
		settleFiles(ctx, s, id, io.Discard)
		if _, serr := os.Stat(s.WorkDir(id)); serr == nil {
			_ = s.RemoveCheckout(ctx, projects[id], s.WorkDir(id))
		}
	}
	for _, id := range marked {
		reportOrphan(s, id)
	}
	return nil
}

// ownerGone reports whether nobody holds the lock at path. A lock that cannot be checked counts as held, so a
// run is never marked lost by mistake.
func ownerGone(path string) bool {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	if err != nil {
		return false
	}
	defer f.Close()
	free, err := tryLock(f)
	if err != nil || !free {
		return false
	}
	_ = unlock(f)
	return true
}

// cancelSlack is the time on top of the grace period that Cancel waits for the owner to see the request; a test
// shortens it.
var cancelSlack = 5 * time.Second

// cancelWait bounds how long Cancel waits for the owner: it checks the request about every pollEvery, then
// gives the processes the grace period. A run of a project with a cleanup recipe also has that recipe's time
// limit and its grace period, as the cleanup runs before the end of the run is recorded.
func cancelWait(ctx context.Context, s *core.Store, id string) time.Duration {
	d := grace + cancelSlack
	var recipe string
	err := s.SQL().QueryRowContext(ctx, `SELECT p.cleanup_recipe FROM runs r JOIN projects p ON p.id = r.project_id
		WHERE r.id = ?`, id).Scan(&recipe)
	if err == nil && recipe != "" {
		d += cleanupTimeout + grace
	}
	return d
}

// open reports whether there is still something to cancel: the run waits or runs, or the repeat of it does.
func (r Run) open() bool { return r.State == Running || r.State == Queued || r.repeatPending }

// Cancel asks the owner of a queued or running run to cancel it, waits until the run has ended and returns it. For a
// failed run whose repeat has not ended it cancels the repeat; the run stays failed.
func Cancel(ctx context.Context, s *core.Store, id string) (Run, error) {
	if err := MarkLost(ctx, s); err != nil {
		return Run{}, err
	}
	err := s.Write(ctx, func(tx core.Tx) error {
		r, err := getRun(ctx, tx, id)
		if err != nil {
			return err
		}
		if !r.open() {
			return fmt.Errorf("%w: run %s has already ended as %s", ErrNotRunning, id, r.State)
		}
		_, err = tx.ExecContext(ctx, `UPDATE runs SET cancel_requested = 1 WHERE id = ?`, id)
		return err
	})
	if err != nil {
		return Run{}, err
	}
	wait := cancelWait(ctx, s, id)
	end := time.Now().Add(wait)
	for {
		r, err := Get(ctx, s, id)
		if err != nil || !r.open() {
			return r, err
		}
		if time.Now().After(end) {
			return r, fmt.Errorf("run %s did not end within %v of the cancel", id, wait)
		}
		select {
		case <-ctx.Done():
			return r, ctx.Err()
		case <-time.After(pollEvery):
		}
	}
}

func newID() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
