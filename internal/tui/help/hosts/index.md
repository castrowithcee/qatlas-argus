---
title: Hosts
order: 3
keywords: [hosts, remote, source, service]
screens: [hosts]
---
# Hosts

The area Hosts lists this device ("Local") and every registered host with its state, the version of qargus and the number of running and waiting tests. A host that does not answer is shown as not reachable, one that speaks another protocol as incompatible. Neither blocks the interface. The area is always there, even without a registered host; the list is read again every few seconds.

With "Local" marked, the lines below the list show the service of this device: whether it is set up and runs, its process, its version and its tests, whether it keeps running without a login (linger), and the search path it was set up with. A path too long for the page is cut; `qargus service status` prints all of it.

- On "Local" these keys act on the service: {service.start} starts it, {service.stop} stops it, {service.restart} restarts it, {service.setup} sets it up and {delete} removes it. The footer names those that its state allows. Setting up and removing ask first. Setting up takes over the search path of this terminal; do it again after a change. Look at the path afterwards: the service keeps it, also directories that only this terminal session has. Stopping, restarting and removing cancel the tests of the service; a question says so first if there are any. The service runs on Linux only.
- After an update of qargus the service finishes its running and waiting tests, takes no new ones and then restarts with the new version. Until then its line says so. Restart it with {service.restart} if you do not want to wait.
- While linger is off, the service ends with your last login. Run `loginctl enable-linger` yourself to keep it running, also after a restart of the machine.
- Press {enter} on a row to choose it as the source. The area Tests then shows the running and waiting tests and the log of that host, and its head names the source. Choose "Local" to return to this device.
- Add a host with {new}: its name and its address, which must be on this machine (loopback) or a socket. Remove a marked host with {delete}; this only forgets the entry.
- In Tests on a host, {test.start} starts a test of a project of that host and {test.cancel} cancels the marked run.
- A test started on a host belongs to the service of that host. Quitting qargus does not cancel it.
- A host carries only running and waiting tests, their log, start and cancel. The budget, earlier runs, Projects and Code stay with this device.
