---
title: Start with arguments
order: 3
keywords: [arguments, parameters, quotes]
screens: [dialog/test.start]
---
# Arguments of a recipe

The recipe takes arguments, and the question names them as the justfile does. Separate them with spaces, and put one that holds spaces in quotes, such as `'two words'`. An empty line starts the recipe without arguments.

- **Start** ({enter}) starts the test. An open quote or a refused start leaves the dialog open with the reason.
- **Cancel** ({back}) starts nothing.

No shell reads the line, so a variable or a wildcard stays as you type it.

`qargus test run --help` starts a test from the command line.
