---
title: Automatic runs
order: 5
keywords: [watch, poll, branch, tag, remote, automatic]
---
# Automatic runs

The service of this device can start a recipe for every new commit. Set the rules in the Settings of the project.

- A rule has patterns for branches and for tags, separated by commas such as `main,release/*`, and the recipe that starts for them.
- Target branch is optional and names a branch of the remote. Each new commit of a matching branch is then tested merged with its tip; the branch itself and tags run without a merge. A conflict makes the test fail. A passed result holds for the state of the target branch the run names and can be out of date later. This needs Git 2.38 or later.
- If several rules match, only the first one starts its recipe. Place changes the order.
- The empty fields marked new rule add one; save to get room for the next. Empty all fields of a rule to remove it.
- The interval is the pause between two queries of the remote, at least 30 seconds.

The first state after switching on is only noted, and so is the state after a pattern has changed: no test starts for it. In Tests such a run is marked poll.

For a private repository, add a Git access on the tab Git accesses of the Settings: qargus then fetches over HTTPS, also for a remote with an SSH address. The Settings of the project say which access applies.

The service never asks for a passphrase and does not use your SSH agent. Without a Git access, a remote over SSH needs a key without a passphrase, best a deploy key of this repository.

`qargus project set --help` has the details.
