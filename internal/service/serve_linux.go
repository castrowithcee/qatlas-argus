package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// maxSocketPath is the longest socket path Linux accepts.
const maxSocketPath = 107

// Serve runs the service in the foreground until ctx ends, then cancels its runs with the reason
// service-stopped and returns once they have ended. Only one service of a user runs at a time; another returns
// ErrRunning. It first runs the transitions of the stored state for version and reports them to report.
// atStart, which may be nil, runs beside the service; Serve cancels its context when it stops and waits for it.
// A value of restart, which may be nil, makes it finish its runs without taking new ones and return ErrRestart.
func Serve(ctx context.Context, version string, report io.Writer, restart <-chan os.Signal,
	atStart func(context.Context)) error {
	dir, err := protocol.Dir()
	if err != nil {
		return err
	}
	if err := privateDir(dir); err != nil {
		return err
	}
	lock, err := lockInstance(filepath.Join(dir, "serve.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := core.RunTransitions(ctx, version, report); err != nil {
		return err
	}
	s, err := core.OpenStore()
	if err != nil {
		return err
	}
	defer s.Close()
	s.UseGitTokens(vault.New(s.Dir()))
	// Cleanup of lost runs may take minutes, so the service listens meanwhile and waits for it before it closes the
	// store. The runs of a service that crashed still stand as running until they are marked lost; a failure to
	// mark them does not keep the service from starting.
	cleaned := make(chan struct{})
	go func() {
		defer close(cleaned)
		if runs.MarkLost(ctx, s) == nil {
			runs.CleanupLost(ctx, s, "")
		}
	}()
	defer func() { <-cleaned }()
	// The clean-up of old data waits too. A restart returns from the server while ctx goes on, so it has its own end.
	keepCtx, stopKeeping := context.WithCancel(ctx)
	kept := make(chan struct{})
	go func() {
		defer close(kept)
		keepWithinLimits(keepCtx, s, retentionEvery)
	}()
	defer func() { stopKeeping(); <-kept }()
	// Only now is the database migrated, which atStart reads.
	defer beside(ctx, atStart)()
	path, err := protocol.SocketPath()
	if err != nil {
		return err
	}
	l, err := listen(path)
	if err != nil {
		return err
	}
	defer l.Close()
	return newServer(s, version).serve(ctx, l, restart)
}

// beside runs f, which may be nil, in the background. The function it returns cancels f and waits for it.
func beside(ctx context.Context, f func(context.Context)) (stop func()) {
	if f == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		f(ctx)
	}()
	return func() { cancel(); <-done }
}

// privateDir creates dir for this user only and keeps it so.
func privateDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if st, ok := info.Sys().(*syscall.Stat_t); !info.IsDir() || !ok || int(st.Uid) != os.Getuid() {
		return fmt.Errorf("the runtime directory %s must be a directory of this user, not a link", dir)
	}
	return os.Chmod(dir, 0o700)
}

// lockInstance holds the lock of the one service of this user until the file is closed or the process ends.
func lockInstance(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrRunning
		}
		return nil, err
	}
	return f, nil
}

// listen replaces a socket a stopped service left, which is safe under the lock, and opens it for the user only.
// The directory is private already, so nobody else reaches the socket before its mode is set.
func listen(path string) (net.Listener, error) {
	if len(path) > maxSocketPath {
		return nil, fmt.Errorf("the socket path %s is longer than %d bytes; set XDG_RUNTIME_DIR to a shorter directory", path, maxSocketPath)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = l.Close()
		return nil, err
	}
	return l, nil
}
