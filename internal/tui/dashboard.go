package tui

import (
	"context"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/overview"
)

// The area Overview is the first page: what runs, what failed last, the code over its limits and the hosts, over
// all projects. Its rows are in dashboard_rows.go and its drawing and keys in dashboard_view.go.
const (
	areaOverview kit.AreaID = "overview"
	// codeInterval is the pause between two checks of the code of all projects, as one reads every file.
	codeInterval = time.Minute
)

// codeCheckedMsg ends the code check of one project.
type codeCheckedMsg struct{ status overview.CodeStatus }

// dashView is the state of the area Overview. The hosts and the service come from the area Hosts.
type dashView struct {
	overview.Quick
	// pressed is the row the left button went down on, until its release.
	pressed string
	// now is the time of the last read and err why it failed; the rows of the last good read stay.
	now time.Time
	err string

	// check measures one project; tests replace it.
	check func(context.Context, core.Project) overview.CodeStatus
	// code is the last outcome per project ID, and round names the projects this round has checked.
	code  map[string]overview.CodeStatus
	round map[string]bool
	// checking is set while a check is under way, as only one runs at a time; checked is when the last one ended.
	checking bool
	checked  time.Time
	// ctx ends with the interface. A check holds busy, so stop can wait for it before the store closes.
	ctx    context.Context
	cancel context.CancelFunc
	busy   sync.Mutex

	// key and idx name the marked row, offset is the first drawn line and page how many rows a page key moves.
	key               string
	idx, offset, page int
}

func newDashView(s *core.Store) *dashView {
	ctx, cancel := context.WithCancel(context.Background())
	return &dashView{ctx: ctx, cancel: cancel, code: map[string]overview.CodeStatus{}, round: map[string]bool{}, page: 1,
		check: func(ctx context.Context, p core.Project) overview.CodeStatus { return overview.Check(ctx, s, p) }}
}

// stop cancels a check under way and waits for its end; none starts after it.
func (v *dashView) stop() {
	v.cancel()
	v.busy.Lock()
	defer v.busy.Unlock()
}

// reloadDash reads what the database answers at once, on every page, as the header counts the failures. shortcut: the read blocks the interface as the one of the
// area Tests does; move both into a command when it hurts.
func (m *model) reloadDash() {
	v := m.dash
	q, err := overview.Read(context.Background(), m.store)
	v.now, v.err = time.Now(), ""
	if err != nil {
		v.err = err.Error()
		return
	}
	v.Quick = q
}

// openDash reads the overview as its page opens and lets a new round of code checks start.
func (m *model) openDash() {
	m.reloadDash()
	clear(m.dash.round)
}

// nextCheck checks the code of the next project in the background, the ones never read first. After the last one
// it returns nil until codeInterval has passed. It is asked only while the overview is open.
func (m *model) nextCheck() tea.Cmd {
	v := m.dash
	if v.checking || v.ctx.Err() != nil {
		return nil
	}
	todo := slices.DeleteFunc(slices.Clone(v.Projects), func(p core.Project) bool { return v.round[p.ID] })
	if len(todo) == 0 {
		if time.Since(v.checked) < codeInterval {
			return nil
		}
		clear(v.round)
		todo = v.Projects
	}
	if len(todo) == 0 {
		return nil
	}
	p := todo[max(slices.IndexFunc(todo, func(p core.Project) bool { return v.code[p.ID].State == "" }), 0)]
	v.checking = true
	ctx, check := v.ctx, v.check
	return func() tea.Msg {
		v.busy.Lock()
		defer v.busy.Unlock()
		if ctx.Err() != nil {
			return nil
		}
		return codeCheckedMsg{check(ctx, p)}
	}
}

// codeChecked keeps the outcome of a check.
func (m *model) codeChecked(st overview.CodeStatus) {
	v := m.dash
	v.checking, v.checked = false, time.Now()
	v.code[st.Project.ID], v.round[st.Project.ID] = st, true
}

// showsService reports whether the open page shows the state of the service of this device.
func (m *model) showsService() bool { return m.area == areaHosts || m.area == areaOverview }

// openRun shows the run of this device in the area Tests and marks it there, also one older than the runs the
// list holds. A host in use gives way to this device, as the run is not on it.
func (m *model) openRun(id string) {
	if m.host != "" {
		m.useSource("", m.local)
		m.fillHosts()
	}
	m.tests.log, m.tests.pinned = nil, id
	m.setArea(areaTests)
	m.zone = kit.ZoneRows
	m.tests.list.Select(kit.ItemID(id))
}

// openCheck shows the check of the project in the area Code, which follows the project marked in Projects.
func (m *model) openCheck(project string) {
	id := kit.ItemID(project)
	if !m.projects.list.Select(id) {
		// The project came from the command line after the area Projects was read.
		m.reloadProjects()
		if !m.projects.list.Select(id) {
			return
		}
	}
	m.setPage(areaCode, tabCheck)
	m.zone = kit.ZoneRows
}

// openProjectRow shows the page of the project in the area Projects, or the list when it was removed since.
func (m *model) openProjectRow(id string) {
	m.setArea(areaProjects)
	if m.projects.list.Select(kit.ItemID(id)) {
		m.openProject(id)
	}
}

// openAccessRow shows the Git access in the Settings and marks it there.
func (m *model) openAccessRow(id string) {
	m.setArea(areaSettings)
	m.setPage(areaSettings, tabAccess)
	m.access.list.Select(kit.ItemID(id))
	m.zone = kit.ZoneRows
}

// openHostRow shows the row of the area Hosts and marks it there.
func (m *model) openHostRow(id string) {
	m.setArea(areaHosts)
	m.hosts.list.Select(kit.ItemID(id))
}
