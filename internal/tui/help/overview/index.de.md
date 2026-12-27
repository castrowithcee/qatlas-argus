---
title: Übersicht
keywords: [Übersicht, Startseite, laufend, fehlgeschlagen, Grenzwerte, Hosts]
---
# Übersicht

Die Übersicht zeigt über alle Projekte dieses Geräts, was Aufmerksamkeit braucht. Sie ist die erste Seite, solange du in den Einstellungen keine andere wählst.

Gehe mit {up} und {down} durch die Zeilen. {enter} oder ein Klick öffnet die Stelle einer Zeile und markiert sie dort: einen Lauf in Tests, ein Projekt in Projekte, seine Prüfung in Code, einen Host in Hosts.

- **Läuft:** die laufenden Tests mit ihrer Zeit, dann die wartenden mit ihrem Platz in der Warteschlange. Ein Lauf auf einem Host nennt den Host.
- **Zuletzt fehlgeschlagen:** die Rezepte, deren letzter beendeter Lauf fehlschlug. Ein Fehlschlag verschwindet, sobald das Rezept mit denselben Argumenten oder ohne Argumente bestanden hat. Ein bestandener Lauf mit anderen Argumenten lässt ihn stehen, weil er nur einen Teil geprüft hat. Abgebrochene und verlorene Läufe zählen nicht. Fehlschläge auf einem Host zählen getrennt von denen auf diesem Gerät.
- **Instabile Tests, letzte 7 Tage:** die Tests, die in den letzten sieben Tagen auf demselben Code scheiterten und bestanden. Eine Zeile öffnet sie im Reiter Instabil unter Tests. Der Abschnitt ist nur da, solange es einen gibt.
- **Automatische Läufe:** die Projekte, deren Remote sich zuletzt nicht abfragen ließ. Sie bekommen keine automatischen Läufe, bis eine Abfrage gelingt. Der Abschnitt steht nur da, solange eine Abfrage fehlschlägt.
- **Code über Grenzwert:** die Projekte mit Dateien oder Funktionen über einem Grenzwert und Projekte, deren Ordner fehlt. Der Code wird im Hintergrund gelesen, jede Minute, solange diese Seite offen ist.
- **Hosts:** der Dienst dieses Geräts und jeder eingetragene Host mit seinem Zustand.

Ohne Projekt sagt die Seite, was ein Projekt ist. Füge das erste mit {new} oder der Schaltfläche hinzu. Die Hosts stehen wie sonst darunter.

`qargus overview` gibt dasselbe aus.
