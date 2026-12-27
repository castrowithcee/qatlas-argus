---
title: Das Log eines Laufs
keywords: [Log, Ausgabe, fehlgeschlagene Tests]
---
# Das Log eines Laufs

Zustand, Zeit und Exitcode des Laufs, seine fehlgeschlagenen Tests, sofern sie gelesen wurden, und das Ende seines Logs. Das Log lädt nach, solange der Lauf geht.

- {back} führt zurück zur Liste der Tests.

Ein Lauf auf einem Host nennt den Host. Sein Log ist die Kopie, die dieses Gerät führt. Dort steht auch, ob Dateien auf dem Host liegen. {test.fetch} holt sie in den Ordner des Laufs auf diesem Gerät, übertragen wird nur auf deine Anforderung.

Die Zeile Log nennt die Datei mit der ganzen Ausgabe. Dateien, die das Rezept aufgehoben hat, stehen nach dem Ende des Laufs mit ihrem Ordner da. `qargus help recipe-environment` erklärt, wie ein Rezept Dateien aufhebt.

`qargus test log --help` gibt ein Log aus.
