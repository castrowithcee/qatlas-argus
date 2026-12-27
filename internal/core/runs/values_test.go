package runs

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/mask"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/release"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

// vaultChild is the vault process, which the test binary doubles as too.
func vaultChild() int {
	dir, err := core.DataDir()
	if err == nil {
		err = vault.New(dir).Serve(context.Background(), vault.ServeOptions{Version: "v1.1.0", Keys: release.TrustedKeys()})
	}
	if err != nil {
		println(err.Error())
		return 1
	}
	return 0
}

// newSecret returns an invented value that no other test has.
func newSecret() string { return "invented-" + rand.Text() }

// giveValue gives every recipe a value in TEST_KEY, as the vault would.
func giveValue(t *testing.T, value string) {
	t.Helper()
	old := readValues
	readValues = func(context.Context, *core.Store, string) ([]vault.Value, error) {
		return []vault.Value{{Variable: "TEST_KEY", Secret: []byte(value)}}, nil
	}
	t.Cleanup(func() { readValues = old })
}

// wantNowhere fails if the value is in a file of the data directory, the database and the logs included.
func wantNowhere(t *testing.T, s *core.Store, value string) {
	t.Helper()
	err := filepath.WalkDir(s.Dir(), func(path string, d os.DirEntry, err error) error {
		// On Windows a file another handle has locked cannot be read; these hold no content.
		if err != nil || !d.Type().IsRegular() || filepath.Ext(path) == ".lock" || strings.HasSuffix(path, "-shm") {
			return err
		}
		b, err := os.ReadFile(path)
		if strings.Contains(string(b), value) {
			t.Errorf("the value is in %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRecipesGetTheValueAndTheLogDoesNot(t *testing.T) {
	secret := newSecret()
	giveValue(t, secret)
	t.Setenv("TEST_KEY", "from-outside")
	s := openStore(t)
	// The value is written in two pieces, once at the very end of the output, and as part of a line without an end.
	project(t, s, "make", "Makefile", "ok:\n\t@test \"$$TEST_KEY\" != from-outside && echo \"key $$TEST_KEY.\"\n"+
		"\t@printf %.12s \"$$TEST_KEY\"; sleep 1; printf %s \"$${TEST_KEY#????????????}\" >&2\n\n"+
		"down:\n\t@echo \"down $$TEST_KEY\"\n")
	if _, err := s.SetCleanupRecipe(context.Background(), "shop", "down"); err != nil {
		t.Fatal(err)
	}
	r, out := runToEnd(t, s, "ok")
	if want := "key " + mask.Marker + ".\n" + mask.Marker + "down " + mask.Marker + "\n"; r.State != Passed || out != want {
		t.Fatalf("%s: log %q, want %q", r.State, out, want)
	}
	stored, err := Get(context.Background(), s, r.ID)
	if err != nil || !slices.Equal(r.Variables, []string{"TEST_KEY"}) || !slices.Equal(stored.Variables, r.Variables) {
		t.Fatalf("variables %q, stored %q, %v", r.Variables, stored.Variables, err)
	}
	if shown := fmt.Sprint(Summary(stored, nil, FileList{}, time.Now(), false)); !strings.Contains(shown, "{variables [TEST_KEY]}") || strings.Contains(shown, secret) {
		t.Fatalf("summary %s", shown)
	}
	wantNowhere(t, s, secret)
}

func TestARunWithoutValuesHasNoVariables(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "ok:\n\t@echo fine\n")
	if r, out := runToEnd(t, s, "ok"); r.Variables != nil || out != "fine\n" || VariablesField(r, false).Value != nil {
		t.Fatalf("run %s, log %q", show(r), out)
	}
	if _, err := os.Stat(vault.New(s.Dir()).Dir()); !os.IsNotExist(err) {
		t.Fatalf("a run made a vault: %v", err)
	}
}

func TestOutputBeforeTheEndIsReadableAtOnce(t *testing.T) {
	giveValue(t, newSecret())
	s := openStore(t)
	project(t, s, "make", "Makefile", "wait:\n\t@printf 'ready? '; sleep 60\n")
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "wait"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Cancel(); _, _ = h.Wait() })
	testwait.Until(t, 10*time.Second, "the text without a line end", func() bool {
		b, _ := os.ReadFile(h.Run().Log)
		return string(b) == "ready? "
	})
}

func TestEndsAreTheSameWithValues(t *testing.T) {
	secret := newSecret()
	for _, values := range []bool{false, true} {
		for _, c := range []struct {
			recipe, reason string
			state          State
			exit           int
		}{{"bad", "", Failed, 2}, {"slow", "", Cancelled, 0}, {"slow", ReasonTimeout, Failed, 0}} {
			t.Run(fmt.Sprintf("%s %s values %v", c.recipe, c.state, values), func(t *testing.T) {
				if values {
					giveValue(t, secret)
				}
				s := openStore(t)
				project(t, s, "make", "Makefile", "bad:\n\t@echo \"key $$TEST_KEY\"; exit 3\n\nslow:\n\t@echo \"key $$TEST_KEY\"; sleep 60\n")
				if c.reason == ReasonTimeout {
					setBudget(t, s, SettingTimeout, "1s")
				}
				h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: c.recipe})
				if err != nil {
					t.Fatal(err)
				}
				if c.state == Cancelled {
					testwait.Until(t, 10*time.Second, "output", func() bool { b, _ := os.ReadFile(h.Run().Log); return len(b) > 4 })
					h.Cancel()
				}
				r, err := h.Wait()
				if err != nil || r.State != c.state || r.Reason != c.reason || c.exit != 0 && (r.ExitCode == nil || *r.ExitCode != c.exit) {
					t.Fatalf("run %s, err %v", show(r), err)
				}
				b, _ := os.ReadFile(r.Log)
				if strings.Contains(string(b), secret) || values != strings.HasPrefix(string(b), "key "+mask.Marker+"\n") {
					t.Fatalf("log %q", b)
				}
			})
		}
	}
}

func TestCancelEndsTheTreeOfARunWithValues(t *testing.T) {
	giveValue(t, newSecret())
	old := grace
	grace = 200 * time.Millisecond
	t.Cleanup(func() { grace = old })
	h, pids := startChildTree(t, openStore(t), "stubborn")
	h.Cancel()
	if r, err := h.Wait(); err != nil || r.State != Cancelled {
		t.Fatalf("run %s, err %v", show(r), err)
	}
	checkTreeEnded(t, pids)
}

// A process the recipe leaves behind holds the pipe. It must not hold up the end of the run, and writing after that
// end must not break it.
func TestAProcessLeftBehindDoesNotHoldUpTheEnd(t *testing.T) {
	secret := newSecret()
	giveValue(t, secret)
	s := openStore(t)
	project(t, s, "make", "Makefile", "leave:\n\t@(while [ ! -e go ]; do sleep 1; done; echo late; echo \"late $$TEST_KEY\"; touch done) & "+
		"i=0; while [ $$i -lt 2000 ]; do echo \"line $$i $$TEST_KEY\"; i=$$((i+1)); done; exit 3\n")
	p, err := s.FindProject(context.Background(), "shop")
	if err != nil {
		t.Fatal(err)
	}
	let := func() { _ = os.WriteFile(filepath.Join(p.Path, "go"), nil, 0o600) }
	t.Cleanup(let)
	h, err := Start(context.Background(), s, Request{Project: "shop", Recipe: "leave"})
	if err != nil {
		t.Fatal(err)
	}
	testwait.Until(t, 20*time.Second, "the end of the run", func() bool {
		select {
		case <-h.Done():
			return true
		default:
			return false
		}
	})
	r, _ := h.Wait()
	b, _ := os.ReadFile(r.Log)
	if r.State != Failed || strings.Count(string(b), mask.Marker) != 2000 || !strings.Contains(string(b), "line 1999 "+mask.Marker+"\n") {
		t.Fatalf("run %s with %d lines", show(r), strings.Count(string(b), "\n"))
	}
	if runtime.GOOS == "windows" {
		return // the end of the run ends every process of it
	}
	let()
	testwait.Until(t, 10*time.Second, "the process left behind to go on", func() bool {
		_, err := os.Stat(filepath.Join(p.Path, "done"))
		return err == nil
	})
	if after, _ := os.ReadFile(r.Log); string(after) != string(b) {
		t.Fatal("the log grew after the end of the run")
	}
}

func TestNamesOfFailedTestsHideTheValue(t *testing.T) {
	secret := newSecret()
	giveValue(t, secret)
	s := openStore(t)
	// The name is cut in the middle of the value, and the test events have one that JSON escapes.
	long := strings.Repeat("x", 190)
	project(t, s, "make", "Makefile", "junit:\n\t@printf '<testsuite name=\"a\"><testcase name=\""+long+"%s\"><failure/></testcase></testsuite>' \"$$TEST_KEY\" > out.xml\n\n"+
		"events:\n\t@rm -f out.xml; printf '{\"Action\":\"fail\",\"Package\":\"p\",\"Test\":\"Test/%s\"}\\n' \"$$TEST_KEY\"\n")
	if _, err := s.SetJUnit(context.Background(), "shop", "*.xml"); err != nil {
		t.Fatal(err)
	}
	for _, recipe := range []string{"junit", "events"} {
		r, _ := runToEnd(t, s, recipe)
		res, err := Result(context.Background(), s, r.ID)
		if err != nil || res == nil || len(res.Failures) != 1 || strings.Contains(res.Failures[0].Name, "invented") || !strings.Contains(res.Failures[0].Name, "[redacted") {
			t.Fatalf("%s: %+v, %v", recipe, res, err)
		}
	}
}

func TestTooShortValuesStillReachTheRecipe(t *testing.T) {
	giveValue(t, "1234")
	s := openStore(t)
	project(t, s, "make", "Makefile", "ok:\n\t@echo \"key $$TEST_KEY\"\n")
	if r, out := runToEnd(t, s, "ok"); out != "key 1234\n" || !slices.Equal(r.Variables, []string{"TEST_KEY"}) {
		t.Fatalf("run %s, log %q", show(r), out)
	}
}

// must ends the test on an error.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func vaultPass() []byte { return []byte("invented-passphrase") }

// realVault makes an open vault with the value in TEST_KEY for the project shop only, beside a project other.
func realVault(t *testing.T, s *core.Store, secret string) (*vault.Vault, core.Project) {
	t.Helper()
	if runtime.GOOS != "windows" {
		// Short, as a socket path has about 100 bytes.
		root, err := os.MkdirTemp("/tmp", "qr")
		must(t, err)
		t.Cleanup(func() { _ = os.RemoveAll(root) })
		t.Setenv("XDG_RUNTIME_DIR", root)
	}
	ctx := context.Background()
	project(t, s, "make", "Makefile", "ok:\n\t@test -n \"$$TEST_KEY\"\n\ndown:\n\t@echo \"down $$TEST_KEY\"\n")
	shop, err := s.FindProject(ctx, "shop")
	must(t, err)
	other := filepath.Join(t.TempDir(), "other")
	must(t, os.Mkdir(other, 0o755))
	must(t, os.WriteFile(filepath.Join(other, "Makefile"), []byte("ok:\n\t@test -z \"$$TEST_KEY\"\n"), 0o644))
	_, err = s.AddProject(ctx, other, "other")
	must(t, err)
	v := vault.New(s.Dir())
	made, err := v.Create(ctx, vaultPass(), vault.Details{Name: "key", Variable: "TEST_KEY", Projects: []string{shop.ID}}, []byte(secret), true)
	must(t, errors.Join(err, made.OpenErr))
	t.Cleanup(func() { _ = v.Lock(ctx) })
	return v, shop
}

func runOther(t *testing.T, s *core.Store) {
	t.Helper()
	h, err := Start(context.Background(), s, Request{Project: "other", Recipe: "ok"})
	must(t, err)
	if r, err := h.Wait(); err != nil || r.State != Passed || r.Variables != nil {
		t.Fatalf("the other project: %s, %v", show(r), err)
	}
}

// TestVaultOfARun goes through a real vault: only the assigned project gets the value, and while the vault is locked
// its recipes do not run: one started by hand fails, one started on its own waits, and the cleanup of a lost run stays
// noted.
func TestVaultOfARun(t *testing.T) {
	ctx, s, secret := context.Background(), openStore(t), newSecret()
	v, shop := realVault(t, s, secret)
	if r, _ := runToEnd(t, s, "ok"); r.State != Passed || !slices.Equal(r.Variables, []string{"TEST_KEY"}) {
		t.Fatalf("run %s", show(r))
	}
	runOther(t, s)

	must(t, v.Lock(ctx))
	_, err := s.SetCleanupRecipe(ctx, "shop", "down")
	must(t, err)
	log := lostRun(t, s, shop, "gone", "")
	_, err = Start(ctx, s, Request{Project: "shop", Recipe: "ok"})
	if !errors.Is(err, vault.ErrLocked) || errors.Is(err, core.ErrInvalid) || !strings.Contains(err.Error(), "shop") {
		t.Fatal(err)
	}
	oldEvery := vaultEvery
	t.Cleanup(func() { vaultEvery = oldEvery })
	vaultEvery = 20 * time.Millisecond
	waiting, err := Start(ctx, s, Request{Project: "shop", Recipe: "ok", Origin: OriginPoll})
	must(t, err)
	t.Cleanup(func() { waiting.Cancel(); _, _ = waiting.Wait() })
	runOther(t, s)
	if list, err := History(ctx, s, Filter{Project: "shop"}); err != nil || len(list) != 3 || list[0].Reason != ReasonVaultLocked {
		t.Fatalf("%d runs, %v", len(list), err)
	}
	CleanupLost(ctx, s, "")
	if cleanupPending(ctx, s, "gone") != "down" {
		t.Fatal("the cleanup ran without its value")
	}

	must(t, v.Unlock(ctx, vaultPass()))
	if r, err := waiting.Wait(); err != nil || r.State != Passed || !slices.Equal(r.Variables, []string{"TEST_KEY"}) {
		t.Fatalf("the run that waited: %s, %v", show(r), err)
	}
	CleanupLost(ctx, s, "")
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "down "+mask.Marker+"\n") {
		t.Fatalf("log of the lost run %q", b)
	}
	wantNowhere(t, s, secret)
}
