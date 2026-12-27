---
title: Offload
order: 2
keywords: [offload, host, order, recipes, remote, this machine]
screens: [settings/offload, form/settings/offload]
---
# Offload

Which recipes go to another machine when you start them, and which machines are tried.

- **Recipes:** patterns of recipe names separated by commas, where `*` stands for any characters. Empty offloads nothing.
- **Order:** registered hosts and `:local`, this machine, separated by commas. The first that answers, takes runs and has the project gets the run.

A host tests the pushed commit of the project, not your folder. Without `:local` in the order nothing runs here. One project can deviate on its page Settings. The command line follows the same setting.

- {save} saves. A refused value stays in the form with the reason.
- {back} leaves the form. With changes it asks first.

`qargus help offloading` has the four usual stages.
