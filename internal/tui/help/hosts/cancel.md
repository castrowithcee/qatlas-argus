---
title: Cancel tests of the service
order: 3
keywords: [service, stop, restart, tests]
screens: [dialog/service.cancel]
---
# The service has tests

The service runs tests or has some waiting, and what you asked for would cancel them.

- **Stop**, **Restart** or **Remove** ({confirm}) does it: the tests of the service end as cancelled. Tests started in a terminal go on.
- **Keep running** ({back}) changes nothing. Try again once the tests are over.

`qargus service --help` has the commands.
