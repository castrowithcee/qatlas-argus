---
title: Auslagern
keywords: [auslagern, Host, Reihenfolge, Rezepte, entfernt, dieser Rechner]
---
# Auslagern

Welche Rezepte beim Start auf einen anderen Rechner gehen und welche Rechner an die Reihe kommen.

- **Rezepte:** Muster von Rezeptnamen mit Komma getrennt, `*` steht für beliebige Zeichen. Leer lagert nichts aus.
- **Reihenfolge:** eingetragene Hosts und `:local`, dieser Rechner, mit Komma getrennt. Der erste, der antwortet, Läufe annimmt und das Projekt kennt, bekommt den Lauf.

Ein Host testet den gepushten Commit des Projekts, nicht deinen Ordner. Ohne `:local` in der Reihenfolge läuft hier nichts. Ein Projekt kann auf seiner Seite Einstellungen abweichen. Die Befehlszeile folgt derselben Einstellung.

- {save} speichert. Ein abgelehnter Wert bleibt mit dem Grund im Formular.
- {back} verlässt das Formular. Bei Änderungen fragt es vorher.

`qargus help offloading` zeigt die vier üblichen Stufen.
