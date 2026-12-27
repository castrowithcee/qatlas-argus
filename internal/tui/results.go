package tui

import (
	"context"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// maxFailureLines is how many failed tests the screen of a run names.
const maxFailureLines = 5

// resultOf is the result read for an ended run, nil when it has none. It is read once per run and kept.
func (m *model) resultOf(r runs.Run) *results.Result {
	v := m.tests
	// An open run has no result yet, so none is kept for it.
	if r.State == runs.Running || r.State == runs.Queued || r.State == runs.Pending || !m.source.Caps().Results {
		return nil
	}
	if res, ok := v.results[r.ID]; ok {
		return res
	}
	res, err := m.source.Result(context.Background(), r.ID)
	if err != nil {
		return nil
	}
	if v.results == nil {
		v.results = map[string]*results.Result{}
	}
	v.results[r.ID] = res
	return res
}

// resultLines is the count of a run's tests and, with failures, the names of the failed ones. They are data of
// the project: the caller escapes them with the other lines.
func (m *model) resultLines(r runs.Run, failures bool) []string {
	res := m.resultOf(r)
	if res == nil {
		return nil
	}
	lines := []string{m.text.Lookup(textResultCounts, res.Passed, res.Failed, res.Skipped)}
	if !failures {
		return lines
	}
	for i, f := range res.Failures {
		if i == maxFailureLines {
			lines = append(lines, m.text.Lookup(textResultMore, res.Failed-i))
			break
		}
		lines = append(lines, m.text.Lookup(textResultFailed, strings.TrimSpace(f.Suite+" › "+f.Name)))
	}
	return lines
}
