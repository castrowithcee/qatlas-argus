package runs

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// The views give runs the fields of the JSON format that the command line prints and the service sends, so both
// stay the same. Times are in RFC 3339 in the local time zone.

// ListColumns are the columns of every list of runs.
var ListColumns = []string{"id", "project", "recipe", "args", "runner", "state", "exit_code", "started", "duration_ms", "log"}

// QueueColumns are the columns of the queue.
var QueueColumns = []string{"position", "id", "project", "recipe", "args", "state", "since"}

func shown(t time.Time) string { return t.Format(time.RFC3339) }

// shortCommit is the length of a commit ID in tables and for a person; JSON carries the full ID.
const shortCommit = 12

// CommitValue is the commit of a run, in short form as text, null for a run without one so that no empty field or
// column appears.
func CommitValue(r Run, text bool) any {
	if r.Commit == "" {
		return nil
	}
	if !text {
		return r.Commit
	}
	return short(r.Commit)
}

func short(commit string) string { return commit[:min(len(commit), shortCommit)] }

// TargetFields are the target branch of a run and its commit, null for a run without them as CommitValue is.
func TargetFields(r Run, text bool) []output.Field {
	f := []output.Field{{Name: "target_branch"}, {Name: "target_commit"}}
	if r.TargetBranch != "" {
		f[0].Value, f[1].Value = r.TargetBranch, CommitValue(Run{Commit: r.TargetCommit}, text)
	}
	return f
}

// HostFields are the host a run was started on and its ID there, null for a run of this machine.
func HostFields(r Run) []output.Field {
	f := []output.Field{{Name: "host"}, {Name: "host_run"}}
	if r.Host != "" {
		f[0].Value, f[1].Value = r.Host, r.HostRun
	}
	return f
}

// VariablesField is the names of the variables of the vault the run got: a list, in one line as text, and null for
// none, so that no empty field appears.
func VariablesField(r Run, text bool) output.Field {
	f := output.Field{Name: "variables"}
	switch {
	case len(r.Variables) == 0:
	case text:
		f.Value = strings.Join(r.Variables, " ")
	default:
		f.Value = r.Variables
	}
	return f
}

func exitValue(r Run) any {
	if r.ExitCode != nil {
		return *r.ExitCode
	}
	return nil
}

// Summary is the run with its result, as a test run ends; the result fields are null where the run has none.
// text gives the notice as its English text, the commit in short form and the arguments in one line, for a
// person, instead of the code, the full ID and the list. files is what the folder of the run holds.
func Summary(r Run, res *results.Result, files FileList, now time.Time, text bool) output.Object {
	var ended any
	if !r.Ended.IsZero() {
		ended = shown(r.Ended)
	}
	notice := r.Notice
	if text {
		notice = NoticeText(r.Notice)
	}
	fields := []output.Field{
		{Name: "id", Value: r.ID}, {Name: "project", Value: r.Project}, {Name: "recipe", Value: r.Recipe},
		{Name: "args", Value: ArgsValue(r, text)}, {Name: "runner", Value: r.Runner},
		{Name: "state", Value: string(r.State)}, {Name: "exit_code", Value: exitValue(r)},
		{Name: "started", Value: shown(r.Started)}, {Name: "ended", Value: ended},
		{Name: "duration_ms", Value: r.Duration(now).Milliseconds()}, {Name: "log", Value: r.Log},
		{Name: "commit", Value: CommitValue(r, text)},
	}
	fields = append(fields, TargetFields(r, text)...)
	fields = append(fields, OriginField(r), VariablesField(r, text), output.Field{Name: "position", Value: int64(r.Position)},
		output.Field{Name: "reason", Value: r.Reason}, output.Field{Name: "ref", Value: r.Ref})
	fields = append(append(fields, RepeatFields(r)...),
		output.Field{Name: "notice", Value: notice}, output.Field{Name: "notice_text", Value: NoticeText(r.Notice)})
	fields = append(append(fields, HostFields(r)...), ResultFields(res)...)
	return output.Object{Fields: append(append(fields, FileFields(r, files, text)...), HostFileFields(r, text)...)}
}

// ResultFields are the fields of a result; they are null where the run has none.
func ResultFields(res *results.Result) []output.Field {
	f := []output.Field{{Name: "passed"}, {Name: "failed"}, {Name: "skipped"}, {Name: "format"}}
	if res != nil {
		f[0].Value, f[1].Value, f[2].Value, f[3].Value = res.Passed, res.Failed, res.Skipped, res.Format
	}
	return f
}

// originOf is the origin of a run, manual for one recorded before origins existed.
func originOf(r Run) string {
	if r.Origin == "" {
		return OriginManual
	}
	return r.Origin
}

// OriginField is the field origin of a run, for views other than Summary.
func OriginField(r Run) output.Field { return output.Field{Name: "origin", Value: originOf(r)} }

// List is a list of runs with ListColumns, and the column commit after them when a run of the list has one, the
// columns target_branch and target_commit when one was merged with a target branch, the column origin when a run of
// the list started on its own, the column reason when one has a reason, the column repeat_of when one repeats a
// failed run and the column host when one was started on a host, so a list without them stays as it was. short gives the commits in short form and the arguments as text, for tables.
func List(list []Run, now time.Time, short bool) output.Collection {
	columns := ListColumns
	for _, extra := range []struct {
		columns []string
		in      func(Run) bool
	}{
		{[]string{"commit"}, func(r Run) bool { return r.Commit != "" }},
		{[]string{"target_branch", "target_commit"}, func(r Run) bool { return r.TargetBranch != "" }},
		{[]string{"origin"}, func(r Run) bool { return r.Origin == OriginPoll }},
		{[]string{"reason"}, func(r Run) bool { return r.Reason != "" }},
		{[]string{"repeat_of"}, func(r Run) bool { return r.RepeatOf != "" }},
		{[]string{"host"}, func(r Run) bool { return r.Host != "" }},
	} {
		if slices.ContainsFunc(list, extra.in) {
			columns = append(slices.Clone(columns), extra.columns...)
		}
	}
	rows := make([]output.Row, len(list))
	for i, r := range list {
		rows[i] = output.Row{"id": r.ID, "project": r.Project, "recipe": r.Recipe, "args": ArgsValue(r, short),
			"runner": r.Runner, "state": string(r.State), "exit_code": exitValue(r), "started": shown(r.Started),
			"duration_ms": r.Duration(now).Milliseconds(), "log": r.Log, "commit": CommitValue(r, short), "origin": originOf(r), "reason": r.Reason,
			"repeat_of": r.RepeatOf, "host": HostFields(r)[0].Value}
		for _, f := range TargetFields(r, short) {
			rows[i][f.Name] = f.Value
		}
	}
	return output.Collection{Columns: columns, Rows: rows}
}

// QueueList is the queue as Queue returns it, with QueueColumns and the column reason after them when a run of the list
// waits for the vault. short gives the arguments as text and no position for a run that waits for the vault, for
// tables.
func QueueList(list []Run, short bool) output.Collection {
	columns := QueueColumns
	if slices.ContainsFunc(list, func(r Run) bool { return r.RepeatOf != "" }) {
		columns = append(slices.Clone(columns), "repeat_of")
	}
	rows := make([]output.Row, len(list))
	for i, r := range list {
		rows[i] = output.Row{"position": int64(r.Position), "id": r.ID, "project": r.Project, "recipe": r.Recipe,
			"args": ArgsValue(r, short), "state": string(r.State), "since": shown(r.Started), "reason": r.Reason,
			"repeat_of": r.RepeatOf}
		if short && r.AwaitsVault() {
			rows[i]["position"] = nil
		}
	}
	if slices.ContainsFunc(list, func(r Run) bool { return r.Reason != "" }) {
		columns = append(slices.Clone(columns), "reason")
	}
	return output.Collection{Columns: columns, Rows: rows}
}

// FileFields are the fields of the files of a run; they are null where the run has none. text gives the list and
// the sizes in the form a person reads them.
func FileFields(r Run, list FileList, text bool) []output.Field {
	f := []output.Field{{Name: "files_dir"}, {Name: "files"}, {Name: "files_count"}, {Name: "files_bytes"},
		{Name: "files_removed"}, {Name: "files_removed_bytes"}}
	if list.Dir != "" {
		f[0].Value, f[2].Value, f[3].Value = list.Dir, int64(list.Count), list.Bytes
		if len(list.Files) > 0 {
			raw, _ := json.Marshal(list.Files)
			f[1].Value = json.RawMessage(raw)
		}
		if text {
			f[1].Value, f[3].Value = FilesText(list.Files, list.Count), core.FormatBytes(list.Bytes)
		}
	}
	if r.FilesRemoved > 0 {
		f[4].Value, f[5].Value = int64(r.FilesRemoved), r.FilesRemovedBytes
		if text {
			f[5].Value = core.FormatBytes(r.FilesRemovedBytes)
		}
	}
	return f
}

// FilesText is the listed files of count files in one line.
func FilesText(files []File, count int) string {
	parts := make([]string, len(files))
	for i, f := range files {
		parts[i] = f.Name + " (" + core.FormatBytes(f.Bytes) + ")"
	}
	if more := count - len(files); more > 0 {
		parts = append(parts, fmt.Sprintf("and %d more", more))
	}
	return strings.Join(parts, ", ")
}
