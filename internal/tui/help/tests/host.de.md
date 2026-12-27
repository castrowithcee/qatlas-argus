---
title: Tests eines Hosts
keywords: [Host, entfernt, starten, abbrechen]
---
# Tests eines Hosts

Ein Host wird verwendet, deshalb zeigt diese Seite die laufenden und wartenden Tests dieses Hosts und darunter die früheren Läufe, die dieses Gerät dort gestartet hat. Sein Name steht im Header.

- {test.start} startet einen Test eines Projekts dieses Hosts.
- {test.cancel} bricht den markierten Lauf nach einer Rückfrage ab.
- {enter} öffnet das Log des markierten Laufs.
- {test.fetch} holt die Dateien, die der markierte Lauf auf seinem Host hinterlassen hat, in den Ordner des Laufs auf diesem Gerät. Übertragen wird nur auf deine Anforderung.

Ein hier gestarteter Test gehört dem Dienst des Hosts. Wer qargus beendet, bricht ihn nicht ab. Dieses Gerät führt den Lauf in seinem Verlauf: Ein noch ausstehendes Ergebnis steht als ausstehend da und wird geholt, sobald der Host wieder antwortet. Diese früheren Läufe stehen auch da, während der Host nicht antwortet. Das Budget, Projekte und Code bleiben bei diesem Gerät.

Um zu diesem Gerät zurückzukehren, drücke in Hosts {enter} auf der Zeile dieses Geräts.

`qargus test --help` nennt die Befehle für Tests.
