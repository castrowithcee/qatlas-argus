package main

import (
	"os"

	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-argus/internal/cli"
	"github.com/castrowithcee/qatlas-argus/internal/tui"
)

func main() {
	var interactive func() error
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		interactive = func() error {
			// Without an updater the interface goes on without the update.
			updater, _ := cli.NewUpdater()
			return tui.Run(os.Stdout, os.Environ(), updater)
		}
	}
	os.Exit(cli.RunWith(os.Args[1:], os.Stdout, os.Stderr, interactive))
}
