package tui

import (
	"context"
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// The start of a recipe the offload setting hands to other machines: the same rule as on the command line, shown
// before it starts, with the choice of this machine or a host.

// offloadStart is the open start dialog of an offloaded recipe.
type offloadStart struct {
	req    runs.Request
	rec    core.Recipe
	hosts  []core.Host
	pick   int // 0 follows the setting, 1 this machine, 2 and on hosts[pick-2]
	seq    int
	result *offloadPreviewMsg // nil while the preview runs
}

// offloadPreviewMsg is what a preview found; seq tells which dialog asked for it.
type offloadPreviewMsg struct {
	seq    int
	choice client.Choice
	err    error
}

// offloadRun is a start on its way: tried gets each host before it is asked, final the end.
type offloadRun struct {
	req   runs.Request
	shown *offloadPreviewMsg
	tried chan offloadTry
	final chan offloadEnd
	// announced is set once a host was named.
	announced bool
}

type offloadTry struct {
	host    core.Host
	skipped []client.Skip
}

type offloadEnd struct {
	choice client.Choice
	ran    client.HostedRun
	err    error
}

type offloadTryMsg struct {
	run *offloadRun
	try offloadTry
}

type offloadEndMsg struct {
	run *offloadRun
	end offloadEnd
}

// offloaded reports whether the setting hands the recipe of the open project to another machine.
func (m *model) offloaded(project, recipe string) (bool, error) {
	ctx := context.Background()
	p, err := m.store.FindProject(ctx, project)
	if err != nil {
		return false, err
	}
	device, err := m.store.Offload(ctx)
	if err != nil {
		return false, err
	}
	return p.Offload.Over(device).Matches(recipe), nil
}

// openOffloadStart asks to start an offloaded recipe and looks for its machine in the background.
func (m *model) openOffloadStart(project string, rec core.Recipe) tea.Cmd {
	hosts, err := m.store.Hosts(context.Background())
	if err != nil {
		m.fail(err)
		return nil
	}
	spec := kit.DialogSpec{
		Title: textStartTitle, Question: m.text.Lookup(textStartQuestion, rec.Name), Consequence: m.text.Lookup(textStartOffloaded),
		Answers: []kit.Answer{{Action: actEnter, Label: textAnswerStart}, {Action: actNext, Label: textAnswerMachine},
			{Action: actBack, Label: textAnswerCancel}},
		Default: actEnter, CloseOutside: actBack, Keys: kit.DialogKeys{Enter: actEnter, Up: actUp, Down: actDown},
	}
	if rec.Params != "" {
		spec.Question, spec.Consequence, spec.Input = m.text.Lookup(textStartArgs, rec.Name, rec.Params), "", &kit.DialogInput{}
	}
	m.openDialog(dialogStartTest, spec, "")
	m.projects.testDialog = startDialog
	m.offloadSeq++
	o := &offloadStart{req: runs.Request{Project: project, Recipe: rec.Name}, rec: rec, hosts: hosts, seq: m.offloadSeq}
	m.offload = o
	m.showOffload()
	store, req, seq := m.store, o.req, o.seq
	return m.work.start(func(ctx context.Context) tea.Msg {
		got, err := client.PreviewOffload(ctx, store, req)
		return offloadPreviewMsg{seq: seq, choice: got, err: err}
	})
}

// previewed takes the preview, unless its dialog is gone.
func (m *model) previewed(msg offloadPreviewMsg) {
	if m.offload == nil || m.offload.seq != msg.seq || m.projects.testDialog != startDialog {
		return
	}
	m.offload.result = &msg
	m.showOffload()
}

// nextMachine moves the choice of the dialog on: the setting, this machine, each host.
func (m *model) nextMachine() {
	m.offload.pick = (m.offload.pick + 1) % (len(m.offload.hosts) + 2)
	m.showOffload()
}

// showOffload puts where the test would run into the dialog.
func (m *model) showOffload() {
	o := m.offload
	kind, text := kit.MessageStatus, ""
	switch {
	case o.pick == 1:
		text = m.text.Lookup(textPickHere)
	case o.pick > 1:
		text = m.text.Lookup(textPickHost, o.hosts[o.pick-2].Name)
	case o.result == nil:
		kind, text = kit.MessageBusy, m.text.Lookup(textPreviewChecking)
	case o.result.err != nil:
		kind, text = kit.MessageError, m.offloadError(o.result.err)
	default:
		got := o.result.choice
		lines := []string{m.text.Lookup(textPreviewHere)}
		if !got.Local {
			lines[0] = m.text.Lookup(textPreviewHost, got.Host.Name, got.Commit)
		}
		lines = append(lines, m.skipLines(got.Skipped)...)
		if got.ProjectUnchecked {
			lines = append(lines, m.text.Lookup(textPreviewUnchecked, got.Host.Name))
		}
		text = strings.Join(lines, "\n")
	}
	m.projects.dialog.SetMessage(&kit.Message{Kind: kind, Text: text})
}

func (m *model) skipLines(skipped []client.Skip) []string {
	lines := make([]string, len(skipped))
	for i, s := range skipped {
		lines[i] = m.text.Lookup(textPreviewSkipped, s.Host, s.Why.Error())
	}
	return lines
}

// offloadError is the refusal of a choice of a machine with its way out.
func (m *model) offloadError(err error) string {
	var remedy kit.TextID
	switch {
	case errors.Is(err, core.ErrSubdirectory):
		remedy = textRemedySubdir
	case errors.Is(err, core.ErrNoPushedCommit):
		remedy = textRemedyPush
	case errors.Is(err, client.ErrNoMachine):
		remedy = textRemedyNoMachine
	default:
		return m.startError(err).Error()
	}
	return err.Error() + "\n" + m.text.Lookup(remedy)
}

// startChosen starts what the dialog shows, or what was chosen in it.
func (m *model) startChosen(o *offloadStart, args []string) (tea.Cmd, error) {
	req := o.req
	req.Args = args
	switch {
	case o.pick == 1:
		return m.startLocal(m.local, req)
	case o.pick > 1:
		return m.startOnSource(m.connect(o.hosts[o.pick-2]), req), nil
	}
	return m.startOffloaded(req, o.result), nil
}

// startOffloaded chooses the machine in the background and follows the run on the host it takes. The run is kept in
// the history of this machine, and ending the interface leaves it to the service.
func (m *model) startOffloaded(req runs.Request, shown *offloadPreviewMsg) tea.Cmd {
	run := &offloadRun{req: req, shown: shown, tried: make(chan offloadTry, 64), final: make(chan offloadEnd, 1)}
	if shown == nil {
		m.say(kit.MessageStatus, m.text.Lookup(textSearching, req.Recipe))
	}
	store, ctx := m.store, m.work.ctx
	m.work.wg.Add(1)
	go func() {
		defer m.work.wg.Done()
		var skipped []client.Skip
		got, ran, err := client.RunOffloaded(ctx, store, req, client.Hooks{
			Skipped: func(s client.Skip) { skipped = append(skipped, s) },
			Trying: func(h core.Host, _ runs.Request) {
				select {
				case run.tried <- offloadTry{h, slices.Clone(skipped)}:
				default: // nobody reads any more
				}
			},
		})
		run.final <- offloadEnd{got, ran, err}
	}()
	return run.next()
}

// next waits for the next host that is tried or for the end.
func (r *offloadRun) next() tea.Cmd {
	return func() tea.Msg {
		select {
		case t := <-r.tried:
			return offloadTryMsg{r, t}
		case e := <-r.final:
			return offloadEndMsg{r, e}
		}
	}
}

// announce names the host that gets the run, and why it is not the one the dialog showed.
func (m *model) announce(run *offloadRun, host core.Host, skipped []client.Skip) {
	run.announced = true
	id, kind := textStartingHost, kit.MessageResult
	lines := []string{}
	if s := run.shown; s != nil && (s.err != nil || s.choice.Local || s.choice.Host.Name != host.Name) {
		id, kind = textStartChanged, kit.MessageWarning
		lines = m.skipLines(skipped)
	}
	m.say(kind, strings.Join(append([]string{m.text.Lookup(id, run.req.Recipe, host.Name)}, lines...), "\n"))
}

// offloadEnded takes the end of a start: a run on this machine is started here.
func (m *model) offloadEnded(run *offloadRun, e offloadEnd) tea.Cmd {
	switch {
	case m.work.ctx.Err() != nil:
		return nil
	case e.err != nil:
		m.say(kit.MessageError, m.offloadError(e.err))
	case e.choice.Local:
		if s := run.shown; run.announced || s != nil && (s.err != nil || !s.choice.Local) {
			m.say(kit.MessageWarning, strings.Join(append([]string{m.text.Lookup(textChangedHere, run.req.Recipe)},
				m.skipLines(e.choice.Skipped)...), "\n"))
		}
		cmd, err := m.startLocal(m.local, run.req)
		if err != nil {
			m.fail(err)
		}
		return cmd
	case !run.announced:
		m.announce(run, e.choice.Host, e.choice.Skipped)
	}
	if e.ran.HistoryErr != nil {
		m.fail(errors.New(m.text.Lookup(textNotKept, e.ran.HistoryErr.Error())))
	}
	if m.area == areaTests {
		m.reloadTests()
	} else if m.projects.open != "" {
		m.reloadLast()
	}
	return nil
}

// offloadMsg handles what a preview and a start in the background report.
func (m *model) offloadMsg(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case offloadPreviewMsg:
		m.previewed(msg)
	case offloadTryMsg:
		m.announce(msg.run, msg.try.host, msg.try.skipped)
		return msg.run.next()
	case offloadEndMsg:
		return m.offloadEnded(msg.run, msg.end)
	}
	return nil
}
