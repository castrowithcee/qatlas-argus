---
title: Übersicht
keywords: [Übersicht, Startseite, läuft, fehlgeschlagen, Grenzwerte, Hosts]
---
# Übersicht

qargus öffnet die Übersicht, solange du in den Einstellungen keine andere Startseite wählst. Sie zeigt über alle Projekte dieses Rechners, was Aufmerksamkeit braucht. `qargus overview` gibt dasselbe aus.

- Läuft: die laufenden Tests mit ihrer Laufzeit, dann die wartenden mit ihrem Platz in der Warteschlange.
- Zuletzt fehlgeschlagen: die Rezepte, deren letzter beendeter Lauf fehlschlug, mit den Argumenten dieses Laufs, der Zahl der fehlgeschlagenen Tests, soweit sie gelesen wurde, und wie lange das her ist. Ein Fehlschlag verschwindet, sobald dasselbe Rezept mit denselben Argumenten oder ganz ohne Argumente bestand, denn ohne Argumente läuft meist alles. Ein bestandener Lauf mit anderen Argumenten lässt ihn stehen, weil er nur einen Teil geprüft hat. Ein abgebrochener oder verlorener Lauf sagt nichts aus, dann zählt der davor. Bei Läufen aus der Zeit, bevor qargus die Argumente festhielt, steht „Argumente unbekannt“. Sie zählen untereinander als Läufe mit denselben Argumenten, aber nie als Läufe ohne Argumente.
- Automatische Läufe: die Projekte, deren Remote sich zuletzt nicht abfragen ließ, mit der Meldung. Sie bekommen keine automatischen Läufe, bis eine Abfrage gelingt. Der Abschnitt steht nur da, solange eine Abfrage fehlschlägt.
- Code über Grenzwert: die Projekte mit Dateien oder Funktionen über einem Grenzwert und deren Zahl, dazu Projekte, deren Ordner fehlt oder die nicht lesbar sind. Der Code wird im Hintergrund gelesen, beim Öffnen der Seite und jede Minute, solange sie offen bleibt.
- Hosts: der Dienst dieses Rechners und jeder eingetragene Host mit seinem Zustand. Antwortet ein Host, aber sein Protokoll passt nicht, aktualisiere qargus auf der älteren Seite.

Gehe mit {up} und {down}, {page.up} und {page.down}, {first} und {last} durch alle Zeilen. {enter} oder ein Klick öffnet die Stelle einer Zeile und markiert sie dort: einen Lauf in Tests, die Seite des Projekts mit der ganzen Meldung in Projekte, die Prüfung des Projekts in Code, den Host in Hosts. Ein Lauf führt zu den Tests dieses Rechners, auch wenn gerade ein Host verwendet wird.

Ohne Projekt sagt die Seite, wozu Projekte da sind. Füge das erste mit {new} oder der Schaltfläche hinzu.
