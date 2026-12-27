---
title: Automatische Läufe
keywords: [beobachten, Abfrage, Branch, Tag, Remote, automatisch]
---
# Automatische Läufe

Der Dienst dieses Geräts kann für jeden neuen Commit ein Rezept starten. Die Regeln stehen in den Einstellungen des Projekts.

- Eine Regel hat Muster für Branches und für Tags, durch Kommas getrennt wie `main,release/*`, und das Rezept, das dafür startet.
- Zielbranch ist freiwillig und nennt einen Branch des Remotes. Jeder neue Commit eines passenden Branches wird dann zusammengeführt mit dessen Spitze getestet, der Zielbranch selbst und Tags laufen ohne Zusammenführen. Ein Konflikt lässt den Test fehlschlagen. Ein grünes Ergebnis gilt für den Stand des Zielbranches, den der Lauf nennt, und kann später veralten. Dafür ist Git 2.38 oder neuer nötig.
- Passen mehrere Regeln, startet nur die erste ihr Rezept. Platz ändert die Reihenfolge.
- Die leeren Felder mit der Aufschrift neue Regel legen eine an. Speichere, um Platz für die nächste zu bekommen. Leere alle Felder einer Regel, um sie zu entfernen.
- Der Abstand ist die Pause zwischen zwei Abfragen des Remotes, mindestens 30 Sekunden.

Der erste Stand nach dem Einschalten wird nur vermerkt, ebenso der Stand nach der Änderung eines Musters: Dafür startet kein Test. In Tests ist ein solcher Lauf mit Abfrage gekennzeichnet.

Für ein privates Repository legst du unter Einstellungen im Reiter Git-Zugänge einen Zugang an: qargus holt dann über HTTPS, auch bei einem Remote mit SSH-Adresse. Die Einstellungen des Projekts zeigen, welcher Zugang gilt.

Der Dienst fragt nie nach einer Passphrase und nutzt deinen SSH-Agenten nicht. Ohne Git-Zugang braucht ein Remote über SSH einen Schlüssel ohne Passphrase, am besten einen Deploy-Key dieses Repositorys.

`qargus project set --help` nennt die Einzelheiten.
