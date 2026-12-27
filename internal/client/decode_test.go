package client

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func TestDecodeRunsReadsStatusAndQueueEntries(t *testing.T) {
	raw := json.RawMessage(`[
	 {"id":"a1","project":"shop","recipe":"check","runner":"just","state":"failed","exit_code":1,
	  "started":"2026-01-02T03:04:05Z","ended":"2026-01-02T03:05:00Z","log":"/x/a1.log","commit":"0123456789abcdef","reason":"timeout","origin":"poll"},
	 {"position":2,"id":"a2","project":"blog","recipe":"build","state":"queued","since":"2026-01-02T03:06:00Z"}]`)
	list, err := DecodeRuns(raw)
	if err != nil || len(list) != 2 {
		t.Fatalf("%v, %v", list, err)
	}
	a, b := list[0], list[1]
	if a.State != runs.Failed || *a.ExitCode != 1 || a.Commit != "0123456789abcdef" || a.Ended.IsZero() || a.Reason != "timeout" ||
		a.Origin != runs.OriginPoll {
		t.Fatalf("status entry: %+v", a)
	}
	if b.State != runs.Queued || b.Position != 2 || b.Started.IsZero() || b.ExitCode != nil {
		t.Fatalf("queue entry: %+v", b)
	}
}

func TestDecodeRunReadsTheTarget(t *testing.T) {
	r, err := DecodeRun(json.RawMessage(`{"id":"a1","started":"2026-01-02T03:04:05Z","target_branch":"main","target_commit":"fedcba9876543210"}`))
	if err != nil || r.TargetBranch != "main" || r.TargetCommit != "fedcba9876543210" {
		t.Fatalf("%+v, err %v", r, err)
	}
}

func TestDecodeRunKeepsUnknownArgumentsApart(t *testing.T) {
	for args, want := range map[string][]string{``: nil, `"args":null,`: nil, `"args":[],`: {}, `"args":["a b"],`: {"a b"}} {
		r, err := DecodeRun(json.RawMessage(`{"id":"a1",` + args + `"started":"2026-01-02T03:04:05Z"}`))
		if err != nil || !reflect.DeepEqual(r.Args, want) {
			t.Errorf("%s: %#v, err %v", args, r.Args, err)
		}
	}
}

func TestDecodeRunRefusesWhatIsNotARun(t *testing.T) {
	for _, raw := range []string{`"x"`, `{"id":"a","started":"yesterday"}`, `{"id":"a"}`} {
		if _, err := DecodeRun(json.RawMessage(raw)); err == nil {
			t.Errorf("%s: no error", raw)
		}
	}
}

func TestDecodeRunReadsTheRepeat(t *testing.T) {
	r, err := DecodeRun(json.RawMessage(`{"id":"a1","started":"2026-01-02T03:04:05Z","repeat_of":"a0","repeat":"a2","repeat_state":"passed"}`))
	if err != nil || r.RepeatOf != "a0" || r.Repeat != "a2" || r.RepeatState != runs.Passed {
		t.Fatalf("%+v, err %v", r, err)
	}
}
