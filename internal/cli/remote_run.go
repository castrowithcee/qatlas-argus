package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// remoteRun runs the recipe on the host and shows its log as it comes. Ctrl+C cancels the run on the host, as
// it does locally, and the end of the run sets the exit code.
func remoteRun(c *cobra.Command, program *cobracli.Program, exit *int, host string, req runs.Request) error {
	sig, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	// The signal does not end the request: the cancelled run ends it, with its result.
	ctx, abort := context.WithCancel(c.Context())
	defer abort()
	cl, err := dialHost(ctx, host)
	if err != nil {
		return err
	}
	defer cl.Close()
	id := make(chan string, 1)
	finish := cancelOnSignal(ctx, sig, abort, host, id)
	raw, err := cl.Run(ctx, req.Project, req.Recipe, req.Commit, req.TargetBranch, req.Args, announceRemote(c, id))
	if cerr := finish(); cerr != nil {
		return remoteFailure(host, cerr)
	}
	if err != nil {
		return remoteFailure(host, err)
	}
	fields, err := decodeFields(raw)
	if err != nil {
		return err
	}
	r := runs.Run{State: runs.State(fmt.Sprint(fieldValue(fields, "state")))}
	if code, ok := fieldValue(fields, "exit_code").(int64); ok {
		n := int(code)
		r.ExitCode = &n
	}
	*exit = runExit(r)
	return encodeRemoteRun(c, program, raw)
}

// cancelOnSignal cancels the run on the host once sig ends and the id of the run is known. If that fails, it
// ends the request with abort. finish stops the watcher and returns what it failed with.
func cancelOnSignal(ctx context.Context, sig context.Context, abort func(), host string, id <-chan string) (finish func() error) {
	finished, gone := make(chan struct{}), make(chan struct{})
	failed := make(chan error, 1)
	go func() {
		defer close(gone)
		select {
		case <-sig.Done():
		case <-finished:
			return
		}
		select {
		case runID := <-id:
			// A second connection, as the first one carries the run.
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

// announceRemote writes the log and the start of the run to standard error as the local run does, and passes
// the id of the run on to id.
func announceRemote(c *cobra.Command, id chan<- string) func(protocol.Message) {
	return func(m protocol.Message) {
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
	}
}

func cancelOnHost(ctx context.Context, host, runID string) error {
	cl, err := dialHost(ctx, host)
	if err != nil {
		return err
	}
	defer cl.Close()
	_, err = cl.Cancel(ctx, runID)
	return err
}

func remoteCancel(c *cobra.Command, program *cobracli.Program, host, id string) error {
	cl, err := dialHost(c.Context(), host)
	if err != nil {
		return err
	}
	defer cl.Close()
	raw, err := cl.Cancel(c.Context(), id)
	if err != nil {
		return remoteFailure(host, err)
	}
	return encodeRemoteRun(c, program, raw)
}

// remoteList shows the running runs (status) or the running and waiting runs (queue) of the host.
func remoteList(c *cobra.Command, program *cobracli.Program, host string, queue bool) error {
	cl, err := dialHost(c.Context(), host)
	if err != nil {
		return err
	}
	defer cl.Close()
	if queue {
		raw, err := cl.Queue(c.Context())
		if err != nil {
			return remoteFailure(host, err)
		}
		return encodeRemoteRuns(c, program, raw, runs.QueueColumns)
	}
	raw, err := cl.Status(c.Context())
	if err != nil {
		return remoteFailure(host, err)
	}
	return encodeRemoteRuns(c, program, raw, runs.ListColumns)
}

// remoteLog writes the log of a run of the host; Ctrl+C ends only the following.
func remoteLog(c *cobra.Command, host, id string, tail int, follow bool) error {
	ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cl, err := dialHost(ctx, host)
	if err != nil {
		return err
	}
	defer cl.Close()
	if err := cl.Log(ctx, id, tail, follow, c.OutOrStdout()); err != nil && !errors.Is(err, context.Canceled) {
		return remoteFailure(host, err)
	}
	return nil
}
