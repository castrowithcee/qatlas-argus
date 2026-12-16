---
title: Prüfung
keywords: [Prüfung, Grenzwerte, Regeln, Ausnahme, einfrieren, senken]
---
# Prüfung

Die Dateien und Funktionen über ihrem Grenzwert, jede mit Regel, Wert, Grenze und deren Herkunft. Darunter stehen die geltenden Grenzwerte und Ausnahmen, die nichts mehr treffen.

- {check.except} legt eine Ausnahme für eine Datei und Regel an.
- {delete} entfernt eine Ausnahme, wenn es eine gibt.
- {check.freeze} friert alle heutigen Verstöße ein, danach zählen nur neue. Das geht, solange nichts eingefroren ist.
- {check.lower} senkt die eingefrorenen Werte auf die heutigen und entfernt, was behoben ist.

Den Grenzwert selbst änderst du in den Einstellungen des Projekts. Grenzwerte, Ausnahmen und die eingefrorene Liste liegen in qargus, in das Projekt wird nichts geschrieben.

`qargus code --help` nennt die Befehle.
