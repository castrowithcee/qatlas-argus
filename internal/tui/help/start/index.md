---
title: About qargus
order: 1
keywords: [areas, projects, tests, code]
screens: [projects, tests, code]
---
# Areas

qargus shows a codebase and its tests. The area Projects lists your projects; Code shows their files; Tests shows the budget of this machine and the tests that run or wait.

- Open an area with its digit ({area}) or step through them with {left} and {right}.
- In Projects, add a project with {new} and remove one with {delete}. Move through the list with {up} and {down}. Removing only forgets the project: its files stay.
- Start a recipe of the marked project as a test with {test.start}. The test shows its time and the end of its log; {test.cancel} cancels it and ends all of its processes, and {back} returns to the list once it has ended.
- In Tests, {budget} changes the budget: how many tests run at a time and the CPU, memory and time of one test. A test that finds no free place waits, and its place in the queue is shown.
- In Code, {sort} changes the order of the files. {history} switches to the recorded commits, where {mark} sets the commit to compare with.
- Change the theme with {set.theme} and the language with {set.language}. Both are kept for this device.
- Quit with {quit}.
