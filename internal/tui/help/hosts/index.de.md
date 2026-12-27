---
title: Hosts
keywords: [Hosts, entfernt, Quelle, Dienst]
---
# Hosts

Dieses Gerät und jeder eingetragene Host mit Zustand, Version und der Zahl der laufenden und wartenden Tests. Die Liste wird alle paar Sekunden neu gelesen.

- {enter} auf einer Zeile verwendet sie: Tests zeigt dann die Tests dieses Hosts. Wähle die Zeile dieses Geräts, um zurückzukehren.
- {new} trägt einen Host ein.
- {delete} auf einem Host entfernt seinen Eintrag.
- {reload} auf Lokal prüft diesen Rechner, seinen Dienst und die Projekte und listet jeden Befund mit Ursache und nächstem Schritt. {reload} prüft erneut, {back} führt zurück.

Ein Host, der nicht antwortet, ist nicht erreichbar. Sobald er antwortet, werden die Ergebnisse geholt, die er diesem Gerät noch schuldet. Einer mit einem anderen Protokoll ist nicht kompatibel: Aktualisiere qargus auf der älteren Seite.

Auf der Zeile dieses Geräts zeigen die Zeilen darunter seinen Dienst, und diese Tasten wirken auf ihn, soweit sein Zustand es zulässt: {service.setup} richtet ihn ein, {service.start} startet ihn, {service.stop} stoppt ihn, {service.restart} startet ihn neu und {delete} entfernt ihn. Siehe die Seite Der Dienst.

`qargus host --help` und `qargus service --help` nennen die Befehle.
