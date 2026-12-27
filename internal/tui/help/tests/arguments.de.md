---
title: Einen Test starten
keywords: [Argumente, Parameter, Anführungszeichen, auslagern, Host]
---
# Einen Test starten

Ein Rezept mit Argumenten fragt nach ihnen, und die Frage nennt sie wie das justfile. Trenne sie mit Leerzeichen und setze eins, das Leerzeichen enthält, in Anführungszeichen, etwa `'zwei Wörter'`. Eine leere Zeile startet das Rezept ohne Argumente.

- **Starten** ({enter}) startet den Test. Ein offenes Anführungszeichen oder ein abgelehnter Start lässt den Dialog mit dem Grund offen.
- **Abbrechen** ({back}) startet nichts.

## Ein ausgelagertes Rezept

Lagert die Einstellung das Rezept aus, nennt der Dialog, wo es laufen würde, welche Hosts ausgelassen sind und warum. Kann ein Host nicht sagen, ob er das Projekt kennt, ist das vorläufig. Die Hosts werden gefragt, während du liest.

- {next} nimmt stattdessen diesen Rechner oder einen Host, erneut den nächsten. Ein gewählter Host testet seinen Projektordner ohne Commit.
- Geht der Start anderswohin als gezeigt, sagt eine Meldung, wo der Test läuft und warum.

Ein Lauf auf einem Host steht im Verlauf unter Tests, mit seinem Log, und lässt sich dort abbrechen.

Keine Shell liest die Zeile. Eine Variable oder ein Platzhalter bleibt so, wie du ihn eingibst.

`qargus test run --help` startet einen Test im Terminal.
