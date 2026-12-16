---
title: Set up the service
order: 2
keywords: [service, set up, search path]
screens: [dialog/service.setup]
---
# Set up the service

- **Set up** ({confirm}) registers the service for your user, without administrator rights. It starts with your next login, or at once with {service.start}. It takes over the search path of this terminal, so the tests find the same programs. A service that runs already uses the new path after a restart.
- **Cancel** ({back}) changes nothing.

Look at the path on the page afterwards: the service keeps it, also directories that only this terminal session has. Set the service up again after you changed your search path.

`qargus service --help` has the commands.
