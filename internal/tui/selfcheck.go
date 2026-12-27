package tui

import (
	"context"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
)

// selfCheckEvery is the least time between two runs of the checks of their own accord. It is long, as each run
// asks every remote.
const selfCheckEvery = time.Hour

// selfCheck is what the header says about this device: the problems of the newest run of the checks, whether the
// interface or the view of the findings started it. Runs end on their own goroutines.
type selfCheck struct {
	// ctx ends when the interface closes.
	ctx    context.Context
	cancel context.CancelFunc
	// next is when the interface checks again; zero before its first run. Only the event loop uses it.
	next time.Time

	mu               sync.Mutex
	started, applied uint64
	running, found   int
}

// selfCheckedMsg only draws the header again.
type selfCheckedMsg struct{}

func newSelfCheck() *selfCheck {
	ctx, cancel := context.WithCancel(context.Background())
	return &selfCheck{ctx: ctx, cancel: cancel}
}

func (s *selfCheck) begin() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started++
	s.running++
	return s.started
}

// end takes the result of the run seq, unless it failed or a run that started later is through already.
func (s *selfCheck) end(seq uint64, findings []kit.Finding, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running--
	if err != nil || seq < s.applied {
		return
	}
	s.applied, s.found = seq, 0
	for _, f := range findings {
		if f.Severity == kit.SeverityError || f.Severity == kit.SeverityWarning {
			s.found++
		}
	}
}

func (s *selfCheck) state() (problems int, busy bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.found, s.running > 0
}

// doctorOptions are those of a run of the checks. It runs beside the interface, so it keeps the translator of
// this moment.
func (m *model) doctorOptions() doctor.Options {
	text := m.text
	return doctor.Options{DataDir: m.dir, Host: m.doctorHost,
		Text: func(id doctor.MessageID) string { return text.Lookup(doctorText(id)) }}
}

// runSelfCheck runs every check in the background.
func (m *model) runSelfCheck() tea.Cmd {
	s, options := m.self, m.doctorOptions()
	s.next = m.now().Add(selfCheckEvery)
	seq := s.begin()
	return func() tea.Msg {
		problems, err := doctor.Problems(s.ctx, options)
		s.end(seq, problems, err)
		return selfCheckedMsg{}
	}
}

// selfCheckDue runs the checks again once their time has come, never beside another run.
func (m *model) selfCheckDue() tea.Cmd {
	if _, busy := m.self.state(); busy || m.self.next.IsZero() || m.now().Before(m.self.next) {
		return nil
	}
	return m.runSelfCheck()
}
