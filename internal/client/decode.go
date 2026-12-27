package client

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// runJSON is a run as the service sends it: the JSON of the command line, a status or ended run, or an entry of
// the queue, which names its start "since".
type runJSON struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Recipe  string `json:"recipe"`
	// Args stays nil, which means unknown, for a service that does not send it.
	Args     []string `json:"args"`
	Runner   string   `json:"runner"`
	State    string   `json:"state"`
	ExitCode *int     `json:"exit_code"`
	Started  string   `json:"started"`
	Since    string   `json:"since"`
	Ended    *string  `json:"ended"`
	Log      string   `json:"log"`
	Commit   *string  `json:"commit"`
	// The target branch and its commit are missing for a run without a merge.
	TargetBranch string   `json:"target_branch"`
	TargetCommit string   `json:"target_commit"`
	Position     int      `json:"position"`
	Reason       string   `json:"reason"`
	Notice       string   `json:"notice"`
	Origin       string   `json:"origin"`
	RepeatOf     string   `json:"repeat_of"`
	Repeat       string   `json:"repeat"`
	RepeatState  string   `json:"repeat_state"`
	Variables    []string `json:"variables"`
	// The files fields are null for a run without files.
	FilesCount        int   `json:"files_count"`
	FilesBytes        int64 `json:"files_bytes"`
	FilesRemoved      int   `json:"files_removed"`
	FilesRemovedBytes int64 `json:"files_removed_bytes"`
}

// maxVariables bounds the names of variables taken from one run of a host.
const maxVariables = 100

// Variables are the names a host sent that can be names of variables, at most maxVariables of them; nil for none.
func Variables(sent []string) []string {
	var names []string
	for _, n := range sent {
		if len(names) < maxVariables && vault.IsVariableName(n) {
			names = append(names, n)
		}
	}
	return names
}

// DecodeRun reads a run of a message of the service into the form of the core. The process and the project ID
// belong to the service and stay empty.
func DecodeRun(raw json.RawMessage) (runs.Run, error) {
	var j runJSON
	if err := json.Unmarshal(raw, &j); err != nil {
		return runs.Run{}, fmt.Errorf("the service sent a run that is not readable: %w", err)
	}
	started := j.Started
	if started == "" {
		started = j.Since
	}
	r := runs.Run{ID: j.ID, Project: j.Project, Recipe: j.Recipe, Args: j.Args, Runner: j.Runner, State: runs.State(j.State),
		ExitCode: j.ExitCode, Log: j.Log, Position: j.Position, Reason: j.Reason, Notice: j.Notice,
		Origin: j.Origin, TargetBranch: j.TargetBranch, TargetCommit: j.TargetCommit,
		RepeatOf: j.RepeatOf, Repeat: j.Repeat, RepeatState: runs.State(j.RepeatState),
		Variables: Variables(j.Variables), SentFiles: j.FilesCount, SentBytes: j.FilesBytes,
		FilesRemoved: j.FilesRemoved, FilesRemovedBytes: j.FilesRemovedBytes}
	if j.Commit != nil {
		r.Commit = *j.Commit
	}
	var err error
	if r.Started, err = time.Parse(time.RFC3339, started); err != nil {
		return runs.Run{}, fmt.Errorf("the service sent a run without a start time: %w", err)
	}
	if j.Ended != nil {
		if r.Ended, err = time.Parse(time.RFC3339, *j.Ended); err != nil {
			return runs.Run{}, fmt.Errorf("the service sent a run with an end time that is not readable: %w", err)
		}
	}
	return r, nil
}

// DecodeRuns reads the runs of a status or queue message.
func DecodeRuns(raw json.RawMessage) ([]runs.Run, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("the service sent a list of runs that is not readable: %w", err)
	}
	out := make([]runs.Run, len(items))
	for i, item := range items {
		r, err := DecodeRun(item)
		if err != nil {
			return nil, err
		}
		out[i] = r
	}
	return out, nil
}
