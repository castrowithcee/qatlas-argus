//go:build !linux

package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestServeIsNotSupported(t *testing.T) {
	err := Serve(context.Background(), "test", io.Discard, nil, nil)
	if !errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "not supported on this system yet") {
		t.Fatalf("err %v", err)
	}
}
