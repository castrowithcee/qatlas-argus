package tui

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// The area Hosts lists this device and the registered hosts. It reads the hosts in the background every
// hostsInterval.
const (
	areaHosts kit.AreaID = "hosts"
	// hostDetailRows is the room below the list.
	hostDetailRows = 4
	// localItem is the ID of the row of this device; the IDs of hosts start with "host:".
	localItem = "local"
)

// The dialogs of the area Hosts and of the area Tests on a host, kept apart from the dialogs of a test run.
const (
	noHostDialog = iota
	hostAddDialog
	hostRemoveDialog
	hostStartDialog
	hostCancelDialog
	serviceDialog
	accessRemoveDialog
)

type hostsTickMsg struct{}

// hostsProbedMsg carries what a probe found: status[i] is the state of hosts[i].
type hostsProbedMsg struct {
	hosts  []core.Host
	status []hostStatus
}

func hostsTick() tea.Cmd {
	return tea.Tick(hostsInterval, func(time.Time) tea.Msg { return hostsTickMsg{} })
}

// hostStatus is what a probe found on a host; err is why it did not answer.
type hostStatus struct {
	checked, reachable bool
	// incompatible is set for a host that answers but does not speak the protocol of this version.
	incompatible     bool
	version          string
	running, waiting int
	err              string
}

// hostsView is the state of the area Hosts.
type hostsView struct {
	list    *kit.List
	hosts   []core.Host
	status  map[string]hostStatus
	local   hostStatus
	probing bool
	service serviceView
	// doctor shows the findings of the checks in place of the list; nil while the list shows.
	doctor *doctorview.View
}

func newHostsList(m *model) (*kit.List, error) {
	return kit.NewList(kit.ListSpec{
		Columns: []kit.Column{
			{Title: textColName},
			{Title: textColAddress, Flex: true, Optional: true},
			{Title: textColState},
			{Title: textColVersion, Optional: true},
			{Title: textColRunning, Right: true},
			{Title: textColWaiting, Right: true},
		},
		Keys: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack},
		Search: kit.SearchNone, Menu: true, Empty: textEmptyHosts,
	}, m.keys, m.text)
}

// probeHost asks a host who it is and what it runs. It never returns an error: a host that does not answer is a
// status of its own.
func probeHost(ctx context.Context, h core.Host) hostStatus {
	ctx, cancel := context.WithTimeout(ctx, remoteTimeout)
	defer cancel()
	c, err := client.DialAddress(ctx, h.Address)
	if err != nil {
		var perr *protocol.Error
		return hostStatus{checked: true, err: err.Error(), incompatible: errors.As(err, &perr) && perr.Code == protocol.CodeIncompatible}
	}
	defer c.Close()
	st := hostStatus{checked: true, reachable: true, version: c.Hello.Version}
	raw, err := c.Queue(ctx)
	if err == nil {
		var list []runs.Run
		if list, err = client.DecodeRuns(raw); err == nil {
			for _, r := range list {
				if r.State == runs.Running {
					st.running++
				} else if r.State == runs.Queued {
					st.waiting++
				}
			}
		}
	}
	if err != nil {
		st.err = err.Error()
	}
	return st
}

// reloadHosts reads the registered hosts and the runs of this device again and shows them.
func (m *model) reloadHosts() {
	v := m.hosts
	hosts, err := m.store.Hosts(context.Background())
	if err != nil {
		m.fail(err)
		return
	}
	v.hosts = hosts
	m.countLocal()
	m.fillHosts()
}

// countLocal reads how many tests of this device run and wait.
func (m *model) countLocal() {
	v := m.hosts
	v.local = hostStatus{checked: true, reachable: true}
	ctx := context.Background()
	if active, err := m.local.Active(ctx); err == nil {
		v.local.running = len(active)
	}
	if queue, err := m.local.Queue(ctx); err == nil {
		for _, r := range queue {
			if r.State == runs.Queued {
				v.local.waiting++
			}
		}
	}
}

// fillHosts shows the this device and the hosts in the list.
func (m *model) fillHosts() {
	v := m.hosts
	row := func(id, name, address string, st hostStatus) kit.ListItem {
		mark := "  "
		if id == localItem && m.host == "" || m.host != "" && id == "host:"+m.host {
			mark = "› "
		}
		state := m.hostState(st)
		if id == localItem {
			state = m.text.Lookup(textHostThis)
		}
		if id == localItem || st.reachable {
			return kit.ListItem{ID: kit.ItemID(id), Cells: []string{kit.Escape(mark + name), kit.Escape(address), state, kit.Escape(st.version),
				strconv.Itoa(st.running), strconv.Itoa(st.waiting)}}
		}
		return kit.ListItem{ID: kit.ItemID(id), Cells: []string{kit.Escape(mark + name), kit.Escape(address), state, "", "", ""}}
	}
	items := []kit.ListItem{row(localItem, m.text.Lookup(textHostLocal), "", v.local)}
	for _, h := range v.hosts {
		items = append(items, row("host:"+h.Name, h.Name, h.Address, v.status[h.Name]))
	}
	if err := v.list.SetItems(items); err != nil {
		m.fail(err)
	}
}

// probeHosts reads every host at once in the background; a read under way is not started again.
func (m *model) probeHosts() tea.Cmd {
	v := m.hosts
	if v.probing || len(v.hosts) == 0 {
		return nil
	}
	v.probing = true
	hosts, probe := slices.Clone(v.hosts), m.probe
	return func() tea.Msg {
		status := make([]hostStatus, len(hosts))
		var wg sync.WaitGroup
		for i, h := range hosts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				status[i] = probe(context.Background(), h)
			}()
		}
		wg.Wait()
		return hostsProbedMsg{hosts: hosts, status: status}
	}
}

// hostsMsg handles the tick of the overview and the end of a probe.
func (m *model) hostsMsg(msg tea.Msg) tea.Cmd {
	v := m.hosts
	switch msg := msg.(type) {
	case hostsTickMsg:
		m.reloadHosts()
		cmds := []tea.Cmd{hostsTick(), m.probeHosts()}
		if m.showsService() {
			cmds = append(cmds, m.readService())
		}
		return tea.Batch(cmds...)
	case hostsProbedMsg:
		v.probing = false
		var cmds []tea.Cmd
		for i, h := range msg.hosts {
			v.status[h.Name] = msg.status[i]
			if msg.status[i].reachable {
				cmds = append(cmds, m.startCatchUp(h))
			}
		}
		m.fillHosts()
		return tea.Batch(cmds...)
	}
	return nil
}

// marked host is the registered host the list marks; false for this device.
func (m *model) markedHost() (core.Host, bool) {
	id, ok := m.hosts.list.Selected()
	name, isHost := strings.CutPrefix(string(id), "host:")
	if !ok || !isHost {
		return core.Host{}, false
	}
	for _, h := range m.hosts.hosts {
		if h.Name == name {
			return h, true
		}
	}
	return core.Host{}, false
}

// onLocalRow reports whether the list marks the row of this device.
func (m *model) onLocalRow() bool {
	_, isHost := m.markedHost()
	return !isHost
}

// useHost makes the marked row the source of the area Tests and opens that area.
func (m *model) useHost() tea.Cmd {
	h, isHost := m.markedHost()
	if !isHost {
		m.useSource("", m.local)
	} else {
		m.useSource(h.Name, m.connect(h))
	}
	m.setArea(areaTests)
	m.zone = kit.ZoneRows
	m.fillHosts()
	return m.sourceRefresh()
}

// useSource sets the source of the area Tests; what the area read from the last one goes.
func (m *model) useSource(name string, src testSource) {
	m.host, m.source = name, src
	v := m.tests
	v.runs, v.running, v.waiting, v.log, v.err, v.pinned = nil, 0, 0, nil, "", ""
	clear(v.results)
}

// sourceRefresh reads a source on another machine in the background; this device is read at once.
func (m *model) sourceRefresh() tea.Cmd {
	if h, ok := m.source.(hostSource); ok {
		return h.Refresh()
	}
	return nil
}

// hostsAction runs a key of the area Hosts.
func (m *model) hostsAction(action kit.ActionID) tea.Cmd {
	if m.doctorShown() {
		return m.checksKey(action) // the list of hosts does not show
	}
	switch action {
	case actEnter:
		return m.useHost()
	case actAdd:
		m.openHostAdd()
	case actRemove:
		if m.onLocalRow() {
			return m.serviceKey(actServiceRemove)
		}
		m.openHostRemove()
	default:
		m.hosts.list.Act(action)
	}
	return nil
}

// hostsWorkspace is the list of the area over the detail of the marked host.
func (m *model) hostsWorkspace(room kit.Rect) string {
	v := m.hosts
	if v.doctor != nil {
		return m.doctorWorkspace(room)
	}
	var detail []string
	if h, ok := m.markedHost(); ok {
		detail = []string{m.text.Lookup(textHostAddress, h.Address)}
		if st := v.status[h.Name]; st.err != "" {
			detail = append(detail, m.text.Lookup(textHostProblem, st.err))
		}
	} else {
		detail = strings.Split(strings.Join(m.serviceLines(), "\n"), "\n")
		// The path takes the rows that the list, its head of two rows and the blank one leave, so every host stays in sight.
		free := max(room.Height-len(v.hosts)-4, hostDetailRows)
		detail = append(detail, m.servicePathLines(room.Width, free-len(detail))...)
	}
	rows := m.drawList(v.list, room, "", max(room.Height-max(len(detail), hostDetailRows)-1, 3))
	return rows + "\n\n" + escapeLines(detail)
}

func (m *model) openHostAdd() {
	m.openDialog(dialogAddHost, kit.DialogSpec{
		Title: textHostAddTitle, Question: m.text.Lookup(textHostAddQuestion), Input: &kit.DialogInput{},
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerAdd}, {Action: actBack, Label: textAnswerCancel}},
		Default: actEnter, Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}, "")
	m.projects.hostDialog = hostAddDialog
}

func (m *model) openHostRemove() {
	h, ok := m.markedHost()
	if !ok {
		return
	}
	m.openDialog(dialogRemoveHost, kit.DialogSpec{
		Title: textHostRemoveTitle, Question: m.text.Lookup(textHostRemoveQuestion, h.Name),
		Consequence: m.text.Lookup(textHostRemoveConsequence),
		Answers:     []kit.Answer{{Action: actConfirm, Label: textAnswerRemove}, {Action: actBack, Label: textAnswerCancel}},
		Default:     actBack, Danger: actConfirm, CloseOutside: actBack, OpenedBy: actRemove,
		Keys: kit.DialogKeys{Enter: actEnter},
	}, h.Name)
	m.projects.hostDialog = hostRemoveDialog
}

// hostDialogAnswer acts on the answer to a dialog of the hosts; a refusal stays in the dialog.
func (m *model) hostDialogAnswer(answer kit.ActionID) tea.Cmd {
	pv := m.projects
	ctx := context.Background()
	refuse := func(text string) tea.Cmd {
		pv.dialog.SetMessage(&kit.Message{Kind: kit.MessageError, Text: text})
		return nil
	}
	var cmd tea.Cmd
	switch {
	case answer == actEnter && pv.hostDialog == hostAddDialog:
		f := strings.Fields(pv.dialog.Value())
		if len(f) != 2 {
			return refuse(m.text.Lookup(textHostAddUsage))
		}
		if _, err := m.store.AddHost(ctx, f[0], f[1]); err != nil {
			return refuse(err.Error())
		}
		m.reloadHosts()
		cmd = m.probeHosts()
	case answer == actConfirm && pv.hostDialog == hostRemoveDialog:
		if h, use, err := m.store.RemoveHost(ctx, pv.removing); err != nil {
			m.fail(err)
		} else {
			m.removedHost(h.Name, use)
		}
		delete(m.hosts.status, pv.removing)
		if m.host == pv.removing {
			m.useSource("", m.local)
		}
		m.reloadHosts()
	case answer == actEnter && pv.hostDialog == hostStartDialog:
		f := strings.Fields(pv.dialog.Value())
		if len(f) != 2 {
			return refuse(m.text.Lookup(textHostStartUsage))
		}
		cmd = m.startOnSource(m.source, runs.Request{Project: f[0], Recipe: f[1]})
	case answer == actConfirm && pv.hostDialog == hostCancelDialog:
		cmd = m.cancelOnHost(pv.removing)
	case answer != actBack:
		return nil
	}
	pv.dialog, pv.hostDialog = nil, noHostDialog
	return cmd
}
