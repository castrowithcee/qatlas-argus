package doctor

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func (c *checker) machineChecks() []kit.Check {
	return []kit.Check{
		c.check("git", AreaMachine, TitleGit, c.git),
		c.check("data-dir", AreaMachine, TitleDataDir, c.dataDir),
		c.check("disk-space", AreaMachine, TitleDisk, c.disk),
		c.check("state", AreaMachine, TitleState, c.database),
		c.check("just", AreaMachine, TitleJust, c.runner("just"), "state"),
		c.check("make", AreaMachine, TitleMake, c.runner("make"), "state"),
		c.check("budget", AreaMachine, TitleBudget, c.budget, "state"),
		c.check("container", AreaMachine, TitleContainer, c.container),
	}
}

func (c *checker) git(context.Context) ([]kit.Finding, error) {
	if _, err := c.host.LookPath("git"); err == nil {
		return nil, nil
	}
	if out := c.afterInstall("git"); out != nil {
		return out, nil
	}
	next, repair := c.install("git")
	f := finding("git", kit.SeverityError, "git", c.msg(CauseNotFound, "git"), next)
	f.Repair = repair
	return []kit.Finding{f}, nil
}

// existing is dir or its nearest ancestor that exists.
func existing(dir string) string {
	for {
		if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) || filepath.Dir(dir) == dir {
			return dir
		}
		dir = filepath.Dir(dir)
	}
}

func (c *checker) dataDir(context.Context) ([]kit.Finding, error) {
	if c.dirErr != nil {
		return nil, c.dirErr
	}
	bad := func(cause string) []kit.Finding {
		return []kit.Finding{finding("data-dir", kit.SeverityError, c.dir, cause, c.msg(NextDataDir))}
	}
	at := existing(c.dir)
	info, err := os.Stat(at)
	switch {
	case err != nil:
		return bad(c.msg(CauseDataDirReadOnly, err)), nil
	case !info.IsDir():
		return bad(c.msg(CauseDataDirNotDir)), nil
	}
	if err := c.host.Writable(at); err != nil {
		return bad(c.msg(CauseDataDirReadOnly, err)), nil
	}
	if at != c.dir {
		return []kit.Finding{ok("data-dir", c.dir, c.msg(CauseDataDirAbsent))}, nil
	}
	return nil, nil
}

func (c *checker) disk(context.Context) ([]kit.Finding, error) {
	if c.dirErr != nil {
		return nil, c.dirErr
	}
	free, err := c.host.Free(existing(c.dir))
	if err != nil {
		return nil, err
	}
	if free >= MinFreeBytes {
		return nil, nil
	}
	return []kit.Finding{finding("disk-space", kit.SeverityWarning, c.dir,
		c.msg(CauseDisk, free>>20, uint64(MinFreeBytes)>>20), c.msg(NextDisk))}, nil
}

func (c *checker) database(ctx context.Context) ([]kit.Finding, error) {
	s, err := c.open(ctx)
	switch {
	case err == nil:
		return nil, s.Close()
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case errors.Is(err, core.ErrSchema):
		return []kit.Finding{finding("state", kit.SeverityWarning, c.dir, c.msg(CauseStateSchema, err), c.msg(NextStateSchema))}, nil
	}
	return []kit.Finding{finding("state", kit.SeverityError, c.dir, c.msg(CauseStateUnreadable, err), c.msg(NextState))}, nil
}

// runner reports a missing task runner: an error for each project that has a file for it, else one warning.
func (c *checker) runner(name string) func(context.Context) ([]kit.Finding, error) {
	title := map[string]MessageID{"just": TitleJust, "make": TitleMake}[name]
	return func(ctx context.Context) ([]kit.Finding, error) {
		if _, err := c.host.LookPath(name); err == nil {
			return nil, nil
		}
		if out := c.afterInstall(name); out != nil {
			return out, nil
		}
		next, repair := c.install(name)
		return c.state(ctx, func(_ *core.Store, projects []core.Project) ([]kit.Finding, error) {
			var out []kit.Finding
			id := newIDs(name)
			for _, p := range projects {
				if slices.Contains(p.Overview().Runners, name) {
					f := finding(id.id(p.Name), kit.SeverityError, c.msg(SubjectProject, p.Name), c.msg(CauseRunnerNeeded, name), next)
					f.Repair = repair
					out = append(out, f)
				}
			}
			if out == nil {
				out = []kit.Finding{finding(name, kit.SeverityWarning, c.msg(title),
					c.msg(CauseRunnerOptional, name), c.msg(NextInstall, name))}
			}
			return out, nil
		})
	}
}

func (c *checker) budget(ctx context.Context) ([]kit.Finding, error) {
	return c.state(ctx, func(s *core.Store, _ []core.Project) ([]kit.Finding, error) {
		b := runs.BudgetInfo{Budget: runs.DefaultBudget()}
		if s != nil {
			var err error
			if b, err = runs.ReadBudget(ctx, s); err != nil {
				return nil, err
			}
		}
		var out []kit.Finding
		add := func(suffix, cause string) {
			out = append(out, finding("budget."+suffix, kit.SeverityWarning, c.msg(TitleBudget), cause, c.msg(NextBudget)))
		}
		cpus := c.host.CPUs()
		if b.MaxRuns > cpus {
			add("runs", c.msg(CauseBudgetRuns, b.MaxRuns, cpus))
		}
		if b.CPUPercent > 0 && b.MaxRuns*b.CPUPercent > cpus*100 {
			add("cpu", c.msg(CauseBudgetCPU, b.MaxRuns, b.CPUPercent, cpus))
		}
		if b.MemoryMB > 0 {
			total, err := c.host.Memory()
			if err != nil {
				return nil, err
			}
			if mb := total >> 20; uint64(b.MaxRuns)*uint64(b.MemoryMB) > mb {
				add("memory", c.msg(CauseBudgetMemory, b.MaxRuns, b.MemoryMB, mb))
			}
		}
		// Linux without a user manager has its own check; Windows enforces the limits itself.
		if (b.CPUPercent > 0 || b.MemoryMB > 0) && c.host.GOOS != "linux" && c.host.GOOS != "windows" {
			add("limits", c.msg(CauseBudgetNoLimits))
		}
		return out, nil
	})
}
