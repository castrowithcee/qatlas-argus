---
title: About qargus
order: 1
keywords: [areas, projects, recipes, tests, code, JUnit, status command, limits]
screens: [projects, tests, code]
---
# Areas

qargus shows a codebase and its tests. It opens on the Overview, which shows what needs attention over all projects. The area Projects lists your projects; Tests shows the budget of this machine, the running and waiting tests and earlier runs; Code shows their files.

- Open an area from the menu ({menu}) or step through the areas with {left} and {right}.
- In Projects, add a project with {new} and remove one with {delete}. Move through the list with {up} and {down}. Removing only forgets the project: its files stay. {enter} or a click opens the marked project.
- An open project has three pages: Overview, Recipes and Settings. {left} and {right} step through them, {down} or {enter} goes into the page, and {up} at its top leads back to the line of pages. {back} returns to the list, where the project is still marked.
- The Overview of a project shows its path, Git state and task runners, its last run and why the last query for automatic runs failed. {enter} or a click on the last run opens it in Tests.
- Recipes lists the recipes of the justfile and the Makefile with their last run and its arguments. Failures that a pass of a part left open are counted beside it. {test.start} starts the marked one as a test. It asks for arguments only if the recipe takes any; put an argument with spaces in quotes. {enter} opens the last run of the marked recipe in Tests. A click marks a recipe, a second one opens its last run.
- A started test takes the place of the recipes of its project with its time and the end of its log. {test.cancel} cancels it and ends all of its processes, and {back} returns to the recipes once it has ended. While it runs, {back} leads to the list and the test goes on; the interface runs one test at a time, and quitting cancels it.
- Settings of a project is a form: the pattern of its JUnit files, the remote whose commits are tested, the status command, the automatic runs and the limit of each rule of the code check, with the default beside it. An empty limit or the value of the default means the default, off switches the rule off. Save with {save}. If one value is refused, nothing is saved. `qargus project show` and `qargus code limits show` show the same values.
- In Tests, the running tests of all projects come first, then the waiting ones with their place in the queue, then the earlier runs with state, time and exit code. {enter} opens the log of the marked run; it keeps loading while the run goes on, and {back} returns to the list.
- In Code, the tab Files lists the files and {sort} changes their order. For files with functions the detail names the longest functions of the marked file with their lines and complexity, and the head the longest function of the project. Code has three tabs: Files, History and Check. {left} and {right} step through them, {down} or {enter} goes into the list, and {up} at its top or {back} leads back to the line of tabs. History lists the recorded commits, where {mark} sets the commit to compare with. Check shows the check of the limits: the files and functions (named file:function) above their limit with the rule, value, limit and where the limit comes from, and the exceptions that match no file or function any more. Change a limit in the Settings of the project. {check.except} adds an exception for one file and rule, with a reason that is required, and {delete} removes one. {check.freeze} freezes all current overruns while the list is empty, and {check.lower} lowers the frozen values to the current ones and drops the fixed ones. The footer names only what does something now. The limits belong to the project in qargus, nothing is written into the project.
- Theme, language, start page, mouse, icons, the lines of the footer and the budget of this machine are in the area Settings. They are kept for this device.
- A newer release shows in the header. {update} or a click on it installs it after a question; see The frame.
- Quit with {quit}.
