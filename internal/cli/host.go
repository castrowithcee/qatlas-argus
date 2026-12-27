package cli

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// statusReachable is the status of a host that answered; a host that did not has the code of its failure.
const statusReachable = "reachable"

func newHostCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "host",
		Short: "Add, remove and list the hosts that run tests for qargus",
		Long: "A host is the qargus service (`qargus serve`) of another machine, reached through a local address that\n" +
			"Qatlas Relay or an SSH tunnel provides: the path of a Unix socket, or 127.0.0.1:<port>, [::1]:<port> or\n" +
			"localhost:<port>. qargus opens and reaches no other network address.\n\n" +
			"For example, to reach the service of the machine ci.example over SSH:\n" +
			"  ssh -N -L /tmp/qargus-ci.sock:/run/user/<uid>/qatlas-argus/serve.sock <user>@ci.example\n" +
			"  qargus host add ci /tmp/qargus-ci.sock\n\n" +
			"`qargus test run --host <name>` runs a recipe there. To have recipes go to hosts without naming one, see\n" +
			"`qargus help offloading`.",
	}
	cmd.AddCommand(newHostAdd(program), newHostRemove(program), newHostList(program))
	return cmd
}

// hostFailure turns an error of the host operations or of connecting to a host into a diagnostic with a next
// step. The codes: not-found for an unknown host, unreachable when no service answers and incompatible when the
// protocols do not match; the kit has no constant for the last one.
func hostFailure(host string, err error) error {
	var perr *protocol.Error
	switch {
	case errors.Is(err, client.ErrUnreachable):
		return &cli.Failure{Code: output.CodeUnreachable, Message: fmt.Sprintf("host %q: %v", host, err), Cause: err,
			NextStep: "Check that the Qatlas Relay client or the SSH tunnel for the host runs and that `qargus serve` runs there."}
	case errors.As(err, &perr) && perr.Code == protocol.CodeIncompatible:
		return &cli.Failure{Code: output.Code(protocol.CodeIncompatible), Message: fmt.Sprintf("host %q: %s", host, perr.Message), Cause: err,
			NextStep: "Update qargus on the older side (this machine or the host) so that both speak the same protocol."}
	case errors.Is(err, core.ErrNotFound):
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), Cause: err, NextStep: "Run `qargus host list` to see the hosts."}
	case errors.Is(err, core.ErrExists):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), Cause: err, NextStep: "Run `qargus host list` to see the hosts.", Usage: true}
	case errors.Is(err, core.ErrInvalid):
		return &cli.Failure{Code: output.CodeInvalidRequest, Message: err.Error(), Cause: err,
			NextStep: "Use the path of a Unix socket or 127.0.0.1:<port>, [::1]:<port> or localhost:<port>.", Usage: true}
	}
	return err
}

func newHostAdd(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "add <name> <address>",
		Short: "Add a host with the local address that reaches its service",
		Long: "Add a host. The address is the absolute path of a Unix socket, or 127.0.0.1:<port>, [::1]:<port> or\n" +
			"localhost:<port>. Any other address is refused as invalid. The name starts with a letter or digit and\n" +
			"has letters, digits, dot, underscore and dash. Nothing connects yet: see `qargus host list`.",
		Args: cobra.ExactArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				h, err := s.AddHost(c.Context(), args[0], args[1])
				if err != nil {
					return hostFailure(args[0], err)
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
					{Name: "name", Value: h.Name}, {Name: "address", Value: h.Address}, {Name: "created", Value: stamp(h.CreatedAt)},
				}})
			})
		},
	}
}

func newHostRemove(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a host from qargus",
		Long: "Remove the entry of the host. The service of the host and its runs are not touched. The host also leaves\n" +
			"every order of the offload (see `qargus help offloading`), and the output names them. An order that is empty\n" +
			"then stays empty: offloaded recipes do not start until it has a machine again.",
		Args: cobra.ExactArgs(1),
	}
	gate := program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.RunE = func(c *cobra.Command, args []string) error {
		return withStore(func(s *core.Store) error {
			h, err := s.FindHost(c.Context(), args[0])
			if err != nil {
				return hostFailure(args[0], err)
			}
			return gate.Run(cobracli.Request{Question: fmt.Sprintf("Remove the host %q from qargus?", h.Name)}, func() error {
				_, use, err := s.RemoveHost(c.Context(), h.Name)
				if err != nil {
					return hostFailure(h.Name, err)
				}
				dropped, err := droppedFields(c, s, use)
				if err != nil {
					return err
				}
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Object{Fields: append([]output.Field{{Name: "removed", Value: h.Name}}, dropped...)})
			})
		})
	}
	return cmd
}

func newHostList(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the hosts with their status and qargus version",
		Long: "List the hosts. Each one is asked for its status: reachable with the version of its qargus, unreachable\n" +
			"when no service answers within a few seconds, or incompatible when its protocol does not match this one.\n" +
			"The version is empty unless the host is reachable.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				all, err := s.Hosts(c.Context())
				if err != nil {
					return err
				}
				rows := probeHosts(c.Context(), s, all)
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Collection{Columns: []string{"name", "address", "status", "version"}, Rows: rows})
			})
		},
	}
}

// probeHosts asks every host for its status at once; the row of a host is name, address, status and version.
func probeHosts(ctx context.Context, s *core.Store, all []core.Host) []output.Row {
	rows := make([]output.Row, len(all))
	var wg sync.WaitGroup
	for i, h := range all {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status, version := probeHost(ctx, s, h)
			rows[i] = output.Row{"name": h.Name, "address": h.Address, "status": status, "version": version}
		}()
	}
	wg.Wait()
	return rows
}

// probeHost connects to the host and returns its status and the version of its qargus. Results of earlier runs that are
// still due from it are fetched on the way.
func probeHost(ctx context.Context, s *core.Store, h core.Host) (status, version string) {
	cl, err := client.DialAddress(ctx, h.Address)
	if err != nil {
		var f *cli.Failure
		if errors.As(hostFailure(h.Name, err), &f) {
			return string(f.Code), ""
		}
		return string(output.CodeUnreachable), ""
	}
	defer cl.Close()
	catchUp(ctx, s, cl)
	return statusReachable, cl.Hello.Version
}
