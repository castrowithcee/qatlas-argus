package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// The files a run on a host left there: what a run says of them, and the fetch of them, which only the action starts.

// filesFetchedMsg ends the fetch of the files of run.
type filesFetchedMsg struct {
	run runs.Run
	got runs.FilesFetched
	err error
}

// shownRun is the run the area Tests shows: the one of the open log, else the marked one.
func (m *model) shownRun() (runs.Run, bool) {
	if l := m.tests.log; l != nil {
		return l.run, true
	}
	return m.markedRun()
}

// canFetch reports whether the host of r has files this device lacks, and no fetch of them runs.
func (m *model) canFetch(r runs.Run) bool {
	h := r.HostFiles
	return runs.FetchableRun(r) == nil && h.Count > 0 && !h.Gone && (!h.Fetched || h.Omitted > 0) && !m.fetching[r.ID]
}

// fetchRunFiles fetches the files of the shown run in the background; ending the program cancels it.
func (m *model) fetchRunFiles() tea.Cmd {
	r, ok := m.shownRun()
	if !ok || !m.canFetch(r) {
		return nil
	}
	m.fetching[r.ID] = true
	m.say(kit.MessageStatus, m.text.Lookup(textFetchStarted, kit.Escape(r.Host)))
	store := m.store
	return m.work.start(func(ctx context.Context) tea.Msg {
		got, err := client.FetchFiles(ctx, store, r)
		return filesFetchedMsg{r, got, err}
	})
}

// filesFetched reads the run and its folder again and says what came of the fetch.
func (m *model) filesFetched(msg filesFetchedMsg) {
	delete(m.fetching, msg.run.ID)
	if l := m.tests.log; l != nil && l.run.ID == msg.run.ID {
		l.files = runs.FileList{} // the folder was read before the fetch
	}
	if m.area == areaTests {
		m.reloadTests()
	}
	if msg.err != nil {
		m.fail(errors.New(m.fetchFailure(msg.run, msg.err)))
		return
	}
	got := msg.got
	lines := []string{m.text.Lookup(textFetchDone, kit.Escape(msg.run.Recipe), got.Fetched,
		core.FormatBytes(got.FetchedBytes), got.Present)}
	for _, o := range got.Omitted {
		lines = append(lines, m.text.Lookup(textFetchOmitted, o.Count, core.FormatBytes(o.Bytes), m.omissionReason(o, got.Limit)))
	}
	if got.HostRemoved > 0 {
		lines = append(lines, m.text.Lookup(textFetchHostRemoved, got.HostRemoved))
	}
	if got.Gone {
		lines = append(lines, m.text.Lookup(textFetchGone, kit.Escape(msg.run.Host)))
	}
	text := strings.Join(lines, " ")
	if len(got.Omitted) > 0 || got.Gone {
		m.warn(text)
		return
	}
	m.say(kit.MessageResult, text)
}

func (m *model) omissionReason(o runs.Omission, limit int64) string {
	switch o.Reason {
	case runs.OmitTooLarge:
		return m.text.Lookup(textOmitTooLarge, core.FormatBytes(limit))
	case runs.OmitUnsafeName:
		return m.text.Lookup(textOmitUnsafeName)
	case runs.OmitCollision:
		return m.text.Lookup(textOmitCollision)
	case runs.OmitTooMany:
		return m.text.Lookup(textOmitTooMany)
	case runs.OmitUnreadableName:
		return m.text.Lookup(textOmitUnreadable)
	}
	return o.Reason
}

// fetchFailure says in the language of the interface why the files of r did not come.
func (m *model) fetchFailure(r runs.Run, err error) string {
	host := kit.Escape(r.Host)
	switch {
	case errors.Is(err, runs.ErrFilesBusy):
		return m.text.Lookup(textFetchBusy)
	case errors.Is(err, client.ErrOtherHost):
		return m.text.Lookup(textFetchOtherHost, host)
	case errors.Is(err, client.ErrHostTooOld):
		return m.text.Lookup(textFetchOldHost, host)
	case errors.Is(err, client.ErrUnreachable):
		return m.text.Lookup(textFetchUnreachable, host)
	case errors.Is(err, core.ErrNotFound):
		return m.text.Lookup(textFetchNoHost, host)
	case errors.Is(err, core.ErrInvalid) && (r.State == runs.Queued || r.State == runs.Running || r.State == runs.Pending):
		return m.text.Lookup(textFetchOpen)
	}
	return m.text.Lookup(textFetchFailed, kit.Escape(fmt.Sprint(err)))
}

// hostFileLines says what the host of a run keeps of its files; nothing for a run that never had any there.
func (m *model) hostFileLines(r runs.Run) []string {
	h := r.HostFiles
	if r.Host == "" || !h.Known() {
		return nil
	}
	var line string
	switch {
	case m.fetching[r.ID]:
		line = m.text.Lookup(textHostFilesFetching, h.Count, core.FormatBytes(h.Bytes))
	case h.Gone:
		return []string{m.text.Lookup(textHostFilesGone)}
	case h.Count == 0 && h.Removed == 0:
		return nil
	case h.Count == 0:
		return []string{m.text.Lookup(textHostFilesAllRemoved, h.Removed, core.FormatBytes(h.RemovedBytes))}
	case !h.Fetched:
		line = m.text.Lookup(textHostFilesOpen, h.Count, core.FormatBytes(h.Bytes))
	case h.Omitted > 0:
		line = m.text.Lookup(textHostFilesPartly, h.Count, core.FormatBytes(h.Bytes), h.Omitted)
	default:
		line = m.text.Lookup(textHostFilesFetched, h.Count, core.FormatBytes(h.Bytes))
	}
	if h.Removed > 0 {
		return []string{line, m.text.Lookup(textHostFilesRemoved, h.Removed, core.FormatBytes(h.RemovedBytes))}
	}
	return []string{line}
}
