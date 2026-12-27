---
title: Tests of a host
order: 2
keywords: [host, remote, start, cancel]
screens: [tests/runs/host]
---
# Tests of a host

A host is in use, so this page shows the running and waiting tests of that host, and below them the earlier runs this device started there. Its name stands in the header.

- {test.start} starts a test of a project of that host.
- {test.cancel} cancels the marked run after a question.
- {enter} opens the log of the marked run.
- {test.fetch} fetches the files the marked run left on its host into the folder of the run on this device. Files travel only when you ask.

A test started here belongs to the service of the host. Quitting qargus does not cancel it. This device keeps the run in its history: a result that is still out shows as pending and is fetched the next time the host answers. Those earlier runs show even while the host does not answer. The budget, Projects and Code stay with this device.

To return to this device, go to Hosts and press {enter} on Local.

`qargus test --help` has the commands for tests.
