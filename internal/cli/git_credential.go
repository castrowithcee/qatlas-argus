package cli

import (
	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// newGitCredentialCommand is the credential helper for a token of the vault, which only Git starts.
func newGitCredentialCommand() *cobra.Command {
	return &cobra.Command{
		Use:    core.GitCredentialCommand + " <action>",
		Short:  "Give Git the token of a running fetch; started by Git only",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return core.AnswerGitCredential(c.Context(), args[0], c.InOrStdin(), c.OutOrStdout())
		},
	}
}
