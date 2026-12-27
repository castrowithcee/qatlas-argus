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
		Name:  "private-repositories",
		Short: "Reach private repositories with Git accesses",
		Text:  privateRepositories,
	}, {
		Name:  "status-command",
		Short: "Report the state of a run on a commit to a code platform",
		Text:  statusCommand,
	}, {
		Name:  "recipe-environment",
		Short: "Variables a recipe gets from its run, for names and files of its own",
		Text:  recipeEnvironment,
	}, {
		Name:  "test-values",
		Short: "Secret values for tests, Git tokens, and what the vault protects",
		Text:  vaultTopic,
	}, {
		Name:  "ports",
		Short: "Free ports for each run",
		Text:  Ports,
	}, {
		Name:  "offloading",
		Short: "Run heavy tests on other machines without changing the call",
		Text:  Offload,
	}, {
		Name:  "runner",
		Short: "Start runs from a GitHub self-hosted runner",
		Text:  Runner,
	}}
}

const overview = `qargus makes a codebase and its tests visible and runs the tests on this machine.

More help:
- qargus --help: all commands and help topics
- qargus <command> --help: one command
- qargus help <topic>: one help topic`

const vaultTopic = `qargus can keep secret values for tests, such as the password of a test mailbox, and the tokens of
Git accesses in an encrypted vault of this machine. Only test values and Git tokens belong there,
never production values. The vault is voluntary and is created with the first value or token:

    qargus vault add --name mail --variable MAIL_PASSWORD --all-projects

Each entry has a name, a comment, an environment variable and the projects it is for. In one
project a variable has one value; an entry of a project goes before one for all projects. No
command shows a stored value, and values are only typed, hidden, at a terminal. Every change needs
a person at a terminal and the passphrase, also while the vault is unlocked, and is refused with
--agent. A forgotten passphrase is reset with the recovery key, which is shown once.

Unlocked, a background process holds the vault open until it locks after 12 hours without use
(qargus vault lock-after). With qargus vault keep-unlocked on, a machine key in the data directory
opens it without you, also after a restart. This user and the administrators of this machine can
read that file, and a backup of the whole data directory holds vault and key. qargus vault lock
and keep-unlocked off remove the key.

What a test gets: every run of an assigned project, automatic or by hand, gets the values as
environment variables, both the recipe and the cleanup recipe, not the status command. A value of
the vault goes before a variable of the same name of the environment. Variables that start with
QARGUS_ and those that decide which programs and libraries start, such as PATH, SHELL, IFS,
BASH_ENV, MAKEFLAGS or those starting with LD_, DYLD_ or JUST_, cannot be set. The run lists the
names of the variables, never a value. A run on a host uses the vault of that host only.

A locked vault: an automatic run that needs a value waits with the reason vault-locked, takes no
place in the queue and holds up no other run. It starts within 5 seconds after the vault is opened,
once it gets a place. A run by hand does not start: unlock the vault and start it again.

What stays readable: qargus replaces a value in the log only where the test prints it unchanged
and it has at least 6 bytes. Files a run writes are not checked. A test can do with a value
everything the value allows, so keep only values for tests here.

Git tokens: a token of a Git access (qargus git-access add --token) goes only to the fetch of that
access and its server. No command shows it, and no run gets it. Deleting the vault deletes the
tokens too. A query with a token counts as a use of the vault, so queries that come more often than
the lock time keep it open. See qargus help private-repositories.

What the vault protects, and what it does not: tests run as your user. The vault protects copies
and backups that hold no machine key, and keeps values from being shown by accident. It does not
protect against a targeted attack by a program that runs as your user. Names, comments and
assignments lie beside the vault in plain text, so a copy of the vault reveals them, but not the
values.`

const recipeEnvironment = `qargus starts every recipe with the environment of qargus plus these variables, which are data,
never code. A variable of qargus with one of these names is replaced; all others stay as they are,
including TMPDIR, TEMP and TMP.
- QARGUS_RUN: the id of the run
- QARGUS_RUN_SLUG: a short name of the run for names of resources: a-z, 0-9 and -, starting with a letter
- QARGUS_PROJECT: the name of the project
- QARGUS_RECIPE: the recipe that runs
- QARGUS_COMMIT: the full commit id, only with qargus test run --commit
- QARGUS_TMP: a temporary directory of this run, readable only by you; qargus creates it before the recipe
  starts and removes it when the run ends, whatever the state
- QARGUS_FILES: a folder of this run, readable only by you, for files worth keeping, such as screenshots and
  reports; qargus creates it before the recipe starts and removes it again if it stays empty. It is kept and
  deleted with the log of the run. If it takes more than 200 MB after the run (change this with qargus
  retention set --files <MB>), qargus removes the largest files first and notes it on the run. qargus never
  opens these files and follows no symbolic link in the folder. The files of a run on a host stay there until
  qargus test fetch <run> brings them to this machine, within this limit of this machine
- QARGUS_CACHE: a cache directory of the project, readable only by you, that stays between runs; qargus
  creates it at the first run. Concurrent runs of one project share it, so use it for caches of tools that
  allow concurrent access, such as the Go build cache or the npm cache, never as a working directory like
  node_modules. qargus deletes it when no run of the project has used it for 30 days (change this with
  qargus retention set --cache <days>) and when the project is removed; qargus retention prune --cache
  <project> empties it now
- QARGUS_PORT_1 to QARGUS_PORT_<n>: free ports on 127.0.0.1, when the project asks for them (see
  qargus help ports)
The values of the vault for the project are variables too (see qargus help test-values).

Two runs of one project at the same time get different values, so a recipe can keep its resources apart.
Use the variables with a default, so the recipe works without qargus too:

    COMPOSE_PROJECT_NAME=${QARGUS_RUN_SLUG:-myproject}
    scratch=${QARGUS_TMP:-/tmp}
    GOCACHE=${QARGUS_CACHE:-$HOME/.cache}/go

Playwright keeps screenshots, traces and the report of a failed run with this playwright.config.ts; without
qargus it writes to test-results and playwright-report as usual:

    import { defineConfig } from '@playwright/test';

    const files = process.env.QARGUS_FILES || '.';

    export default defineConfig({
      outputDir: files + '/test-results',
      reporter: [['list'], ['html', { open: 'never', outputFolder: files + '/playwright-report' }]],
      use: { screenshot: 'only-on-failure', trace: 'retain-on-failure' },
    });`

const statusCommand = `A project can have a status command: a program that qargus calls with the state of every run on a
commit, so a code platform can show the result next to the commit, as it does for a CI.

Set it with qargus project set <project> --status-command <program> (or in the project dialog of the
terminal interface). Give a program name found in PATH or a path, without arguments. An empty value
(--status-command "") removes it. The setting belongs to you: qargus never takes it from a project or a
commit. qargus does not store a token or read any credentials. The program brings its own login.

When it is called
- When a run on a commit is queued, with QARGUS_STATE=queued, only if you turned that on with
  qargus project set <project> --status-queued (--status-queued=false turns it off). It is off by
  default, because a script written for the earlier states may report a state it does not know as an
  error. The call ends before the one for running begins, also when the run starts at once.
- When a run on a commit (qargus test run --commit) starts, with QARGUS_STATE=running.
- When it ends, with passed, failed or cancelled. A failed run that is repeated (qargus project set
  <project> --repeat-failed, or qargus test run --commit --repeat) is reported only after the repeat,
  still as failed. The repeat has no calls of its own.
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
- QARGUS_STATE: queued (only with --status-queued), running, passed, failed, cancelled or lost
- QARGUS_EXIT_CODE: the exit code of the recipe, only when the run has ended and has one
- QARGUS_DESCRIPTION: a short text with the recipe, the state and the duration. For a failed run whose
  repeat passed it says "probably flaky"; the state stays failed
- QARGUS_TARGET_BRANCH: the branch of the remote the commit was merged with, only for a run with a target
  branch (qargus test run --commit --target, or target= in a watch rule)
- QARGUS_TARGET_COMMIT: the full commit id of that branch, only with QARGUS_TARGET_BRANCH

A run with a target branch tests the commit merged with that branch of the remote, which needs Git 2.38 or
later. A conflict ends it with failed. The state is reported on QARGUS_COMMIT. A passed result holds for
the state of the target branch named in QARGUS_TARGET_COMMIT and can be out of date once the branch moves.

If it fails
The program may run for 30 seconds, then it is ended. Its output goes into the log of the run, with
secrets removed. A failure or timeout shows as a notice on the run and changes neither the state nor the
exit code of the run. qargus does not try again.

Example for GitHub with Qatlas Connect (recommended: the token stays in the vault of qconnect)

Before you use it:
- The tools list of the connection names github.commit-statuses.create explicitly.
- The token of the connection may write commit statuses.
- The vault is unlocked while the qargus service runs.

    #!/bin/sh
    # Reports a qargus run as a commit status on GitHub through qconnect.
    set -eu
    case "$QARGUS_STATE" in
    queued | running) state=pending ;;
    passed) state=success ;;
    failed) state=failure ;;
    *) state=error ;; # cancelled, lost
    esac
    # Use the repository of the remote, or fix it: repo=example-org/shop
    repo=$(printf '%s' "$QARGUS_REMOTE_URL" |
        sed -E 's#^.*github\.com[:/]##; s#\.git$##')
    # GitHub takes at most 140 characters.
    description=$(printf '%s' "$QARGUS_DESCRIPTION" | cut -c 1-140)
    qconnect invoke github.commit-statuses.create \
        --connection example-github --confirm \
        --arg repository="$repo" \
        --arg sha="$QARGUS_COMMIT" \
        --arg state="$state" \
        --arg context="qargus/$QARGUS_RECIPE" \
        --arg description="$description"

Alternative for GitHub with gh (needs the gh program, logged in with a token that may set commit statuses)

    #!/bin/sh
    # Reports a qargus run as a commit status on GitHub.
    set -eu
    case "$QARGUS_STATE" in
    queued | running) state=pending ;;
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

Make the script of your choice executable, then run: qargus project set shop --status-command /home/example/bin/qargus-status`

// Runner is the text of the help topic runner. A test checks every command and option it names.
const Runner = `A GitHub self-hosted runner can start its tests through qargus, so the queue and the budget of this
machine apply to workflows too. qargus needs nothing of its own for this: a workflow step runs the
command line.

Workflow step

    - name: Test with qargus
      run: qargus test run shop check --commit "$GITHUB_SHA"

- qargus test run tests exactly the commit of the workflow in a directory of its own. The commit must be
  on a branch or tag of the remote of the project; see qargus project set --remote.
- In a workflow for pull requests, GITHUB_SHA is a merge commit that no branch holds, and qargus refuses
  it. Test the head of the pull request instead, whose branch is in the repository:
  --commit "${{ github.event.pull_request.head.sha }}".
- The exit code of the recipe decides whether the job passes.
- Add --output json for the details of the run on standard output: qargus --output json test run shop
  check --commit "$GITHUB_SHA".
- Add --host to run the test on a registered host instead of this machine: qargus --host build test run
  shop check --commit "$GITHUB_SHA". See qargus host add.

Same user
Run the runner as the same user as qargus. Only then does the runner reach the socket of the qargus
service and the data of this user.

Security
- Never run workflows of pull requests from forks on a self-hosted runner. Their code would run on this
  machine with the rights of the runner.
- qargus itself tests only commits of the registered remote of a project, never a commit that only a fork
  or a pull request holds.

Without a runner
qargus can report the state of a run as a commit status on its own, without a runner or a workflow. See
qargus help status-command.`
