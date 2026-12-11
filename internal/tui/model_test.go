package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/archtest"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// The size of every test screen; goldens never depend on the real terminal.
const (
	testWidth  = 80
	testHeight = 24
)

// newTestModel builds a model on a temporary folder, without colour, sized once. It never reads the home.
func newTestModel(t *testing.T) *model {
	t.Helper()
	m, err := newModel(t.TempDir(), kit.ProfileNone, kit.CharsetUnicode)
	if err != nil {
		t.Fatal(err)
	}
	m.Update(tea.WindowSizeMsg{Width: testWidth, Height: testHeight})
	return m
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

func TestAreasOpenByDigitAndStep(t *testing.T) {
	m := newTestModel(t)
	press(m, "3")
	if m.area != "code" {
		t.Fatalf("area %q after 3", m.area)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if m.area != "projects" {
		t.Fatalf("area %q after right from the last", m.area)
	}
	if !strings.Contains(m.view, "No projects yet.") {
		t.Fatalf("the empty view is missing:\n%s", m.view)
	}
}

func TestSettingsAreKeptPerDevice(t *testing.T) {
	dir := t.TempDir()
	m, err := newModel(dir, kit.ProfileNone, kit.CharsetUnicode)
	if err != nil {
		t.Fatal(err)
	}
	m.Update(tea.WindowSizeMsg{Width: testWidth, Height: testHeight})
	press(m, "l")
	press(m, "t")
	if !strings.Contains(m.view, "Noch keine Projekte.") {
		t.Fatalf("the screen is not German:\n%s", m.view)
	}
	again, err := newModel(dir, kit.ProfileNone, kit.CharsetUnicode)
	if err != nil {
		t.Fatal(err)
	}
	if again.prefs.Language != uiprefs.LanguageGerman || again.prefs.Theme != m.prefs.Theme || again.prefs.Theme == kit.ThemeTerminal {
		t.Fatalf("the settings were not kept: %+v", again.prefs)
	}
	if _, err := os.Stat(filepath.Join(dir, uiprefs.FileName)); err != nil {
		t.Fatal(err)
	}
}

func TestHelpOpensAndCloses(t *testing.T) {
	m := newTestModel(t)
	press(m, "?")
	if m.help == nil || !strings.Contains(ansi.Strip(m.view), "Areas") {
		t.Fatalf("the help did not open:\n%s", m.view)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.help != nil {
		t.Fatal("back did not close the help")
	}
}

func TestDataDirOverride(t *testing.T) {
	t.Setenv("QARGUS_DATA_DIR", "/example/argus")
	if dir, err := dataDir(); err != nil || dir != "/example/argus" {
		t.Fatalf("dir %q, err %v", dir, err)
	}
	t.Setenv("QARGUS_DATA_DIR", "")
	t.Setenv("HOME", "/example/home")
	t.Setenv("USERPROFILE", "/example/home")
	if dir, err := dataDir(); err != nil || dir != filepath.Join("/example/home", ".qatlas", "argus") {
		t.Fatalf("dir %q, err %v", dir, err)
	}
}
