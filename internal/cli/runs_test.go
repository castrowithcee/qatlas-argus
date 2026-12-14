package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

func decodeRows(t *testing.T, out string) []map[string]any {
	t.Helper()
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("rows %q: %v", out, err)
	}
	return rows
}

func twoRuns(t *testing.T) []map[string]any {
	t.Helper()
	makeProject(t)
	run(t, "test", "run", "shop", "green")
	run(t, "test", "run", "shop", "red")
	_, out, _ := run(t, "--output", "json", "test", "history", "shop")
	return decodeRows(t, out)
}

func TestHistory(t *testing.T) {
	rows := twoRuns(t)
	if len(rows) != 2 || rows[0]["recipe"] != "red" || rows[0]["state"] != "failed" || rows[0]["exit_code"] != 2.0 ||
		rows[1]["state"] != "passed" || rows[1]["duration_ms"] == nil {
		t.Fatalf("history: %v", rows)
	}
	if _, out, _ := run(t, "--output", "json", "test", "history", "--recipe", "green"); len(decodeRows(t, out)) != 1 {
		t.Fatalf("recipe filter: %q", out)
	}
	if _, out, _ := run(t, "--output", "json", "test", "history", "--limit", "1"); len(decodeRows(t, out)) != 1 {
		t.Fatalf("limit: %q", out)
	}
	if code, _, _ := run(t, "test", "history", "--limit", "0"); code != 2 {
		t.Fatalf("limit 0: code %d", code)
	}
	if code, _, errOut := run(t, "test", "history", "nope"); code != 1 || !strings.Contains(errOut, "not-found") {
		t.Fatalf("unknown project: code %d, err %q", code, errOut)
	}
}

func TestLog(t *testing.T) {
	rows := twoRuns(t)
	if code, out, _ := run(t, "test", "log", rows[1]["id"].(string)); code != 0 || out != "all good\n" {
		t.Fatalf("log: code %d, out %q", code, out)
	}
	if code, out, _ := run(t, "test", "log", "--tail", "1", rows[0]["id"].(string)); code != 0 || strings.Count(out, "\n") != 1 || !strings.Contains(out, "make:") {
		t.Fatalf("tail: code %d, out %q", code, out)
	}
	if code, _, errOut := run(t, "test", "log", "nope"); code != 1 || !strings.Contains(errOut, "not-found") {
		t.Fatalf("unknown run: code %d, err %q", code, errOut)
	}
}

func TestStatusAndFollowOfRunningTest(t *testing.T) {
	makeProject(t)
	if _, out, _ := run(t, "--output", "json", "test", "status"); len(decodeRows(t, out)) != 0 {
		t.Fatalf("status of an idle machine: %q", out)
	}
	id, done := startSlow(t)
	_, out, _ := run(t, "--output", "json", "test", "status")
	rows := decodeRows(t, out)
	if len(rows) != 1 || rows[0]["id"] != id || rows[0]["project"] != "shop" || rows[0]["state"] != "running" ||
		rows[0]["exit_code"] != nil {
		t.Fatalf("status: %q", out)
	}
	followed := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		Run([]string{"test", "log", "--follow", id}, &buf, &bytes.Buffer{})
		followed <- buf.String()
	}()
	// Following must not end while the run lives.
	select {
	case got := <-followed:
		t.Fatalf("follow ended early: %q", got)
	case <-time.After(testwait.Scaled(500 * time.Millisecond)):
	}
	run(t, "test", "cancel", id)
	waitExit(t, done)
	select {
	case <-followed:
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatal("follow did not end with the run")
	}
}
