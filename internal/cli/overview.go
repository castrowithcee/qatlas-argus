package cli

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/doctor"
	"github.com/castrowithcee/qatlas-argus/internal/core/overview"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/daemon"
	"github.com/castrowithcee/qatlas-argus/internal/service"
)

// overviewColumns are the columns of every row of the overview; a row leaves the ones that do not apply to its
// section empty.
var overviewColumns = []string{"section", "id", "project", "recipe", "args", "state", "position", "started", "ended", "duration_ms",
	"reason", "passed", "failed", "skipped", "count", "violations", "name", "address", "version", "expires", "days_left", "error",
	"severity", "subject", "cause", "next_step", "host"}

func newOverviewCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "overview",
		Short: "Show what needs attention across all projects and hosts",
		Long: "List, over all projects of this machine, what the terminal interface shows on its page Overview. Every row has a\n" +
			"section: running and waiting (test runs of this machine, a waiting one with its position, or with the\n" +
			"reason vault-locked while it waits for the vault, and those a qargus here follows on a host, with the host and\n" +
			"the position there), failed (the\n" +
			"recipes with an open failure and its arguments, with the counts of failed tests where they were read, and with\n" +
			"the host for a run started on one), flaky\n" +
			"(tests that failed and passed on the same commit within the last seven days, with the failed run as id, the\n" +
			"count and, as ended, the last failure, see `qargus test flaky`), watch\n" +
			"(watched projects whose last query of the remote failed, with the state failed and the message as error; they\n" +
			"get no automatic runs until a query succeeds), git_access (Git accesses whose token expires within 14 days or\n" +
			"has expired, with state expiring or expired, expires and days_left), code (projects over a code limit, see `qargus code check`, and\n" +
			"projects whose directory is gone or that could not be read), service (the service of this machine, see\n" +
			"`qargus service status`; its state is\n" +
			"running, by_hand, stopped, not_installed, unsupported or error), host (each host, asked at once: state\n" +
			"reachable, unreachable or incompatible, see `qargus host list`) and doctor (the errors and warnings of\n" +
			"`qargus doctor`, with id, severity, subject, cause and next_step). An unreachable host and a problem of\n" +
			"doctor are states, not a failure of the command, which exits with 0. Rows come in this order of\n" +
			"sections. Each run row names the run id, project and recipe, so `qargus test log <id>` and\n" +
			"`qargus test run <project> <recipe>` follow. The command asks the remotes of the projects, as doctor does, and\n" +
			"measures the code of every project, which takes as long as `code check` for each of them. It does not take\n" +
			"--host.\n\n" +
			"A failure is gone once the same recipe has passed with the same arguments or without any, which by custom\n" +
			"runs everything. A pass with other arguments leaves it, as it tested only a part. A run you cancelled or that\n" +
			"was lost says nothing, so the run before it counts. Each host counts apart from this machine: a pass on one\n" +
			"does not clear a failure on the other. The arguments of a run are unknown if it was recorded before\n" +
			"qargus kept them: args is then null in JSON and " + runs.UnknownArgs + " in the other formats. Such runs count as runs\n" +
			"with the same arguments, but never as runs without any.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			var rows []output.Row
			err := withStore(func(s *core.Store) error {
				var err error
				rows, err = overviewRows(c.Context(), s, program.Format() != output.FormatJSON)
				return err
			})
			if err != nil {
				return failure(err)
			}
			return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: overviewColumns, Rows: rows})
		},
	}
}

// overviewRows are all rows; text gives the arguments of the runs as text.
func overviewRows(ctx context.Context, s *core.Store, text bool) ([]output.Row, error) {
	q, err := overview.Read(ctx, s)
	if err != nil {
		return nil, err
	}
	hosts, err := s.Hosts(ctx)
	if err != nil {
		return nil, err
	}
	// The self-check asks remotes, so it runs beside everything else.
	checkCtx, stopCheck := context.WithCancel(ctx)
	defer stopCheck()
	checked := make(chan []output.Row, 1)
	go func() { checked <- doctorRows(checkCtx) }()
	now := time.Now()
	var rows []output.Row
	for _, r := range q.Running {
		rows = append(rows, runRow("running", r, now, text))
	}
	rows = append(rows, waitingRows(q.Waiting, now, text)...)
	for _, f := range q.Failed {
		row := runRow("failed", f.Run, now, text)
		row["ended"] = f.Run.Ended.Format(time.RFC3339)
		if f.Result != nil {
			row["passed"], row["failed"], row["skipped"] = f.Result.Passed, f.Result.Failed, f.Result.Skipped
		}
		rows = append(rows, row)
	}
	for _, f := range q.Flaky {
		rows = append(rows, flakyRow(f))
	}
	for _, p := range q.WatchFailed() {
		rows = append(rows, output.Row{"section": "watch", "project": p.Name, "state": string(runs.Failed), "error": p.Watch.Error})
	}
	rows = append(rows, accessRows(q.Expiring, now)...)
	for _, st := range overview.CheckAll(ctx, s, q.Projects) {
		if st.State == overview.CodeChecked && st.Violations == 0 {
			continue
		}
		row := output.Row{"section": "code", "project": st.Project.Name, "state": string(st.State), "error": st.Err}
		if st.State == overview.CodeChecked {
			row["violations"] = st.Violations
		}
		rows = append(rows, row)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows = append(rows, serviceRow(ctx))
	for _, h := range probeHosts(ctx, s, hosts) {
		h["section"], h["state"] = "host", h["status"]
		delete(h, "status")
		rows = append(rows, h)
	}
	return append(rows, <-checked...), nil
}

// doctorRows are the errors and warnings of the self-check; why it could not run is a row too.
func doctorRows(ctx context.Context) []output.Row {
	problems, err := doctor.Problems(ctx, doctorOptions)
	var rows []output.Row
	for _, f := range problems {
		rows = append(rows, problemRow(f))
		rows[len(rows)-1]["section"] = "doctor"
	}
	if err != nil {
		rows = append(rows, output.Row{"section": "doctor", "state": "error", "error": err.Error()})
	}
	return rows
}

// waitingRows are the queued runs with their place; a run that waits for the vault has a reason instead.
func waitingRows(waiting []runs.Run, now time.Time, text bool) []output.Row {
	var rows []output.Row
	for _, r := range waiting {
		row := runRow("waiting", r, now, text)
		row["position"], row["reason"] = int64(r.Position), r.Reason
		if text && r.AwaitsVault() {
			row["position"] = nil
		}
		rows = append(rows, row)
	}
	return rows
}

// flakyRow is a flaky test, with the run that failed last.
func flakyRow(f runs.Flaky) output.Row {
	row := output.Row{"section": "flaky", "id": f.Failed.ID, "project": f.Project, "recipe": f.Recipe,
		"count": int64(f.Count), "ended": f.Last.Format(time.RFC3339)}
	if f.Test != nil {
		row["name"] = strings.TrimPrefix(f.Test.Suite+" "+f.Test.Name, " ")
	}
	return row
}

// accessRows are the Git accesses whose token expires soon or has expired.
func accessRows(expiring []core.GitAccess, now time.Time) []output.Row {
	var rows []output.Row
	for _, a := range expiring {
		days, _ := a.DaysLeft(now)
		state := "expiring"
		if days < 0 {
			state = "expired"
		}
		rows = append(rows, output.Row{"section": "git_access", "id": a.ID, "name": a.Name, "state": state,
			"expires": a.Expires, "days_left": int64(days)})
	}
	return rows
}

func runRow(section string, r runs.Run, now time.Time, text bool) output.Row {
	return output.Row{"section": section, "id": r.ID, "project": r.Project, "recipe": r.Recipe,
		"args": runs.ArgsValue(r, text), "state": string(r.State), "started": r.Started.Format(time.RFC3339),
		"duration_ms": r.Duration(now).Milliseconds(), "host": runs.HostFields(r)[0].Value}
}

// serviceRow is the service of this machine; what keeps it from being read is its state.
func serviceRow(ctx context.Context) output.Row {
	row := output.Row{"section": "service"}
	d, err := daemon.New(daemonHost)
	var st daemon.Status
	if err == nil {
		st, err = d.Status(ctx)
	}
	switch {
	case errors.Is(err, service.ErrUnsupported):
		row["state"] = "unsupported"
	case err != nil:
		row["state"], row["error"] = "error", err.Error()
	case st.Running:
		row["state"], row["version"] = "running", st.Version
	case st.ByHand:
		row["state"], row["version"] = "by_hand", st.Version
	case st.Installed:
		row["state"] = "stopped"
	default:
		row["state"] = "not_installed"
	}
	return row
}
