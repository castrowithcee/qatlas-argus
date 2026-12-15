---
title: About qargus
order: 1
keywords: [areas, projects, tests, code]
screens: [projects, tests, code]
---
# Areas

qargus shows a codebase and its tests. It opens on the Overview, which shows what needs attention over all projects. The area Projects lists your projects; Tests shows the budget of this machine, the running and waiting tests and earlier runs; Code shows their files.

- Open an area from the menu ({menu}) or step through the areas with {left} and {right}.
- In Projects, add a project with {new} and remove one with {delete}. Move through the list with {up} and {down}. Removing only forgets the project: its files stay.
- Start a recipe of the marked project as a test with {test.start}. The test shows its time and the end of its log; {test.cancel} cancels it and ends all of its processes, and {back} returns to the list once it has ended.
- In Tests, the running tests of all projects come first, then the waiting ones with their place in the queue, then the earlier runs with state, time and exit code. {enter} opens the log of the marked run; it keeps loading while the run goes on, and {back} returns to the list.
- In Code, {sort} changes the order of the files. For files with functions the detail names the longest functions of the marked file with their lines and complexity, and the head the longest function of the project. {history} switches to the recorded commits, where {mark} sets the commit to compare with. {check} switches to the check of the limits: the files and functions (named file:function) above their limit with the rule, value, limit and where the limit comes from, and the exceptions that match no file or function any more. {check.limit} changes the limit of a rule (a number, off, or default for the standard). {check.except} adds an exception for one file and rule, with a reason that is required, and {delete} removes one. {check.freeze} freezes all current overruns while the list is empty, {check.lower} lowers the frozen values to the current ones and drops the fixed ones, and {back} returns to the files. The limits belong to the project in qargus, nothing is written into the project.
- Theme, language, start page, mouse, icons, the lines of the footer and the budget of this machine are in the area Settings. They are kept for this device.
- Quit with {quit}.
