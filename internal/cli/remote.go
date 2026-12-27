package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

const (
	hostFlag       = "host"
	hostAnnotation = "qargus/host"
)

// addHostFlag adds the global option --host. Only the commands marked by allowHost accept it.
func addHostFlag(root *cobra.Command) {
	root.PersistentFlags().String(hostFlag, "", "run the command on this host (see `qargus host`) instead of this machine")
	root.PersistentPreRunE = func(c *cobra.Command, _ []string) error {
		if c.Flag(hostFlag).Changed && c.Annotations[hostAnnotation] == "" {
			return &cli.Failure{Code: output.CodeInvalidRequest, Message: fmt.Sprintf("--host does not apply to `%s`", c.CommandPath()),
				NextStep: "Use --host only with test run, test cancel, test status, test queue and test log.", Usage: true}
		}
		return nil
	}
}

// allowHost marks the commands that run on a host with --host.
func allowHost(cmds ...*cobra.Command) {
	for _, c := range cmds {
		if c.Annotations == nil {
			c.Annotations = map[string]string{}
		}
		c.Annotations[hostAnnotation] = "1"
	}
}

// hostName is the host the command runs on and whether --host is given.
func hostName(c *cobra.Command) (string, bool) {
	f := c.Flag(hostFlag)
	return f.Value.String(), f.Changed
}

// catchUpLimit bounds how long a command that has done its work fetches results still due from the host it spoke to.
const catchUpLimit = 2 * time.Second

// onHost looks the host up in the own table and runs fn with a connection to it. Then it fetches the results of
// earlier runs that are still due from the host; what goes wrong there is no failure of the command.
func onHost(ctx context.Context, name string, fn func(s *core.Store, cl *client.Client) error) error {
	return withStore(func(s *core.Store) error {
		h, err := s.FindHost(ctx, name)
		if err != nil {
			return hostFailure(name, err)
		}
		cl, err := client.DialAddress(ctx, h.Address)
		if err != nil {
			return hostFailure(name, err)
		}
		defer cl.Close()
		if err := fn(s, cl); err != nil {
			return err
		}
		catchUp(ctx, s, cl)
		return nil
	})
}

func catchUp(ctx context.Context, s *core.Store, cl *client.Client) {
	ctx, cancel := context.WithTimeout(ctx, catchUpLimit)
	defer cancel()
	_ = cl.CatchUp(ctx, s) // what failed stays due
}

// remoteFailure gives an error of a request to a host the diagnostic the command line gives it locally: the
// service sends the code and the next step.
func remoteFailure(host string, err error) error {
	var perr *protocol.Error
	if errors.As(err, &perr) && perr.Code != protocol.CodeIncompatible {
		return &cli.Failure{Code: output.Code(perr.Code), Message: perr.Message, Cause: err, NextStep: perr.NextStep}
	}
	return hostFailure(host, err)
}
