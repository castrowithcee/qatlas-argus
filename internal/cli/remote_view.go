package cli

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// decodeFields reads a JSON object into its fields in the order of the document, with numbers as int64.
func decodeFields(raw json.RawMessage) ([]output.Field, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var fields []output.Field
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		if n, ok := v.(json.Number); ok {
			if i, err := n.Int64(); err == nil {
				v = i
			} else {
				v, _ = n.Float64()
			}
		}
		if (key == "args" || key == "files") && v != nil {
			// As runs.ArgsValue: the output would drop an empty list, which then reads as unknown.
			v, _ = json.Marshal(v)
			v = json.RawMessage(v.([]byte))
		}
		if key == "variables" {
			v = hostVariables(v)
		}
		fields = append(fields, output.Field{Name: key.(string), Value: v})
	}
	return fields, nil
}

// hostVariables are the names of variables a host sent, bounded as client.Variables does; nil for none.
func hostVariables(v any) any {
	list, _ := v.([]any)
	var sent []string
	for _, n := range list {
		s, _ := n.(string)
		sent = append(sent, s)
	}
	if names := client.Variables(sent); names != nil {
		return names
	}
	return nil
}

func fieldValue(fields []output.Field, name string) any {
	for _, f := range fields {
		if f.Name == name {
			return f.Value
		}
	}
	return nil
}

// filesForPerson is the value of a field of the files of a run in the form a person reads it.
func filesForPerson(f output.Field, fields []output.Field) any {
	if n, ok := f.Value.(int64); ok {
		return core.FormatBytes(n)
	}
	raw, ok := f.Value.(json.RawMessage)
	var list []runs.File
	if !ok || json.Unmarshal(raw, &list) != nil {
		return f.Value
	}
	n := len(list)
	if count, ok := fieldValue(fields, "files_count").(int64); ok {
		n = int(count)
	}
	for i := range list {
		list[i].Name = runs.CleanName(list[i].Name) // a host is not trusted to have done it
	}
	return runs.FilesText(list, n)
}

// forPerson gives a run of the protocol, which carries the JSON of the command line, the form the command line
// prints for a person, as runs.Summary does: the notice as text, the commit in short form and the arguments in
// one line. A run without arguments in its JSON, as an older service sends it, has unknown ones.
func forPerson(fields []output.Field) []output.Field {
	text := fieldValue(fields, "notice_text")
	why, _ := fieldValue(fields, "reason").(string)
	state, _ := fieldValue(fields, "state").(string)
	waits := runs.Run{State: runs.State(state), Reason: why}.AwaitsVault()
	for i, f := range fields {
		switch s, _ := f.Value.(string); f.Name {
		case "position":
			if waits {
				fields[i].Value = nil
			}
		case "variables":
			if names, ok := f.Value.([]string); ok {
				fields[i].Value = strings.Join(names, " ")
			}
		case "notice":
			fields[i].Value = text
		case "files", "files_bytes", "files_removed_bytes":
			fields[i].Value = filesForPerson(f, fields)
		case "commit", "target_commit":
			if s != "" {
				fields[i].Value = runs.CommitValue(runs.Run{Commit: s}, true)
			}
		}
	}
	var r runs.Run
	if raw, ok := fieldValue(fields, "args").(json.RawMessage); ok {
		_ = json.Unmarshal(raw, &r.Args) // what is no list of strings stays unknown
	}
	args := output.Field{Name: "args", Value: runs.ArgsValue(r, true)}
	if i := slices.IndexFunc(fields, func(f output.Field) bool { return f.Name == "args" }); i >= 0 {
		fields[i] = args
		return fields
	}
	i := slices.IndexFunc(fields, func(f output.Field) bool { return f.Name == "recipe" })
	return slices.Insert(fields, i+1, args)
}

// encodeRemoteRun prints a run of a host as encodeRun prints a local one.
func encodeRemoteRun(c *cobra.Command, program *cobracli.Program, raw json.RawMessage) error {
	fields, err := decodeFields(raw)
	if err != nil {
		return err
	}
	return encodeFields(c, program, fields)
}

func encodeFields(c *cobra.Command, program *cobracli.Program, fields []output.Field) error {
	if program.Format() != output.FormatJSON {
		fields = forPerson(fields)
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: fields})
}

// encodeHostedRun prints a run that was started on the host from here: what the host sent, the name of the host and, as
// local_id, the ID of the run in the history of this machine. The files the host named are on the host, so the fields
// files_* stay empty and host_files* say what is known of them.
func encodeHostedRun(c *cobra.Command, program *cobracli.Program, fields []output.Field, host string, kept runs.Run) error {
	var local any
	if kept.ID != "" {
		local = kept.ID
	}
	fields = slices.DeleteFunc(fields, func(f output.Field) bool {
		return f.Name == "host" || f.Name == "host_run" || f.Name == "local_id" || strings.HasPrefix(f.Name, "host_files")
	})
	// A host that works on the data directory of this machine leaves the entry without a host: its files are here.
	if kept.ID == "" || kept.Host != "" {
		for i := range fields {
			if fields[i].Name == "files" || strings.HasPrefix(fields[i].Name, "files_") {
				fields[i].Value = nil
			}
		}
	}
	fields = append(fields, output.Field{Name: "host", Value: host}, output.Field{Name: "local_id", Value: local})
	return encodeFields(c, program, append(fields, runs.HostFileFields(kept, program.Format() != output.FormatJSON)...))
}

// encodeRemoteRuns prints a list of runs of a host as the command line prints it locally, with columns as the
// core gives them: those of a status list, or of the queue.
func encodeRemoteRuns(c *cobra.Command, program *cobracli.Program, raw json.RawMessage, columns []string) error {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return err
	}
	rows := make([]output.Row, len(items))
	has := map[string]bool{}
	for i, item := range items {
		fields, err := decodeFields(item)
		if err != nil {
			return err
		}
		if program.Format() != output.FormatJSON {
			fields = forPerson(fields)
		}
		rows[i] = output.Row{}
		for _, f := range fields {
			rows[i][f.Name] = f.Value
		}
		why, _ := fieldValue(fields, "reason").(string)
		target, _ := fieldValue(fields, "target_branch").(string)
		has["commit"] = has["commit"] || fieldValue(fields, "commit") != nil
		has["target"] = has["target"] || target != ""
		has["origin"] = has["origin"] || fieldValue(fields, "origin") == runs.OriginPoll
		has["reason"] = has["reason"] || why != ""
		again, _ := fieldValue(fields, "repeat_of").(string)
		has["repeat_of"] = has["repeat_of"] || again != ""
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: remoteColumns(columns, has), Rows: rows})
}

// remoteColumns are the columns of a list of a host with those its runs have values for, in the order of runs.List.
func remoteColumns(columns []string, has map[string]bool) []string {
	list := slices.Equal(columns, runs.ListColumns)
	columns = slices.Clone(columns)
	if list && has["commit"] {
		columns = append(columns, "commit")
	}
	if list && has["target"] {
		columns = append(columns, "target_branch", "target_commit")
	}
	for _, name := range []string{"origin", "reason", "repeat_of"} {
		if has[name] {
			columns = append(columns, name)
		}
	}
	return columns
}
