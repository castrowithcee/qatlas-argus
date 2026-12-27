---
title: Settings of a project
order: 4
keywords: [JUnit, remote, status command, limits, save]
screens: [projects/settings, form/projects/settings]
---
# Settings of a project

A form with what qargus knows about this project. Nothing is written into the project, and nothing applies before you save.

- **JUnit files:** the pattern of the reports the tests write, relative to the project. qargus reads the failed tests from them.
- **Remote:** the Git remote whose commits are tested.
- **Git access:** how a private repository is reached. On its own picks the most exact one; **Applies now** says which and why. {access.check} tries which accesses of the server reach the project, and the list of values marks them.
- **Status command:** a command that reports the result of a test at its commit.
- **Repeat failed runs:** off by default. A failed run on a commit is run once more. A pass shows that the failure is flaky, the run stays failed and the status command gets it once, after the repeat.
- **Cleanup recipe:** a recipe that runs after every test, whatever its end, with the same environment.
- **Offload:** where the tests of this project run. Per value: inherited from this machine (with its value), never offload, or a value of its own. See the page Offload of the settings.
- **Automatic runs:** which branches and tags start a recipe; see the page Automatic runs.
- **Limits:** the limit of each rule of the code check. Empty or the default value means the default, off switches the rule off.

Go into the form with {down} or {enter}. {next} and {prev} move between the fields.

- {save} saves. If one value is refused, nothing is saved and the field says why.
- {back} leaves the form. With changes it asks first.

`qargus project set --help` and `qargus help status-command` have the details.
