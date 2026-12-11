//go:build !windows

package runs

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// tree is the process group the runner leads; every process it starts stays in the group unless it leaves it.
type tree struct{ pgid int }

// startTree starts cmd as the leader of a new process group, so a signal to the group reaches its children and
// a Ctrl+C at the terminal reaches only qargus, which then cancels the run. The limits are set by limitArgv.
func startTree(cmd *exec.Cmd, _ Limits) (*tree, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &tree{pgid: cmd.Process.Pid}, nil
}

func (t *tree) terminate() error { return syscall.Kill(-t.pgid, syscall.SIGTERM) }

func (t *tree) kill() error { return syscall.Kill(-t.pgid, syscall.SIGKILL) }

// alive reports whether a process of the group is left, the not yet reaped leader included.
func (t *tree) alive() bool {
	err := syscall.Kill(-t.pgid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func (t *tree) close() {}

func tryLock(f *os.File) (bool, error) {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

func unlock(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }
