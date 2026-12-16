---
title: Eine Ausnahme anlegen
keywords: [Ausnahme, Regel, Grenzwert, Grund]
---
# Eine Ausnahme anlegen

Gib vier Dinge ein, durch Leerzeichen getrennt: die Datei, die Regel, den Grenzwert, der stattdessen für sie gilt, und den Grund. Datei und Regel des markierten Verstoßes sind schon eingetragen.

- `src/big.go lines-code 800 erzeugte Tabelle` erlaubt dieser Datei 800 Zeilen Code.
- `off` statt einer Zahl schaltet die Regel für die Datei ab.
- Bei einer Regel für Funktionen lautet die Datei `<Datei>:<Funktion>`.

Die Antworten:

- **Hinzufügen** ({enter}) wendet die Ausnahme an. Ohne Grund oder mit unbekannter Regel wird sie abgelehnt, und der Dialog bleibt offen.
- **Abbrechen** ({back}) legt nichts an.

Ein Pfad mit Leerzeichen lässt sich hier nicht eingeben. Dafür gibt es den Befehl, den `qargus code --help` nennt.
