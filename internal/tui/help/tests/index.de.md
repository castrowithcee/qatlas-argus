---
title: Tests
keywords: [Tests, Warteschlange, Budget, Verlauf, Läufe]
---
# Tests

Die Tests aller Projekte: zuerst die laufenden, dann die wartenden mit ihrem Platz in der Warteschlange, dann die früheren Läufe. Der Kopf zeigt, wie viele Tests laufen und warten, und das Budget dieses Rechners.

- {up} und {down} markieren einen Lauf. Unter der Liste stehen Zustand, Zeit, Exitcode und die fehlgeschlagenen Tests, sofern sie gelesen wurden.
- {enter} oder ein Doppelklick öffnet sein Log.
- Der Reiter Instabil listet die Tests, die auf demselben Code scheiterten und bestanden.

Ein Test wartet, solange das Budget ausgeschöpft ist, und startet dann von selbst. Starte einen Test auf der Seite Rezepte seines Projekts. Solange ein Host verwendet wird, zeigt die Liste stattdessen die Tests dieses Hosts.

Die Liste dieses Geräts enthält auch die Läufe, die es auf einem Host gestartet hat, mit dem Namen des Hosts. Ein Lauf, dessen Ergebnis noch fehlt, ist ausstehend. Bei einem markierten Lauf eines Hosts bricht {test.cancel} ihn dort ab, solange er nicht beendet ist, und {test.start} startet ihn erneut auf demselben Host. {test.fetch} holt die Dateien, die er dort hinterlassen hat.

`qargus test --help` nennt die Befehle für Tests.
