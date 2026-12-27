---
title: Daten
keywords: [Daten, Aufbewahrung, Logs, Verlauf, Aufräumen, Bereinigen, Platte, Dateien, Speicherplatz]
---
# Daten

Wie lange dieser Rechner die Daten von qargus behält.

- **Logs:** Tage, bis das Log eines Laufs gelöscht wird.
- **Verlauf:** Tage, bis ein Lauf mit seinen Ergebnissen gelöscht wird.
- **Cache:** Tage ohne Lauf, bis der Cache eines Projekts gelöscht wird.
- **Dateien je Lauf:** MB, die die Dateien eines Laufs belegen dürfen. Darüber entfernt qargus am Ende des Laufs die größten zuerst.

Der letzte Lauf je Projekt, Rezept und Ref bleibt immer, mit seinem Log und seinen Dateien, ebenso jeder Lauf, der wartet oder läuft. Spiegel nicht mehr eingetragener Projekte und übrig gebliebene Checkouts werden ebenfalls gelöscht. Angefasst wird nur der Datenordner von qargus.

Der Dienst räumt selbst auf, und ohne Dienst tut qargus es nach einem Testlauf, höchstens einmal am Tag. {prune} räumt jetzt auf und zeigt, was gelöscht wurde und wie viel Platz frei wurde.

Unter dem Formular steht der belegte Platz, als Summe und je Art.

Neben jedem Wert steht der Standard. Gib `default` ein, um zu ihm zurückzukehren.

- {save} speichert. Ein abgelehnter Wert bleibt mit dem Grund im Formular.
- {back} verlässt das Formular. Bei Änderungen fragt es vorher.

`qargus retention --help` nennt die Einzelheiten.
