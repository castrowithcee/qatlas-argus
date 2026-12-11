---
title: Über qargus
keywords: [Bereiche, Projekte, Tests, Code]
---
# Bereiche

qargus macht eine Codebasis und ihre Tests sichtbar. Der Bereich Projekte listet deine Projekte, Tests zeigt das Budget dieses Rechners, die laufenden und wartenden Tests und frühere Läufe, Code zeigt ihre Dateien.

- Öffne einen Bereich mit seiner Ziffer ({area}) oder gehe mit {left} und {right} durch sie.
- Füge in Projekte mit {new} ein Projekt hinzu und entferne eins mit {delete}. Gehe mit {up} und {down} durch die Liste. Beim Entfernen bleiben die Dateien des Projekts erhalten.
- Starte mit {test.start} ein Rezept des markierten Projekts als Test. Der Test zeigt seine Laufzeit und das Ende seines Logs. {test.cancel} bricht ihn ab und beendet alle seine Prozesse, {back} führt nach dem Ende zurück zur Liste.
- In Tests stehen die laufenden Tests aller Projekte zuerst, dann die wartenden mit ihrem Platz in der Warteschlange, dann frühere Läufe mit Zustand, Dauer und Exitcode. {enter} öffnet das Log des markierten Laufs, es lädt nach, solange der Lauf geht, und {back} führt zurück zur Liste. {budget} ändert das Budget: wie viele Tests gleichzeitig laufen und CPU, Speicher und Zeit eines Tests.
- In Code ändert {sort} die Reihenfolge der Dateien. {history} wechselt zu den aufgezeichneten Commits, dort setzt {mark} den Commit, mit dem verglichen wird.
- Wechsle das Thema mit {set.theme} und die Sprache mit {set.language}. Beides gilt für dieses Gerät.
- Beende mit {quit}.
