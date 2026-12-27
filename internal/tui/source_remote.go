package tui

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// remoteTimeout bounds one exchange with a host: a read, a probe or a cancel.
const remoteTimeout = 15 * time.Second

var (
	errNotOnHost  = errors.New("the host does not carry this")
	errRunUnknown = errors.New("the host does not list this run")
)

// remoteSource is the testSource over the protocol of the service of a host. The protocol carries the running and
// waiting runs, their logs, start and cancel; the earlier runs and their results are those the history of this
// machine holds of the host. Each exchange opens a connection of its own and closes it, so nothing stays open that
// a hanging host could hold.
type remoteSource struct {
	host  core.Host
	store *core.Store
	work  *hostWork

	mu     sync.Mutex
	busy   bool
	err    error
	active []runs.Run
	queue  []runs.Run
	logs   map[string][]string
	// wanted are the runs whose log the screen asked for since the last read; the next read fetches them.
	wanted map[string]bool
}

func newRemoteSource(h core.Host, store *core.Store, work *hostWork) testSource {
	return &remoteSource{host: h, store: store, work: work, logs: map[string][]string{}, wanted: map[string]bool{}}
}

func (*remoteSource) Caps() sourceCaps { return sourceCaps{History: true, Results: true} }

func (*remoteSource) Budget(context.Context) (runs.BudgetInfo, error) {
	return runs.BudgetInfo{}, errNotOnHost
}

func (*remoteSource) SetBudget(context.Context, map[string]string) (runs.BudgetInfo, error) {
	return runs.BudgetInfo{}, errNotOnHost
}

// History is what this machine keeps of its runs on the host; the running and waiting ones come from the host.
func (s *remoteSource) History(ctx context.Context, limit int) ([]runs.Run, error) {
	list, err := runs.HistoryOnHost(ctx, s.store, s.host, limit)
	return slices.DeleteFunc(list, func(r runs.Run) bool { return r.State == runs.Running || r.State == runs.Queued }), err
}

func (s *remoteSource) Result(ctx context.Context, id string) (*results.Result, error) {
	if _, err := s.kept(ctx, id); err != nil {
		return nil, nil // a run the host names has no result here
	}
	return runs.Result(ctx, s.store, id)
}

// kept is the run with the ID in the history of this machine, if it was started on a host.
func (s *remoteSource) kept(ctx context.Context, id string) (runs.Run, error) {
	r, err := runs.Get(ctx, s.store, id)
	if err != nil || r.Host == "" {
		return runs.Run{}, errRunUnknown
	}
	return r, nil
}

// list is a copy of one list of the last read, or its error.
func (s *remoteSource) list(pick func() []runs.Run) ([]runs.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return nil, s.err
	}
	return slices.Clone(pick()), nil
}

func (s *remoteSource) Active(context.Context) ([]runs.Run, error) {
	return s.list(func() []runs.Run { return s.active })
}

func (s *remoteSource) Queue(context.Context) ([]runs.Run, error) {
	return s.list(func() []runs.Run { return s.queue })
}

func (s *remoteSource) Get(ctx context.Context, id string) (runs.Run, error) {
	s.mu.Lock()
	listed := slices.Concat(s.active, s.queue)
	s.mu.Unlock()
	for _, r := range listed {
		if r.ID == id {
			return r, nil
		}
	}
	return s.kept(ctx, id)
}

func (s *remoteSource) Position(ctx context.Context, id string) (int, error) {
	r, err := s.Get(ctx, id)
	return r.Position, err
}

// Tail gives the end of the log as the last read found it and asks the next read for it.
func (s *remoteSource) Tail(_ context.Context, r runs.Run, n int) ([]string, error) {
	if r.Host != "" {
		lines, err := runs.Tail(r.Log, n)
		return lines, runs.LogError(r, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wanted[r.ID] = true
	lines := s.logs[r.ID]
	return lines[max(len(lines)-n, 0):], nil
}

// Refresh reads the runs and the wanted logs in the background; it does nothing while a read is under way.
func (s *remoteSource) Refresh() tea.Cmd {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy {
		return nil
	}
	s.busy = true
	wanted := make([]string, 0, len(s.wanted))
	for id := range s.wanted {
		wanted = append(wanted, id)
	}
	clear(s.wanted)
	return func() tea.Msg {
		active, queue, logs, err := s.read(wanted)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.busy, s.err = false, err
		if err == nil {
			s.active, s.queue = active, queue
			for id, lines := range logs {
				s.logs[id] = lines
			}
		}
		return sourceReadMsg{}
	}
}

func (s *remoteSource) read(wanted []string) (active, queue []runs.Run, logs map[string][]string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), remoteTimeout)
	defer cancel()
	c, err := client.DialAddress(ctx, s.host.Address)
	if err != nil {
		return nil, nil, nil, err
	}
	defer c.Close()
	raw, err := c.Status(ctx)
	if err == nil {
		active, err = client.DecodeRuns(raw)
	}
	if err == nil {
		if raw, err = c.Queue(ctx); err == nil {
			queue, err = client.DecodeRuns(raw)
		}
	}
	logs = map[string][]string{}
	for _, id := range wanted {
		if err != nil {
			break
		}
		var b bytes.Buffer
		// A log that is gone, such as one of a run that ended and was cleaned, leaves the old lines on the screen.
		if lerr := c.Log(ctx, id, logLines, false, &b); lerr == nil {
			logs[id] = strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
		} else if !isHostError(lerr) {
			err = lerr
		}
	}
	return active, queue, logs, err
}

func (s *remoteSource) CancelRun(id string) tea.Cmd {
	return func() tea.Msg { return hostActionMsg{err: s.cancel(id)} }
}

// cancel asks the service to cancel the run and waits until it has ended.
func (s *remoteSource) cancel(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), remoteTimeout)
	defer cancel()
	c, err := client.DialAddress(ctx, s.host.Address)
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Cancel(ctx, id)
	return err
}

// Start returns at once with the run as queued; the exchange goes on in the background and the handle follows it.
func (s *remoteSource) Start(_ context.Context, req runs.Request) (runHandle, error) {
	ctx, stop := context.WithCancel(s.work.ctx)
	h := &remoteHandle{src: s, stop: stop, done: make(chan struct{}),
		run: runs.Run{Project: req.Project, Recipe: req.Recipe, Args: append([]string{}, req.Args...), State: runs.Queued, Started: time.Now()}}
	s.work.wg.Add(1)
	go func() {
		defer s.work.wg.Done()
		h.stream(ctx, req)
	}()
	return h, nil
}
