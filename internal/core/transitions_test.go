package core

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/transition"
)

func TestRunTransitionsAppliesEachStepOnce(t *testing.T) {
	t.Setenv(DataDirEnv, t.TempDir())
	applied := 0
	old := Transitions
	t.Cleanup(func() { Transitions = old })
	Transitions = []transition.Transition{{
		ID:    "v0.1.0-example",
		Done:  func(context.Context, transition.Host) (bool, error) { return false, nil },
		Apply: func(context.Context, transition.Host) error { applied++; return nil },
	}}
	var report bytes.Buffer
	for range 2 {
		if err := RunTransitions(context.Background(), "v0.1.0", &report); err != nil {
			t.Fatal(err)
		}
	}
	if applied != 1 || !strings.Contains(report.String(), "v0.1.0-example") {
		t.Fatalf("applied %d times, report %q", applied, report.String())
	}
}

func TestRunTransitionsEmptyRegister(t *testing.T) {
	t.Setenv(DataDirEnv, t.TempDir())
	if err := RunTransitions(context.Background(), "v0.1.0", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}
