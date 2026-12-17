package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// testSource is where the area Tests reads its runs from and where it starts and stops them. The local source
// goes through the core; another source may lack what its protocol does not carry, which Caps names.
type testSource interface {
	// Caps names what the source can show; the area does not offer the rest.
	Caps() sourceCaps
	Budget(ctx context.Context) (runs.BudgetInfo, error)
	SetBudget(ctx context.Context, changes map[string]string) (runs.BudgetInfo, error)
	Active(ctx context.Context) ([]runs.Run, error)
	Queue(ctx context.Context) ([]runs.Run, error)
	// History is the newest earlier runs, at most limit.
	History(ctx context.Context, limit int) ([]runs.Run, error)
	Get(ctx context.Context, id string) (runs.Run, error)
	Position(ctx context.Context, id string) (int, error)
	// Tail is the last n lines of the log of r.
	Tail(ctx context.Context, r runs.Run, n int) ([]string, error)
	// Result is the result read for an ended run, nil when it has none.
	Result(ctx context.Context, id string) (*results.Result, error)
	Start(ctx context.Context, req runs.Request) (runHandle, error)
}

// sourceCaps lists what a source can show beyond the running and waiting runs and their logs.
type sourceCaps struct {
	History, Results, Budget bool
}

// runHandle is a run the interface started; it belongs to the source that started it.
type runHandle interface {
	Run() runs.Run
	Cancel()
	Done() <-chan struct{}
	Wait() (runs.Run, error)
}

// localSource is the testSource over the store of this device.
type localSource struct{ store *core.Store }

func (localSource) Caps() sourceCaps { return sourceCaps{History: true, Results: true, Budget: true} }

func (s localSource) Budget(ctx context.Context) (runs.BudgetInfo, error) {
	return runs.ReadBudget(ctx, s.store)
}

func (s localSource) SetBudget(ctx context.Context, changes map[string]string) (runs.BudgetInfo, error) {
	return runs.SetBudget(ctx, s.store, changes)
}

func (s localSource) Active(ctx context.Context) ([]runs.Run, error) {
	return runs.Active(ctx, s.store)
}

func (s localSource) Queue(ctx context.Context) ([]runs.Run, error) { return runs.Queue(ctx, s.store) }

func (s localSource) History(ctx context.Context, limit int) ([]runs.Run, error) {
	return runs.History(ctx, s.store, runs.Filter{Limit: limit})
}

func (s localSource) Get(ctx context.Context, id string) (runs.Run, error) {
	return runs.Get(ctx, s.store, id)
}

func (s localSource) Position(ctx context.Context, id string) (int, error) {
	return runs.Position(ctx, s.store, id)
}

func (localSource) Tail(_ context.Context, r runs.Run, n int) ([]string, error) {
	lines, err := runs.Tail(r.Log, n)
	return lines, runs.LogError(r, err)
}

func (s localSource) Result(ctx context.Context, id string) (*results.Result, error) {
	return runs.Result(ctx, s.store, id)
}

func (s localSource) Start(ctx context.Context, req runs.Request) (runHandle, error) {
	h, err := runs.Start(ctx, s.store, req)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// hostSource is a source on another machine. It reads in the background, so a host that hangs never stops the
// interface: the methods of testSource answer from what the last read found.
type hostSource interface {
	testSource
	// Refresh reads the host again; the command ends with a sourceReadMsg.
	Refresh() tea.Cmd
	// CancelRun cancels the run with the ID, also one the interface did not start; the command ends with a
	// hostActionMsg.
	CancelRun(id string) tea.Cmd
}

// sourceReadMsg ends the read of a host.
type sourceReadMsg struct{}

// hostActionMsg ends an action on a host; err is its failure.
type hostActionMsg struct{ err error }

// detacher is a handle that leaves its run to the service when the interface ends.
type detacher interface{ Detach() }
