---
title: Update
order: 3
keywords: [update, release, install]
screens: [dialog/update.ask]
---
# Install a newer release

{update} or a click on the note about the newer release beside the name in the header looks for a newer release and then asks this question. It names the installed and the new version and what the installation means.

- **Update** ({confirm}) downloads the release, checks its signature and replaces the program. qargus stays usable meanwhile. What the new version reports after the installation, such as problems it found, is kept in the messages.
- **Cancel** ({back}) installs nothing.

A service that is set up finishes its tests and then restarts with the new version. While Check for updates is off in Settings, qargus does not look for releases.

`qargus update --help` has the same for the command line.
