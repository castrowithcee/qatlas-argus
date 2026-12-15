---
title: Automatische Läufe
keywords: [Abfrage, Branch, Tag, Remote, automatisch]
---
# Automatische Läufe

Die automatischen Läufe eines Projekts stellst du in Projekte ein: Öffne es mit {enter} und gehe zu seiner Seite Einstellungen. Der Abschnitt Automatische Läufe hat die Muster der Branches und der Tags, mit Komma getrennt wie `main,release/*`, das Rezept und den Abstand in Sekunden (mindestens 30). Ohne Muster läuft nichts automatisch.

- Der Dienst (`qargus serve`) fragt das Remote des Projekts in diesem Abstand ab und startet das Rezept für jeden neuen Commit eines passenden Branches oder Tags. Der erste Stand nach dem Einschalten wird nur gemerkt, dafür startet kein Test.
- Änderst du ein Muster, merkt sich der Dienst die dann vorhandenen Branches und Tags neu, ohne Test. Andere Einstellungen zu speichern ändert daran nichts.
- Die Übersicht des Projekts zeigt die Meldung der letzten fehlgeschlagenen Abfrage.
- Der Dienst fragt nie nach einer Passphrase und nutzt deinen SSH-Agenten nicht, weil die Tests sonst Zugriff auf alle deine Schlüssel hätten. Ein Remote über SSH braucht einen Schlüssel ohne Passphrase, am besten einen Deploy-Key dieses Repositorys. Wähle sonst in den Einstellungen des Projekts ein Remote mit HTTPS-Adresse. Einzelheiten nennt `qargus project set --help`, auch für eine Git-Konfiguration, die HTTPS auf SSH umleitet.
- In Tests ist ein so gestarteter Lauf mit Abfrage gekennzeichnet.
