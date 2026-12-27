---
title: The frame
order: 8
keywords: [frame, tabs, menu, actions, header, action bar, mouse, keys, messages]
---
# The frame

Every page sits below the same lines: the header, the areas, a second line of tabs where the area has some, and the bar with the actions of the page.

- {next} and {prev} move the focus from line to line, and so do {down} and {up}. In a line, {left} and {right} step through the tabs.
- {menu} lists all pages. Choose one with {enter} or a click.
- {keys} lists the actions that are possible now, each with its key and a sentence. {search} filters them, {enter} runs one.
- The bar at the top names the main ones, and the way back. What does not fit is in that list.

**Header:** beside the name stands the running version. Once a newer release is known, the note "Update v1.4.0 → v1.5.0" stands in its place, and {update} or a click on it installs the release after a question. At the right stands only what matters now: the host in use, running and waiting tests, recipes that failed last, a source that cannot be read, problems of this device, an installation or a restart that is due, and the number of messages. A click on a mark opens its place. qargus checks this device in the background when it starts and about once an hour; the mark counts the errors and warnings, also while the host in use is another, and a click on it opens the check.

**Mouse:** a click marks a row, and a double click does what {enter} does. On the overview and on the last run of a project, one click opens. The wheel moves the mark or rolls the text under the pointer, and scroll bars can be dragged. What can be clicked lights up under the pointer, and resting it on a button shows what the button does and its key. A right click, alt+click or a long press on a row marks it and shows what can be done with it now; each of these actions is also in the list of {keys}. In Settings you switch off the mouse, only the right click, or the tooltips.

**Keys:** {save} saves a form, {delete} or d removes what is marked. In a question, the answers stand at the bottom right, the main one last.

**Text fields:** ctrl+a selects all, ctrl+c copies, ctrl+x cuts, ctrl+v pastes what was copied in qargus, ctrl+z undoes and ctrl+y redoes. Shift with the arrows selects, and the mouse does too. While you type, ctrl+c without a selection does nothing. Elsewhere it quits qargus.

**Messages:** what just happened shows for a moment and goes by itself. A click closes it. A failure stays in the messages afterwards, as does a warning that belongs to no page, a success does not. {messages} or a click on their number in the header opens them; they are gone after a restart.

`qargus --help` lists the commands.
