package tui

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// isHostError tells an answer of the service that refuses a request from a connection that failed.
func isHostError(err error) bool {
	var perr *protocol.Error
	return errors.As(err, &perr)
}

// remoteHandle is a run started on a host. The run belongs to the service of the host: the handle only follows
// it over a connection of its own, and Detach, which the interface calls when it ends, closes that connection
// and leaves the run going.
type remoteHandle struct {
	src  *remoteSource
	stop context.CancelFunc
	done chan struct{}

	mu       sync.Mutex
	run      runs.Run
	err      error
	cancelIt bool
	// historyErr is why the run is not, or not completely, in the history of this machine; set before done closes.
	historyErr error
}

func (h *remoteHandle) Run() runs.Run {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.run
}

func (h *remoteHandle) Done() <-chan struct{} { return h.done }

func (h *remoteHandle) Wait() (runs.Run, error) {
	<-h.done
	return h.Run(), h.err
}

// HistoryError is why the history of this machine lacks the run; to be read after Done.
func (h *remoteHandle) HistoryError() error { return h.historyErr }

// Detach ends the connection and leaves the run to the service.
func (h *remoteHandle) Detach() { h.stop() }

// Cancel asks the service to cancel the run as soon as its ID is known.
func (h *remoteHandle) Cancel() {
	h.mu.Lock()
	id := h.run.ID
	h.cancelIt = id == ""
	h.mu.Unlock()
	if id != "" {
		go func() { _ = h.src.cancel(id) }()
	}
}

// take notes a run of a message and sends a cancel that waited for the ID.
func (h *remoteHandle) take(raw json.RawMessage) {
	r, err := client.DecodeRun(raw)
	if err != nil {
		return
	}
	h.mu.Lock()
	h.run = r
	late := h.cancelIt && r.ID != ""
	h.cancelIt = h.cancelIt && !late
	h.mu.Unlock()
	if late {
		go func() { _ = h.src.cancel(r.ID) }()
	}
}

// stream runs the exchange of test.run until the service reports the end of the run. The run is kept in the history
// of this machine; where the interface leaves, its result stays due there.
func (h *remoteHandle) stream(ctx context.Context, req runs.Request) {
	defer close(h.done)
	defer h.stop()
	got, err := client.RunOnHost(ctx, h.src.store, h.src.host, req, func(m protocol.Message, _ runs.Run) {
		if len(m.Run) > 0 {
			h.take(m.Run)
		}
	})
	h.historyErr = got.HistoryErr
	if err != nil {
		if ctx.Err() == nil {
			h.err = err
		}
		return
	}
	h.take(got.Raw)
}
