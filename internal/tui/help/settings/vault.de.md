---
title: Tresor
keywords: [Tresor, Geheimnis, Passwort, Token, Schlüssel, Passphrase, Wiederherstellung, entsperren, sperren, Testwerte]
---
# Tresor

Der Tresor ist freiwillig. Er bewahrt geheime Werte für Tests, etwa Testpasswörter und Testschlüssel, und die Tokens der Git-Zugänge verschlüsselt auf diesem Gerät auf. Hier gehören nur Testwerte und Git-Tokens hinein, keine Werte aus Produktion. Git-Tokens verwaltest du unter Einstellungen, Git-Zugänge. Wird der Tresor gelöscht, verschwinden auch sie. Er gehört zu diesem Gerät, auch während du einen Host ansiehst.

{new} legt einen Wert an, und der erste legt den Tresor mit einer Passphrase an. Ein Eintrag hat einen eindeutigen Namen, eine Umgebungsvariable, einen Kommentar und die Projekte, für die er gilt, oder alle Projekte. Kein Bildschirm zeigt je einen gespeicherten Wert.

Die Seite zeigt oberhalb der Einträge den Stand des Tresors und seine Einstellungen. {enter} tut, was die markierte Zeile nennt, etwa entsperren, sperren, die Sperrzeit oder die Passphrase ändern oder einen Eintrag ändern, wobei sich auch sein Wert ersetzen lässt. {delete} löscht den markierten Eintrag. Die Befehlszeile bietet jeden Schritt, auch das Ersetzen eines Wertes.

- Jede Änderung verlangt die Passphrase, auch bei offenem Tresor. Das Sperren nicht.
- Der Wiederherstellungsschlüssel wird einmal angezeigt. Er setzt eine neue Passphrase, wenn du sie vergessen hast.
- **Bleibt entsperrt** legt einen Maschinenschlüssel in einer Datei des Datenordners ab, sodass sich der Tresor ohne Passphrase öffnet, auch nach einem Neustart. Das Sperren entfernt diesen Schlüssel zuerst.
- Sind Passphrase und Wiederherstellungsschlüssel verloren, bleibt nur, den Tresor zu löschen.

## Wovor der Tresor nicht schützt

Tests laufen unter deinem Benutzer. Der Tresor schützt Kopien und Backups ohne den Maschinenschlüssel und davor, einen Wert aus Versehen anzuzeigen. Er schützt nicht vor einem gezielten Angriff durch ein Programm deines Benutzers. Ein Backup des ganzen Datenordners mit Maschinenschlüssel enthält beides.

Namen, Variablen, Kommentare und Zuordnung der Einträge liegen im Klartext neben dem Tresor, nur für deinen Benutzer lesbar, damit sie sich auch bei gesperrtem Tresor auflisten lassen.

`qargus help test-values` und `qargus vault --help` haben die Einzelheiten.
