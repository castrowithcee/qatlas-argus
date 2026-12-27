---
title: The log of a run
order: 1
keywords: [log, output, failed tests]
screens: [tests/runs/log]
---
# The log of a run

The state, time and exit code of the run, its failed tests where they were read, and the end of its log. The log keeps loading while the run goes on.

- {back} returns to the list of the tests.

A run on a host names the host. Its log is the copy this device keeps. It also says whether files lie on the host. {test.fetch} fetches them into the folder of the run on this device; files travel only when you ask.

The line Log names the file with the whole output. Files the recipe kept are listed after the end of the run, with their folder; `qargus help recipe-environment` explains how a recipe keeps files.

`qargus test log --help` prints a log.
