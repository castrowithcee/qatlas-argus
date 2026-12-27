// Package service is the local service of qargus: it listens on a Unix socket that only its own user can open
// and answers the protocol of package protocol by calling the core. It runs only recipes of added projects,
// never code or commands from a request. The runs it starts belong to it and outlive the client that asked.
package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// ErrRunning is returned by Serve while another service of this user runs.
var ErrRunning = errors.New("another qargus service of this user is running")

// ErrUnsupported is returned by Serve on a system the service does not support.
var ErrUnsupported = fmt.Errorf("the qargus service is not supported on this system yet: %w", errors.ErrUnsupported)

// ErrRestart is returned by Serve after a request to restart, once its runs are done. The process has to end with a
// failure: systemd starts the service again only then.
var ErrRestart = errors.New("the service ends to start again with the installed version")

// errRestarting refuses a run that is asked for while the service finishes its runs before a restart.
var errRestarting = errors.New("the service restarts after an update as soon as its tests are done and takes no new ones until then")

// errStopping refuses a run that is asked for while the service stops.
var errStopping = errors.New("the service is stopping")

// writeGrace is how long a client still gets to read what is sent to it once the service stops.
const writeGrace = 5 * time.Second

type server struct {
	store   *core.Store
	version string

	mu       sync.Mutex
	stopping bool
	// draining is set from the request to restart on: the runs go on, new ones are refused.
	draining bool
	runs     map[string]*runs.Handle
	conns    map[net.Conn]struct{}
	owned    sync.WaitGroup
	handlers sync.WaitGroup
	// watching counts the watch loop and its queries; stopWatch ends them.
	watching  sync.WaitGroup
	stopWatch context.CancelFunc
	// drained is closed with draining set; it ends the watch loop but not the queries under way.
	drained chan struct{}
}

func newServer(s *core.Store, version string) *server {
	return &server{store: s, version: version, runs: map[string]*runs.Handle{}, conns: map[net.Conn]struct{}{},
		drained: make(chan struct{})}
}

// serve accepts connections until ctx ends, then stops: it takes no new connection, cancels its runs with the
// reason service-stopped, waits for them to end and lets the open connections finish what they send. A value of
// restart makes it finish its runs first and return ErrRestart.
func (sv *server) serve(ctx context.Context, l net.Listener, restart <-chan os.Signal) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	accepting, done := context.WithCancel(ctx)
	defer done()
	stop := context.AfterFunc(accepting, func() { _ = l.Close() })
	defer stop()
	var wctx context.Context
	wctx, sv.stopWatch = context.WithCancel(ctx)
	sv.watching.Add(1)
	go sv.watchLoop(wctx)
	go func() {
		select {
		case <-restart:
			sv.drain()
			done()
		case <-accepting.Done():
		}
	}()
	var err error
	for {
		c, aerr := l.Accept()
		if aerr != nil {
			switch {
			case accepting.Err() == nil:
				err = aerr
			case ctx.Err() == nil:
				err = ErrRestart
			}
			break
		}
		if sv.track(c) {
			go sv.handle(ctx, c)
		}
	}
	_ = l.Close()
	sv.shutdown(cancel)
	return err
}

// drain refuses new runs, ends the watch loop and returns once every run has ended, also those that a query under
// way still starts. A run that waits for the vault could hold that up for good, so it is cancelled. The next service
// finds its commit again, and the commits that come meanwhile.
func (sv *server) drain() {
	sv.mu.Lock()
	sv.draining = true
	close(sv.drained)
	sv.mu.Unlock()
	sv.watching.Wait()
	sv.mu.Lock()
	for _, h := range sv.runs {
		h.CancelVaultWait(runs.ReasonServiceStopped)
	}
	sv.mu.Unlock()
	sv.owned.Wait()
}

func (sv *server) isDraining() bool {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	return sv.draining
}

func (sv *server) track(c net.Conn) bool {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	if sv.stopping {
		_ = c.Close()
		return false
	}
	sv.conns[c] = struct{}{}
	sv.handlers.Add(1)
	return true
}

func (sv *server) untrack(c net.Conn) {
	_ = c.Close()
	sv.mu.Lock()
	delete(sv.conns, c)
	sv.mu.Unlock()
	sv.handlers.Done()
}

// shutdown ends the runs of the service before the connections, so a client that follows a run still gets its
// end. Reading stops then, so each connection ends after its current request.
func (sv *server) shutdown(cancel context.CancelFunc) {
	sv.mu.Lock()
	sv.stopping = true
	sv.mu.Unlock()
	// The queries end first, so that no run they start escapes the cancel below.
	sv.stopWatch()
	sv.watching.Wait()
	sv.mu.Lock()
	for _, h := range sv.runs {
		h.CancelWith(runs.ReasonServiceStopped)
	}
	sv.mu.Unlock()
	sv.owned.Wait()
	cancel()
	sv.mu.Lock()
	for c := range sv.conns {
		_ = c.SetWriteDeadline(time.Now().Add(writeGrace))
		if r, ok := c.(interface{ CloseRead() error }); ok {
			_ = r.CloseRead()
		} else {
			_ = c.Close()
		}
	}
	sv.mu.Unlock()
	sv.handlers.Wait()
}

// start starts a run that belongs to the service until it has ended.
func (sv *server) start(ctx context.Context, req runs.Request) (*runs.Handle, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	if sv.stopping {
		return nil, errStopping
	}
	if sv.draining {
		return nil, errRestarting
	}
	h, err := runs.Start(ctx, sv.store, req)
	if err != nil {
		return nil, err
	}
	sv.adoptLocked(h)
	return h, nil
}

// adopt makes a run that a query of the watch started belong to the service, as start does.
func (sv *server) adopt(h *runs.Handle) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	sv.adoptLocked(h)
}

func (sv *server) adoptLocked(h *runs.Handle) {
	id := h.Run().ID
	sv.runs[id] = h
	sv.owned.Add(1)
	go func() {
		<-h.Done()
		sv.mu.Lock()
		delete(sv.runs, id)
		sv.mu.Unlock()
		sv.owned.Done()
	}()
}
