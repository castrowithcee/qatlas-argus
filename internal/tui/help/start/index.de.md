---
title: Über qargus
keywords: [Bereiche, Projekte, Tests, Code]
---
# Bereiche

qargus macht eine Codebasis und ihre Tests sichtbar. Es öffnet die Übersicht, die über alle Projekte zeigt, was Aufmerksamkeit braucht. Der Bereich Projekte listet deine Projekte, Tests zeigt das Budget dieses Rechners, die laufenden und wartenden Tests und frühere Läufe, Code zeigt ihre Dateien.

- Öffne einen Bereich im Menü ({menu}) oder gehe mit {left} und {right} durch die Bereiche.
- Füge in Projekte mit {new} ein Projekt hinzu und entferne eins mit {delete}. Gehe mit {up} und {down} durch die Liste. Beim Entfernen bleiben die Dateien des Projekts erhalten.
- Starte mit {test.start} ein Rezept des markierten Projekts als Test. Der Test zeigt seine Laufzeit und das Ende seines Logs. {test.cancel} bricht ihn ab und beendet alle seine Prozesse, {back} führt nach dem Ende zurück zur Liste.
- In Tests stehen die laufenden Tests aller Projekte zuerst, dann die wartenden mit ihrem Platz in der Warteschlange, dann frühere Läufe mit Zustand, Dauer und Exitcode. {enter} öffnet das Log des markierten Laufs, es lädt nach, solange der Lauf geht, und {back} führt zurück zur Liste.
- In Code ändert {sort} die Reihenfolge der Dateien. Bei Dateien mit Funktionen nennt das Detail die längsten Funktionen der markierten Datei mit Zeilen und Komplexität, der Kopf die längste Funktion des Projekts. {history} wechselt zu den aufgezeichneten Commits, dort setzt {mark} den Commit, mit dem verglichen wird. {check} wechselt zur Prüfung der Grenzwerte: die Dateien und Funktionen (als Datei:Funktion) über ihrer Grenze mit Regel, Wert, Grenze und Herkunft der Grenze, dazu die Ausnahmen, die keine Datei oder Funktion mehr treffen. {check.limit} ändert die Grenze einer Regel (eine Zahl, off oder default für den Standard). {check.except} legt eine Ausnahme für eine Datei und Regel an, der Grund ist Pflicht, und {delete} entfernt eine. {check.freeze} friert alle heutigen Überschreitungen ein, solange die Liste leer ist, {check.lower} senkt die eingefrorenen Werte auf den heutigen Stand und entfernt behobene, und {back} kehrt zu den Dateien zurück. Die Grenzwerte gehören in qargus zum Projekt, in das Projekt wird nichts geschrieben.
- Design, Sprache, Startseite, Maus, Symbole, die Zeilen der Fußzeile und das Budget dieses Rechners stehen im Bereich Einstellungen. Sie gelten für dieses Gerät.
- Beende mit {quit}.
