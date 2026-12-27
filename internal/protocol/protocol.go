// Package protocol is the versioned format between the qargus service and its clients: one JSON object per
// line. The client opens with a hello that names its protocol version; the service answers with the range it
// speaks and its own version, or with the error incompatible and closes. Then the client sends one request after
// the other, and the service answers each with messages up to one that ends it: ended, run, runs, done or error.
// The answers to test.files and test.fetch come in several messages of type files or data before their done.
// The run and runs of a message carry the same JSON the command line prints for the same command.
package protocol

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// MinVersion and MaxVersion are the range of protocol versions this build speaks. Version 2 adds the commit of
// test.run, version 3 its target branch and version 4 its repeat; version 5 adds test.show, the ID of the data
// directory in the answer to hello and the names of the failed tests with the end of a run; version 6 adds project.find,
// version 7 test.files and test.fetch for the files of a run. A client that opened with an earlier version neither
// sends nor gets them.
const (
	MinVersion = 1
	MaxVersion = 7
)

// The commands of a request.
const (
	CmdHello  = "hello"
	CmdRun    = "test.run"
	CmdCancel = "test.cancel"
	CmdStatus = "test.status"
	CmdQueue  = "test.queue"
	CmdLog    = "test.log"
	CmdShow   = "test.show"
	CmdFind   = "project.find"
	CmdFiles  = "test.files"
	CmdFetch  = "test.fetch"
)

// The types of a message. Queued, started and log come while a test.run goes on, log also for test.log.
const (
	TypeHello   = "hello"
	TypeQueued  = "queued"
	TypeStarted = "started"
	TypeLog     = "log"
	TypeEnded   = "ended"
	TypeRun     = "run"
	TypeRuns    = "runs"
	TypeFiles   = "files"
	TypeData    = "data"
	TypeDone    = "done"
	TypeError   = "error"
)

// Restarting is the message of the error that refuses test.run while the service waits for its restart.
const Restarting = "the service restarts after an update as soon as its tests are done and takes no new ones until then"

// Stopping is the message of the error that refuses test.run while the service stops.
const Stopping = "the service is stopping"

// CodeIncompatible is the error code of a hello whose version the service does not speak. The other codes are
// those of the command line, such as invalid-request and not-found.
const CodeIncompatible = "incompatible"

// MaxRequest bounds a line the service reads and MaxMessage a line the client reads, newline included.
const (
	MaxRequest = 64 << 10
	MaxMessage = 1 << 20
)

// Request is a line a client sends. Each command takes only its own fields; the service refuses any other.
type Request struct {
	Command string `json:"command"`
	// Protocol is the version of the client, for hello.
	Protocol int `json:"protocol,omitempty"`
	// Project, Recipe and Args are for test.run; Args go to the recipe as a list. Project is also for project.find,
	// which answers done where the service has a project of that name and not-found where not, since version 6.
	Project string   `json:"project,omitempty"`
	Recipe  string   `json:"recipe,omitempty"`
	Args    []string `json:"args,omitempty"`
	// Commit is the full ID of a commit of the remote of the project to test, for test.run since version 2.
	Commit string `json:"commit,omitempty"`
	// TargetBranch is a branch of that remote to merge the commit with before the test, for test.run since version 3.
	TargetBranch string `json:"target_branch,omitempty"`
	// Repeat overrides for this run whether a failed run on a commit is repeated once, for test.run since version 4;
	// without it the setting of the project on the host counts.
	Repeat *bool `json:"repeat,omitempty"`
	// Run is the id of a run, for test.cancel, test.log, test.show, which gives a run also after its end, test.files
	// and test.fetch.
	Run string `json:"run,omitempty"`
	// File is the path of a file below the folder of the run, with "/", as test.files names it, for test.fetch.
	File string `json:"file,omitempty"`
	// Tail and Follow are for test.log, as --tail and --follow of the command line.
	Tail   int  `json:"tail,omitempty"`
	Follow bool `json:"follow,omitempty"`
}

// Message is a line the service sends.
type Message struct {
	Type string `json:"type"`
	// Min, Max and Version answer hello, also with the error incompatible: the range of protocol versions and
	// the version of qargus that serves.
	Min     int    `json:"min,omitempty"`
	Max     int    `json:"max,omitempty"`
	Version string `json:"version,omitempty"`
	// Restarting is set in the answer to hello while the service finishes its runs before it restarts after an
	// update; it refuses test.run then.
	Restarting bool `json:"restarting,omitempty"`
	// Instance answers hello since version 5: the random ID of the data directory of the service, by which a client
	// knows the host of a run again.
	Instance string `json:"instance,omitempty"`
	// Run is a run with the fields of `qargus test run --output json`, for queued, started, ended and run.
	Run json.RawMessage `json:"run,omitempty"`
	// Open is set for run as an answer to test.show while the run, or the repeat of it, goes on.
	Open bool `json:"open,omitempty"`
	// Failures names failed tests of the run, for ended and run since version 5.
	Failures []results.Failure `json:"failures,omitempty"`
	// Runs is a list of runs as the command line prints it, for runs.
	Runs json.RawMessage `json:"runs,omitempty"`
	// Text is a line of the log with its newline; a long line comes in parts.
	Text string `json:"text,omitempty"`
	// Files are a part of the files of a run, for files.
	Files []File `json:"files,omitempty"`
	// Data is a part of a file, for data.
	Data []byte `json:"data,omitempty"`
	// Size is the number of bytes of the file, and Sum its SHA-256 in hex, for the done of test.fetch. For the done of
	// test.files, Count and Size are the files left out as their names are no valid text.
	Size  int64  `json:"size,omitempty"`
	Sum   string `json:"sum,omitempty"`
	Count int    `json:"count,omitempty"`
	Error *Error `json:"error,omitempty"`
}

// File is a file of a run: its path below the folder with "/", and its size.
type File struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// Error is the error of a request, with a stable code and the next step for the person or agent.
type Error struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	NextStep string `json:"next_step,omitempty"`
}

func (e *Error) Error() string {
	if e.NextStep == "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s; %s", e.Code, e.Message, e.NextStep)
}

// Dir is the runtime directory of the service: qatlas-argus under $XDG_RUNTIME_DIR, else run under the data
// directory.
func Dir() (string, error) {
	if d := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(d) {
		return filepath.Join(d, "qatlas-argus"), nil
	}
	d, err := core.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "run"), nil
}

// SocketPath is the socket of the service in Dir.
func SocketPath() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "serve.sock"), nil
}
