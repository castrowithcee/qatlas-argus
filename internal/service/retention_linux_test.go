package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
	"github.com/castrowithcee/qatlas-argus/internal/testwait"
)

func TestKeepWithinLimitsCleansAtStartAndStopsWithItsContext(t *testing.T) {
	s, err := core.OpenStoreAt(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		keepWithinLimits(ctx, s, time.Hour)
	}()
	testwait.Until(t, 10*time.Second, "the clean-up at the start", func() bool {
		_, ok, err := retention.LastRun(ctx, s)
		return err == nil && ok
	})
	cancel()
	testwait.Until(t, 10*time.Second, "the loop to end", func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	})
}
