package runs

import (
	"time"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// The views give runs the fields of the JSON format that the command line prints and the service sends, so both
// stay the same. Times are in RFC 3339 in the local time zone.

// ListColumns are the columns of every list of runs.
var ListColumns = []string{"id", "project", "recipe", "runner", "state", "exit_code", "started", "duration_ms", "log"}

// QueueColumns are the columns of the queue.
var QueueColumns = []string{"position", "id", "project", "recipe", "state", "since"}

func shown(t time.Time) string { return t.Format(time.RFC3339) }

func exitValue(r Run) any {
	if r.ExitCode != nil {
		return *r.ExitCode
	}
	return nil
}

// Summary is the run with its result, as a test run ends; the result fields are null where the run has none.
// textNotice gives the notice as its English text, for a person, instead of its code.
func Summary(r Run, res *results.Result, now time.Time, textNotice bool) output.Object {
	var ended any
	if !r.Ended.IsZero() {
		ended = shown(r.Ended)
	}
	notice := r.Notice
	if textNotice {
		notice = NoticeText(r.Notice)
	}
	fields := []output.Field{
		{Name: "id", Value: r.ID}, {Name: "project", Value: r.Project}, {Name: "recipe", Value: r.Recipe},
		{Name: "runner", Value: r.Runner}, {Name: "state", Value: string(r.State)}, {Name: "exit_code", Value: exitValue(r)},
		{Name: "started", Value: shown(r.Started)}, {Name: "ended", Value: ended},
		{Name: "duration_ms", Value: r.Duration(now).Milliseconds()}, {Name: "log", Value: r.Log},
		{Name: "position", Value: int64(r.Position)}, {Name: "reason", Value: r.Reason},
		{Name: "notice", Value: notice}, {Name: "notice_text", Value: NoticeText(r.Notice)},
	}
	return output.Object{Fields: append(fields, ResultFields(res)...)}
}

// ResultFields are the fields of a result; they are null where the run has none.
func ResultFields(res *results.Result) []output.Field {
	f := []output.Field{{Name: "passed"}, {Name: "failed"}, {Name: "skipped"}, {Name: "format"}}
	if res != nil {
		f[0].Value, f[1].Value, f[2].Value, f[3].Value = res.Passed, res.Failed, res.Skipped, res.Format
	}
	return f
}

// List is a list of runs with ListColumns.
func List(list []Run, now time.Time) output.Collection {
	rows := make([]output.Row, len(list))
	for i, r := range list {
		rows[i] = output.Row{"id": r.ID, "project": r.Project, "recipe": r.Recipe, "runner": r.Runner,
			"state": string(r.State), "exit_code": exitValue(r), "started": shown(r.Started),
			"duration_ms": r.Duration(now).Milliseconds(), "log": r.Log}
	}
	return output.Collection{Columns: ListColumns, Rows: rows}
}

// QueueList is the queue as Queue returns it, with QueueColumns.
func QueueList(list []Run) output.Collection {
	rows := make([]output.Row, len(list))
	for i, r := range list {
		rows[i] = output.Row{"position": int64(r.Position), "id": r.ID, "project": r.Project, "recipe": r.Recipe,
			"state": string(r.State), "since": shown(r.Started)}
	}
	return output.Collection{Columns: QueueColumns, Rows: rows}
}
