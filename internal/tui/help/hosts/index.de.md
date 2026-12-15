---
title: Hosts
keywords: [Hosts, entfernt, Quelle, Dienst]
---
# Hosts

Der Bereich Hosts listet diesen Rechner („Lokal“) und jeden eingetragenen Host mit Zustand, Version von qargus und Zahl der laufenden und wartenden Tests. Ein Host, der nicht antwortet, erscheint als nicht erreichbar, bei einem anderen Protokoll steht „Protokoll passt nicht“. Beides blockiert die Oberfläche nicht. Der Bereich ist immer da, auch ohne eingetragenen Host; die Liste wird alle paar Sekunden neu gelesen.

Ist „Lokal“ markiert, zeigen die Zeilen unter der Liste den Dienst dieses Rechners: ob er eingerichtet ist und läuft, Prozess, Version und seine Tests, ob er ohne Anmeldung weiterläuft (Linger), und den Suchpfad, mit dem er eingerichtet wurde. Ein zu langer Suchpfad wird gekürzt, `qargus service status` gibt ihn ganz aus.

- Mit {service} auf „Lokal“ richtest du den Dienst ein, startest, stoppst oder entfernst ihn oder startest ihn neu. Einrichten übernimmt den Suchpfad dieses Terminals. Wiederhole es nach einer Änderung. Sieh dir den Suchpfad danach an: Der Dienst behält ihn, auch Ordner, die nur diese Sitzung des Terminals hat. Stoppen bricht die Tests des Dienstes ab und fragt vorher, wenn es welche gibt. Der Dienst läuft nur unter Linux.
- Nach einem Update von qargus bringt der Dienst laufende und wartende Tests zu Ende, nimmt keine neuen an und startet dann mit der neuen Version. Bis dahin steht das in seiner Zeile. Willst du nicht warten, starte ihn mit {service} neu.
- Ist Linger aus, endet der Dienst mit deiner letzten Anmeldung. Führe `loginctl enable-linger` selbst aus, damit er weiterläuft, auch nach einem Neustart des Rechners.
- Mit {enter} wählst du die markierte Zeile als Quelle. Der Bereich Tests zeigt dann die laufenden und wartenden Tests und das Log dieses Hosts, im Kopf steht die Quelle. Wähle „Lokal“, um zu diesem Rechner zurückzukehren.
- Trage einen Host mit {new} ein: Name und Adresse, die auf diesem Rechner (Loopback) oder ein Socket sein muss. Entferne den markierten Host mit {delete}; das vergisst nur den Eintrag.
- Im Bereich Tests auf einem Host startet {test.start} einen Test eines Projekts dieses Hosts, {test.cancel} bricht den markierten Lauf ab.
- Ein auf einem Host gestarteter Test gehört dem Dienst dieses Hosts. Beenden von qargus bricht ihn nicht ab.
- Ein Host kennt nur laufende und wartende Tests, ihr Log, Start und Abbruch. Budget, frühere Läufe, Projekte und Code bleiben bei diesem Rechner.
