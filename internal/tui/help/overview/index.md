---
title: Overview
order: 2
keywords: [overview, start page, running, failed, limits, hosts]
screens: [overview, overview/empty]
---
# Overview

The Overview shows over all projects of this device what needs attention. It is the first page unless you choose another in Settings.

Move through the rows with {up} and {down}. {enter} or a click opens the place of a row and marks it there: a run in Tests, a project in Projects, its check in Code, a host in Hosts.

- **Running:** the running tests with their time, then the waiting ones with their place in the queue. A run on a host names the host.
- **Failed last:** the recipes whose last finished run failed. A failure goes away once the recipe has passed with the same arguments or without any. A pass with other arguments leaves it, as it tested only a part, and a cancelled or lost run counts for nothing. Failures on a host count apart from those on this device.
- **Flaky tests, last 7 days:** the tests that failed and passed on the same code in the last seven days. A row opens it on the tab Flaky of Tests. The section is there only while there is one.
- **Automatic runs:** the projects whose remote could not be queried last. They get no automatic runs until a query succeeds. The section is there only while a query fails.
- **Code over its limits:** the projects with files or functions over a limit, and projects whose folder is gone. The code is read in the background, every minute while this page is open.
- **Hosts:** the service of this device and every registered host with its state.

Without a project the page says what a project is. Add the first one with {new} or the button. The hosts stand below as ever.

`qargus overview` prints the same.
