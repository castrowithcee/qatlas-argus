package cli

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// offloadWatch keeps which host has the request of an offloaded run, for the signal that cancels it.
type offloadWatch struct {
	mu    sync.Mutex
	sig   context.Context
	abort func()
	host  core.Host
	has   bool
}

func (w *offloadWatch) sent() (core.Host, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.host, w.has
}

// trying notes the host that gets the request next; after a signal it gets none.
func (w *offloadWatch) trying(h core.Host) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sig.Err() != nil {
		w.abort()
		return
	}
	w.host, w.has = h, true
}

// refused notes that no host has the request any more, so a signal that came meanwhile ends the whole start.
func (w *offloadWatch) refused() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.has = false
	if w.sig.Err() != nil {
		w.abort()
	}
}

// offloadedRun runs req on the host the offload setting chooses; sig ends with the signal that cancels the run. done
// is false for a run on this machine, which the caller starts with the unchanged request.
func offloadedRun(c *cobra.Command, program *cobracli.Program, exit *int, s *core.Store, sig context.Context, req runs.Request) (done bool, err error) {
	// The signal does not end a request a host has: the cancelled run ends it, with its result.
	ctx, abort := context.WithCancel(c.Context())
	defer abort()
	w := &offloadWatch{sig: sig, abort: abort}
	// A signal before the choice starts ends it at once, without a host.
	if sig.Err() != nil {
		abort()
	}
	id := make(chan string, 1)
	say := func(format string, args ...any) { _, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: "+format+"\n", args...) }
	skipped := false
	finish := cancelOnSignal(ctx, sig, abort, w.sent, id)
	got, ran, err := client.RunOffloaded(ctx, s, req, client.Hooks{
		Skipped: func(sk client.Skip) {
			skipped = true
			w.refused()
			say("host %s left out: %v", sk.Host, sk.Why)
		},
		Trying: func(h core.Host, r runs.Request) {
			say("recipe %q is offloaded, starting it on host %s with commit %.12s", r.Recipe, h.Name, r.Commit)
			w.trying(h)
		},
		Message: announceRemote(c, id),
	})
	cerr := finish()
	switch {
	case cerr == nil && sig.Err() != nil && (err == nil && got.Local || errors.Is(err, context.Canceled)):
		say("cancelled before the run started; nothing ran")
		*exit = exitCancelled
		return true, nil
	case err == nil && got.Local:
		if skipped {
			say("running on this machine, the next in the order")
		}
		return false, nil
	case cerr == nil && err != nil:
		if f := offloadFailure(err); f != nil {
			return true, f
		}
		if got.Host.Name == "" {
			return true, testFailure(err)
		}
	}
	return true, endRemoteRun(c, program, exit, s, got.Host.Name, ran, cerr, err)
}

// offloadFailure gives the errors of the choice of a machine their next step, nil for any other error.
func offloadFailure(err error) error {
	var next string
	switch {
	case errors.Is(err, core.ErrSubdirectory):
		next = "Run it on this machine with --local, or register the root of the repository as the project."
	case errors.Is(err, core.ErrNoPushedCommit):
		next = "Commit and push, then start the test again, or run it on this machine with --local."
	case errors.Is(err, client.ErrNoMachine):
		next = "Check the hosts with `qargus host list` and the order (`qargus help offloading`), or run it on this machine with --local."
	default:
		return nil
	}
	return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), Cause: err, NextStep: next}
}
