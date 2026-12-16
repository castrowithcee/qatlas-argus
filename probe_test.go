package main

import "testing"

var probeRuns int

// Temporary: fails in every second run.
func TestProbeUnstable(t *testing.T) {
	probeRuns++
	if probeRuns%2 == 0 {
		t.Fatalf("run %d fails", probeRuns)
	}
}
