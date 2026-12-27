package client

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// The choice of the machine of a run started on this machine, by the offload setting. The command line and the
// terminal interface use it; the service never does, so a run it got is never passed on.

// ErrNoMachine is wrapped where a recipe is offloaded and no machine of the order can take it. It never runs here then.
var ErrNoMachine = errors.New("no machine of the order can take the run")

// Skip is a host of the order that does not get the run, and why.
type Skip struct {
	Host string
	Why  error
}

// Choice is where a run goes.
type Choice struct {
	// Local is set for a run on this machine: the caller starts the unchanged request with runs.Start.
	Local bool
	// Host is where the run goes otherwise, and Commit what it tests there.
	Host    core.Host
	Commit  string
	Skipped []Skip
	// ProjectUnchecked is set by PreviewOffload where Host is too old to tell whether it has the project; the start
	// may then pass it over.
	ProjectUnchecked bool
}

// Hooks tell the caller of RunOffloaded what happens; each may be nil.
type Hooks struct {
	// Skipped gets each host that is passed over, as soon as it is.
	Skipped func(Skip)
	// Trying gets the host and the request before they are sent. Another host follows where this one refuses.
	Trying func(core.Host, runs.Request)
	// Message gets the messages of the run, as with RunOnHost.
	Message func(protocol.Message, runs.Run)
}

// PreviewOffload tells where req would go now, without starting it. See Choice.ProjectUnchecked.
func PreviewOffload(ctx context.Context, s *core.Store, req runs.Request) (Choice, error) {
	got, _, err := offload(ctx, s, req, nil)
	return got, err
}

// RunOffloaded chooses the machine and, for a host, runs req there until it ends, as RunOnHost does. For a Local
// choice it starts nothing. Once a host may have taken the run, no other machine is tried.
func RunOffloaded(ctx context.Context, s *core.Store, req runs.Request, hooks Hooks) (Choice, HostedRun, error) {
	return offload(ctx, s, req, &hooks)
}

// attempt is one choice on its way through the order.
type attempt struct {
	s     *core.Store
	req   runs.Request // as it goes to a host
	start *Hooks       // nil starts nothing
	got   Choice
	// unpushed is why no host can be asked for the directory of the project.
	unpushed error
}

// offload is both; without hooks it starts nothing.
func offload(ctx context.Context, s *core.Store, req runs.Request, start *Hooks) (Choice, HostedRun, error) {
	a := &attempt{s: s, req: req, start: start}
	order, err := a.prepare(ctx)
	if err != nil {
		return Choice{}, HostedRun{}, err
	}
	if order == nil {
		return Choice{Local: true}, HostedRun{}, nil
	}
	for _, name := range order {
		if name == core.LocalMachine {
			a.got.Local = true
			return a.got, HostedRun{}, nil
		}
		ran, done, err := a.try(ctx, name)
		if done {
			return a.got, ran, err
		}
		a.skip(name, err)
	}
	return a.got, HostedRun{}, noMachine(a.got.Skipped, a.unpushed)
}

// prepare returns the order to go through, nil for a run that is not offloaded, and completes the request for a host.
func (a *attempt) prepare(ctx context.Context) ([]string, error) {
	p, err := a.s.FindProject(ctx, a.req.Project)
	if err != nil {
		return nil, err
	}
	device, err := a.s.Offload(ctx)
	if err != nil {
		return nil, err
	}
	setting := p.Offload.Over(device)
	if !setting.Matches(a.req.Recipe) {
		return nil, nil
	}
	if len(setting.Order) == 0 {
		return nil, fmt.Errorf("%w: %w: the recipe %q is offloaded, but the order is empty; add a host or %q to it",
			core.ErrInvalid, ErrNoMachine, a.req.Recipe, core.LocalMachine)
	}
	a.req.Project = p.Name
	onHost := func(n string) bool { return n != core.LocalMachine }
	if a.req.Commit == "" && slices.ContainsFunc(setting.Order, onHost) {
		a.req.Commit, a.unpushed = core.PushedCommit(ctx, p)
		if a.unpushed != nil && !errors.Is(a.unpushed, core.ErrNoPushedCommit) && !errors.Is(a.unpushed, core.ErrSubdirectory) {
			return nil, a.unpushed
		}
	}
	return setting.Order, nil
}

func (a *attempt) skip(host string, why error) {
	a.got.Skipped = append(a.got.Skipped, Skip{host, why})
	if a.start != nil && a.start.Skipped != nil {
		a.start.Skipped(Skip{host, why})
	}
}

// try asks the host of the name. done is false where the next machine of the order may be tried, err then says why.
func (a *attempt) try(ctx context.Context, name string) (ran HostedRun, done bool, err error) {
	if a.unpushed != nil {
		return ran, false, a.unpushed
	}
	h, c, err := usable(ctx, a.s, name, a.req)
	if c != nil {
		defer c.Close()
	}
	if ctx.Err() != nil {
		return ran, true, ctx.Err()
	}
	if err != nil {
		return ran, false, err
	}
	a.got.Host, a.got.Commit = h, a.req.Commit
	if a.start == nil {
		a.got.ProjectUnchecked = c.version < 6
		return ran, true, nil
	}
	ran, refused, err := c.offer(ctx, a.s, h, a.req, *a.start)
	if refused {
		a.got.Host, a.got.Commit = core.Host{}, ""
	}
	return ran, !refused, err
}

// usable connects to the host of the name, if it can take the run as far as that shows without sending it. All of
// it together is bounded by DialTimeout.
func usable(ctx context.Context, s *core.Store, name string, req runs.Request) (core.Host, *Client, error) {
	h, err := s.FindHost(ctx, name)
	if err != nil {
		return h, nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, DialTimeout)
	defer cancel()
	c, err := DialAddress(ctx, h.Address)
	if err != nil {
		return h, nil, err
	}
	if c.Hello.Restarting {
		err = errors.New(protocol.Restarting)
	} else {
		err = c.carries(req)
	}
	if err == nil && c.version >= 6 {
		var perr *protocol.Error
		if err = c.find(ctx, req.Project); err != nil && !errors.As(err, &perr) {
			err = fmt.Errorf("%w at %s: %w", ErrUnreachable, h.Address, err)
		}
	}
	if err != nil {
		_ = c.Close()
		return h, nil, err
	}
	return h, c, nil
}

// offer sends the run to the host. refused is set only where the answer says for certain that the host did not take
// it, so that another machine may.
func (c *Client) offer(ctx context.Context, s *core.Store, h core.Host, req runs.Request, hooks Hooks) (ran HostedRun, refused bool, err error) {
	if hooks.Trying != nil {
		hooks.Trying(h, req)
	}
	// The caller may give up in Trying; nothing is sent then.
	if err := ctx.Err(); err != nil {
		return ran, false, err
	}
	answered := false
	ran, err = c.follow(ctx, s, h, req, func(m protocol.Message, local runs.Run) {
		answered = true
		if hooks.Message != nil {
			hooks.Message(m, local)
		}
	})
	var perr *protocol.Error
	switch {
	case err == nil || answered:
		return ran, false, err
	case !errors.As(err, &perr):
		return ran, false, fmt.Errorf("the host %q may have taken the run, so no other machine is tried: %w", h.Name, err)
	case perr.Message == protocol.Restarting, perr.Message == protocol.Stopping,
		perr.Code == string(output.CodeNotFound) && strings.HasSuffix(perr.Message, core.UnknownProject(req.Project)):
		return ran, true, err
	case perr.Code == string(output.CodeInvalidRequest) && strings.Contains(perr.Message, core.NotOnRemote):
		return ran, false, fmt.Errorf("%w: the host %q refused the commit: %w", core.ErrNoPushedCommit, h.Name, err)
	}
	return ran, false, err
}

func noMachine(skipped []Skip, unpushed error) error {
	why := make([]string, len(skipped))
	for i, s := range skipped {
		why[i] = s.Host + ": " + s.Why.Error()
	}
	if unpushed != nil {
		return fmt.Errorf("%w: %w", ErrNoMachine, unpushed)
	}
	return fmt.Errorf("%w: %w (%s); add %q to the order or run it on this machine", core.ErrInvalid, ErrNoMachine,
		strings.Join(why, "; "), core.LocalMachine)
}
