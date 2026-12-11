---
title: Über qargus
keywords: [Bereiche, Projekte, Tests, Code]
---
# Bereiche

qargus macht eine Codebasis und ihre Tests sichtbar. Der Bereich Projekte listet deine Projekte, Code zeigt ihre Dateien, Tests zeigt das Budget dieses Rechners und die Tests, die laufen oder warten.

- Öffne einen Bereich mit seiner Ziffer ({area}) oder gehe mit {left} und {right} durch sie.
- Füge in Projekte mit {new} ein Projekt hinzu und entferne eins mit {delete}. Gehe mit {up} und {down} durch die Liste. Beim Entfernen bleiben die Dateien des Projekts erhalten.
- Starte mit {test.start} ein Rezept des markierten Projekts als Test. Der Test zeigt seine Laufzeit und das Ende seines Logs. {test.cancel} bricht ihn ab und beendet alle seine Prozesse, {back} führt nach dem Ende zurück zur Liste.
- In Tests ändert {budget} das Budget: wie viele Tests gleichzeitig laufen und CPU, Speicher und Zeit eines Tests. Ein Test ohne freien Platz wartet, sein Platz in der Warteschlange wird angezeigt.
- In Code ändert {sort} die Reihenfolge der Dateien. {history} wechselt zu den aufgezeichneten Commits, dort setzt {mark} den Commit, mit dem verglichen wird.
- Wechsle das Thema mit {set.theme} und die Sprache mit {set.language}. Beides gilt für dieses Gerät.
- Beende mit {quit}.
