// Package helptopics holds the help topics that ship inside the binary.
package helptopics

import "github.com/castrowithcee/qatlas-kit/helptopics"

// All returns the topics in the order a newcomer reads them.
func All() []helptopics.Topic {
	return []helptopics.Topic{{
		Name:  "about",
		Short: "What qargus is and what it is for",
		Text:  overview,
	}}
}

const overview = `qargus makes a codebase and its tests visible and runs the tests on this machine.

More help:
- qargus --help: all commands and help topics
- qargus <command> --help: one command
- qargus help <topic>: one help topic`
