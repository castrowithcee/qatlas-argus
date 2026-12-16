---
title: The service
order: 1
keywords: [service, linger, systemd, path, update]
---
# The service

The service runs tests in the background, for this device and for others that use it as a host. It runs on Linux only.

The lines below the list say whether it is set up and runs, its process, its version and its tests, whether it keeps running without a login, and the search path it was set up with.

- While linger is off, the service ends with your last login. Run `loginctl enable-linger` yourself to keep it running, also after a restart of the machine.
- A search path too long for the page is cut. `qargus service status` prints all of it.
- After an update of qargus the service finishes its running and waiting tests, takes no new ones and then restarts with the new version. Press {service.restart} if you do not want to wait.

`qargus service --help` has the commands.
