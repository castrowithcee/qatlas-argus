package cli

import (
	"os"

	"golang.org/x/term"
)

// atTerminal reports whether a person sits at qargus: input and output are a terminal, as for the interface.
// Tests replace it.
var atTerminal = func() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}
