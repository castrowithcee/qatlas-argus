---
title: Einstellungen eines Projekts
keywords: [JUnit, Remote, Statusbefehl, Grenzwerte, speichern]
---
# Einstellungen eines Projekts

Ein Formular mit dem, was qargus über dieses Projekt weiß. In das Projekt wird nichts geschrieben, und vor dem Speichern gilt nichts.

- **JUnit-Dateien:** das Muster der Berichte, die die Tests schreiben, relativ zum Projekt. Daraus liest qargus die fehlgeschlagenen Tests.
- **Remote:** das Git-Remote, dessen Commits getestet werden.
- **Git-Zugang:** wie ein privates Repository erreicht wird. Von selbst wählt den genauesten, **Gilt jetzt** zeigt welchen und warum. {access.check} prüft, welche Zugänge des Servers das Projekt erreichen, und die Liste der Werte kennzeichnet sie.
- **Statusbefehl:** ein Befehl, der das Ergebnis eines Tests an seinem Commit meldet.
- **Rote Läufe wiederholen:** standardmäßig aus. Ein roter Lauf eines Commits wird einmal wiederholt. Besteht die Wiederholung, ist der Fehler instabil, der Lauf bleibt rot, und der Statusbefehl erhält ihn einmal, nach der Wiederholung.
- **Aufräumrezept:** ein Rezept, das nach jedem Test in jedem Endzustand mit derselben Umgebung läuft.
- **Auslagern:** wo die Tests dieses Projekts laufen. Je Wert: geerbt von diesem Rechner (mit seinem Wert), nie auslagern oder ein eigener Wert. Siehe die Seite Auslagern in den Einstellungen.
- **Automatische Läufe:** welche Branches und Tags ein Rezept starten, siehe die Seite Automatische Läufe.
- **Grenzwerte:** der Grenzwert jeder Regel der Codeprüfung. Leer oder der Wert des Standards heißt Standard, off schaltet die Regel ab.

Gehe mit {down} oder {enter} in das Formular. {next} und {prev} wechseln das Feld.

- {save} speichert. Wird ein Wert abgelehnt, wird nichts gespeichert, und das Feld nennt den Grund.
- {back} verlässt das Formular. Bei Änderungen fragt es vorher.

`qargus project set --help` und `qargus help status-command` nennen die Einzelheiten.
