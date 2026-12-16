---
title: Test budget
order: 1
keywords: [budget, tests, CPU, memory, time]
screens: [settings/budget, form/settings/budget]
---
# Test budget

How much of this machine the tests may take. It also applies while a host is in use, as a host has a budget of its own.

- **Tests at a time:** further tests wait in the queue.
- **CPU**, **Memory** and **Time per test:** a test over its time is ended. CPU and memory are limited only once you set a value.

The standard stands beside each value. Type `default` to return to it.

- {save} saves. A refused value stays in the form with the reason.
- {back} leaves the form. With changes it asks first.

`qargus test budget --help` has the details.
