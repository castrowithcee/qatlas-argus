---
title: Start a test
order: 3
keywords: [arguments, parameters, quotes, offload, host]
screens: [dialog/test.start]
---
# Start a test

A recipe that takes arguments asks for them, and the question names them as the justfile does. Separate them with spaces, and put one that holds spaces in quotes, such as `'two words'`. An empty line starts the recipe without arguments.

- **Start** ({enter}) starts the test. An open quote or a refused start leaves the dialog open with the reason.
- **Cancel** ({back}) starts nothing.

## An offloaded recipe

Where the offload setting hands the recipe to another machine, the dialog says where it would run, which hosts are left out and why. A host that cannot tell whether it has the project makes this provisional. The hosts are asked while you look at it.

- {next} takes this machine or a host instead, and again goes on to the next. A host you name tests its project folder, without a commit.
- If the start goes elsewhere than shown, a message says where the test runs and why.

A run on a host is kept in the history under Tests, with its log, and can be cancelled there.

No shell reads the line, so a variable or a wildcard stays as you type it.

`qargus test run --help` starts a test from the command line.
