package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// serves reports whether the request is one for files of theRun, which the host still knows.
func (h *host) serves(req protocol.Request) bool {
	return (req.Command == protocol.CmdFiles || req.Command == protocol.CmdFetch) && req.Run == theRun && h.state != ""
}

// fileAnswer is a host's answer to test.files and test.fetch.
func (h *host) fileAnswer(req protocol.Request, send func(protocol.Message)) bool {
	h.asked = append(h.asked, req.Command)
	if req.Command == protocol.CmdFiles {
		for name, data := range h.files {
			send(protocol.Message{Type: protocol.TypeFiles, Files: []protocol.File{{Name: name, Bytes: int64(len(data))}}})
		}
		send(protocol.Message{Type: protocol.TypeDone})
		return true
	}
	data := h.files[req.File] + h.extra
	send(protocol.Message{Type: protocol.TypeData, Data: []byte(data)})
	if h.cut {
		return false
	}
	sum := sha256.Sum256([]byte(data))
	send(protocol.Message{Type: protocol.TypeDone, Size: int64(len(data)), Sum: hex.EncodeToString(sum[:])})
	return true
}

func ranOnHost(t *testing.T, h *host) (*core.Store, core.Host, runs.Run) {
	t.Helper()
	s := openStore(t)
	reg := h.serve(t, s, "ci")
	got, err := RunOnHost(context.Background(), s, reg, check, nil)
	if err != nil || got.HistoryErr != nil {
		t.Fatal(err, got.HistoryErr)
	}
	return s, reg, got.Local
}

// stored is what the entry of the run says of its files.
func stored(t *testing.T, s *core.Store, id string) runs.HostFilesState {
	t.Helper()
	r, err := runs.Get(context.Background(), s, id)
	if err != nil {
		t.Fatal(err)
	}
	return r.HostFiles
}

// tree are the files below the data directory that belong to the fetch of the run.
func tree(t *testing.T, s *core.Store) string {
	t.Helper()
	var out []string
	for _, d := range []string{"files", "host-runs"} {
		_ = filepath.WalkDir(filepath.Join(s.Dir(), d), func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() && !strings.HasSuffix(p, ".lock") {
				rel, _ := filepath.Rel(s.Dir(), p)
				out = append(out, filepath.ToSlash(rel))
			}
			return nil
		})
	}
	return strings.Join(out, " ")
}

func twoFiles() *host {
	return &host{max: 7, instance: oneInstance, state: "failed", files: map[string]string{"shots/a.png": "picture", "video": "moving"}}
}

// wantPlainFiles checks the fetched files of twoFiles: their bytes, and no right to run them.
func wantPlainFiles(t *testing.T, dir string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "shots", "a.png"))
	info, serr := os.Stat(filepath.Join(dir, "video"))
	if err != nil || serr != nil || string(b) != "picture" || info.Mode()&0o111 != 0 {
		t.Fatal(string(b), err, serr)
	}
}

func TestFilesAreFetchedOnlyOnDemand(t *testing.T) {
	h := twoFiles()
	s, _, r := ranOnHost(t, h)
	if state := stored(t, s, r.ID); state.Count != 2 || state.Bytes != 13 || state.Fetched {
		t.Fatalf("%+v", state)
	}
	if h.commands() != "test.run" || tree(t, s) != "" {
		t.Fatalf("asked %s, has %s", h.commands(), tree(t, s))
	}
	got, err := FetchFiles(context.Background(), s, r)
	if err != nil || got.Fetched != 2 || got.FetchedBytes != 13 || len(got.Omitted) != 0 || got.Dir != s.RunFilesDir(r.ID) {
		t.Fatalf("%+v, %v", got, err)
	}
	wantPlainFiles(t, got.Dir)
	if state := stored(t, s, r.ID); !state.Fetched {
		t.Fatalf("%+v", state)
	}
}

func TestFetchingAgainAndAfterTheHostRemovedTheFiles(t *testing.T) {
	h := twoFiles()
	s, _, r := ranOnHost(t, h)
	fetch := func() runs.FilesFetched {
		got, err := FetchFiles(context.Background(), s, r)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	fetch()
	if got := fetch(); got.Fetched != 0 || got.Present != 2 {
		t.Fatalf("again: %+v", got)
	}
	h.set(func() { h.files = nil })
	if got := fetch(); !got.Gone {
		t.Fatalf("gone on the host: %+v", got)
	}
	h.set(func() { h.state = "" })
	if got := fetch(); !got.Gone {
		t.Fatalf("run gone on the host: %+v", got)
	}
}

func TestBrokenFetchLeavesNoHalfFile(t *testing.T) {
	h := &host{max: 7, instance: oneInstance, state: "failed", files: map[string]string{"a": "complete"}, cut: true}
	s, _, r := ranOnHost(t, h)
	if _, err := FetchFiles(context.Background(), s, r); err == nil || tree(t, s) != "" {
		t.Fatalf("%v, has %s", err, tree(t, s))
	}
	// What a killed process left does not stand in the way.
	if err := os.WriteFile(filepath.Join(s.Dir(), "host-runs", r.ID+".part"), []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.set(func() { h.cut = false })
	if got, err := FetchFiles(context.Background(), s, r); err != nil || got.Fetched != 1 || tree(t, s) != "files/"+r.ID+"/a" {
		t.Fatalf("%+v, %v, has %s", got, err, tree(t, s))
	}
}

func TestHostThatSendsMoreThanAnnouncedIsRefused(t *testing.T) {
	h := &host{max: 7, instance: oneInstance, state: "failed", files: map[string]string{"a": "complete"}, extra: "and more"}
	s, _, r := ranOnHost(t, h)
	if _, err := FetchFiles(context.Background(), s, r); err == nil || tree(t, s) != "" {
		t.Fatalf("%v, has %s", err, tree(t, s))
	}
}

func TestNamesOfAHostileHostAreNotWritten(t *testing.T) {
	h := &host{max: 7, instance: oneInstance, state: "failed", files: map[string]string{"../escape": "1", "/abs": "2", `..\w`: "3", "nul.txt": "4",
		"a/../../b": "5", "C:x": "6", "ok": "7"}}
	s, _, r := ranOnHost(t, h)
	got, err := FetchFiles(context.Background(), s, r)
	if err != nil || got.Fetched != 1 || len(got.Omitted) != 1 || got.Omitted[0].Reason != runs.OmitUnsafeName || got.Omitted[0].Count != 6 {
		t.Fatalf("%+v, %v", got, err)
	}
	if tree(t, s) != "files/"+r.ID+"/ok" {
		t.Fatal(tree(t, s))
	}
}

func TestLimitOfThisMachineHolds(t *testing.T) {
	h := &host{max: 7, instance: oneInstance, state: "failed", files: map[string]string{"big": strings.Repeat("x", 1<<20), "small": "s"}}
	s, _, r := ranOnHost(t, h)
	if _, err := s.SQL().Exec(`INSERT INTO retention (name, value) VALUES (?, 1)`, core.SettingFiles); err != nil {
		t.Fatal(err)
	}
	got, err := FetchFiles(context.Background(), s, r)
	if err != nil || got.Fetched != 1 || len(got.Omitted) != 1 || got.Omitted[0] != (runs.Omission{Reason: runs.OmitTooLarge, Count: 1, Bytes: 1 << 20}) {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestFilesOfAnOlderHostAndOfAnotherHost(t *testing.T) {
	h := &host{max: 6, instance: oneInstance, state: "failed", files: map[string]string{"a": "1"}}
	s, reg, r := ranOnHost(t, h)
	_, err := FetchFiles(context.Background(), s, r)
	var perr *protocol.Error
	if !errors.As(err, &perr) || !strings.Contains(perr.NextStep, "qargus update") || h.commands() != "test.run" {
		t.Fatalf("%v, asked %s", err, h.commands())
	}
	h.set(func() { h.max, h.instance = 7, otherInstance })
	if _, err := FetchFiles(context.Background(), s, r); !errors.Is(err, ErrOtherHost) || h.commands() != "test.run" || reg.Name == "" {
		t.Fatalf("%v, asked %s", err, h.commands())
	}
}
