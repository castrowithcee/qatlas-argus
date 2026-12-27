package doctor

import (
	"context"
	"sync"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
)

// Problems runs all checks and returns the findings of severity error and warning, in the order of the registry.
// Where ctx ends first, it returns the error of ctx with the problems of the checks that finished before. Nobody is asked
// here, so no finding carries a repair.
func Problems(ctx context.Context, o Options) ([]kit.Finding, error) {
	o.Repair = nil
	var mu sync.Mutex
	finished := map[string]bool{}
	reg, err := newRegistry(o, func(ch kit.Check) kit.Check {
		run := ch.Run
		ch.Run = func(checkCtx context.Context) ([]kit.Finding, error) {
			out, err := run(checkCtx)
			if ctx.Err() == nil {
				mu.Lock()
				defer mu.Unlock()
				finished[ch.ID] = true
			}
			return out, err
		}
		return ch
	})
	if err != nil {
		return nil, err
	}
	report, err := reg.Run(ctx)
	if err != nil {
		return nil, err
	}
	cut := ctx.Err()
	mu.Lock()
	defer mu.Unlock()
	var out []kit.Finding
	for _, f := range report.Findings {
		// The kit reports a check that ctx ended as an error of its own, which is no problem of this machine.
		if (f.Severity == kit.SeverityError || f.Severity == kit.SeverityWarning) && (cut == nil || finished[f.Check]) {
			out = append(out, f)
		}
	}
	return out, cut
}
