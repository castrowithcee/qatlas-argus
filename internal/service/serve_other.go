//go:build !linux

package service

import (
	"context"
	"io"
	"os"
)

// Serve returns ErrUnsupported: the service runs only on Linux so far.
func Serve(context.Context, string, io.Writer, <-chan os.Signal, func(context.Context)) error {
	return ErrUnsupported
}
