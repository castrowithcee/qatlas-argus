package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/archtest"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The size of every test screen; goldens never depend on the real terminal.
const (
	testWidth  = 80
	testHeight = 24
)

// newTestModel builds a model on the area Projects, where most tests begin.
func newTestModel(t *testing.T) *model {
	t.Helper()
	m := newStartModel(t)
	m.setArea(areaProjects)
	m.refresh()
	return m
}

// newStartModel builds a model as the interface starts, on a temporary folder, without colour, sized once. It never
// reads the home.
func newStartModel(t *testing.T) *model {
	t.Helper()
	dir := t.TempDir()
	copyEmptyStore(t, dir)
	m, err := newModel(dir, kit.ProfileNone, kit.CharsetUnicode)
	if err != nil {
		t.Fatal(err)
	}
	standStill(m)
	// Windows cannot remove the temporary folder while the database is open.
	t.Cleanup(func() { _ = m.close() })
	m.Update(tea.WindowSizeMsg{Width: testWidth, Height: testHeight})
	return m
}

// emptyStore is the content of a data directory whose database is new and has no projects. Running every migration
// for each model would take most of the time of these tests; internal/core tests the migrations.
var emptyStore = sync.OnceValues(func() (files map[string][]byte, err error) {
	dir, err := os.MkdirTemp("", "qargus-empty-store")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	s, err := core.OpenStoreAt(dir)
	if err != nil {
		return nil, err
	}
	if err := s.Close(); err != nil {
		return nil, err
	}
	return readFiles(dir)
})

// readFiles is the content of the files in dir by name.
func readFiles(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, e := range entries {
		if files[e.Name()], err = os.ReadFile(filepath.Join(dir, e.Name())); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// copyEmptyStore puts a new database into dir.
func copyEmptyStore(t *testing.T, dir string) {
	t.Helper()
	files, err := emptyStore()
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// standStill stops the clock of the toasts and the double click, and the ticks of the toasts, so no test waits for them.
func standStill(m *model) {
	at := time.Now()
	m.now, m.toasting = func() time.Time { return at }, true
	m.doctorHost = inventedDevice() // no test checks the real machine
}

// pass moves the clock on.
func pass(m *model, d time.Duration) {
	at := m.now().Add(d)
	m.now = func() time.Time { return at }
}

// helpOf, menuOf and actionsOf are what stands on top of the screen, nil where that is something else.
func helpOf(m *model) *kit.Help              { return topOf[kit.Help](m) }
func menuOf(m *model) *kit.PathNav           { return topOf[kit.PathNav](m) }
func actionsOf(m *model) *kit.ActionOverview { return topOf[kit.ActionOverview](m) }

func topOf[T any](m *model) *T {
	top, _ := m.windows.Top().(*T)
	return top
}

func press(m *model, key string) {
	m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
}

func TestCatalogIsComplete(t *testing.T) {
	if err := archtest.CheckCatalog(os.DirFS("."), ".", catalog()); err != nil {
		t.Fatal(err)
	}
}

func TestFramePassesChecks(t *testing.T) {
	spec := newTestModel(t).frameSpec()
	if err := kit.CheckFrame(spec); err != nil {
		t.Fatal(err)
	}
}

func TestHelpOpensAndCloses(t *testing.T) {
	m := newTestModel(t)
	press(m, "?")
	if helpOf(m) == nil || !strings.Contains(ansi.Strip(m.view), "The list of your projects") {
		t.Fatalf("the help did not open:\n%s", m.view)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if helpOf(m) != nil {
		t.Fatal("back did not close the help")
	}
}
