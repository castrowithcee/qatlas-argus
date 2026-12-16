---
title: Recipes
order: 2
keywords: [recipes, justfile, Makefile, start, test]
screens: [projects/recipes]
---
# Recipes

The recipes of the justfile and the Makefile of the project with their last run. Failures that a pass with other arguments left open are counted beside it.

Go into the list with {down} or {enter}. A click marks a recipe.

- {test.start} starts the marked recipe as a test. If it takes arguments, a question asks for them first.
- {enter} or a second click opens its last run in Tests.

A started test takes the place of the recipes. The interface runs one test at a time. A recipe of the Makefile with the name of one of the justfile cannot start, as the name stands for the other.

`qargus test --help` has the commands for tests.
