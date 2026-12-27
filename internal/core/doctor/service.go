package doctor

import (
	"context"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
	"github.com/castrowithcee/qatlas-kit/userservice"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func (c *checker) serviceChecks() []kit.Check {
	return []kit.Check{
		c.check("user-manager", AreaService, TitleUserManager, c.onLinux("user-manager", TitleUserManager, c.userManager)),
		c.check("service", AreaService, TitleService, c.onLinux("service", TitleService, c.service)),
		c.check("linger", AreaService, TitleLinger, c.onLinux("linger", TitleLinger, c.linger)),
	}
}

func (c *checker) onLinux(id string, title MessageID, run func(context.Context) ([]kit.Finding, error)) func(context.Context) ([]kit.Finding, error) {
	return func(ctx context.Context) ([]kit.Finding, error) {
		if c.host.GOOS != "linux" {
			return []kit.Finding{unchecked(id, c.msg(title), c.msg(ReasonNotLinux))}, nil
		}
		return run(ctx)
	}
}

func (c *checker) userManager(context.Context) ([]kit.Finding, error) {
	if c.host.UserManager() {
		return nil, nil
	}
	return []kit.Finding{finding("user-manager", kit.SeverityWarning, c.msg(TitleUserManager),
		c.msg(CauseNoUserManager), c.msg(NextUserManager))}, nil
}

// installed says whether systemd starts the service at login.
func installed(ctx context.Context, run func(context.Context, string, ...string) ([]byte, error)) (bool, error) {
	u, err := userservice.New(userservice.Config{Program: runs.ServiceProgram, Args: []string{"serve"}},
		userservice.WithRunner(run))
	if err != nil {
		return false, err
	}
	st, err := u.Status(ctx)
	return st.Installed, err
}

// service warns about a missing service only where a project watches its remote, else it is a note.
func (c *checker) service(ctx context.Context) ([]kit.Finding, error) {
	if !c.host.UserManager() {
		return []kit.Finding{unchecked("service", c.msg(TitleService), c.msg(CauseNoUserManager))}, nil
	}
	installed, err := c.host.Installed(ctx)
	if err != nil {
		return []kit.Finding{finding("service", kit.SeverityWarning, c.msg(TitleService),
			c.msg(CauseServiceUnit, err), c.msg(NextInstallService))}, nil
	}
	if installed {
		return nil, nil
	}
	severity := kit.SeverityInfo
	// An unreadable database has its own finding; here it only leaves the note.
	_, _ = c.state(ctx, func(_ *core.Store, projects []core.Project) ([]kit.Finding, error) {
		for _, p := range projects {
			if p.Watch.On() {
				severity = kit.SeverityWarning
			}
		}
		return nil, nil
	})
	return []kit.Finding{finding("service", severity, c.msg(TitleService), c.msg(CauseNotInstalled), c.msg(NextInstallService))}, nil
}

func (c *checker) linger(ctx context.Context) ([]kit.Finding, error) {
	if _, err := c.host.LookPath("loginctl"); err != nil {
		return []kit.Finding{unchecked("linger", c.msg(TitleLinger), c.msg(ReasonNoLoginctl))}, nil
	}
	if on, _ := runs.Linger(ctx, c.host.Output); on {
		return nil, nil
	}
	severity := kit.SeverityInfo
	if installed, err := c.host.Installed(ctx); err == nil && installed {
		severity = kit.SeverityWarning
	}
	return []kit.Finding{finding("linger", severity, c.msg(TitleLinger), c.msg(CauseNoLinger), c.msg(NextLinger))}, nil
}
