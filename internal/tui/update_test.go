package tui

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/selfupdate"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-argus/internal/releasefake"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// found is a rig on v0.1.0 that has seen the release v0.1.1.
func found(t *testing.T) *rig {
	t.Helper()
	signer := releasefake.NewSigner(t)
	r := newRig(t, "v0.1.0", signer, signer, "v0.1.1", "v0.1.0")
	settle(r.m, r.m.updateBackground())
	return r
}

// clickMark clicks the mark of the header that holds text and returns what the click starts.
func clickMark(t *testing.T, m *model, text string) tea.Cmd {
	t.Helper()
	line := strings.Split(screen(m), "\n")[0]
	i := strings.Index(line, text)
	if i < 0 {
		t.Fatalf("no %q in the header:\n%s", text, screen(m))
	}
	_, cmd := m.Update(tea.MouseClickMsg{X: len([]rune(line[:i])), Y: 0, Button: tea.MouseLeft})
	return cmd
}

func TestTheHeaderShowsANewerReleaseAndNothingOtherwise(t *testing.T) {
	r := found(t)
	wantScreen(t, r.m, "Update v0.1.0 → v0.1.1")
	if r.srv.Requests() == 0 {
		t.Fatal("no request went to the release server")
	}
	signer := releasefake.NewSigner(t)
	same := newRig(t, "v0.1.1", signer, signer, "v0.1.1")
	settle(same.m, same.m.updateBackground())
	if got := screen(same.m); strings.Contains(got, "Update v") || same.srv.Requests() == 0 {
		t.Fatalf("requests %d, header:\n%s", same.srv.Requests(), got)
	}
}

func TestNothingIsSentWithTheSwitchOffOrInADevelopmentBuild(t *testing.T) {
	signer := releasefake.NewSigner(t)
	for name, set := range map[string]func(*rig){
		"switch off":        func(r *rig) { r.m.prefs.ReleaseCheck = false },
		"development build": func(r *rig) { r.m.upd.updater = r.updater(t, "dev", r.srv.API()) },
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, "v0.1.0", signer, signer, "v0.1.1")
			set(r)
			settle(r.m, r.m.updateBackground())
			settle(r.m, r.m.updateBackground())
			act(r.m, "U")
			if r.m.projects.dialog != nil || r.m.toast.Kind != kit.MessageWarning {
				t.Fatalf("the key did not name its reason: %+v", r.m.toast)
			}
			runCommand(r.m, "update")
			settle(r.m, r.m.updateAction())
			if n := r.srv.Requests(); n != 0 {
				t.Fatalf("%d requests went out", n)
			}
		})
	}
}

// switchCheckOn takes the value on, the first of its list, and returns the command that asks for.
func switchCheckOn(t *testing.T, m *model) tea.Cmd {
	t.Helper()
	focusField(t, m, fieldRelease)
	pressKey(m, tea.KeyEnter)
	pressKey(m, tea.KeyUp)
	return upd(m, tea.KeyPressMsg{Code: tea.KeyEnter})
}

func TestSwitchingTheCheckOffHidesTheMarkAndOnChecksAgain(t *testing.T) {
	r := found(t)
	before := r.srv.Requests()
	openSettings(r.m, tabGeneral, kit.ZoneRows)
	choose(t, r.m, fieldRelease, choiceOff)
	if strings.Contains(screen(r.m), "Update v0.1.0 → v0.1.1") || r.m.prefs.ReleaseCheck {
		t.Fatalf("the mark stays with the switch off:\n%s", screen(r.m))
	}
	// the last check is younger than a day, so switching on asks nothing and shows what is known
	settle(r.m, switchCheckOn(t, r.m))
	if n := r.srv.Requests(); n != before || !strings.Contains(screen(r.m), "Update v0.1.0 → v0.1.1") {
		t.Fatalf("requests %d, want %d:\n%s", n, before, screen(r.m))
	}
	r.m.upd.last = time.Now().Add(-25 * time.Hour)
	choose(t, r.m, fieldRelease, choiceOff)
	settle(r.m, switchCheckOn(t, r.m))
	if r.srv.Requests() <= before {
		t.Fatal("switching on after a day did not check")
	}
}

func TestACheckHappensAtMostOnceADay(t *testing.T) {
	r := found(t)
	n := r.srv.Requests()
	settle(r.m, r.m.updateBackground())
	// the tick of the next day also arms the one after it, which waits a day; only the decision is looked at
	r.m.Update(updateTickMsg{})
	if r.srv.Requests() != n || r.m.upd.checking {
		t.Fatal("a second check came within a day")
	}
	r.m.upd.last = time.Now().Add(-25 * time.Hour)
	if _, cmd := r.m.Update(updateTickMsg{}); cmd == nil || !r.m.upd.checking {
		t.Fatal("no check after a day")
	}
}

func TestAnErrorOfTheBackgroundIsSilentAndOneOfThePersonIsNamed(t *testing.T) {
	signer := releasefake.NewSigner(t)
	r := newRig(t, "v0.1.0", signer, signer)
	r.m.upd.updater = r.updater(t, "v0.1.0", "http://127.0.0.1:1/repos/example/qargus")
	settle(r.m, r.m.updateBackground())
	if r.m.toast.Text != "" || r.m.upd.latest != "" {
		t.Fatalf("the background said %+v", r.m.toast)
	}
	act(r.m, "U")
	if r.m.toast.Kind != kit.MessageError {
		t.Fatalf("the person was told %+v", r.m.toast)
	}
}

func TestAHangingServerHoldsNeitherTheKeysNorTheEnd(t *testing.T) {
	signer := releasefake.NewSigner(t)
	r := newRig(t, "v0.1.0", signer, signer)
	r.m.upd.updater = r.updater(t, "v0.1.0", hangingAPI(t))
	r.m.upd.timeout = testwait.Scaled(300 * time.Millisecond)
	background := runInBackground(r.m.updateBackground())
	press(r.m, "?")
	if helpOf(r.m) == nil {
		t.Fatal("the keys wait for the check")
	}
	if msg, ok := within(t, "the time limit", background).(updateCheckedMsg); !ok || msg.err == nil {
		t.Fatalf("the check of a hanging server ended with %+v", msg)
	}
	// the end of the interface cancels a check that has no limit in sight
	r.m.upd.timeout = time.Hour
	asked := runInBackground(r.m.upd.checkCmd(true))
	closed := make(chan struct{})
	go func() { _ = r.m.close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatal("closing waits for the hanging server")
	}
	if msg := within(t, "the cancelled check", asked).(updateCheckedMsg); msg.err == nil {
		t.Fatal("the check did not end with an error")
	}
}

// askToInstall clicks the mark and lets the check run until the question is open.
func askToInstall(t *testing.T, r *rig) {
	t.Helper()
	settle(r.m, clickMark(t, r.m, "Update v0.1.0 → v0.1.1"))
	wantScreen(t, r.m, "Update qargus from v0.1.0 to v0.1.1?", "A service that is set up")
}

func TestAnInstallationEndsWithTheServiceToldAndAnOfferToQuit(t *testing.T) {
	r := found(t)
	askToInstall(t, r)
	_, install := r.m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if !r.m.upd.installing || !strings.Contains(screen(r.m), "Installing v0.1.1") {
		t.Fatalf("no installation under way:\n%s", screen(r.m))
	}
	if _, second := r.m.Update(tea.KeyPressMsg{Code: 'U', Text: "U"}); second != nil {
		t.Fatal("a second installation started while the first runs")
	}
	settle(r.m, install)
	service, asked := "No service of this device", 0
	if runtime.GOOS == "linux" {
		service, asked = "Stop it and start it", 1
	}
	wantScreen(t, r.m, "qargus v0.1.1 is installed", "still runs the old version", service, "Quit", "Close")
	if got := r.steps(t); got != "update migrate v0.1.0\n" || int(r.asked.Load()) != asked {
		t.Fatalf("transition step %q, service asked %d times, want %d", got, r.asked.Load(), asked)
	}
	press(r.m, "esc")
	wantScreen(t, r.m, "Restart needed")
	n := r.srv.Requests()
	act(r.m, "U")
	wantScreen(t, r.m, "qargus v0.1.1 is installed")
	_, quit := r.m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if r.srv.Requests() != n || quit == nil {
		t.Fatalf("the action installed again or Quit did not quit: %d requests", r.srv.Requests())
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatal("Quit did not end the program")
	}
}

func TestAWrongSignatureIsRefusedFromTheInterfaceAndChangesNothing(t *testing.T) {
	r := newRig(t, "v0.1.0", releasefake.NewSigner(t), releasefake.NewSigner(t), "v0.1.1")
	settle(r.m, r.m.updateBackground())
	before, err := os.ReadFile(r.exe)
	if err != nil {
		t.Fatal(err)
	}
	askToInstall(t, r)
	_, install := r.m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	settle(r.m, install)
	after, _ := os.ReadFile(r.exe)
	if string(before) != string(after) || r.steps(t) != "" || r.m.upd.done != nil || r.asked.Load() != 0 {
		t.Fatal("an unverified release changed the installation")
	}
	if r.m.toast.Kind != kit.MessageError || !strings.Contains(r.m.toast.Text, "unchanged") {
		t.Fatalf("the failure was not named: %+v", r.m.toast)
	}
}

func TestQuittingWaitsForAnInstallationThatHasBegun(t *testing.T) {
	r := found(t)
	askToInstall(t, r)
	t.Setenv(updateProgramEnv, "slow")
	_, install := r.m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	installed := runInBackground(install)
	testwait.Until(t, 10*time.Second, "the transition step to begin", func() bool { return r.steps(t) != "" })
	if err := r.m.close(); err != nil {
		t.Fatal(err)
	}
	// closing returned, so the step the new program runs after the files were replaced is through
	if got := r.steps(t); got != "update migrate v0.1.0\nfinished\n" {
		t.Fatalf("closing did not wait for the installation: %q", got)
	}
	if msg := within(t, "the end of the installation", installed).(updateInstalledMsg); msg.err != nil {
		t.Fatalf("the installation was cut short: %v", msg.err)
	}
}

func TestQuittingEndsAlsoWhereTheProgramDropsTheCommand(t *testing.T) {
	r := found(t)
	askToInstall(t, r)
	r.m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	closed := make(chan error, 1)
	go func() { closed <- r.m.close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatal("closing waits for a command that never runs")
	}
}

func TestTheCommandUpdateAsksLikeTheKeyAndNamesWhyItCannot(t *testing.T) {
	r := found(t)
	runCommand(r.m, "update")
	wantScreen(t, r.m, "Update qargus from v0.1.0 to v0.1.1?")
	press(r.m, "esc")
	r.m.prefs.ReleaseCheck = false
	press(r.m, ":")
	typeLine(r.m, "update")
	r.m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if r.m.commandLine() == nil || !contains(screen(r.m), "Checking for updates is switched off") {
		t.Fatalf("the line did not name the reason:\n%s", screen(r.m))
	}
}

func TestAResultDoesNotReplaceAnotherDialog(t *testing.T) {
	r := found(t)
	press(r.m, "n")
	open := r.m.projects.dialog
	if open == nil {
		t.Fatal("no dialog to protect")
	}
	target := selfupdate.Target{Entry: selfupdate.Entry{Version: "v0.1.1"}}
	r.m.Update(updateCheckedMsg{byPerson: true, res: selfupdate.Result{Latest: "v0.1.1", UpdateAvailable: true}, target: target,
		cons: selfupdate.Consequences{Version: "v0.1.1"}})
	r.m.Update(updateInstalledMsg{version: "v0.1.1"})
	if r.m.projects.dialog != open || r.m.upd.dialog != noUpdateDialog {
		t.Fatal("an update dialog replaced the open one")
	}
	press(r.m, "esc")
	wantScreen(t, r.m, "Restart needed")
}

func TestAnExistingSettingsFileWithoutTheKeyChecksForUpdates(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(uiprefs.Path(dir), []byte("theme: terminal\nlanguage: deutsch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m := reopen(t, dir); !m.prefs.ReleaseCheck {
		t.Fatal("a file without release_check counts as off")
	}
	if err := os.WriteFile(uiprefs.Path(dir), []byte("release_check: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m := reopen(t, dir); m.prefs.ReleaseCheck {
		t.Fatal("release_check: false is ignored")
	}
}
