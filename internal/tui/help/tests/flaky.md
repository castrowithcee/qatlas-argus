---
title: Flaky tests
order: 5
keywords: [flaky, unstable, repeat, same commit]
screens: [tests/flaky]
---
# Flaky tests

The tests that failed in one run and passed in another of the same code, the latest failure first. Below the list stand the recipe and the failed and the passed run.

- {up} and {down} mark a test.
- {enter} or a double click opens the failed run.

A test is flaky when a run failed on it and another run of the same commit, the same state of the target branch, the same recipe and the same arguments passed as a whole, also a run you started again yourself. Where the failed run names no test, the recipe as a whole counts. The failed run stays failed, red stays red.

The list is made of the stored runs, so an entry disappears with them. Runs in the project folder are not repeated and do not count. To have a failed run on a commit repeated once, turn it on in the settings of the project.

`qargus test flaky` prints the list.
