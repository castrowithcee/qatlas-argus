package helptopics

// Offload is the text of the help topic offloading. A test runs every command it shows.
const Offload = `The offload setting says which recipes of "qargus test run" go to another machine, and which machines
are tried. The call stays the same whatever the setting says:

    qargus test run shop test

The setting has two values. The recipes are patterns of recipe names where * stands for any
characters. The order lists the machines that are tried in turn: registered hosts (see
qargus host add) and :local, which stands for this machine.

Four stages, here with the recipes test-fast (quick), test and test-e2e (full)

1. Only quick tests, on this machine. Nothing to set:

    qargus test run shop test-fast

2. Full tests on this machine too. Still nothing to set:

    qargus test run shop test

3. Full tests on a test server, the quick ones here. If the server cannot take a run, it runs here:

    qargus host add ci /tmp/qargus-ci.sock
    qargus offload set --recipes test,test-e2e --order ci,:local

4. Every test elsewhere, on the first of two hosts that can take it, never on this machine:

    qargus host add build /tmp/qargus-build.sock
    qargus offload set --recipes "*" --order ci,build

Back to this machine only:

    qargus offload set --recipes ""

One project

Each value of a project can deviate, and the other stays that of this machine:

    qargus project set shop --offload-never
    qargus project set shop --offload-recipes test-e2e --offload-order build,:local
    qargus project set shop --inherit-offload-recipes --inherit-offload-order

One call

--host ci names the host and --local forces this machine, whatever the setting says.

Rules

- Which host: the first of the order that answers, takes runs and has the project under the same
  name. The others are named with the reason on standard error before the run starts.
- Only pushed commits: a host tests a commit, not your directory. Without --commit qargus takes the
  commit of the project directory, once everything is committed, untracked files included and
  ignored ones not, and a branch of the remote of the project or a tag holds it. Otherwise no host
  gets the run.
- :local: when it is its turn, the run is a normal run on this machine, also with changes that are
  not committed or pushed. Without :local in the order nothing runs here.
- At most one start: once a host may have taken the run, no other machine is tried, also after a
  broken connection.
- No forwarding: the setting counts for runs you start on this machine. A host never passes a run
  on, and neither does the service for an automatic run.
- A host that is removed leaves every order.`
