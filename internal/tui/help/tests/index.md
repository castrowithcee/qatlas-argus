---
title: Tests
order: 4
keywords: [tests, queue, budget, history, runs]
screens: [tests, tests/runs]
---
# Tests

The tests of all projects: the running ones first, then the waiting ones with their place in the queue, then the earlier runs. The head shows how many tests run and wait, and the budget of this machine.

- {up} and {down} mark a run. Below the list stand its state, time, exit code and the failed tests, where they were read.
- {enter} or a double click opens its log.
- The tab Flaky lists the tests that failed and passed on the same code.

A test waits while the budget is used up, and starts by itself. Start a test on the page Recipes of its project. While a host is in use, the list shows the tests of that host instead.

`qargus test --help` has the commands for tests.
