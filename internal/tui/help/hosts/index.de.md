---
title: Hosts
keywords: [Hosts, entfernt, Quelle, Dienst]
---
# Hosts

Der Bereich Hosts listet diesen Rechner („Lokal“) und jeden eingetragenen Host mit Zustand, Version von qargus und Zahl der laufenden und wartenden Tests. Ein Host, der nicht antwortet, erscheint als nicht erreichbar, bei einem anderen Protokoll steht „Protokoll passt nicht“. Beides blockiert die Oberfläche nicht. Der Bereich ist immer da, auch ohne eingetragenen Host; die Liste wird alle paar Sekunden neu gelesen.

Ist „Lokal“ markiert, zeigen die Zeilen unter der Liste den Dienst dieses Rechners: ob er eingerichtet ist und läuft, Prozess, Version und seine Tests, ob er ohne Anmeldung weiterläuft (Linger), und den Suchpfad, mit dem er eingerichtet wurde. Ein zu langer Suchpfad wird gekürzt, `qargus service status` gibt ihn ganz aus.

- Auf „Lokal“ wirken diese Tasten auf den Dienst: {service.start} startet ihn, {service.stop} stoppt ihn, {service.restart} startet ihn neu, {service.setup} richtet ihn ein und {delete} entfernt ihn. Die Fußzeile nennt die, die sein Zustand zulässt. Einrichten und Entfernen fragen vorher nach. Einrichten übernimmt den Suchpfad dieses Terminals. Wiederhole es nach einer Änderung. Sieh dir den Suchpfad danach an: Der Dienst behält ihn, auch Ordner, die nur diese Sitzung des Terminals hat. Stoppen, neu starten und entfernen brechen die Tests des Dienstes ab. Gibt es welche, sagt das vorher eine Rückfrage. Der Dienst läuft nur unter Linux.
- Nach einem Update von qargus bringt der Dienst laufende und wartende Tests zu Ende, nimmt keine neuen an und startet dann mit der neuen Version. Bis dahin steht das in seiner Zeile. Willst du nicht warten, starte ihn mit {service.restart} neu.
- Ist Linger aus, endet der Dienst mit deiner letzten Anmeldung. Führe `loginctl enable-linger` selbst aus, damit er weiterläuft, auch nach einem Neustart des Rechners.
- Mit {enter} wählst du die markierte Zeile als Quelle. Der Bereich Tests zeigt dann die laufenden und wartenden Tests und das Log dieses Hosts, im Kopf steht die Quelle. Wähle „Lokal“, um zu diesem Rechner zurückzukehren.
- Trage einen Host mit {new} ein: Name und Adresse, die auf diesem Rechner (Loopback) oder ein Socket sein muss. Entferne einen markierten Host mit {delete}; das vergisst nur den Eintrag.
- Im Bereich Tests auf einem Host startet {test.start} einen Test eines Projekts dieses Hosts, {test.cancel} bricht den markierten Lauf ab.
- Ein auf einem Host gestarteter Test gehört dem Dienst dieses Hosts. Beenden von qargus bricht ihn nicht ab.
- Ein Host kennt nur laufende und wartende Tests, ihr Log, Start und Abbruch. Budget, frühere Läufe, Projekte und Code bleiben bei diesem Rechner.
