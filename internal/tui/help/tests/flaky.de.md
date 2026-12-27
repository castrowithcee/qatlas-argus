---
title: Instabile Tests
keywords: [instabil, flaky, wiederholen, derselbe Commit]
---
# Instabile Tests

Die Tests, die in einem Lauf scheiterten und in einem anderen auf demselben Code bestanden, der letzte Fehlschlag zuerst. Unter der Liste stehen das Rezept sowie der rote und der grüne Lauf.

- {up} und {down} markieren einen Test.
- {enter} oder ein Doppelklick öffnet den roten Lauf.

Ein Test ist instabil, wenn ein Lauf an ihm scheiterte und ein anderer Lauf mit demselben Commit, demselben Stand des Zielbranches, demselben Rezept und denselben Argumenten als Ganzes bestand, auch ein Lauf, den du selbst erneut gestartet hast. Nennt der rote Lauf keinen Test, zählt das Rezept als Ganzes. Der rote Lauf bleibt rot.

Die Liste besteht aus den gespeicherten Läufen, ein Eintrag verschwindet also mit ihnen. Läufe im Projektordner werden nicht wiederholt und zählen nicht. Damit ein roter Lauf eines Commits einmal wiederholt wird, schalte das in den Einstellungen des Projekts ein.

`qargus test flaky` gibt die Liste aus.
