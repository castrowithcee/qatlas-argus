//go:build !windows

package runs

import (
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func limitsOn(t *testing.T, system string, manager bool) {
	t.Helper()
	oldOS, oldManager := goos, userManager
	goos, userManager = system, func() bool { return manager }
	t.Cleanup(func() { goos, userManager = oldOS, oldManager })
}

func TestLimitsOnLinuxWithUserManager(t *testing.T) {
	limitsOn(t, "linux", true)
	argv, notice := limitArgv([]string{"just", "check"}, Limits{CPUPercent: 200, MemoryMB: 512})
	want := []string{"systemd-run", "--user", "--scope", "--quiet", "-p", "CPUQuota=200%", "-p", "MemoryMax=512M",
		"-p", "MemorySwapMax=0", "--", "just", "check"}
	if !slices.Equal(argv, want) || notice != "" {
		t.Fatalf("argv %q, notice %q", argv, notice)
	}
}

func TestLimitsDoNotApplyWithoutUserManagerOrOnMac(t *testing.T) {
	for _, c := range []struct {
		system  string
		manager bool
		why     string
	}{{"linux", false, "no user manager"}, {"darwin", true, "no limit of CPU and memory it can enforce"}} {
		limitsOn(t, c.system, c.manager)
		argv, notice := limitArgv([]string{"just", "check"}, Limits{MemoryMB: 512})
		if !strings.Contains(notice, "do not apply") || !strings.Contains(notice, c.why) {
			t.Fatalf("%s: notice %q", c.system, notice)
		}
		if len(argv) < 2 || argv[len(argv)-2] != "just" || strings.Contains(strings.Join(argv, " "), "systemd-run") {
			t.Fatalf("%s: argv %q", c.system, argv)
		}
	}
}

func TestNoLimitsLeavesTheCommandAlone(t *testing.T) {
	limitsOn(t, "linux", true)
	argv, notice := limitArgv([]string{"just", "check"}, Limits{})
	if !slices.Equal(argv, []string{"just", "check"}) || notice != "" {
		t.Fatalf("argv %q, notice %q", argv, notice)
	}
}

func serviceUnit(t *testing.T) {
	t.Helper()
	old := inService
	inService = func() bool { return true }
	t.Cleanup(func() { inService = old })
}

func TestInTheServiceARunWithoutLimitsGetsAScope(t *testing.T) {
	limitsOn(t, "linux", true)
	serviceUnit(t)
	argv, notice := limitArgv([]string{"just", "check"}, Limits{})
	if !slices.Equal(argv, []string{"systemd-run", "--user", "--scope", "--quiet", "--", "just", "check"}) || notice != "" {
		t.Fatalf("argv %q, notice %q", argv, notice)
	}
	limitsOn(t, "linux", false)
	if argv, notice = limitArgv([]string{"just", "check"}, Limits{}); len(argv) != 2 || notice != "" {
		t.Fatalf("argv %q, notice %q", argv, notice)
	}
}

// systemd signals the processes of the unit, and a run among them may end before the service cancels it.
func TestARunSignalledWithTheServiceEndsAsCancelled(t *testing.T) {
	serviceUnit(t)
	s := openStore(t)
	h, pids := startChildTree(t, s, "plain")
	if err := syscall.Kill(pids[0], syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	h.CancelWith(ReasonServiceStopped)
	if r, err := h.Wait(); err != nil || r.State != Cancelled || r.Reason != ReasonServiceStopped {
		t.Fatalf("run %s, %v", show(r), err)
	}
}
