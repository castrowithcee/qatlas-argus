//go:build !linux

package service

import (
	"context"
	"io"
)

// Serve returns ErrUnsupported: the service runs only on Linux so far.
func Serve(context.Context, string, io.Writer) error { return ErrUnsupported }
