package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
)

func TestRetentionShowAndSet(t *testing.T) {
	setup(t)
	code, out, errOut := run(t, "--output", "json", "retention", "show")
	if code != 0 || !strings.Contains(out, `"log_days":14`) || !strings.Contains(out, `"history_days":90`) || !strings.Contains(out, `"cache_days":30`) || !strings.Contains(out, `"changed":""`) {
		t.Fatalf("show: code %d, out %q, err %q", code, out, errOut)
	}
	if code, out, _ = run(t, "--output", "json", "retention", "set", "--logs", "3"); code != 0 || !strings.Contains(out, `"log_days":3`) || !strings.Contains(out, `"changed":"logs"`) {
		t.Fatalf("set: code %d, out %q", code, out)
	}
	if code, out, _ = run(t, "--output", "json", "retention", "set", "--logs", "default", "--history", "30"); code != 0 || !strings.Contains(out, `"changed":"history"`) {
		t.Fatalf("set default: code %d, out %q", code, out)
	}
	for _, args := range [][]string{{"retention", "set"}, {"retention", "set", "--logs", "0"}, {"retention", "set", "--history", "soon"}} {
		if code, _, _ := run(t, args...); code == 0 {
			t.Errorf("%v: accepted", args)
		}
	}
}

func TestPruneDeletesOldLogsAndKeepsTheLatestWithItsLog(t *testing.T) {
	makeProject(t)
	run(t, "test", "run", "shop", "green")
	run(t, "test", "run", "shop", "green")
	_, out, _ := run(t, "--output", "json", "test", "history", "shop")
	rows := decodeRows(t, out) // newest first
	newest, oldest := rows[0]["id"].(string), rows[1]["id"].(string)
	// Past the period of logs, not past that of the history: the run stays, without its log.
	t.Setenv(cleanNowEnv, time.Now().Add(20*24*time.Hour).Format(time.RFC3339))
	code, out, errOut := run(t, "--output", "json", "retention", "prune")
	if code != 0 || !strings.Contains(out, `"logs":1`) || !strings.Contains(out, `"runs":0`) || !strings.Contains(out, `"freed_bytes":`) || !strings.Contains(out, `"skipped":0`) {
		t.Fatalf("prune: code %d, out %q, err %q", code, out, errOut)
	}
	if code, out, _ = run(t, "test", "log", newest); code != 0 || out != "all good\n" {
		t.Fatalf("the latest run lost its log: code %d, out %q", code, out)
	}
	if code, _, errOut = run(t, "test", "log", oldest); code != 1 || !strings.Contains(errOut, "deleted after its retention period") || strings.Contains(errOut, "no such file") {
		t.Fatalf("log of a deleted run: code %d, err %q", code, errOut)
	}
	t.Setenv(cleanNowEnv, "tomorrow")
	if code, _, _ = run(t, "retention", "prune"); code != 2 && code != 1 {
		t.Fatalf("a wrong time: code %d", code)
	}
}

func TestLogOfARunWhoseFileWasDeletedSaysSo(t *testing.T) {
	makeProject(t)
	run(t, "test", "run", "shop", "green")
	_, out, _ := run(t, "--output", "json", "test", "history", "shop")
	row := decodeRows(t, out)[0]
	if err := os.Remove(row["log"].(string)); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"test", "log", row["id"].(string)}, {"test", "log", "--tail", "2", row["id"].(string)}} {
		if code, _, errOut := run(t, args...); code != 1 || !strings.Contains(errOut, "deleted after its retention period") {
			t.Errorf("%v: code %d, err %q", args, code, errOut)
		}
	}
}

func TestATestRunCleansUpAtMostOnceADay(t *testing.T) {
	makeProject(t)
	ctx := context.Background()
	lastRun := func() int64 {
		s, err := core.OpenStore()
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		at, ok, err := retention.LastRun(ctx, s)
		if err != nil || !ok {
			t.Fatalf("no clean-up noted: %v", err)
		}
		return at.Unix()
	}
	run(t, "test", "run", "shop", "green")
	first := lastRun()
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	// Move the note one hour back: a second run must leave it, as less than a day has passed.
	if _, err := s.SQL().Exec(`UPDATE retention SET value = value - 3600 WHERE name = 'last_run'`); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	run(t, "test", "run", "shop", "green")
	if got := lastRun(); got != first-3600 {
		t.Fatalf("the second run cleaned up again: %d, want %d", got, first-3600)
	}
}

func TestPruneCacheEmptiesOnlyTheCacheOfTheProject(t *testing.T) {
	makeProject(t)
	run(t, "test", "run", "shop", "green")
	s, err := core.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(s.CacheDir(p.ID), "f")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if code, out, errOut := run(t, "--output", "json", "retention", "prune", "--cache", "shop"); code != 0 || !strings.Contains(out, `"caches":1`) || !strings.Contains(out, `"logs":0`) {
		t.Fatalf("prune --cache: code %d, out %q, err %q", code, out, errOut)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("the cache was not emptied: %v", err)
	}
	if code, _, _ := run(t, "retention", "prune", "--cache", "nothing"); code == 0 {
		t.Fatal("an unknown project was accepted")
	}
}

func TestRetentionShowsTheSpaceTakenAndTheSizeLimitOfFiles(t *testing.T) {
	makeProject(t)
	run(t, "test", "run", "shop", "green")
	code, out, errOut := run(t, "--output", "json", "retention", "show")
	for _, field := range []string{`"files_mb":200`, `"used_logs_bytes":`, `"used_files_bytes":`, `"used_caches_bytes":`, `"used_repos_bytes":`, `"used_database_bytes":`, `"used_total_bytes":`} {
		if code != 0 || !strings.Contains(out, field) {
			t.Fatalf("show: %s missing, code %d, out %q, err %q", field, code, out, errOut)
		}
	}
	if code, out, errOut = run(t, "retention", "show"); code != 0 || !strings.Contains(out, "USED_TOTAL") {
		t.Fatalf("show as text: code %d, out %q, err %q", code, out, errOut)
	}
	if code, out, _ = run(t, "--output", "json", "retention", "set", "--files", "5"); code != 0 || !strings.Contains(out, `"files_mb":5`) {
		t.Fatalf("set: code %d, out %q", code, out)
	}
	if code, _, _ = run(t, "retention", "set", "--files", "0"); code == 0 {
		t.Fatal("0 MB accepted")
	}
}
