---
title: Add an exception
order: 3
keywords: [exception, rule, limit, reason]
screens: [dialog/limit.except]
---
# Add an exception

Type four things, separated by spaces: the file, the rule, the limit that applies to it instead, and the reason. The file and rule of the marked violation are filled in.

- `src/big.go lines-code 800 generated table` allows this file 800 lines of code.
- `off` in place of a number switches the rule off for the file.
- For a rule of functions the file is `<file>:<function>`.

The answers:

- **Add** ({enter}) applies the exception. Without a reason or with an unknown rule it is refused, and the dialog stays open.
- **Cancel** ({back}) adds nothing.

A path with a space cannot be typed here; use `qargus code --help` then.
