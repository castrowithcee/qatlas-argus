package tui

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// checkGolden compares the screen of m, without escape sequences, with the golden file name.
func checkGolden(t *testing.T, name string, m *model) {
	t.Helper()
	got := ansi.Strip(m.view) + "\n"
	golden := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the screen differs from %s:\ngot:\n%s\nwant:\n%s", golden, got, want)
	}
}

func TestGoldenScreens(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := newStartModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.refresh()
		checkGolden(t, "start."+lang.code+".golden", m)
		press(m, "?")
		checkGolden(t, "help."+lang.code+".golden", m)
	}
}
