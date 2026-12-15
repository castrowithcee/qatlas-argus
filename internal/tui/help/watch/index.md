---
title: Automatic runs
order: 3
keywords: [watch, poll, branch, tag, remote, automatic]
---
# Automatic runs

Set the automatic runs of a project in Projects: open it with {enter} and go to its page Settings. The section Automatic runs has the rules and the interval in seconds (at least 30). A rule has the patterns of the branches and of the tags, separated by commas such as `main,release/*`, and the recipe that starts for them. Without a pattern nothing runs automatically.

- Several rules start different recipes, such as a fast one for `task/*` and the full one for `main`. The empty fields marked new rule add one; save to get room for the next. Empty all fields of a rule to remove it.
- For a branch or tag that matches several rules only the first one starts its recipe. Place changes the order.

How the runs start:

- The service (`qargus serve`) asks the remote of the project in that interval and starts the recipe of the first matching rule for every new commit of a matching branch or tag. The first state after switching on is only noted, no test starts for it.
- Changing a pattern notes the branches and tags that exist then again, without a test. Saving other settings, another recipe or another order does not.
- The Overview of the project shows the message of the last failed query.
- The service never asks for a passphrase and does not use your SSH agent, as the agent would give the tests access to all your keys. A remote over SSH needs a key without a passphrase, best a deploy key of this repository. Otherwise choose a remote with an HTTPS address in the settings of the project. `qargus project set --help` has the details, also for a Git configuration that turns HTTPS into SSH.
- In Tests a run that started this way is marked poll.
