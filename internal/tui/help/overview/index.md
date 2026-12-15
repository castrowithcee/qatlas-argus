---
title: Overview
order: 2
keywords: [overview, start page, running, failed, limits, hosts]
screens: [overview]
---
# Overview

qargus opens on the Overview unless you choose another start page in Settings. It shows over all projects of this device what needs attention. `qargus overview` prints the same.

- Running: the running tests with their time, then the waiting ones with their place in the queue.
- Failed last: the recipes whose last finished run failed, with the arguments of that run, how many tests failed where that was read, and how long ago. A failure goes away once the same recipe has passed with the same arguments or without any, which usually runs everything. A pass with other arguments leaves it, because it tested only a part. A run that was cancelled or lost says nothing, so the one before it counts. Runs recorded before qargus kept the arguments say "arguments unknown"; they count as runs with the same arguments, but never as runs without any.
- Automatic runs: the projects whose remote could not be queried last, with the message. They get no automatic runs until a query succeeds. The section is there only while a query fails.
- Code over its limits: the projects with files or functions over a limit and how many, and projects whose folder is gone or that cannot be read. The code is read in the background, when the page opens and every minute while it stays open.
- Hosts: the service of this device and every registered host with its state. A host that answers but speaks another protocol is incompatible: update qargus on the older side.

Move through all rows with {up} and {down}, {page.up} and {page.down}, {first} and {last}. {enter} or a click opens the place of a row and marks it there: a run in Tests, the page of the project with the whole message in Projects, the check of the project in Code, the host in Hosts. A run leads to the tests of this device, also while a host is in use.

Without a project the page says what projects are for. Add the first one with {new} or the button.
