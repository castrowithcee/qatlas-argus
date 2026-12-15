package service

import "os"

// NotifyRestart returns no channel: the service does not run on Windows.
func NotifyRestart() <-chan os.Signal { return nil }

// SignalRestart returns ErrUnsupported: the service does not run on Windows.
func SignalRestart(int) error { return ErrUnsupported }
