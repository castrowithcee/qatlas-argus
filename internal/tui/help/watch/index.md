---
title: Automatic runs
order: 3
keywords: [watch, poll, branch, tag, remote, automatic]
---
# Automatic runs

Set the automatic runs of the marked project with {watch}. Give one line with the branch patterns, the tag patterns, the recipe and the interval in seconds (at least 30), with - for empty, for example `main,release/* v* check 60`.

- The service (`qargus serve`) asks the remote of the project in that interval and starts the recipe for every new commit of a matching branch or tag. The first state after switching on is only noted, no test starts for it.
- The detail of the project shows the setting and the message of the last failed query.
- In Tests a run that started this way is marked poll.
