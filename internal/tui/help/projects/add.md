---
title: Add a project
order: 6
keywords: [add, folder, path]
screens: [dialog/project.add]
---
# Add a project

Type the path of the folder that holds the project. While you type, folders are offered: {up} and {down} mark one, {next} takes it.

- **Add** ({enter}) puts the project into the list under the name of its folder. A path that is no folder or is in the list already is refused, and the dialog stays open with the reason.
- **Cancel** ({back}) adds nothing.

qargus only notes the path. It writes nothing into the folder.

`qargus project add --help` adds one from the command line.
