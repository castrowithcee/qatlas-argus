---
title: Mit Argumenten starten
keywords: [Argumente, Parameter, Anführungszeichen]
---
# Argumente eines Rezepts

Das Rezept nimmt Argumente, und die Frage nennt sie wie das justfile. Trenne sie mit Leerzeichen und setze eins, das Leerzeichen enthält, in Anführungszeichen, etwa `'zwei Wörter'`. Eine leere Zeile startet das Rezept ohne Argumente.

- **Starten** ({enter}) startet den Test. Ein offenes Anführungszeichen oder ein abgelehnter Start lässt den Dialog mit dem Grund offen.
- **Abbrechen** ({back}) startet nichts.

Keine Shell liest die Zeile. Eine Variable oder ein Platzhalter bleibt so, wie du ihn eingibst.

`qargus test run --help` startet einen Test im Terminal.
