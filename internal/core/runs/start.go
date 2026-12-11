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
}

// Start runs the recipe through its task runner in the project directory. The runner gets the recipe and the
// arguments as a list, so no shell of qargus interprets them; stdout and stderr of the recipe go to the log.
func Start(ctx context.Context, s *core.Store, req Request) (*Handle, error) {
	p, err := s.FindProject(ctx, req.Project)
	if err != nil {
		return nil, err
	}
	if !p.Overview().Exists {
		return nil, fmt.Errorf("%w: the directory %q of the project is missing", core.ErrInvalid, p.Path)
	}
	rec, err := findRecipe(ctx, p, req.Recipe)
	if err != nil {
		return nil, err
	}
	argv := []string{"just", rec.Name}
	if rec.Source == "make" {
		// "--" keeps an argument that starts with "-" from being read as an option of make.
		argv = []string{"make", "--", rec.Name}
	}
	if _, err := exec.LookPath(argv[0]); err != nil {
		return nil, fmt.Errorf("%w: %s is not installed or not on the search path", core.ErrInvalid, argv[0])
	}
	return start(ctx, s, Run{ProjectID: p.ID, Project: p.Name, Recipe: rec.Name, Runner: rec.Source}, p.Path,
		append(argv, req.Args...))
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

	mu         sync.Mutex
	exited     bool
	cancelling bool
	stopped    chan struct{}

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

// start records the run and starts argv in dir. The lock is held before the row exists, so no other process
// ever sees the run without its owner.
func start(ctx context.Context, s *core.Store, r Run, dir string, argv []string) (*Handle, error) {
	if err := MarkLost(ctx, s); err != nil {
		return nil, err
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	r.ID, r.State, r.Started = id, Running, time.Now().UTC()
	r.Log = filepath.Join(s.Dir(), "logs", id+".log")
	h := &Handle{s: s, run: r, stopped: make(chan struct{}), done: make(chan struct{})}
	if err := h.open(); err != nil {
		h.release()
		return nil, err
	}
	err = s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
			VALUES (?, ?, ?, ?, ?, 'running', ?)`, r.ID, r.ProjectID, r.Recipe, r.Runner, stamp(r.Started), r.Log)
		return err
	})
	if err != nil {
		h.release()
		_ = os.Remove(r.Log)
		return nil, err
	}
	h.cmd = exec.Command(argv[0], argv[1:]...)
	h.cmd.Dir, h.cmd.Stdout, h.cmd.Stderr = dir, h.log, h.log
	if h.tree, err = startTree(h.cmd); err != nil {
		_, _ = fmt.Fprintf(h.log, "qargus: %s could not start: %v\n", strings.Join(argv, " "), err)
		_, rerr := h.record(Failed, nil, nil)
		h.release()
		return nil, errors.Join(err, rerr)
	}
	h.run.PID = h.cmd.Process.Pid
	_, _ = s.SQL().ExecContext(context.WithoutCancel(ctx), `UPDATE runs SET pid = ? WHERE id = ?`, h.run.PID, id)
	go h.watch()
	go h.pollCancel()
	return h, nil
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

// release closes the log and gives up the lock; the run is recorded by then.
func (h *Handle) release() {
	if h.log != nil {
		_ = h.log.Close()
	}
	if h.lock != nil {
		_ = unlock(h.lock)
		_ = h.lock.Close()
		_ = os.Remove(h.lock.Name())
	}
}

// Run is the run as it was started.
func (h *Handle) Run() Run { return h.run }

// Done is closed when the run has ended and its result is recorded.
func (h *Handle) Done() <-chan struct{} { return h.done }

// Wait waits for the end of the run and returns it as recorded.
func (h *Handle) Wait() (Run, error) {
	<-h.done
	return h.final, h.err
}

// Cancel ends the process tree of the run: on Linux and macOS SIGTERM to its process group and SIGKILL after the
// grace period, on Windows the end of its job object. It returns at once; Wait reports the end.
func (h *Handle) Cancel() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.exited || h.cancelling {
		return
	}
	h.cancelling = true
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
	h.mu.Lock()
	h.exited = true
	cancelled := h.cancelling
	h.mu.Unlock()
	if cancelled {
		<-h.stopped
	}
	h.tree.close()
	state := Passed
	code := h.cmd.ProcessState.ExitCode()
	switch {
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
	err := h.s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE runs SET state = ?, ended_at = ?, exit_code = ? WHERE id = ?`,
			string(state), stamp(time.Now()), code, h.run.ID)
		if err != nil {
			return err
		}
		return saveResult(ctx, tx, h.run.ID, res)
	})
	if err != nil {
		return h.run, err
	}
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
