// Package helptopics holds the help topics that ship inside the binary.
package helptopics

import "github.com/castrowithcee/qatlas-kit/helptopics"

// All returns the topics in the order a newcomer reads them.
func All() []helptopics.Topic {
	return []helptopics.Topic{{
		Name:  "about",
		Short: "What qargus is and what it is for",
		Text:  overview,
	}, {
		Name:  "status-command",
		Short: "Report the state of a run on a commit to a code platform",
		Text:  statusCommand,
	}}
}

const overview = `qargus makes a codebase and its tests visible and runs the tests on this machine.

More help:
- qargus --help: all commands and help topics
- qargus <command> --help: one command
- qargus help <topic>: one help topic`

const statusCommand = `A project can have a status command: a program that qargus calls with the state of every run on a
commit, so a code platform can show the result next to the commit, as it does for a CI.

Set it with qargus project set <project> --status-command <program> (or in the project dialog of the
terminal interface). Give a program name found in PATH or a path, without arguments. An empty value
(--status-command "") removes it. The setting belongs to you: qargus never takes it from a project or a
commit. qargus does not store a token or read any credentials. The program brings its own login.

When it is called
- When a run on a commit (qargus test run --commit) starts, with QARGUS_STATE=running.
- When it ends, with passed, failed or cancelled.
- When a run is marked as lost, with lost.
- When a waiting run is cancelled before it starts, with cancelled.
Runs without a commit never call it.

How it is called
The program starts without a shell, without arguments, in the data folder of qargus, never in the project.
It gets the environment of qargus plus these variables, which are data, never code:
- QARGUS_PROJECT: the name of the project
- QARGUS_RECIPE: the recipe that runs
- QARGUS_RUN: the id of the run
- QARGUS_COMMIT: the full commit id
- QARGUS_REMOTE_URL: the URL of the remote of the project, without credentials; empty if it has none
- QARGUS_STATE: running, passed, failed, cancelled or lost
- QARGUS_EXIT_CODE: the exit code of the recipe, only when the run has ended and has one
- QARGUS_DESCRIPTION: a short text with the recipe, the state and the duration

If it fails
The program may run for 30 seconds, then it is ended. Its output goes into the log of the run, with
secrets removed. A failure or timeout shows as a notice on the run and changes neither the state nor the
exit code of the run. qargus does not try again.

Example for GitHub (needs the gh program, logged in with a token that may set commit statuses)

    #!/bin/sh
    # Reports a qargus run as a commit status on GitHub.
    set -eu
    case "$QARGUS_STATE" in
    running) state=pending ;;
    passed) state=success ;;
    failed) state=failure ;;
    *) state=error ;; # cancelled, lost
    esac
    # Use the repository of the remote, or fix it: repo=example-org/shop
    repo=$(printf '%s' "$QARGUS_REMOTE_URL" | sed -E 's#^.*github\.com[:/]##; s#\.git$##')
    gh api "repos/$repo/statuses/$QARGUS_COMMIT" \
        -f state="$state" \
        -f context="qargus/$QARGUS_RECIPE" \
        -f description="$QARGUS_DESCRIPTION"

Make the script executable, then run: qargus project set shop --status-command /home/example/bin/qargus-status`
