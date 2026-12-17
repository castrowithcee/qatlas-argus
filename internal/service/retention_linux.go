package service

import (
	"context"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
)

// retentionEvery is how often the service checks whether the daily clean-up is due.
const retentionEvery = time.Hour

// keepWithinLimits cleans up the data when the service starts, then checks every interval whether a day has
// passed since the last clean-up, and returns when ctx ends. A clean-up touches no run that waits or runs, and a
// failure is left for the next check, so it never keeps the service from its work.
func keepWithinLimits(ctx context.Context, s *core.Store, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		_, _, _ = retention.RunDaily(ctx, s, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
