package runs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// A run this machine starts on a host has an entry in the history here, in the table host_runs. The process that
// started it follows it: it holds the lock of the entry, writes the log as it comes and records the end. Without that
// process the entry waits for its result, which any other process fetches from the host later. An entry that has ended
// never changes its result again. Everything a host sends is data and checked here before it is stored.

// HostTarget is the host a run is started on: its name and address here, and the ID its service named itself with,
// empty for a service that names none.
type HostTarget struct{ Name, Address, Instance string }

// maxHostLog bounds the log kept of a run on a host; tests lower it.
var maxHostLog int64 = 64 << 20

var (
	// hostRunID is the form newID gives.
	hostRunID   = regexp.MustCompile(`^[0-9a-f]{12}$`)
	hostCommit  = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	hostCode    = regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)
	errLogFull  = errors.New("the log is longer than what is kept of it")
	errOtherRun = errors.New("the host sent another run than the one that was started there")
)

// checkSent keeps of a run a host sent what an entry stores, and drops every value that has not the form it should
// have. A run without a usable ID or state is refused.
func checkSent(sent Run) (Run, error) {
	if !hostRunID.MatchString(sent.ID) {
		return Run{}, fmt.Errorf("%w: the host sent a run without a usable id", core.ErrInvalid)
	}
	if !sentState(sent.State) {
		return Run{}, fmt.Errorf("%w: the host sent a run without a known state", core.ErrInvalid)
	}
	r := Run{ID: sent.ID, Recipe: sent.Recipe, Commit: sent.Commit, State: sent.State, Started: sent.Started, Ended: sent.Ended,
		Reason: sentCode(sent.Reason), Notice: sentCode(sent.Notice), Variables: sent.Variables}
	if sent.Runner == "just" || sent.Runner == "make" {
		r.Runner = sent.Runner
	}
	if sent.ExitCode != nil && *sent.ExitCode >= 0 && *sent.ExitCode <= 255 {
		r.ExitCode = sent.ExitCode
	}
	if sent.Position > 0 && sent.Position < 1<<20 {
		r.Position = sent.Position
	}
	if hostCommit.MatchString(sent.TargetCommit) {
		r.TargetCommit = sent.TargetCommit
	}
	checkSentFiles(&r, sent)
	if hostRunID.MatchString(sent.Repeat) && sentState(sent.RepeatState) {
		r.Repeat, r.RepeatState = sent.Repeat, sent.RepeatState
	}
	return r, nil
}

// sentState reports whether a host can send the state.
func sentState(s State) bool {
	return slices.Contains([]State{Queued, Running, Passed, Failed, Cancelled, Lost}, s)
}

// sentCode is the code a host sent, or empty for what is none.
func sentCode(s string) string {
	if len(s) > 64 || !hostCode.MatchString(s) {
		return ""
	}
	return s
}

// HostLock is the lock file of an entry of a run on a host.
func HostLock(s *core.Store, id string) string {
	return filepath.Join(s.Dir(), "host-runs", id+".lock")
}

// HostRecord is the entry of a run on a host that this process follows. It is not safe for concurrent use.
type HostRecord struct {
	s    *core.Store
	run  Run
	lock *os.File
	file *os.File
	log  *cappedLog
	// partial is set once a part of the log could not be written here.
	partial bool
}

// RecordHostRun creates the entry of the run sent, which the host has just queued or started for req; asked is when
// it was asked to. End or Leave has to follow. Where the host works on this very data directory, the run is already
// in its history: the record then stands for that run and changes nothing.
func RecordHostRun(ctx context.Context, s *core.Store, t HostTarget, req Request, sent Run, asked time.Time) (*HostRecord, error) {
	sent, err := checkSent(sent)
	if err != nil {
		return nil, err
	}
	if own, err := getRun(ctx, s.SQL(), sent.ID); err == nil && !own.Started.Before(asked) {
		return &HostRecord{s: s, run: own}, nil
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	r := Run{ID: id, Project: req.Project, Recipe: req.Recipe, Args: knownArgs(req.Args), Runner: sent.Runner, Origin: OriginManual,
		Commit: strings.ToLower(req.Commit), TargetBranch: req.TargetBranch, TargetCommit: sent.TargetCommit, State: Queued, Position: sent.Position,
		Started: between(sent.Started, asked, now), Log: filepath.Join(s.Dir(), "logs", id+".log"), LogDue: true,
		Host: t.Name, HostRun: sent.ID, HostAddress: t.Address, HostInstance: t.Instance}
	if sent.State == Running {
		r.State, r.Position = Running, 0
	}
	if p, err := s.FindProject(ctx, req.Project); err == nil {
		r.ProjectID, r.Project = p.ID, p.Name
	}
	h := &HostRecord{s: s, run: r}
	if err := h.open(); err != nil {
		h.release()
		_ = os.Remove(r.Log)
		return nil, err
	}
	if err := insertHostRun(ctx, s, r, asked); err != nil {
		h.release()
		_ = os.Remove(r.Log)
		return nil, err
	}
	return h, nil
}

// open takes the lock of the entry, before the entry exists, and creates its log.
func (h *HostRecord) open() error {
	path := HostLock(h.s, h.run.ID)
	for _, d := range []string{filepath.Dir(path), filepath.Dir(h.run.Log)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	var err error
	if h.lock, err = os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600); err != nil {
		return err
	}
	if free, err := tryLock(h.lock); err != nil || !free {
		return errors.Join(errors.New("the lock of the new entry is taken"), err)
	}
	if h.file, err = os.OpenFile(h.run.Log, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600); err != nil {
		return err
	}
	h.log = &cappedLog{w: h.file, left: maxHostLog}
	return nil
}

func (h *HostRecord) release() {
	if h.file != nil {
		_ = h.file.Close()
	}
	if h.lock != nil {
		_ = unlock(h.lock)
		_ = h.lock.Close()
		_ = os.Remove(h.lock.Name())
	}
	h.file, h.lock, h.log = nil, nil, nil
}

// Run is the entry as it is now.
func (h *HostRecord) Run() Run { return h.run }

// Update notes that the run has started on the host.
func (h *HostRecord) Update(ctx context.Context, sent Run) error {
	sent, err := checkSent(sent)
	if err != nil || h.lock == nil || sent.State != Running || h.run.State != Queued {
		return err
	}
	h.run.State, h.run.Position = Running, 0
	h.run.Started = between(sent.Started, h.run.Started, time.Now())
	return h.s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE host_runs SET state = 'running', position = 0, started_at = ? WHERE id = ? AND state = 'queued'`,
			stamp(h.run.Started), h.run.ID)
		return err
	})
}

// WriteLog adds a part of the log. A part that cannot be written leaves the log to be fetched later.
func (h *HostRecord) WriteLog(text string) {
	if h.log == nil || h.partial {
		return
	}
	if _, err := io.WriteString(h.log, text); err != nil && !errors.Is(err, errLogFull) {
		h.partial = true
	}
}

// LogMissed notes that a part of the log did not reach WriteLog.
func (h *HostRecord) LogMissed() { h.partial = true }

// End records the end of the run with its result and gives the entry up.
func (h *HostRecord) End(ctx context.Context, sent Run, res *results.Result) (Run, error) {
	if h.lock == nil {
		r, err := getRun(ctx, h.s.SQL(), h.run.ID)
		if err == nil {
			h.run = r
		}
		return h.run, err
	}
	err := endHostRun(ctx, h.s, h.run.ID, sent, res, h.partial)
	return h.leave(ctx, err)
}

// Leave gives the entry up without an end: its result is due from now on.
func (h *HostRecord) Leave(ctx context.Context) (Run, error) {
	if h.lock == nil {
		return h.run, nil
	}
	return h.leave(ctx, nil)
}

func (h *HostRecord) leave(ctx context.Context, err error) (Run, error) {
	h.release()
	r, gerr := getHostRun(ctx, h.s, h.run.ID)
	if gerr == nil {
		h.run = r
	}
	return h.run, errors.Join(err, gerr)
}

// SettleHostRun records the end a host gave when it was asked for the run of the entry later. It changes nothing if
// the entry has ended by then, and refuses another run than the one that was started.
func SettleHostRun(ctx context.Context, s *core.Store, id string, sent Run, res *results.Result) error {
	return endHostRun(ctx, s, id, sent, res, true)
}

// LoseHostRun ends the entry of a run its host no longer knows as lost.
func LoseHostRun(ctx context.Context, s *core.Store, r Run) error {
	won, err := changeHostRun(ctx, s, `UPDATE host_runs SET state = 'lost', reason = ?, ended_at = ?, position = 0, log_due = 0
		WHERE id = ? AND state IN ('queued', 'running')`, ReasonUnknownOnHost, stamp(time.Now()), r.ID)
	if won {
		appendLog(r.Log, "the host no longer knows this run, so its result is lost and this log may be incomplete")
	}
	return err
}

// GiveUpHostLog keeps what there is of the log of an entry, as its host no longer has the log.
func GiveUpHostLog(ctx context.Context, s *core.Store, r Run) error {
	won, err := changeHostRun(ctx, s, `UPDATE host_runs SET log_due = 0 WHERE id = ? AND log_due = 1`, r.ID)
	if won {
		appendLog(r.Log, "the host no longer has the log of this run, so this log may be incomplete")
	}
	return err
}

func appendLog(path, text string) {
	if f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600); err == nil {
		_, _ = fmt.Fprintf(f, "qargus: %s\n", text)
		_ = f.Close()
	}
}

// ReplaceHostLog puts the whole log of an entry, which fetch writes, in the place of the part there is. The log is
// written beside it first, so two processes that do this at once neither mix nor double it.
func ReplaceHostLog(ctx context.Context, s *core.Store, r Run, fetch func(io.Writer) error) error {
	dir, name := filepath.Split(r.Log)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// The clean-up takes a file one of them left behind for a log without a run.
	f, err := os.CreateTemp(dir, strings.TrimSuffix(name, ".log")+"-*.log")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = fetch(&cappedLog{w: f, left: maxHostLog})
	if errors.Is(err, errLogFull) {
		err = nil
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if now, err := getHostRun(ctx, s, r.ID); err != nil || !now.LogDue {
		return err
	}
	if err := renameLog(f.Name(), r.Log); err != nil {
		return err
	}
	_, err = changeHostRun(ctx, s, `UPDATE host_runs SET log_due = 0 WHERE id = ?`, r.ID)
	return err
}

// cappedLog writes at most left bytes to w, then a line that says so. Every write after that fails with errLogFull.
type cappedLog struct {
	w    io.Writer
	left int64
}

func (c *cappedLog) Write(p []byte) (int, error) {
	if c.left < 0 {
		return 0, errLogFull
	}
	if int64(len(p)) <= c.left {
		c.left -= int64(len(p))
		return c.w.Write(p)
	}
	n, err := c.w.Write(p[:c.left])
	c.left = -1
	if err != nil {
		return n, err
	}
	_, err = fmt.Fprintf(c.w, "\nqargus: this machine keeps only the first %s of the log of a run on a host\n", core.FormatBytes(maxHostLog))
	return n, errors.Join(errLogFull, err)
}

// between moves t into the time from low to high, as the clock of a host may be wrong.
func between(t, low, high time.Time) time.Time {
	if t.Before(low) || high.Before(low) {
		return low
	}
	if t.After(high) {
		return high
	}
	return t
}
