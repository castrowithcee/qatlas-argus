---
title: Git-Zugänge
keywords: [Git, Zugang, privates Repository, Token, Tresor, Credential Helper, HTTPS, Ablauf]
---
# Git-Zugänge

qargus nutzt keinen SSH-Agenten. Ein Git-Zugang legt fest, wie es private Repositorys eines Servers über HTTPS erreicht, auch bei einem Remote mit SSH-Adresse. Das Token kommt aus einem Credential Helper von Git oder aus dem Tresor von qargus. Die Zugänge gehören zu diesem Gerät, auch wenn ein Host verwendet wird.

- {new} legt einen Zugang an, {enter} ändert den markierten, {delete} entfernt ihn nach Rückfrage.
- {access.check} fragt mit dem markierten Zugang die Projekte auf seinem Server ab. Das Ergebnis steht unter der Liste.
- **Gilt für:** Eigentümer oder Repositorys, durch Kommas getrennt, etwa `acme` oder `kunde/shop`. Leer heißt ganzer Server.
- **Token kommt aus:** dem Credential Helper oder dem Tresor, der das Token verschlüsselt aufbewahrt.
- **Credential Helper:** so, wie `credential.helper` von Git ihn nimmt. Melde dich zuerst mit dem Programm an.
    - GitHub CLI: `!gh auth git-credential`
    - GitLab CLI: `!glab auth git-credential`
    - Git Credential Manager: `manager`
- **Ablaufdatum:** Die Übersicht warnt ab 14 Tagen vorher und danach.

## Welcher Zugang für ein Projekt gilt

Der in den Einstellungen des Projekts zugeordnete, sonst der genaueste Treffer aus Server und Pfad: Repository vor Eigentümer vor ganzem Server. Sind zwei gleich genau, gilt keiner.

Zwei Konten auf einem Server brauchen zwei Zugänge mit verschiedenen Pfaden und Benutzernamen. Der Git Credential Manager hält sie am Benutzernamen auseinander. `gh` und `glab` geben je Server nur ein Konto heraus.

## Das Token

Nimm ein Token, das nur lesen darf und nur für die nötigen Repositorys gilt. Tests laufen unter demselben Benutzer wie qargus: Sie können denselben Credential Helper fragen und das Token bekommen. Auch der Tresor schützt nicht vor einem gezielten Angriff durch ein Programm deines Benutzers.

Steht **Token kommt aus** auf Tresor, fragt das Speichern verdeckt nach dem Token und der Passphrase und legt den Tresor an, wenn es noch keinen gibt. Im Feld **Token** bleibt es, wird ersetzt oder entfernt, und der Wechsel zurück zum Helper nimmt es aus dem Tresor. Mit dem Zugang verschwindet auch sein Token. Kein Bildschirm zeigt es je.

- Mit dem Token geht der Benutzername `x-access-token` an den Server. Trage unter **Benutzername** einen anderen ein, wenn ein Server ihn verlangt.
- Das Token ist an den Server des Zugangs gebunden, und Weiterleitungen werden nie befolgt.
- Bei gesperrtem Tresor pausieren die Abfragen über den Zugang mit einer Meldung am Projekt, und nichts geht verloren. Jede Abfrage mit einem Token zählt als Nutzung des Tresors, häufige Abfragen halten ihn also offen.

`qargus help private-repositories` nennt die Einzelheiten.
