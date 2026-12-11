package core

import (
	"context"
	"io"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/transition"
)

// Transitions is the register of steps that bring the state of any earlier release to this one, in the order they
// run. A released transition keeps its ID and meaning for good. It is empty until a release changes stored state.
var Transitions []transition.Transition

// RunTransitions runs the register against the data directory. The update runs it in the newly installed program,
// and a later service runs it at its start; whichever comes first makes the steps, and the other finds nothing to
// do. version is the program version recorded with each step, report receives one line per step.
func RunTransitions(ctx context.Context, version string, report io.Writer) error {
	dir, err := DataDir()
	if err != nil {
		return err
	}
	return transition.Run(ctx, Transitions, transition.Options{
		Log:     filepath.Join(dir, "transitions", "log.json"),
		Backups: filepath.Join(dir, "transitions", "backups"),
		Version: version,
		Report:  report,
	})
}
