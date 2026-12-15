//go:build !windows

package service

import (
	"os"
	"os/signal"
	"syscall"
)

// NotifyRestart returns the channel for Serve that gets the requests SignalRestart sends to this process.
func NotifyRestart() <-chan os.Signal {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGUSR1)
	return c
}

// SignalRestart asks the service in the process pid to restart once its runs are done. A signal keeps the request
// on this machine: the protocol, which clients elsewhere reach, has none for it.
func SignalRestart(pid int) error { return syscall.Kill(pid, syscall.SIGUSR1) }
