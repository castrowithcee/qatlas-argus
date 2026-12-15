package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/castrowithcee/qatlas-argus/internal/service"
)

// Update is what an update of the program meant for the service.
type Update string

const (
	// UpdateNone: no service runs the updated program.
	UpdateNone Update = "none"
	// UpdateRestarts: the service restarts with the new version once its tests are done.
	UpdateRestarts Update = "restarts"
	// UpdateByHand: a service started by hand keeps the old version until its user restarts it.
	UpdateByHand Update = "by-hand"
)

// Updated asks the running service of systemd to restart once its tests are done, after the program exe was
// replaced. It only signals the process on this machine and does not wait.
func Updated(ctx context.Context, h Host, exe string) (Update, error) {
	s, err := New(h)
	if errors.Is(err, service.ErrUnsupported) {
		return UpdateNone, nil
	}
	if err != nil {
		return UpdateNone, err
	}
	byHand := func() Update {
		if _, err := s.h.Ask(ctx); err == nil {
			return UpdateByHand
		}
		return UpdateNone
	}
	u, err := s.unit(ctx)
	if err != nil {
		// Without a user manager systemd runs no service, but somebody may by hand.
		return byHand(), nil
	}
	k, err := u.Status(ctx)
	if err != nil {
		return UpdateNone, fmt.Errorf("the state of the service is not readable: %w", err)
	}
	if !k.Running {
		return byHand(), nil
	}
	if !sameFile(u.Paths().Program, exe) {
		return UpdateNone, nil
	}
	if err := s.h.Signal(k.PID); err != nil {
		return UpdateNone, fmt.Errorf("cannot signal the service (process %d): %w", k.PID, err)
	}
	return UpdateRestarts, nil
}

func sameFile(a, b string) bool {
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	return aerr == nil && berr == nil && os.SameFile(ai, bi)
}
