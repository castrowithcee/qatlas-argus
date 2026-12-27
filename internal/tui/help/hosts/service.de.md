---
title: Der Dienst
keywords: [Dienst, Linger, systemd, Pfad, Update]
---
# Der Dienst

Der Dienst führt Tests im Hintergrund aus, für dieses Gerät und für andere, die es als Host verwenden. Er läuft nur unter Linux.

Die Zeilen unter der Liste sagen, ob er eingerichtet ist und läuft, nennen Prozess, Version und Tests, ob er ohne Anmeldung weiterläuft, und den Suchpfad, mit dem er eingerichtet wurde.

- Solange Linger aus ist, endet der Dienst mit deiner letzten Abmeldung. Beim Einrichten des Dienstes und in der Prüfung dieses Rechners ({reload}) lässt es sich einschalten. Dann läuft der Dienst weiter, auch nach einem Neustart des Rechners.
- Überlässt das System Linger einem Administrator, gibt qargus das Terminal an `sudo` ab, das nach deinem Passwort fragt, und kehrt danach zurück. qargus liest es nie. Scheitert das oder lehnst du ab, wird der Dienst trotzdem eingerichtet, und die Meldung nennt den Befehl.
- Ein Suchpfad, der zu lang für die Seite ist, wird gekürzt. `qargus service status` gibt ihn ganz aus.
- Nach einem Update von qargus bringt der Dienst laufende und wartende Tests zu Ende, nimmt keine neuen an und startet dann mit der neuen Version. Drücke {service.restart}, wenn du nicht warten willst.

`qargus service --help` nennt die Befehle.
