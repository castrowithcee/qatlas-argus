package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// besideLimit bounds the fetching of earlier results beside a run.
const besideLimit = 2 * time.Minute

// recordWait is how long a cancel waits for the process that follows the run to record its end.
const recordWait = 10 * time.Second

// ErrStillOpen is returned by Settle for a run that goes on on its host.
var ErrStillOpen = errors.New("the run has not ended on the host yet")

var instanceID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// instance is the ID the service named its data directory with, empty for an older service.
func (c *Client) instance() string {
	if c.version < 5 || !instanceID.MatchString(c.Hello.Instance) {
		return ""
	}
	return c.Hello.Instance
}

// CatchUp fetches the results and logs that are still due from the host at the other end of c into the history of s,
// over connections of its own. It does nothing where nothing is due, for a service before protocol 5 and for a run that
// another process of this machine follows. The caller bounds it with ctx; what is not fetched by then stays due.
func (c *Client) CatchUp(ctx context.Context, s *core.Store) error {
	due, err := runs.DueOnHost(ctx, s, c.instance())
	if err != nil {
		return err
	}
	return c.catchUpWith(ctx, s, due)
}

// catchUpWith is CatchUp for the entries due.
func (c *Client) catchUpWith(ctx context.Context, s *core.Store, due []runs.Run) error {
	var errs []error
	for _, r := range due {
		if ctx.Err() != nil {
			break
		}
		if err := c.beside(ctx, s, r); !errors.Is(err, ErrStillOpen) {
			errs = append(errs, err)
		}
	}
	return errors.Join(append(errs, ctx.Err())...)
}

// beside fetches a run over a connection of its own, which a log that breaks off spoils.
func (c *Client) beside(ctx context.Context, s *core.Store, r runs.Run) error {
	dctx, cancel := context.WithTimeout(ctx, DialTimeout)
	defer cancel()
	other, err := dial(dctx, c.network, c.addr)
	if err != nil {
		return err
	}
	defer other.Close()
	if other.instance() != r.HostInstance {
		return errOtherHost
	}
	return other.fetch(ctx, s, r)
}

// catchUpBeside is CatchUp in the background for what is due now, so never for the run that is about to start. The
// function it returns gives it a moment to end, then ends it and waits until it no longer uses s.
func (c *Client) catchUpBeside(ctx context.Context, s *core.Store) (finish func()) {
	due, err := runs.DueOnHost(ctx, s, c.instance())
	if err != nil || len(due) == 0 {
		return func() {}
	}
	ctx, cancel := context.WithTimeout(ctx, besideLimit)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = c.catchUpWith(ctx, s, due) // what failed stays due
	}()
	return func() {
		defer cancel()
		select {
		case <-done:
		case <-time.After(catchUpGrace):
			cancel()
			<-done
		}
	}
}

// fetch brings the entry of a run up to date over c, which speaks to the host of the run.
func (c *Client) fetch(ctx context.Context, s *core.Store, r runs.Run) error {
	if r.State == runs.Pending {
		m, err := c.show(ctx, r.HostRun)
		if isNotFound(err) {
			return runs.LoseHostRun(ctx, s, r)
		}
		if err != nil {
			return err
		}
		if m.Open {
			return ErrStillOpen
		}
		sent, res, err := decodeEnd(m)
		if err != nil {
			return err
		}
		if err := runs.SettleHostRun(ctx, s, r.ID, sent, res); err != nil {
			return err
		}
	}
	return c.fetchLog(ctx, s, r)
}

func (c *Client) fetchLog(ctx context.Context, s *core.Store, r runs.Run) error {
	err := runs.ReplaceHostLog(ctx, s, r, func(w io.Writer) error { return c.Log(ctx, r.HostRun, 0, false, w) })
	if isNotFound(err) {
		return runs.GiveUpHostLog(ctx, s, r)
	}
	return err
}

func isNotFound(err error) bool {
	var perr *protocol.Error
	return errors.As(err, &perr) && perr.Code == string(output.CodeNotFound)
}

// errOtherHost is why a run is not looked for at an address: another data directory answers there.
var errOtherHost = errors.New("another qargus service than the one of the run answers there")

// reach connects to the host of the run. The address the run was started over comes first, then the one its name has
// now. Whoever answers has to be the service the run was started on; for a run of a service that named none, only the
// same address will do.
func reach(ctx context.Context, s *core.Store, r runs.Run) (*Client, error) {
	hosts, err := s.Hosts(ctx)
	if err != nil {
		return nil, err
	}
	var addresses []string
	for _, h := range hosts {
		if h.Address == r.HostAddress {
			addresses = append(addresses, h.Address)
			break
		}
	}
	for _, h := range hosts {
		if strings.EqualFold(h.Name, r.Host) && r.HostInstance != "" && !slices.Contains(addresses, h.Address) {
			addresses = append(addresses, h.Address)
		}
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("%w: the host %q of the run is no longer registered", core.ErrNotFound, r.Host)
	}
	for _, a := range addresses {
		c, derr := DialAddress(ctx, a)
		if derr == nil && r.HostInstance != "" && c.instance() != r.HostInstance {
			_ = c.Close()
			derr = fmt.Errorf("%s: %w", a, errOtherHost)
		}
		if derr == nil {
			return c, nil
		}
		err = errors.Join(err, derr)
	}
	return nil, err
}

// Settle asks the host of one run, as runs.Get returned it, for what is still due of it and returns the run as it is
// then. Nothing happens for a run with nothing due. The error says why something is still due, ErrStillOpen for a run
// that goes on; the run is usable beside it.
func Settle(ctx context.Context, s *core.Store, r runs.Run) (runs.Run, error) {
	if !r.Due() {
		return r, nil
	}
	if r.HostInstance == "" {
		return r, errors.New("the qargus service that ran it speaks a protocol before 5, which cannot send the result of an earlier run")
	}
	c, err := reach(ctx, s, r)
	if err == nil {
		err = c.fetch(ctx, s, r)
		_ = c.Close()
	}
	now, gerr := runs.Get(context.WithoutCancel(ctx), s, r.ID)
	if gerr != nil {
		return r, errors.Join(err, gerr)
	}
	return now, err
}

// CancelOnHost cancels a run this machine started on a host, as runs.Get returned it, waits until it has ended and
// returns it as the history has it then.
func CancelOnHost(ctx context.Context, s *core.Store, r runs.Run) (runs.Run, error) {
	if r.State != runs.Queued && r.State != runs.Running && r.State != runs.Pending {
		return r, fmt.Errorf("%w: run %s has already ended as %s", runs.ErrNotRunning, r.ID, r.State)
	}
	c, err := reach(ctx, s, r)
	if err != nil {
		return r, err
	}
	defer c.Close()
	m, err := c.one(ctx, protocol.Request{Command: protocol.CmdCancel, Run: r.HostRun}, protocol.TypeRun)
	if err != nil {
		if r.State == runs.Pending && r.HostInstance != "" {
			_ = c.fetch(ctx, s, r) // it may have ended by now, or be gone
		}
		return r, err
	}
	if r, err = awaitRecord(ctx, s, r); err != nil || r.State != runs.Pending {
		return r, err
	}
	sent, res, err := decodeEnd(m)
	if err == nil {
		err = runs.SettleHostRun(ctx, s, r.ID, sent, res)
	}
	if err != nil {
		return r, err
	}
	_ = c.fetchLog(ctx, s, r) // what is missing stays due
	return runs.Get(ctx, s, r.ID)
}

// awaitRecord waits until the process that follows the run has recorded its end or is gone.
func awaitRecord(ctx context.Context, s *core.Store, r runs.Run) (runs.Run, error) {
	for end := time.Now().Add(recordWait); r.State == runs.Queued || r.State == runs.Running; {
		if time.Now().After(end) {
			return r, fmt.Errorf("run %s was cancelled on the host, but the qargus that follows it did not record that", r.ID)
		}
		select {
		case <-ctx.Done():
			return r, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
		var err error
		if r, err = runs.Get(ctx, s, r.ID); err != nil {
			return r, err
		}
	}
	return r, nil
}
