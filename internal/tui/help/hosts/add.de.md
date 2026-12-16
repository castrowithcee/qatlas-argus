---
title: Einen Host eintragen
keywords: [Host, eintragen, Adresse, Tunnel]
---
# Einen Host eintragen

Gib einen Namen deiner Wahl und die Adresse ein, durch ein Leerzeichen getrennt, etwa `build1 127.0.0.1:7777`.

- **Hinzufügen** ({enter}) trägt den Host ein, und sein Zustand wird sofort gelesen. Eine unzulässige Adresse oder ein vergebener Name wird abgelehnt, und der Dialog bleibt mit dem Grund offen.
- **Abbrechen** ({back}) trägt nichts ein.

Die Adresse ist ein Port auf diesem Rechner oder der volle Pfad eines Sockets. Von dort führt ein Tunnel oder ein Relay zum Dienst des Hosts. qargus baut selbst keine Verbindung zu einem anderen Rechner auf.

`qargus host --help` nennt die Befehle.
