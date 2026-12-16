---
title: Check
order: 2
keywords: [check, limits, rules, exception, freeze, lower]
screens: [code/check]
---
# Check

The files and functions over their limit, each with the rule, its value, the limit and where that comes from. Below stand the limits in force, and exceptions that match nothing any more.

- {check.except} adds an exception for one file and rule.
- {delete} removes an exception, where there is one.
- {check.freeze} freezes all violations of today, so only new ones count. It is possible while nothing is frozen.
- {check.lower} lowers the frozen values to those of today and drops what is fixed.

Change a limit itself in the Settings of the project. Limits, exceptions and the frozen list are kept in qargus; nothing is written into the project.

`qargus code --help` has the commands.
