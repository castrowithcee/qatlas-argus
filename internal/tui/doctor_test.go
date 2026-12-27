package tui

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
)

// inventedDevice is a machine without just, the same on every system: it answers every check from here.
func inventedDevice() doctor.Host {
	return doctor.Host{
		GOOS: "linux",
		LookPath: func(name string) (string, error) {
			if name == "just" || name == "podman" {
				return "", errors.New("not found")
			}
			return name, nil
		},
		Output: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			switch name {
			case "docker":
				return []byte(`["name=seccomp"]`), nil
			case "loginctl":
				return []byte("Linger=yes\n"), nil
			}
			return nil, errors.New("not on this machine")
		},
		UID:         func() int { return 1000 },
		CPUs:        func() int { return 1024 },
		Memory:      func() (uint64, error) { return 1 << 40, nil },
		Free:        func(string) (uint64, error) { return 1 << 40, nil },
		Writable:    func(string) error { return nil },
		UserManager: func() bool { return false },
	}
}

func openChecks(t testing.TB, m *model) {
	m.hosts.list.Select(localItem)
	settle(m, m.openDoctor())
}

func checksModel(t *testing.T) *model {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	m := newTestModel(t)
	withHosts(t, m)
	openArea(m, areaHosts)
	return m
}

func sendKey(m *model, msg tea.KeyPressMsg) {
	_, cmd := m.Update(msg)
	settle(m, cmd)
}

var reloadKey = tea.KeyPressMsg{Code: 'R', Text: "R"}

func TestTheRowOfThisDeviceOpensTheChecksAndBackLeaves(t *testing.T) {
	m := checksModel(t)
	sendKey(m, reloadKey)
	if !m.doctorShown() || !strings.Contains(screen(m), "just is not on the search path") {
		t.Fatalf("no findings:\n%s", screen(m))
	}
	// The keys of the list of hosts and of the service do nothing while the findings show.
	for _, key := range []string{"n", "d", "u", "s"} {
		press(m, key)
		if m.windows.Active() {
			t.Fatalf("%s opened a window:\n%s", key, screen(m))
		}
	}
	// A filter takes every letter, and back clears it before it leaves the view.
	for _, key := range []string{"/", "q", "m"} {
		press(m, key)
	}
	esc := tea.KeyPressMsg{Code: tea.KeyEscape}
	sendKey(m, esc)
	if !m.doctorShown() {
		t.Fatalf("back left the view although a filter was set:\n%s", screen(m))
	}
	sendKey(m, esc)
	if m.doctorShown() || !strings.Contains(screen(m), "build1") {
		t.Fatalf("back did not leave:\n%s", screen(m))
	}
}

func TestOnlyTheRowOfThisDeviceOffersTheChecks(t *testing.T) {
	m := checksModel(t)
	if !m.can(actReload) {
		t.Fatal("the row of this device offers no check")
	}
	press(m, "down")
	sendKey(m, reloadKey)
	if m.can(actReload) || m.doctorShown() {
		t.Fatalf("a host offers the check:\n%s", screen(m))
	}
}

func TestTheCommandDoctorOpensTheChecksFromAnywhere(t *testing.T) {
	m := checksModel(t)
	m.setArea(areaProjects)
	press(m, ":")
	typeText(m, "doctor")
	sendKey(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.area != areaHosts || !m.doctorShown() {
		t.Fatalf("area %q:\n%s", m.area, screen(m))
	}
}

func TestGoldenChecks(t *testing.T) {
	for _, lang := range []struct{ code, pref string }{{"en", uiprefs.LanguageEnglish}, {"de", uiprefs.LanguageGerman}} {
		m := checksModel(t)
		m.prefs.Language = lang.pref
		if err := m.rebuildText(); err != nil {
			t.Fatal(err)
		}
		m.reloadHosts()
		openChecks(t, m)
		m.refresh()
		checkGolden(t, "doctor."+lang.code+".golden", m)
	}
}

func TestTheChecksAreTranslatedCompletely(t *testing.T) {
	verbs := regexp.MustCompile(`%[%a-z]`)
	german, english := doctorGerman(), doctor.English()
	if len(german) != len(english) {
		t.Errorf("%d German texts, %d English", len(german), len(english))
	}
	for id, text := range english {
		if got := german[id]; got == "" || !slices.Equal(verbs.FindAllString(got, -1), verbs.FindAllString(text, -1)) {
			t.Errorf("%s: %q does not fit %q", id, got, text)
		}
		if _, ok := catalog()[i18n.German][doctorText(id)]; !ok {
			t.Errorf("%s is not in the catalog", id)
		}
	}
	for id, text := range doctorTexts(i18n.German) {
		if strings.ContainsAny(text, ";–—") {
			t.Errorf("%s: %q", id, text)
		}
	}
}
