---
title: Automatic runs
order: 3
keywords: [watch, poll, branch, tag, remote, automatic]
---
# Automatic runs

Set the automatic runs of a project in Projects: open it with {enter} and go to its page Settings. The section Automatic runs has the patterns of the branches and of the tags, separated by commas such as `main,release/*`, the recipe and the interval in seconds (at least 30). Without a pattern nothing runs automatically.

- The service (`qargus serve`) asks the remote of the project in that interval and starts the recipe for every new commit of a matching branch or tag. The first state after switching on is only noted, no test starts for it.
- Changing a pattern notes the branches and tags that exist then again, without a test. Saving other settings does not.
- The Overview of the project shows the message of the last failed query.
- In Tests a run that started this way is marked poll.
