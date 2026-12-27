package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/retention"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// remoteRun runs the recipe on the host, shows its log as it comes and keeps the run in the history of this machine.
// Ctrl+C cancels the run on the host, as it does locally, and the end of the run sets the exit code.
func remoteRun(c *cobra.Command, program *cobracli.Program, exit *int, host string, req runs.Request) error {
	sig, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	// The signal does not end the request: the cancelled run ends it, with its result.
	ctx, abort := context.WithCancel(c.Context())
	defer abort()
	return withStore(func(s *core.Store) error {
		h, err := s.FindHost(ctx, host)
		if err != nil {
			return hostFailure(host, err)
		}
		id := make(chan string, 1)
		finish := cancelOnSignal(ctx, sig, abort, func() (core.Host, bool) { return h, true }, id)
		ran, err := client.RunOnHost(ctx, s, h, req, announceRemote(c, id))
		return endRemoteRun(c, program, exit, s, h.Name, ran, finish(), err)
	})
}

// endRemoteRun reports a run on a host that has ended or broken off: cerr is what cancelling it failed with, err what
// the request failed with.
func endRemoteRun(c *cobra.Command, program *cobracli.Program, exit *int, s *core.Store, host string, ran client.HostedRun, cerr, err error) error {
	if ran.HistoryErr != nil {
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: the history of this machine lacks the run on the host or a part of it: %v\n", ran.HistoryErr)
	}
	if cerr != nil {
		return remoteFailure(host, cerr)
	}
	if err != nil {
		if ran.Local.State == runs.Pending {
			_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: the run may go on on the host; `qargus test result %s` fetches its result\n", ran.Local.ID)
		}
		return remoteFailure(host, err)
	}
	fields, err := decodeFields(ran.Raw)
	if err != nil {
		return err
	}
	r := runs.Run{State: runs.State(fmt.Sprint(fieldValue(fields, "state")))}
	if code, ok := fieldValue(fields, "exit_code").(int64); ok {
		n := int(code)
		r.ExitCode = &n
	}
	*exit = runExit(r)
	err = encodeHostedRun(c, program, fields, host, ran.Local.ID)
	// As after a local run: a machine that only starts runs on hosts keeps their logs within limits too.
	_, _, _ = retention.RunDaily(c.Context(), s, time.Now())
	return err
}

// cancelOnSignal cancels the run on the host once sig ends and the id of the run is known. sent tells which host has
// the request; while none has, the signal ends the requests with abort. A cancel that fails does so too. finish stops
// the watcher and returns what it failed with.
func cancelOnSignal(ctx context.Context, sig context.Context, abort func(), sent func() (core.Host, bool), id <-chan string) (finish func() error) {
	finished, gone := make(chan struct{}), make(chan struct{})
	failed := make(chan error, 1)
	go func() {
		defer close(gone)
		select {
		case <-sig.Done():
		case <-finished:
			return
		}
		if _, ok := sent(); !ok {
			abort()
			return
		}
		select {
		case runID := <-id:
			// A second connection, as the first one carries the run.
			host, _ := sent()
			if err := cancelOnHost(ctx, host, runID); err != nil {
				failed <- err
				abort()
			}
		case <-finished:
		}
	}()
	return func() error {
		close(finished)
		<-gone
		select {
		case err := <-failed:
			return err
		default:
			return nil
		}
	}
}

// announceRemote writes the log and the start of the run to standard error as the local run does, once with the ID the
// run has in the history of this machine, and passes the ID on the host on to id.
func announceRemote(c *cobra.Command, id chan<- string) func(protocol.Message, runs.Run) {
	kept := false
	return func(m protocol.Message, local runs.Run) {
		if m.Type == protocol.TypeLog {
			_, _ = io.WriteString(c.ErrOrStderr(), m.Text)
			return
		}
		fields, err := decodeFields(m.Run)
		if err != nil {
			return
		}
		select {
		case id <- fmt.Sprint(fieldValue(fields, "id")):
		default:
		}
		state := "started"
		if m.Type == protocol.TypeQueued {
			state = fmt.Sprintf("queued at position %d", fieldValue(fields, "position"))
		}
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: run %s %s, log %s\n", fieldValue(fields, "id"), state, fieldValue(fields, "log"))
		if local.Host != "" && !kept {
			kept = true
			_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: the history of this machine has it as run %s, log %s\n", local.ID, local.Log)
		}
	}
}

func cancelOnHost(ctx context.Context, host core.Host, runID string) error {
	cl, err := client.DialAddress(ctx, host.Address)
	if err != nil {
		return err
	}
	defer cl.Close()
	_, err = cl.Cancel(ctx, runID)
	return err
}

func remoteCancel(c *cobra.Command, program *cobracli.Program, host, id string) error {
	return onHost(c.Context(), host, func(_ *core.Store, cl *client.Client) error {
		raw, err := cl.Cancel(c.Context(), id)
		if err != nil {
			return remoteFailure(host, err)
		}
		return encodeRemoteRun(c, program, raw)
	})
}

// remoteList shows the running runs (status) or the running and waiting runs (queue) of the host.
func remoteList(c *cobra.Command, program *cobracli.Program, host string, queue bool) error {
	return onHost(c.Context(), host, func(_ *core.Store, cl *client.Client) error {
		list, columns := cl.Status, runs.ListColumns
		if queue {
			list, columns = cl.Queue, runs.QueueColumns
		}
		raw, err := list(c.Context())
		if err != nil {
			return remoteFailure(host, err)
		}
		return encodeRemoteRuns(c, program, raw, columns)
	})
}

// remoteLog writes the log of a run of the host; Ctrl+C ends only the following.
func remoteLog(c *cobra.Command, host, id string, tail int, follow bool) error {
	ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return onHost(ctx, host, func(_ *core.Store, cl *client.Client) error {
		if err := cl.Log(ctx, id, tail, follow, c.OutOrStdout()); err != nil && !errors.Is(err, context.Canceled) {
			return remoteFailure(host, err)
		}
		return nil
	})
}

// settle fetches what is still due of a run this machine started on a host, within limit, and says on standard error
// what stays due. It never fails: the history shows what it has.
func settle(c *cobra.Command, s *core.Store, r runs.Run, limit time.Duration) runs.Run {
	if !r.Due() {
		return r
	}
	ctx, cancel := context.WithTimeout(c.Context(), limit)
	defer cancel()
	now, err := client.Settle(ctx, s, r)
	what := "the result of run %s is still due from the host %s: %v\n"
	if now.State != runs.Pending {
		what = "the log of run %s may lack a part that is still due from the host %s: %v\n"
	}
	if err != nil {
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: "+what, now.ID, now.Host, err)
	}
	return now
}

// cancelRun cancels a run of this machine, or on its host one that this machine started there.
func cancelRun(ctx context.Context, s *core.Store, id string) (runs.Run, error) {
	r, err := runs.Get(ctx, s, id)
	if err != nil || r.Host == "" {
		if err == nil {
			r, err = runs.Cancel(ctx, s, id)
		}
		return r, testFailure(err)
	}
	got, err := client.CancelOnHost(ctx, s, r)
	switch {
	case errors.Is(err, runs.ErrNotRunning):
		return got, testFailure(err)
	case err != nil:
		return got, remoteFailure(r.Host, err)
	}
	return got, nil
}
