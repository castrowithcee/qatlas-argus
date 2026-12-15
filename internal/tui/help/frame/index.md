---
title: The frame
order: 2
keywords: [frame, tabs, sub-pages, menu, actions, commands, header, footer, hosts]
---
# The frame

Every page of qargus sits in the same frame: the header at the top, the line of areas, the work area and the footer.

- The areas Overview, Projects, Tests, Code, Hosts and Settings are always there, in this order, also without a registered host. Step through them with {left} and {right}, or click one.
- An area can have sub-pages, shown as a second line of tabs under the areas. The focus is on the line of areas, on the line of sub-pages or in the work area. {next} and {prev} move it from one to the next, and so do {down} and {enter} where the line has the focus. In a line, {left} and {right} step through its tabs. A click on a tab opens it. Projects has sub-pages only while a project is open; {back} or a click on Projects returns to the list.
- {menu} opens the list of all pages. Choose one with {up}, {down} and {enter}, or with a click. {back} closes the list.
- {keys} opens the overview of the actions, and so does the function key F4. It lists every action that is possible on this page in its current state, with its key, its name and one sentence, and the actions that act everywhere. What is not possible now is not listed. {enter} or a click on a row does what its key does. {search} filters the rows. {back}, {keys} or a click beside the overview closes it.
- {command} opens the command line. Type to find a command by its name, and run it with {enter} or a click. {back} closes the line. Every page has a command, so has every project, written as the word project and its name. The main actions have one too: start test, cancel test, add project, check code, update and the steps of the service of this device (service setup, start, stop, restart and remove). A command does what the key of its action does and asks what that key asks. Where it cannot act now, the line stays open and names the reason. In a text field {command} types a character.
- In the lists of Projects, Tests, Code and Hosts a click marks a row, and a click on the marked row does what {enter} does. The wheel moves the mark. Dialogs and this help take clicks and the wheel too. The mouse can be switched off in the area Settings.
- The header shows the product at the left. At the right it shows only what matters now: the host in use, how many tests run and wait, a warning when the source cannot be read, a newer release (Update and its version) or Restart needed once one is installed, and Back where {back} leads one step back.
- The footer names the actions of this page that are possible now, and the fixed keys: {help}, {keys}, {menu}, {command}, {back} where it leads back, and {quit}. Where the line is too short, {command} drops out first, then the actions of the page. What does not fit is in the overview.
- {update} looks for a newer release and asks before it installs it. A click on the mark Update in the header does the same. The question names the installed and the new version, what the installation means for other qargus processes, that a service which is set up finishes its tests and then restarts, and that quitting cancels a test of this interface. The interface stays usable while it installs. Afterwards it says to restart qargus, tells what happened to the service and offers Quit. While the setting Check for updates in Settings is off, qargus sends nothing and the action says so. A development build never checks.
