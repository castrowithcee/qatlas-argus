package tui

import (
	"context"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// minWidth and minHeight are the smallest terminal the frame is drawn in.
const (
	minWidth  = 40
	minHeight = 12
)

// model is the state of the interface. Every change of state ends in refresh, which draws the frame once and
// keeps its click targets, so a click always meets the screen the person sees.
type model struct {
	dir   string
	store *core.Store
	// source is where the area Tests reads and starts runs; the other areas use the store. local is the source of
	// this device and host the name of the host that source is on, empty for this device.
	source, local testSource
	host          string
	hosts         *hostsView
	// probe reads one host for the overview and connect makes the source on a host; tests replace them.
	probe   func(context.Context, core.Host) hostStatus
	connect func(core.Host) testSource
	// catching are the hosts whose due results are being fetched, and work are the exchanges with hosts that write to
	// the store.
	catching map[string]bool
	// fetching are the runs whose files are being fetched from their host.
	fetching map[string]bool
	work     *hostWork
	projects *projectsView
	test     *testView
	tests    *testsView
	code     *codeView
	access   *accessView
	dash     *dashView
	vault    *vaultView
	prefs    uiprefs.Prefs
	upd      updateView
	schema   uiprefs.Schema
	// applied is the command a change of the settings asks for.
	applied tea.Cmd
	// form is the open form of a settings page; leaving is what waits for the answer to the question about its
	// unsaved changes; workTargets are the click targets of the work area.
	form    *pageForm
	leaving func() tea.Cmd
	// cleaning is set while a clean-up of the data runs in the background.
	cleaning bool
	// offload is the open start dialog of an offloaded recipe, and offloadSeq the number of the last one.
	offload     *offloadStart
	offloadSeq  int
	workTargets []kit.Target
	// usage is the space the data takes, nil until measured; measuring while a measurement runs, usageWanted
	// while another one is due, and onUsage while the page that shows it is open.
	usage                           *core.Usage
	measuring, usageWanted, onUsage bool
	// standard is the budget while nothing is set; tests replace it, as it depends on the machine.
	standard func() runs.Budget
	// doctorHost is what the checks take from the machine; tests replace it.
	doctorHost doctor.Host
	self       *selfCheck
	// terminal runs a step with the terminal handed over, see handOver; nil where there is none to hand over.
	terminal func(func() error) error
	// changing is held while this machine is changed.
	changing sync.Mutex

	areas   []area
	themes  *kit.ThemeSet
	keys    *kit.Keymap
	text    kit.Translator
	frame   *kit.Frame
	styles  kit.Styles
	profile kit.ColorProfile
	charset kit.CharsetMode
	// fg and bg are what the terminal reported; both are needed for the terminal theme.
	fg, bg kit.Color
	term   *kit.TerminalColors

	width, height int
	area          kit.AreaID
	// tab is the open tab of an area with tabs, else empty; zone is the line that has the focus.
	tab  kit.TabID
	zone kit.FocusZone
	// windows holds what lies over the page: a dialog, the command line, the menu, the help or the action overview.
	windows *kit.WindowStack
	// inbox keeps the warnings and failures that belong to no page, after their toast is gone.
	inbox kit.Inbox
	// toast is what just happened, and toasting says that a tick for it is on its way.
	toast    kit.Toast
	toasting bool
	// now is the clock of every time a page shows, of the toast and of the double click; tests replace it.
	now     func() time.Time
	mouse   *kit.MouseMap
	clicks  kit.Clicks
	hover   kit.Hover
	tooltip kit.Tooltip
	// drawn is the screen without what lies under the pointer, view the one shown.
	drawn, view string
}

// newModel loads the settings of the device from dir and builds the interface.
func newModel(dir string, profile kit.ColorProfile, charset kit.CharsetMode) (*model, error) {
	as := areas()
	ids := make([]string, len(as))
	for i, a := range as {
		ids[i] = string(a.ID)
	}
	if err := kit.CheckAreas(kitAreas(as)); err != nil {
		return nil, err
	}
	themes, err := kit.NewThemeSet(nil)
	if err != nil {
		return nil, err
	}
	var tooltips bool
	schema := prefsSchema(themes.Names(), ids, &tooltips)
	prefs, warnings := uiprefs.LoadWarnings(uiprefs.Path(dir), schema)
	schema.WriteKeys[tooltipsKey] = tooltips
	keys, err := kit.NewKeymap(keyTable(), charset)
	if err != nil {
		return nil, err
	}
	store, err := core.OpenStoreAt(dir)
	if err != nil {
		return nil, err
	}
	store.UseGitTokens(vault.New(dir))
	m := &model{dir: dir, store: store, source: localSource{store}, local: localSource{store}, probe: probeHost, catching: map[string]bool{}, fetching: map[string]bool{}, work: newHostWork(), standard: runs.DefaultBudget,
		hosts: &hostsView{status: map[string]hostStatus{}}, access: newAccessView(), projects: &projectsView{recipes: map[string]core.Recipes{}}, code: &codeView{sortBy: 1, hist: &historyView{}, check: &checkView{}}, tests: &testsView{}, dash: newDashView(store), vault: newVaultView(dir, store), prefs: prefs, upd: newUpdateView(), self: newSelfCheck(), schema: schema, areas: as, themes: themes, keys: keys, profile: profile,
		charset: charset, area: kit.AreaID(prefs.Start), zone: kit.ZoneTabs, now: time.Now}
	m.connect = func(h core.Host) testSource { return newRemoteSource(h, store, m.work) }
	m.clicks.Now = func() time.Time { return m.now() }
	m.clicks.NoRightClick, m.tooltip.Off = !prefs.RightClick, !tooltips
	m.tab = m.current().firstTab()
	if err := m.rebuildText(); err != nil {
		_ = store.Close()
		return nil, err
	}
	if len(warnings) > 0 {
		m.warn(warnings[0].Format(m.text))
	}
	m.restyle()
	m.reloadHosts()
	m.reloadDash()
	switch m.area {
	case areaCode:
		m.reloadCode()
	case areaTests:
		m.reloadTests()
	}
	return m, nil
}

// rebuildText builds the translator and the frame again for the language in force.
func (m *model) rebuildText() error {
	text, err := kit.NewTranslator(uiprefs.Language(m.prefs.Language), catalog(), m.keys)
	if err != nil {
		return err
	}
	m.text, m.frame, m.form = text, kit.NewFrame(m.keys, text), nil
	if m.windows, err = newWindows(m); err != nil {
		return err
	}
	list, err := newProjectList(m)
	if err != nil {
		return err
	}
	m.projects.list = list
	if m.projects.recipeList, err = newRecipeList(m); err != nil {
		return err
	}
	if m.code.list, err = newCodeList(m); err != nil {
		return err
	}
	if m.code.hist.list, err = newHistoryList(m); err != nil {
		return err
	}
	if m.code.check.list, err = newCheckList(m); err != nil {
		return err
	}
	if m.tests.list, err = newTestsList(m); err != nil {
		return err
	}
	if m.tests.flakyList, err = newFlakyList(m); err != nil {
		return err
	}
	if m.hosts.list, err = newHostsList(m); err != nil {
		return err
	}
	if m.vault.list, err = newVaultList(m); err != nil {
		return err
	}
	if m.access.list, err = newAccessList(m); err != nil {
		return err
	}
	m.reloadProjects()
	m.fillCode()
	m.fillCheck()
	m.fillTests()
	m.fillFlaky()
	m.reloadHistory()
	m.fillHosts()
	m.fillVault()
	m.reloadAccesses()
	return nil
}

// close waits for an installation, also one of a repair, ends a running test and a code check and releases the database.
func (m *model) close() error {
	m.self.cancel()
	m.closeUpdate()
	m.changing.Lock()
	defer m.changing.Unlock()
	m.closeVault()
	m.dash.stop()
	m.stopTest()
	m.leaveHostRuns()
	m.work.end()
	return m.store.Close()
}

// restyle resolves the theme in force; a theme the set does not know falls back to the terminal theme.
func (m *model) restyle() {
	var known bool
	m.styles, known = m.themes.Resolve(m.prefs.Theme, m.profile, m.charset, m.term)
	if !known {
		m.prefs.Theme = kit.ThemeTerminal
		m.styles, _ = m.themes.Resolve(m.prefs.Theme, m.profile, m.charset, m.term)
	}
}

func (m *model) Init() tea.Cmd {
	cmds := []tea.Cmd{testsTick(), hostsTick(), m.probeHosts(), m.updateStart(), vaultTick(), m.readVault(), m.runSelfCheck()}
	if m.showsService() {
		cmds = append(cmds, m.readService())
	}
	if cmd := m.toastCmd(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if m.themes.AsksTerminalColors(m.prefs.Theme, m.profile) {
		cmds = append(cmds, tea.RequestForegroundColor, tea.RequestBackgroundColor)
	}
	return tea.Batch(cmds...)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if step, ok := msg.(terminalMsg); ok {
		return m, step.exec()
	}
	tip, tipChanged := m.tooltip.Update(m.mouse, msg)
	if only, hoverChanged := m.pointerMoved(msg); only {
		if tipChanged || hoverChanged {
			m.paint()
		}
		return m, tip
	}
	cmd := tea.Batch(tip, m.update(msg))
	cmd = tea.Batch(cmd, m.measureUsage())
	// What a text field copied or cut goes to the clipboard of the terminal too.
	if text, ok := m.keys.TakeCopy(); ok {
		cmd = tea.Batch(cmd, tea.SetClipboard(text))
	}
	if tick := m.toastCmd(); tick != nil {
		cmd = tea.Batch(cmd, tick)
	}
	m.refresh()
	return m, cmd
}

// update changes the state without drawing it.
func (m *model) update(msg tea.Msg) tea.Cmd {
	before, page := m.area, m.page()
	cmd := tea.Batch(m.handle(msg), m.applied)
	m.applied = nil
	if m.page() == onVault && page != onVault {
		cmd = tea.Batch(cmd, m.readVault())
	}
	if m.showsService() && m.area != before {
		cmd = tea.Batch(cmd, m.readService())
	}
	if m.area == areaOverview {
		cmd = tea.Batch(cmd, m.nextCheck())
	}
	return cmd
}

// handle gives input to the open window, where there is one, and everything else to handlePage. A click on the toast
// reaches neither.
func (m *model) handle(msg tea.Msg) tea.Cmd {
	if _, press := msg.(tea.MouseClickMsg); press {
		m.dash.pressed = "" // only the release of this press may open a row
	}
	if bareMotion(msg) || m.closesToast(msg) {
		return nil
	}
	if cmd, handled := m.windows.Update(msg, m.mouse); handled {
		return cmd
	}
	return m.handlePage(msg)
}

func (m *model) handlePage(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case kit.InputBatch:
		var cmds []tea.Cmd
		for _, one := range msg {
			cmds = append(cmds, m.handle(one))
		}
		return tea.Batch(cmds...)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ForegroundColorMsg:
		m.fg = kit.ColorOf(msg.Color)
		m.takeTerminalColors()
	case tea.BackgroundColorMsg:
		m.bg = kit.ColorOf(msg.Color)
		m.takeTerminalColors()
	case tea.KeyPressMsg, tea.PasteMsg:
		return m.keyboard(msg)
	case testsTickMsg:
		return tea.Batch(m.testsMsg(), m.selfCheckDue())
	case testTickMsg, testEndedMsg:
		return m.testMsg(msg)
	case hostsTickMsg, hostsProbedMsg:
		return m.hostsMsg(msg)
	case hostStartedMsg, hostActionMsg, sourceReadMsg, caughtUpMsg, serviceMsg, offloadPreviewMsg, offloadTryMsg, offloadEndMsg, filesFetchedMsg:
		return m.hostRunMsg(msg)
	case cleanedMsg, accessCheckedMsg, usageMsg:
		m.jobDone(msg)
	case codeCheckedMsg:
		m.codeChecked(msg.status)
	case toastTickMsg:
		m.toasting = false
	case tea.MouseMsg:
		return m.pointer(msg)
	default:
		return m.doctorMsg(msg)
	}
	return nil
}

// jobDone takes the outcome of a job that ran in the background.
func (m *model) jobDone(msg tea.Msg) {
	switch msg := msg.(type) {
	case cleanedMsg:
		m.cleaned(msg)
	case accessCheckedMsg:
		m.accessChecked(msg)
	case usageMsg:
		m.measured(msg)
	}
}

func (m *model) takeTerminalColors() {
	if m.fg != "" && m.bg != "" {
		m.term = &kit.TerminalColors{Foreground: m.fg, Background: m.bg}
		m.restyle()
	}
}

func (m *model) key(msg tea.KeyPressMsg) tea.Cmd {
	if f := m.focusedForm(); f != nil {
		return m.formKey(f, msg)
	}
	if v := m.shownDoctor(); v != nil {
		if cmd, handled := v.Update(msg); handled {
			return m.asked(v, cmd)
		}
	}
	if action, ok := m.pageKeys().Match(msg, kit.InputNavigation); ok {
		return m.run(action)
	}
	return nil
}

// keyboard takes a key press, and a paste into the focused field of the form on the page; a window takes its own.
func (m *model) keyboard(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.PasteMsg:
		if v := m.shownDoctor(); v != nil {
			v.Paste(msg.Content)
		}
		if f := m.focusedForm(); f != nil {
			m.dropNote()
			f.Paste(msg.Content)
		}
	}
	return nil
}

// run does one action.
func (m *model) run(action kit.ActionID) tea.Cmd {
	if m.lineKey(action) {
		return nil
	}
	switch action {
	case actQuit, actForceQuit:
		return m.leave(func() tea.Cmd { return tea.Quit })
	case actBack:
		if m.onFormPage() {
			return m.formBack()
		}
		return m.areaKey(action)
	case actSave:
		return m.saveForm()
	case actMenu:
		m.openMenu()
	case actActions, actActionsF4:
		m.openActions()
	case actNext, actPrev, actLeft, actRight:
		m.stepKey(action)
	case actHelp, actHelpF9:
		m.openHelp()
	case actCommand:
		m.openCommands()
	case actUpdate:
		return m.updateAction()
	case actStart, actCancel, actSort, actMark, actException, actFreeze, actLower, actPrune, actCheckAccess, actFetch,
		actReload, actSearch, doctorview.ActionRepair:
		return m.areaKey(action)
	case actServiceStart, actServiceStop, actServiceRestart, actServiceSetup:
		return m.serviceKey(action)
	case actEnter, actAdd, actRemove, actUp, actDown, actPageUp, actPageDown, actFirst, actLast:
		return m.projectsAction(action)
	}
	return m.openMark(action)
}

// setArea opens an area on its first tab; the projects are read again, as their directories change without qargus.
func (m *model) setArea(id kit.AreaID) {
	if m.holdUnsaved(pageName(id, m.areaOf(id).firstTab()), func() { m.setArea(id) }) {
		return
	}
	m.dropResult()
	m.closeProject()
	m.hosts.doctor = nil
	m.closeAccessForm()
	m.area, m.zone = id, kit.ZoneTabs
	m.tab = m.current().firstTab()
	if id != areaTests {
		m.tests.pinned = ""
	}
	switch id {
	case areaOverview:
		m.openDash()
	case areaHosts:
		m.reloadHosts()
	case areaProjects:
		m.reloadProjects()
	case areaCode:
		m.reloadCode()
	case areaTests:
		m.reloadTests()
	}
}

// projectsAction runs the keys of the lists in the area that is open.
func (m *model) projectsAction(action kit.ActionID) tea.Cmd {
	switch m.area {
	case areaOverview:
		return m.dashAction(action)
	case areaCode:
		m.codeAction(action)
		return nil
	case areaTests:
		m.testsAction(action)
		return nil
	case areaHosts:
		return m.hostsAction(action)
	case areaSettings:
		return m.settingsAction(action)
	case areaProjects:
		m.projectsMove(action)
	}
	return nil
}
