package runs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// grace is the time the processes of a cancelled run get to end after the polite signal, before they are killed.
var grace = 5 * time.Second

// pollEvery is how often the owner looks for a cancel request and Follow for new output.
const pollEvery = 200 * time.Millisecond

// Request names what to run: a recipe of a project and the arguments handed to the recipe as they are.
type Request struct {
	Project string
	Recipe  string
	Args    []string
	// Commit is the full ID of a commit of the project's remote to test in a directory of its own; empty runs in
	// the project directory.
	Commit string
	// Origin is OriginManual (also when empty) or OriginPoll.
	Origin string
}

// Start runs the recipe through its task runner in the project directory, or with a commit in a checkout of that
// commit that the run owns and removes when it ends. The runner gets the recipe and the arguments as a list, so
// no shell of qargus interprets them; stdout and stderr of the recipe go to the log.
func Start(ctx context.Context, s *core.Store, req Request) (*Handle, error) {
	p, err := s.FindProject(ctx, req.Project)
	if err != nil {
		return nil, err
	}
	if !p.Overview().Exists {
		return nil, fmt.Errorf("%w: the directory %q of the project is missing", core.ErrInvalid, p.Path)
	}
	if req.Commit != "" {
		return startCommit(ctx, s, p, req)
	}
	rec, err := findRecipe(ctx, p, req.Recipe)
	if err != nil {
		return nil, err
	}
	argv, err := recipeArgv(rec, req.Args)
	if err != nil {
		return nil, err
	}
	return start(ctx, s, Run{ProjectID: p.ID, Project: p.Name, Recipe: rec.Name, Args: req.Args, Runner: rec.Source, Origin: req.Origin}, p.Path, argv)
}

// recipeArgv is the command that runs the recipe with the arguments.
func recipeArgv(rec core.Recipe, args []string) ([]string, error) {
	argv := []string{"just", rec.Name}
	if rec.Source == "make" {
		// "--" keeps an argument that starts with "-" from being read as an option of make.
		argv = []string{"make", "--", rec.Name}
	}
	if _, err := exec.LookPath(argv[0]); err != nil {
		return nil, fmt.Errorf("%w: %s is not installed or not on the search path", core.ErrInvalid, argv[0])
	}
	return append(argv, args...), nil
}

// ErrNoRecipe is wrapped by a start of a recipe the project does not have.
var ErrNoRecipe = errors.New("unknown recipe")

// findRecipe picks the recipe by name; just comes first where both runners have one of that name.
func findRecipe(ctx context.Context, p core.Project, name string) (core.Recipe, error) {
	r := p.Recipes(ctx)
	for _, rec := range r.Recipes {
		if rec.Name == name {
			return rec, nil
		}
	}
	msg := fmt.Sprintf("the project %q has no recipe %q", p.Name, name)
	for _, n := range r.Notes {
		msg += fmt.Sprintf("; the recipes of %s could not be read (%s)", n.Source, n.Reason)
	}
	return core.Recipe{}, fmt.Errorf("%w: %s", ErrNoRecipe, msg)
}

// Handle is a run this process started and owns.
type Handle struct {
	s    *core.Store
	run  Run
	cmd  *exec.Cmd
	tree *tree
	lock *os.File
	log  *os.File
	// budget is the budget in force when the run got its place.
	budget Budget
	ports  []int // given with its place

	dir  string
	argv []string
	// abort is closed by a cancel while the run still waits in the queue.
	abort chan struct{}
	// begun is closed when the process of the run has started.
	begun chan struct{}
	timer *time.Timer
	// reason is why the run failed or was cancelled, set before its end is recorded.
	reason string

	mu         sync.Mutex
	exited     bool
	cancelling bool
	launched   bool
	timedOut   bool
	stopped    chan struct{}
	// started is closed when the status command has been called for the start; nil for a run without one.
	started chan struct{}

	done  chan struct{}
	final Run
	err   error
}

func newID() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// start queues the run and starts argv in dir once the budget has a place for it, at once if it has. The lock
// is held before the row exists, so no other process ever sees the run without its owner. A run that has to wait
// is started by its own goroutine; Start returns at once with the run queued.
func start(ctx context.Context, s *core.Store, r Run, dir string, argv []string) (*Handle, error) {
	return startWith(ctx, s, r, func(*Run) (string, []string, error) { return dir, argv, nil })
}

// startWith is start for a run whose directory and command are only known once it has its ID: prepare gets the
// run, may set its recipe and runner, and returns the directory and the command. It leaves nothing behind when
// it fails.
func startWith(ctx context.Context, s *core.Store, r Run, prepare func(*Run) (string, []string, error)) (*Handle, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	r.ID, r.State, r.Started, r.Args = id, Queued, time.Now().UTC(), knownArgs(r.Args)
	if r.Origin == "" {
		r.Origin = OriginManual
	}
	r.Log = filepath.Join(s.Dir(), "logs", id+".log")
	dir, argv, err := prepare(&r)
	if err != nil {
		return nil, err
	}
	h := &Handle{s: s, run: r, dir: dir, argv: argv, stopped: make(chan struct{}), done: make(chan struct{}),
		abort: make(chan struct{}), begun: make(chan struct{})}
	if err := h.open(); err != nil {
		h.release()
		return nil, err
	}
	err = s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO runs (id, project_id, recipe, runner, started_at, queued_at, state, log_path, commit_id, origin, args)
			VALUES (?, ?, ?, ?, ?, ?, 'queued', ?, ?, ?, ?)`, r.ID, r.ProjectID, r.Recipe, r.Runner, stamp(r.Started), stamp(r.Started), r.Log, r.Commit, r.Origin, encodeArgs(r.Args))
		return err
	})
	if err != nil {
		h.release()
		_ = os.Remove(r.Log)
		return nil, err
	}
	granted, err := h.tryGrant(ctx)
	if err != nil {
		_, rerr := h.record(Failed, nil, nil)
		h.release()
		return nil, errors.Join(err, rerr)
	}
	if granted {
		return h, h.launch(ctx)
	}
	go h.waitForPlace(context.WithoutCancel(ctx))
	return h, nil
}

// tryGrant asks the budget for a place; it keeps the budget and the state of the run, or the place in the queue.
func (h *Handle) tryGrant(ctx context.Context) (bool, error) {
	var b Budget
	var position int
	now := time.Now().UTC()
	err := h.s.Write(ctx, func(tx core.Tx) (err error) {
		if b, position, err = grant(ctx, tx, h.run.ID, now); err == nil && position == 0 {
			h.ports, err = allocatePorts(ctx, tx, h.run.ID)
		}
		return err
	})
	if err != nil {
		return false, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.run.Position = position
	if position > 0 {
		return false, nil
	}
	h.budget, h.run.State, h.run.Started = b, Running, now
	return true, nil
}

// waitForPlace waits in the queue until the run has a place, then starts it. A cancel, also one asked for by
// another process, ends the wait.
func (h *Handle) waitForPlace(ctx context.Context) {
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-h.abort:
			h.finish(Cancelled)
			return
		case <-t.C:
		}
		var asked int
		if err := h.s.SQL().QueryRow(`SELECT cancel_requested FROM runs WHERE id = ?`, h.run.ID).Scan(&asked); err == nil && asked == 1 {
			h.finish(Cancelled)
			return
		}
		granted, err := false, MarkLost(ctx, h.s)
		if err == nil {
			granted, err = h.tryGrant(ctx)
		}
		if err != nil {
			h.err = err
			h.finish(Failed)
			return
		}
		if granted {
			if err := h.launch(ctx); err != nil {
				h.err = err
				close(h.done)
			}
			return
		}
	}
}

// finish records the end of a run that never started its process.
func (h *Handle) finish(state State) {
	r, err := h.record(state, nil, nil)
	h.final, h.err = r, errors.Join(h.err, err)
	h.release()
	close(h.done)
}

// launch starts the process of a run that has its place.
func (h *Handle) launch(ctx context.Context) error {
	h.mu.Lock()
	if h.cancelling {
		h.mu.Unlock()
		h.finish(Cancelled)
		return nil
	}
	h.launched = true
	h.mu.Unlock()
	lim := Limits{CPUPercent: h.budget.CPUPercent, MemoryMB: h.budget.MemoryMB}
	argv, detail := limitArgv(h.argv, lim)
	notice := ""
	if detail != "" {
		notice = NoticeLimitsUnavailable
	}
	h.cmd = exec.Command(argv[0], argv[1:]...)
	h.cmd.Dir, h.cmd.Stdout, h.cmd.Stderr = h.dir, h.log, h.log
	h.cmd.Env = runEnv(h.ports)
	var err error
	if h.tree, err = startTree(h.cmd, lim); err != nil {
		_, _ = fmt.Fprintf(h.log, "qargus: %s could not start: %v\n", strings.Join(argv, " "), err)
		_, rerr := h.record(Failed, nil, nil)
		h.release()
		return errors.Join(err, rerr)
	}
	if detail != "" {
		_, _ = fmt.Fprintf(h.log, "qargus: %s\n", detail)
	}
	h.mu.Lock()
	h.run.PID, h.run.Notice = h.cmd.Process.Pid, notice
	h.mu.Unlock()
	_, _ = h.s.SQL().ExecContext(context.WithoutCancel(ctx), `UPDATE runs SET pid = ?, notice = NULLIF(?, '') WHERE id = ?`,
		h.cmd.Process.Pid, notice, h.run.ID)
	if h.budget.Timeout > 0 {
		h.timer = time.AfterFunc(h.budget.Timeout, h.timeout)
	}
	close(h.begun)
	h.startReport()
	go h.watch()
	go h.pollCancel()
	return nil
}

// timeout ends the process tree of a run that ran longer than the budget allows.
func (h *Handle) timeout() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.exited || h.cancelling {
		return
	}
	h.timedOut, h.cancelling = true, true
	_, _ = fmt.Fprintf(h.log, "qargus: the run is ended: it ran longer than the time limit of %v\n", h.budget.Timeout)
	go h.stop()
}

// open takes the lock of the run and creates its log; both are only for the user.
func (h *Handle) open() error {
	lockFile := lockPath(h.s, h.run.ID)
	for _, d := range []string{filepath.Dir(lockFile), filepath.Dir(h.run.Log)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	var err error
	if h.lock, err = os.OpenFile(lockFile, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600); err != nil {
		return err
	}
	if free, err := tryLock(h.lock); err != nil || !free {
		return errors.Join(errors.New("the lock of the new run is taken"), err)
	}
	// Not O_APPEND: on Windows that opens the file for appending only, and the MSYS shells that just and make
	// start there cannot write to such a handle. Every process of the run shares the one offset anyway.
	h.log, err = os.OpenFile(h.run.Log, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	return err
}

// release closes the log and gives up the lock and removes the checkout of the run; the run is recorded by then.
func (h *Handle) release() {
	if h.run.Commit != "" {
		_ = h.s.RemoveCheckout(context.Background(), h.run.ProjectID, h.dir)
	}
	if h.log != nil {
		_ = h.log.Close()
	}
	if h.lock != nil {
		_ = unlock(h.lock)
		_ = h.lock.Close()
		_ = os.Remove(h.lock.Name())
	}
}

// Run is the run as it is now: queued with its position, or running. Its end is in the run Wait returns.
func (h *Handle) Run() Run {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.run
}

// Begun is closed when the process of the run has started; it stays open for a run that ends in the queue.
func (h *Handle) Begun() <-chan struct{} { return h.begun }

// Done is closed when the run has ended and its result is recorded.
func (h *Handle) Done() <-chan struct{} { return h.done }

// Wait waits for the end of the run and returns it as recorded.
func (h *Handle) Wait() (Run, error) {
	<-h.done
	return h.final, h.err
}

// Cancel ends the process tree of the run: on Linux and macOS SIGTERM to its process group and SIGKILL after the
// grace period, on Windows the end of its job object. It returns at once; Wait reports the end.
func (h *Handle) Cancel() { h.CancelWith("") }

// CancelWith is Cancel that records reason, such as ReasonServiceStopped, with the cancelled run.
func (h *Handle) CancelWith(reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.exited || h.cancelling {
		return
	}
	h.cancelling, h.reason = true, reason
	if !h.launched && h.abort != nil {
		close(h.abort)
		return
	}
	go h.stop()
}

func (h *Handle) stop() {
	defer close(h.stopped)
	_ = h.tree.terminate()
	end := time.Now().Add(grace)
	for h.tree.alive() && time.Now().Before(end) {
		time.Sleep(20 * time.Millisecond)
	}
	if h.tree.alive() {
		_ = h.tree.kill()
	}
}

// watch waits for the runner, and after a cancel for the rest of its tree, then records the result.
func (h *Handle) watch() {
	_ = h.cmd.Wait()
	if h.timer != nil {
		h.timer.Stop()
	}
	if !h.cmd.ProcessState.Success() && inService() {
		h.awaitCancel()
	}
	h.mu.Lock()
	h.exited = true
	cancelled, timedOut := h.cancelling, h.timedOut
	h.mu.Unlock()
	if cancelled {
		<-h.stopped
	}
	h.tree.close()
	state := Passed
	code := h.cmd.ProcessState.ExitCode()
	switch {
	case timedOut:
		state, h.reason = Failed, ReasonTimeout
	case cancelled:
		state = Cancelled
	case code != 0:
		state = Failed
	}
	var exit *int
	if code >= 0 {
		exit = &code
	}
	h.final, h.err = h.record(state, exit, h.collect(h.cmd.Dir))
	h.release()
	close(h.done)
}

// record stores the end of the run. It does not use the context of the caller, which a signal may have ended.
func (h *Handle) record(state State, code *int, res *results.Result) (Run, error) {
	ctx := context.Background()
	h.mu.Lock()
	reason := h.reason
	h.mu.Unlock()
	err := h.s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE runs SET state = ?, ended_at = ?, exit_code = ?, reason = NULLIF(?, '') WHERE id = ?`,
			string(state), stamp(time.Now()), code, reason, h.run.ID)
		if err != nil {
			return err
		}
		return saveResult(ctx, tx, h.run.ID, res)
	})
	if err != nil {
		return h.run, err
	}
	h.reportEnd(state, code)
	return getRun(ctx, h.s.SQL(), h.run.ID)
}

// pollCancel cancels the run once another process asks for it.
func (h *Handle) pollCancel() {
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-h.done:
			return
		case <-t.C:
		}
		var asked int
		err := h.s.SQL().QueryRow(`SELECT cancel_requested FROM runs WHERE id = ?`, h.run.ID).Scan(&asked)
		if err == nil && asked == 1 {
			h.Cancel()
			return
		}
	}
}

// Follow writes the log to w as it grows and returns once the run has ended and the whole log is written.
func (h *Handle) Follow(w io.Writer) error {
	f, err := os.Open(h.run.Log)
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		if _, err := io.Copy(w, f); err != nil {
			return err
		}
		select {
		case <-h.done:
			_, err := io.Copy(w, f)
			return err
		case <-time.After(pollEvery):
		}
	}
}
