package doctor

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// remoteParallel is how many remotes are asked at the same time.
const remoteParallel = 8

func (c *checker) projectChecks() []kit.Check {
	return []kit.Check{
		c.check("remote", AreaProjects, TitleRemote, c.remotes, "git", "state"),
		c.check("status-command", AreaProjects, TitleStatusCommand, c.statusCommands, "state"),
		c.check("recipes", AreaProjects, TitleRecipes, c.recipes, "state"),
	}
}

// remoteSeverity: the watch needs the remote of its project, anything else only warns.
func remoteSeverity(p core.Project) kit.Severity {
	if p.Watch.On() {
		return kit.SeverityError
	}
	return kit.SeverityWarning
}

func (c *checker) remotes(ctx context.Context) ([]kit.Finding, error) {
	return c.state(ctx, func(s *core.Store, projects []core.Project) ([]kit.Finding, error) {
		results := make([]*kit.Finding, len(projects))
		applies := make([]bool, len(projects))
		slots := make(chan struct{}, remoteParallel)
		var wg sync.WaitGroup
		for i, p := range projects {
			wg.Add(1)
			slots <- struct{}{}
			go func() {
				defer func() { <-slots; wg.Done() }()
				results[i], applies[i] = c.remote(ctx, s, p)
			}()
		}
		wg.Wait()
		var out []kit.Finding
		id := newIDs("remote")
		applied := false
		for i, f := range results {
			applied = applied || applies[i]
			if f != nil {
				f.ID = id.id(projects[i].Name)
				out = append(out, *f)
			}
		}
		if !applied {
			out = []kit.Finding{ok("remote", c.msg(NoProjectsRemote), "")}
		}
		return out, nil
	})
}

// remote is the problem of the remote of p, if any, and whether there is a remote to ask.
func (c *checker) remote(ctx context.Context, s *core.Store, p core.Project) (*kit.Finding, bool) {
	problem := func(cause, next string) (*kit.Finding, bool) {
		f := finding("", remoteSeverity(p), c.msg(SubjectProject, p.Name), cause, next)
		return &f, true
	}
	if !p.Overview().Exists {
		return problem(c.msg(CauseProjectGone, p.Path), c.msg(NextProjectGone))
	}
	ctx, cancel := context.WithTimeout(ctx, remoteTimeout)
	defer cancel()
	if !p.Watch.On() && p.Remote == "" && s.RemoteURL(ctx, p) == "" {
		return nil, false
	}
	// Git may leave a child of SSH holding its output open, so the time limit does not wait for it.
	done := make(chan error, 1)
	go func() { done <- s.CheckRemote(ctx, p) }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		err = errors.New("no answer in time")
	}
	if err != nil {
		return problem(c.msg(CauseRemote, err), c.msg(NextRemote))
	}
	return nil, true
}

// statusCommands looks the status command up as the run starts it, from the data directory, without running it.
func (c *checker) statusCommands(ctx context.Context) ([]kit.Finding, error) {
	return c.state(ctx, func(_ *core.Store, projects []core.Project) ([]kit.Finding, error) {
		var out []kit.Finding
		id := newIDs("status-command")
		applied := false
		for _, p := range projects {
			program := p.StatusCommand
			if program == "" {
				continue
			}
			applied = true
			if filepath.Base(program) != program && !filepath.IsAbs(program) {
				program = filepath.Join(c.dir, program)
			}
			if _, err := c.host.LookPath(program); err != nil {
				out = append(out, finding(id.id(p.Name), kit.SeverityError, c.msg(SubjectProject, p.Name),
					c.msg(CauseStatus, p.StatusCommand), c.msg(NextStatus)))
			}
		}
		if !applied {
			out = []kit.Finding{ok("status-command", c.msg(NoProjectsStatus), "")}
		}
		return out, nil
	})
}

func (c *checker) recipes(ctx context.Context) ([]kit.Finding, error) {
	return c.state(ctx, func(_ *core.Store, projects []core.Project) ([]kit.Finding, error) {
		var out []kit.Finding
		id := newIDs("recipes")
		applied := false
		for _, p := range projects {
			if !p.Watch.On() {
				continue
			}
			applied = true
			out = append(out, c.projectRecipes(ctx, id, p)...)
		}
		if !applied {
			out = []kit.Finding{ok("recipes", c.msg(NoProjectsWatch), "")}
		}
		return out, nil
	})
}

// projectRecipes are the problems with the recipes that the watch rules of p start.
func (c *checker) projectRecipes(ctx context.Context, id *ids, p core.Project) []kit.Finding {
	if !p.Overview().Exists {
		return []kit.Finding{finding(id.id(p.Name), kit.SeverityError, c.msg(SubjectProject, p.Name),
			c.msg(CauseProjectGone, p.Path), c.msg(NextProjectGone))}
	}
	recipes := p.Recipes(ctx)
	have := map[string]bool{}
	for _, r := range recipes.Recipes {
		have[r.Name] = true
	}
	var out []kit.Finding
	for _, rule := range p.Watch.Rules {
		if len(rule.Branches)+len(rule.Tags) == 0 || rule.Recipe == "" || have[rule.Recipe] {
			continue
		}
		have[rule.Recipe] = true // one finding for a recipe of several rules
		subject := c.msg(SubjectRecipe, p.Name, rule.Recipe)
		if len(recipes.Notes) > 0 {
			out = append(out, unchecked(id.id(p.Name, rule.Recipe), subject, c.msg(ReasonRecipes, recipes.Notes[0].Source)))
			continue
		}
		out = append(out, finding(id.id(p.Name, rule.Recipe), kit.SeverityError, subject,
			c.msg(CauseNoRecipe, rule.Recipe), c.msg(NextNoRecipe)))
	}
	return out
}
