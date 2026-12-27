---
title: Git-Zugänge
keywords: [Git, Zugang, privates Repository, Token, Credential Helper, HTTPS, Ablauf]
---
# Git-Zugänge

qargus nutzt keinen SSH-Agenten. Ein Git-Zugang legt fest, wie es private Repositorys eines Servers über HTTPS erreicht, auch bei einem Remote mit SSH-Adresse. Es speichert kein Token: Der Credential Helper des Zugangs liefert es. Die Zugänge gehören zu diesem Gerät, auch wenn ein Host verwendet wird.

- {new} legt einen Zugang an, {enter} ändert den markierten, {delete} entfernt ihn nach Rückfrage.
- {access.check} fragt mit dem markierten Zugang die Projekte auf seinem Server ab. Das Ergebnis steht unter der Liste.
- **Gilt für:** Eigentümer oder Repositorys, durch Kommas getrennt, etwa `acme` oder `kunde/shop`. Leer heißt ganzer Server.
- **Credential Helper:** so, wie `credential.helper` von Git ihn nimmt. Melde dich zuerst mit dem Programm an.
    - GitHub CLI: `!gh auth git-credential`
    - GitLab CLI: `!glab auth git-credential`
    - Git Credential Manager: `manager`
- **Ablaufdatum:** Die Übersicht warnt ab 14 Tagen vorher und danach.

## Welcher Zugang für ein Projekt gilt

Der in den Einstellungen des Projekts zugeordnete, sonst der genaueste Treffer aus Server und Pfad: Repository vor Eigentümer vor ganzem Server. Sind zwei gleich genau, gilt keiner.

Zwei Konten auf einem Server brauchen zwei Zugänge mit verschiedenen Pfaden und Benutzernamen. Der Git Credential Manager hält sie am Benutzernamen auseinander. `gh` und `glab` geben je Server nur ein Konto heraus.

## Das Token

Nimm ein Token, das die Repositorys nur lesen darf. Tests laufen unter demselben Benutzer wie qargus: Sie können denselben Credential Helper fragen und das Token bekommen.

`qargus help private-repositories` nennt die Einzelheiten.
