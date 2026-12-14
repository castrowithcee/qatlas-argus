---
title: Hosts
keywords: [Hosts, entfernt, Quelle, Dienst]
---
# Hosts

Der Bereich Hosts listet diesen Rechner („Lokal“) und jeden eingetragenen Host mit Zustand, Version von qargus und Zahl der laufenden und wartenden Tests. Ein Host, der nicht antwortet, erscheint als nicht erreichbar und blockiert die Oberfläche nicht. Öffne den Bereich mit {hosts}; die Liste wird alle paar Sekunden neu gelesen.

- Mit {enter} wählst du die markierte Zeile als Quelle. Der Bereich Tests zeigt dann die laufenden und wartenden Tests und das Log dieses Hosts, im Kopf steht die Quelle. Wähle „Lokal“, um zu diesem Rechner zurückzukehren.
- Trage einen Host mit {new} ein: Name und Adresse, die auf diesem Rechner (Loopback) oder ein Socket sein muss. Entferne den markierten Host mit {delete}; das vergisst nur den Eintrag.
- Im Bereich Tests auf einem Host startet {test.start} einen Test eines Projekts dieses Hosts, {test.cancel} bricht den markierten Lauf ab.
- Ein auf einem Host gestarteter Test gehört dem Dienst dieses Hosts. Beenden von qargus bricht ihn nicht ab.
- Ein Host kennt nur laufende und wartende Tests, ihr Log, Start und Abbruch. Budget, frühere Läufe, Projekte und Code bleiben bei diesem Rechner.
