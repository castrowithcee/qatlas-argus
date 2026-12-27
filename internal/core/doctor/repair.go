package doctor

import (
	"context"
	"errors"
	"strings"
	"sync"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
	"github.com/castrowithcee/qatlas-kit/userservice"

	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// byHand is where a person gets program without a package manager qargus knows.
func byHand(goos, program string) string {
	switch {
	case goos == "darwin" && program != "just":
		return "`xcode-select --install`"
	case program == "just":
		return "https://just.systems/man/en/packages.html"
	case program == "git":
		return "https://git-scm.com/downloads"
	case goos == "windows":
		return "https://sourceforge.net/projects/ezwinports/files/"
	}
	return "https://www.gnu.org/software/make/"
}

// install is the next step for a missing program that something needs and, where the surface repairs, its repair.
// The findings of one run of a check share the repair, which runs once then.
func (c *checker) install(program string) (string, *kit.Repair) {
	hand := byHand(c.host.GOOS, program)
	var runner provision.Runner
	if c.repair != nil {
		runner = *c.repair
	}
	plan, ok := provision.NewInstall(provision.Machine{GOOS: c.host.GOOS, Root: c.host.UID() == 0, LookPath: c.host.LookPath}, runner, program)
	if !ok {
		return c.msg(NextInstallByHand, program, hand), nil
	}
	next := c.msg(NextInstallOffer, program, hand)
	if c.repair == nil {
		return next, nil
	}
	var once sync.Once
	var err error
	return next, &kit.Repair{Summary: c.msg(RepairInstall, program, plan.Manager), Display: display(plan.Steps),
		Run: func(ctx context.Context) error {
			once.Do(func() { err = c.finish(program, hand, plan.Run(ctx)) })
			return err
		}}
}

func display(steps [][]string) []string {
	out := make([]string, len(steps))
	for i, argv := range steps {
		out[i] = strings.Join(argv, " ")
	}
	return out
}

// finish words the end of an installation and notes a program this process cannot find although it is there.
func (c *checker) finish(program, hand string, err error) error {
	if errors.Is(err, provision.ErrNotCarried) {
		return errors.New(c.msg(RepairNotCarried, program, hand))
	}
	if err != nil {
		return c.repairError(err)
	}
	if _, err := c.host.LookPath(program); err != nil {
		c.newPath.Store(program, true)
	}
	return nil
}

func (c *checker) repairError(err error) error {
	var failed *provision.Failed
	if errors.As(err, &failed) {
		return errors.New(c.msg(RepairFailed, failed.Err, failed.ByHand))
	}
	return err
}

// afterInstall is the finding of a program that a repair installed but the search path of this process lacks, as
// Windows hands a new one only to new terminals; nil for every other program.
func (c *checker) afterInstall(program string) []kit.Finding {
	if _, ok := c.newPath.Load(program); !ok {
		return nil
	}
	return []kit.Finding{finding(program, kit.SeverityInfo, program, c.msg(CauseNewPath), c.msg(NextNewPath))}
}

// unit is the service of the kit on this machine.
func unit(run func(context.Context, string, ...string) ([]byte, error)) (*userservice.Service, error) {
	return userservice.New(userservice.Config{Program: runs.ServiceProgram, Args: []string{"serve"}}, userservice.WithRunner(run))
}

// lingerRepair turns on lingering; nil where the surface does not repair.
func (c *checker) lingerRepair() *kit.Repair {
	if c.repair == nil {
		return nil
	}
	steps := display(provision.LingerSteps(*c.repair, c.host.UID()))
	if len(steps) > 1 {
		steps[1] = c.msg(StepIfRefused, steps[1])
	}
	return &kit.Repair{Summary: c.msg(RepairLinger), Display: steps, Run: func(ctx context.Context) error {
		u, err := unit(c.host.Output)
		if err != nil {
			return err
		}
		return c.repairError(provision.EnableLinger(ctx, u, *c.repair, c.host.UID() == 0))
	}}
}
