---
title: Start on a host
order: 4
keywords: [start, host, project, recipe]
screens: [dialog/host.start]
---
# Start a test on a host

Type the name of a project of the host and the name of its recipe, separated by a space, such as `shop check`.

- **Start** ({enter}) hands the test to the service of the host. It runs there once the budget of the host has room. Without exactly two words the dialog stays open.
- **Cancel** ({back}) starts nothing.

The project has to be registered on the host. qargus sends no code there.

`qargus test --help` has the commands for tests.
