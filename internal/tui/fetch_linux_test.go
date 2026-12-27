//go:build linux

package tui

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// onFetch is the area Tests with the ended run of the fake marked, which left a file there.
func onFetch(t *testing.T) (*model, *hostFake) {
	t.Helper()
	m, f, h, _ := onFake(t)
	f.files = map[string]string{"shot.png": "pixels"}
	settle(m, m.startCatchUp(h))
	m.setArea(areaTests)
	m.zone = kit.ZoneRows
	return m, f
}

func TestFetchOfTheFilesOfARunOnAHost(t *testing.T) {
	m, f := onFetch(t)
	f.release = make(chan struct{})
	m.Update(nil)
	if got := screen(m); !strings.Contains(got, "On host:  1 files, 6 B, not fetched yet") || !m.can(actFetch) {
		t.Fatalf("before:\n%s", got)
	}
	if f.saw(protocol.CmdFiles) || f.saw(protocol.CmdFetch) {
		t.Fatal("files were asked for without the action")
	}
	cmd := m.run(actFetch)
	m.Update(nil)
	if got := screen(m); cmd == nil || m.can(actFetch) || m.run(actFetch) != nil || !strings.Contains(got, "being fetched") {
		t.Fatalf("while fetching:\n%s", got)
	}
	close(f.release)
	settle(m, cmd)
	m.run(actEnter)
	m.Update(nil)
	got := screen(m)
	if m.can(actFetch) || !strings.Contains(got, "1 files, 6 B, fetched") || !strings.Contains(got, "shot.png (6 B)") ||
		!strings.Contains(flat(m), "1 fetched (6 B)") {
		t.Fatalf("after:\n%s", got)
	}
}

func TestFetchFromAHostThatIsGoneSaysSo(t *testing.T) {
	m, f := onFetch(t)
	if err := os.Remove(f.path); err != nil {
		t.Fatal(err)
	}
	settle(m, m.run(actFetch))
	m.Update(nil)
	if !strings.Contains(m.toast.Text, "cannot be reached") || !m.can(actFetch) {
		t.Fatalf("toast %q", m.toast.Text)
	}
}

func TestQuittingCancelsARunningFetch(t *testing.T) {
	m, f := onFetch(t)
	f.release = make(chan struct{})
	defer close(f.release)
	r, _ := m.markedRun()
	if m.run(actFetch) == nil {
		t.Fatal("no fetch started")
	}
	part := filepath.Join(m.store.Dir(), "host-runs", r.ID+".part")
	testwait.Until(t, 10*time.Second, "the first bytes to arrive", func() bool {
		info, err := os.Stat(part)
		return err == nil && info.Size() > 0
	})
	var closed atomic.Bool
	go func() {
		_ = m.close()
		closed.Store(true)
	}()
	testwait.Until(t, 10*time.Second, "quitting to end the fetch", closed.Load)
	if _, err := os.Stat(filepath.Join(m.store.RunFilesDir(r.ID), "shot.png")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("half a file under its name: %v", err)
	}
}
