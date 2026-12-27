package runs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ServiceProgram is the program of the user service of qargus and ServiceUnit its systemd unit.
const (
	ServiceProgram = "qargus"
	ServiceUnit    = ServiceProgram + ".service"
)

// OwnedBy counts the queued and running runs that belong to the process pid, and the failed ones that wait for their
// repeat, whichever data directory it uses. It reads the locks the process holds from /proc, so it works on Linux
// only. A process that has ended owns none.
func OwnedBy(pid int) (int, error) {
	proc := filepath.Join("/proc", strconv.Itoa(pid))
	fds, err := os.ReadDir(filepath.Join(proc, "fd"))
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n := 0
	for _, fd := range fds {
		file, err := os.Readlink(filepath.Join(proc, "fd", fd.Name()))
		if err != nil || filepath.Ext(file) != ".lock" || filepath.Base(filepath.Dir(file)) != "runs" {
			continue
		}
		// The process also opens the locks of foreign runs to see whether their owner lives; it holds only its own.
		info, err := os.ReadFile(filepath.Join(proc, "fdinfo", fd.Name()))
		if err == nil && strings.Contains(string(info), "FLOCK") {
			n++
		}
	}
	return n, nil
}

// stopLag is how far the signal of a stopping service may reach a run before the service cancels the run.
const stopLag = 500 * time.Millisecond

// awaitCancel gives a cancel the time to arrive. A run that systemd signals together with the service, before its
// scope exists or where it has none, would otherwise end as failed.
func (h *Handle) awaitCancel() {
	for end := time.Now().Add(stopLag); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		h.mu.Lock()
		cancelling := h.cancelling
		h.mu.Unlock()
		if cancelling {
			return
		}
	}
}
