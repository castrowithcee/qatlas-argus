//go:build !windows

package runs

import (
	"context"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

// goos and userManager are variables so a test reaches every system and both outcomes on one.
var (
	goos        = runtime.GOOS
	userManager = userManagerReachable
)

// userManagerReachable reports whether systemd-run can start a scope in the user manager of this person.
func userManagerReachable() bool {
	if _, err := exec.LookPath("systemd-run"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "systemctl", "--user", "--quiet", "is-active", "default.target").Run() == nil
}

// limitArgv puts argv under the limits. Linux with a user manager gets a systemd scope, which enforces both
// limits for the whole process tree. Every other case, macOS included, has no limit it can enforce, so the run
// gets a lower priority and the second result says, in English, why the limits do not apply.
func limitArgv(argv []string, l Limits) ([]string, string) {
	if !l.any() {
		return argv, ""
	}
	if goos == "linux" && userManager() {
		wrapped := []string{"systemd-run", "--user", "--scope", "--quiet"}
		if l.CPUPercent > 0 {
			wrapped = append(wrapped, "-p", "CPUQuota="+strconv.Itoa(l.CPUPercent)+"%")
		}
		if l.MemoryMB > 0 {
			wrapped = append(wrapped, "-p", "MemoryMax="+strconv.Itoa(l.MemoryMB)+"M", "-p", "MemorySwapMax=0")
		}
		return append(append(wrapped, "--"), argv...), ""
	}
	why := "this system has no limit of CPU and memory it can enforce"
	if goos == "linux" {
		why = "no user manager of systemd is reachable"
	}
	notice := "the limits of CPU and memory do not apply: " + why
	if _, err := exec.LookPath("nice"); err != nil {
		return argv, notice
	}
	return append([]string{"nice", "-n", "10"}, argv...), notice + "; the run has a lower priority instead"
}
