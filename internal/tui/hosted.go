package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// The runs this machine started on hosts: their history is filled, cancelled and repeated here.

const (
	// catchUpLimit bounds the fetching of results that are still due from one host.
	catchUpLimit = 2 * time.Minute
	// hostedCancelTimeout bounds a cancel, which also waits for the record of the end.
	hostedCancelTimeout = 30 * time.Second
	// hostCellWidth is the most a list shows of the name of a host.
	hostCellWidth = 16
)

// hostWork are the exchanges with hosts that write to the store. end stops them and waits, so the store closes after.
type hostWork struct {
	ctx  context.Context
	stop context.CancelFunc
	wg   sync.WaitGroup
}

func newHostWork() *hostWork {
	w := &hostWork{}
	w.ctx, w.stop = context.WithCancel(context.Background())
	return w
}

// start runs f at once, not only when the program gets to the command, which it may never do while it ends.
func (w *hostWork) start(f func(context.Context) tea.Msg) tea.Cmd {
	done := make(chan tea.Msg, 1)
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		done <- f(w.ctx)
	}()
	return func() tea.Msg { return <-done }
}

func (w *hostWork) end() {
	w.stop()
	w.wg.Wait()
}

// caughtUpMsg ends the fetching of the results due from the host with the name.
type caughtUpMsg struct{ host string }

// catchUpHost fetches what the host still owes the history of s.
func catchUpHost(ctx context.Context, s *core.Store, h core.Host) error {
	c, err := client.DialAddress(ctx, h.Address)
	if err != nil {
		return err
	}
	defer c.Close()
	return c.CatchUp(ctx, s)
}

// startCatchUp fetches from the host in the background where something is due from it, once at a time for each host.
func (m *model) startCatchUp(h core.Host) tea.Cmd {
	if m.catching[h.Name] {
		return nil
	}
	if owes, err := runs.OwesResult(context.Background(), m.store, h); err != nil || !owes {
		return nil
	}
	m.catching[h.Name] = true
	store := m.store
	return m.work.start(func(ctx context.Context) tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, catchUpLimit)
		defer cancel()
		_ = catchUpHost(ctx, store, h) // what failed stays due
		return caughtUpMsg{h.Name}
	})
}

// caughtUp reads the open page again, as entries may have ended.
func (m *model) caughtUp(msg caughtUpMsg) {
	delete(m.catching, msg.host)
	m.reloadDash()
	switch {
	case m.area == areaTests:
		m.reloadTests()
	case m.projects.open != "":
		m.reloadLast()
	}
}

// cancelOnHost cancels a run on a host in the background: one this machine started there through the client, which
// records the end, any other through the source.
func (m *model) cancelOnHost(id string) tea.Cmd {
	r, err := runs.Get(context.Background(), m.store, id)
	if err != nil || r.Host == "" {
		if h, ok := m.onHost(); ok {
			return h.CancelRun(id)
		}
		return nil
	}
	store := m.store
	return m.work.start(func(ctx context.Context) tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, hostedCancelTimeout)
		defer cancel()
		_, err := client.CancelOnHost(ctx, store, r)
		return hostActionMsg{err: err}
	})
}

// repeatOnHost starts the run again on its host, and nowhere else.
func (m *model) repeatOnHost(r runs.Run) tea.Cmd {
	if m.projects.dialog != nil {
		return nil
	}
	hosts, err := m.store.Hosts(context.Background())
	if err != nil {
		m.fail(err)
		return nil
	}
	i := slices.IndexFunc(hosts, func(h core.Host) bool { return strings.EqualFold(h.Name, r.Host) })
	if i < 0 {
		i = slices.IndexFunc(hosts, func(h core.Host) bool { return h.Address == r.HostAddress })
	}
	if i < 0 {
		m.fail(errors.New(m.text.Lookup(textHostGone, r.Host)))
		return nil
	}
	return m.startOnSource(m.connect(hosts[i]), runs.Request{Project: r.Project, Recipe: r.Recipe, Args: r.Args,
		Commit: r.Commit, TargetBranch: r.TargetBranch})
}

// hostedRepeatable reports whether the marked run of this device's list can be started again on its host.
func (m *model) hostedRepeatable(r runs.Run) bool { return m.host == "" && r.Host != "" }

// cancellable reports whether the run can be cancelled from the list of the area Tests.
func (m *model) cancellable(r runs.Run) bool {
	switch r.State {
	case runs.Running, runs.Queued:
		return m.host != "" || r.Host != ""
	case runs.Pending:
		return r.Host != ""
	}
	return false
}

// onHostText names the host of a run for a list, empty for a run without one.
func (m *model) onHostText(r runs.Run) string {
	if r.Host == "" {
		return ""
	}
	return " (" + m.text.Lookup(textOnHost, ansi.Truncate(kit.Escape(r.Host), hostCellWidth, "…")) + ")"
}

// shownRuns orders the runs for the list: the running ones, the waiting ones and the earlier ones. past holds the
// runs on hosts that run or wait, which active and queue of this device lack.
func shownRuns(active, queue, past []runs.Run) (list []runs.Run, running, waiting int) {
	var queued, earlier []runs.Run
	list = active
	for _, r := range queue {
		if r.State == runs.Queued {
			queued = append(queued, r)
		}
	}
	for _, r := range past {
		switch {
		case r.State == runs.Running && r.Host != "":
			list = append(list, r)
		case r.State == runs.Queued && r.Host != "":
			queued = append(queued, r)
		case r.State != runs.Running && r.State != runs.Queued:
			earlier = append(earlier, r)
		}
	}
	running, waiting = len(list), len(queued)
	return append(append(list, queued...), earlier...), running, waiting
}
