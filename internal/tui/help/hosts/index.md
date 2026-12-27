---
title: Hosts
order: 6
keywords: [hosts, remote, source, service]
screens: [hosts]
---
# Hosts

This device, named Local, and every registered host with its state, its version and the number of running and waiting tests. The list is read again every few seconds.

- {enter} on a row uses it: Tests then shows the tests of that host. Choose Local to return to this device.
- {new} registers a host.
- {delete} on a host removes its entry.
- {reload} on Local checks this device, its service and the projects and lists every finding with its cause and next step. {reload} checks again and {back} returns.

A host that does not answer is not reachable. Once it answers, the results it still owes this device are fetched. One that speaks another protocol is incompatible: update qargus on the older side.

On Local the lines below show the service of this device, and these keys act on it as far as its state allows: {service.setup} sets it up, {service.start} starts it, {service.stop} stops it, {service.restart} restarts it and {delete} removes it. See the page The service.

`qargus host --help` and `qargus service --help` have the commands.
