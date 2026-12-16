---
title: Rezepte
keywords: [Rezepte, justfile, Makefile, starten, Test]
---
# Rezepte

Die Rezepte aus justfile und Makefile des Projekts mit ihrem letzten Lauf. Daneben steht, wie viele Fehlschläge ein bestandener Lauf mit anderen Argumenten offen ließ.

Gehe mit {down} oder {enter} in die Liste. Ein Klick markiert ein Rezept.

- {test.start} startet das markierte Rezept als Test. Nimmt es Argumente, fragt zuerst ein Dialog danach.
- {enter} oder ein zweiter Klick öffnet seinen letzten Lauf in Tests.

Ein gestarteter Test steht an der Stelle der Rezepte. Die Oberfläche führt immer nur einen Test zugleich aus. Ein Rezept des Makefile mit dem Namen eines Rezepts aus dem justfile lässt sich nicht starten, weil der Name für das andere steht.

`qargus test --help` nennt die Befehle für Tests.
