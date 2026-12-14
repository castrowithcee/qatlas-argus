---
title: Automatische Läufe
keywords: [Abfrage, Branch, Tag, Remote, automatisch]
---
# Automatische Läufe

Die automatischen Läufe des markierten Projekts stellst du mit {watch} ein. Gib eine Zeile mit den Branch-Mustern, den Tag-Mustern, dem Rezept und dem Abstand in Sekunden (mindestens 30) ein, mit - für leer, zum Beispiel `main,release/* v* check 60`.

- Der Dienst (`qargus serve`) fragt das Remote des Projekts in diesem Abstand ab und startet das Rezept für jeden neuen Commit eines passenden Branches oder Tags. Der erste Stand nach dem Einschalten wird nur gemerkt, dafür startet kein Test.
- Das Detail des Projekts zeigt die Einstellung und die Meldung der letzten fehlgeschlagenen Abfrage.
- In Tests ist ein so gestarteter Lauf mit Abfrage gekennzeichnet.
