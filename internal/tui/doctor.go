package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	checks "github.com/castrowithcee/qatlas-kit/doctor"
	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
)

// The row of this device opens the findings of the checks of package doctor in place of the list, on the view of
// the kit, which repairs a finding after a yes.

// shownDoctor is the view of the findings on the open page; nil where the page does not show it.
func (m *model) shownDoctor() *doctorview.View {
	if m.area != areaHosts {
		return nil
	}
	return m.hosts.doctor
}

func (m *model) doctorShown() bool { return m.shownDoctor() != nil }

// openDoctor shows the findings and runs the checks; where they show already it only runs them again.
func (m *model) openDoctor() tea.Cmd {
	if v := m.hosts.doctor; v != nil {
		return v.Run()
	}
	text := m.text
	options, runner := m.doctorOptions(), m.provisionRunner()
	options.Repair = &runner
	reg, err := doctor.New(options)
	if err != nil {
		m.fail(err)
		return nil
	}
	self := m.self
	check := func(ctx context.Context, ids ...string) (report checks.Report, err error) {
		seq := self.begin()
		defer func() { self.end(seq, ids, report.Findings, err) }()
		return reg.Run(ctx, ids...)
	}
	spec := doctorview.Spec{Check: check, Repair: m.repair(text.Lookup(textRepairBusy)), Keys: doctorview.Keys{Recheck: actReload,
		Repair: doctorview.ActionRepair, Confirm: actConfirm, Cancel: actNo, List: kit.ListKeys{Up: actUp, Down: actDown, PageUp: actPageUp, PageDown: actPageDown, First: actFirst, Last: actLast,
			Left: actLeft, Right: actRight, Enter: actEnter, Back: actBack, Search: actSearch}}}
	v, err := doctorview.New(spec, m.keys, text)
	if err != nil {
		m.fail(err)
		return nil
	}
	m.hosts.doctor = v
	return v.Run()
}

// goToDoctor opens the findings from anywhere.
func (m *model) goToDoctor() tea.Cmd {
	return m.goThen(onHosts, func() { m.setArea(areaHosts) }, func() tea.Cmd {
		m.hosts.list.Select(localItem)
		return m.openDoctor()
	})
}

// checksKey runs a key, or what a click or a row of a list stands for, in the area Hosts: the view of the
// findings takes what it knows, and back without a filter leaves it.
func (m *model) checksKey(action kit.ActionID) tea.Cmd {
	v := m.hosts.doctor
	if v == nil {
		if action == actReload && m.can(actReload) {
			return m.openDoctor()
		}
		return nil
	}
	cmd, handled := v.Act(action)
	if !handled && action == actBack {
		m.hosts.doctor = nil
	}
	return m.asked(v, cmd)
}

// doctorMsg takes the end of a run of the checks, which is dropped once the view is left, and hands every other
// message on.
func (m *model) doctorMsg(msg tea.Msg) tea.Cmd {
	if v := m.hosts.doctor; v != nil && v.Handle(msg) {
		return nil
	}
	return m.updateMsg(msg)
}

// doctorWorkspace is the view below the line that names what it checks.
func (m *model) doctorWorkspace(room kit.Rect) string {
	view, targets := m.hosts.doctor.View(m.styles, room.Width, room.Height-1)
	m.workTargets = kit.OffsetTargets(targets, room.X, room.Y+1)
	return m.text.Lookup(textDoctorTitle) + "\n" + view
}
