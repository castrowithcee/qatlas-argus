package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

func newFetchCommand(program *cobracli.Program, exit *int) *cobra.Command {
	return &cobra.Command{
		Use:   "fetch <run>",
		Short: "Fetch the files of a run on a host to this machine",
		Long: "Bring the files that a run this machine started on a host kept there (see `qargus help recipe-environment`)\n" +
			"into the folder files/<run> of the data directory, where the files of local runs are too. <run> is the id the\n" +
			"run has in the history of this machine. Files are only transferred by this command, never on their own, and\n" +
			"qargus never opens or starts them. The size limit and the retention of this machine apply (see `qargus\n" +
			"retention`): files beyond the limit are left out, the largest first, and listed with the reason, which is no\n" +
			"failure. Files that are here already are kept, so an interrupted fetch can be repeated. A result still due\n" +
			"from the host is fetched first, as `qargus test result` does.\n\n" +
			"files_dir is the folder here, fetched_* the files written now, present_* those that were here already,\n" +
			"omitted those left out, host_removed_files those the size limit of the host had removed, and host_files_gone\n" +
			"is true when the host no longer has the files it had.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				r, err := runs.Get(c.Context(), s, args[0])
				if err != nil {
					return testFailure(err)
				}
				r = settle(c, s, r, settleResultLimit)
				if err := runs.FetchableRun(r); err != nil {
					return fetchFailure(r, err)
				}
				ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
				defer stop()
				_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: fetching the files of run %s from the host %s\n", r.ID, r.Host)
				got, err := client.FetchFiles(ctx, s, r)
				if ctx.Err() != nil && err != nil {
					*exit = exitCancelled
					_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: interrupted; repeat `%s`, the files fetched so far are kept\n", runs.FetchCommand(r.ID))
					return nil
				}
				if err != nil {
					return fetchFailure(r, err)
				}
				return encodeFetched(c, program, r, got)
			})
		},
	}
}

// fetchFailure gives an error of a fetch of the files of r its next step.
func fetchFailure(r runs.Run, err error) error {
	next := func(code output.Code, step string) error {
		return &cli.Failure{Code: code, Message: err.Error(), Cause: err, NextStep: step}
	}
	switch {
	case errors.Is(err, runs.ErrFilesBusy):
		return next(output.CodeRuntime, "Wait until the other fetch has ended, then repeat the command.")
	case errors.Is(err, client.ErrOtherHost):
		return next(output.CodeUnreachable, "Point the host at the service the run was started on (see `qargus host list`), then repeat the command.")
	case errors.Is(err, core.ErrInvalid):
		step := "Run `qargus test result " + r.ID + "` to see the run and its files."
		if r.Host != "" && (r.State == runs.Queued || r.State == runs.Running || r.State == runs.Pending) {
			step = "Repeat the command once the run has ended; `qargus test result " + r.ID + "` shows its state."
		}
		return next(output.CodeInvalidRequest, step)
	case errors.Is(err, context.Canceled):
		return err
	}
	return remoteFailure(r.Host, err)
}

func encodeFetched(c *cobra.Command, program *cobracli.Program, r runs.Run, got runs.FilesFetched) error {
	text := program.Format() != output.FormatJSON
	size := func(n int64) any {
		if text {
			return core.FormatBytes(n)
		}
		return n
	}
	type omission struct {
		Reason string `json:"reason"`
		Files  int    `json:"files"`
		Bytes  int64  `json:"bytes"`
		Text   string `json:"text"`
	}
	var omitted []omission
	count := 0
	for _, o := range got.Omitted {
		why := runs.OmissionText(o, got.Limit)
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: left out %s\n", why)
		omitted = append(omitted, omission{o.Reason, o.Count, o.Bytes, why})
		count += o.Count
	}
	if got.Gone {
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: the host %s no longer has the files of run %s\n", r.Host, r.ID)
	}
	var list, dir, removed, gone any
	switch {
	case len(omitted) == 0:
	case text:
		list = fmt.Sprintf("%d, see the notes above", count)
	default:
		raw, err := json.Marshal(omitted)
		if err != nil {
			return err
		}
		list = json.RawMessage(raw)
	}
	if got.Dir != "" {
		dir = got.Dir
	}
	if got.HostRemoved > 0 {
		removed = int64(got.HostRemoved)
	}
	if got.Gone || !text {
		gone = got.Gone
	}
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
		{Name: "id", Value: r.ID}, {Name: "host", Value: r.Host}, {Name: "files_dir", Value: dir},
		{Name: "fetched_files", Value: int64(got.Fetched)}, {Name: "fetched_bytes", Value: size(got.FetchedBytes)},
		{Name: "present_files", Value: int64(got.Present)}, {Name: "present_bytes", Value: size(got.PresentBytes)},
		{Name: "omitted", Value: list}, {Name: "limit_bytes", Value: size(got.Limit)},
		{Name: "host_removed_files", Value: removed}, {Name: "host_files_gone", Value: gone},
	}})
}
