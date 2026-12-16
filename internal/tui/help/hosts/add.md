---
title: Register a host
order: 5
keywords: [host, add, address, tunnel]
screens: [dialog/host.add]
---
# Register a host

Type a name of your choice and the address, separated by a space, such as `build1 127.0.0.1:7777`.

- **Add** ({enter}) registers the host, and its state is read at once. An address that is not allowed or a name that is taken is refused, and the dialog stays open with the reason.
- **Cancel** ({back}) registers nothing.

The address is a port on this machine or the full path of a socket. A tunnel or a relay leads from there to the service of the host; qargus opens no connection to another machine by itself.

`qargus host --help` has the commands.
