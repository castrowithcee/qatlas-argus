package service

import (
	"context"
	"testing"
)

func TestBesideEndsItsWorkBeforeStopReturns(t *testing.T) {
	ended := false
	stop := beside(context.Background(), func(ctx context.Context) {
		<-ctx.Done()
		ended = true
	})
	stop()
	if !ended {
		t.Fatal("stop returned while the work went on")
	}
}
