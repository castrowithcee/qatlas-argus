---
title: Testbudget
keywords: [Budget, Tests, CPU, Speicher, Zeit]
---
# Testbudget

Wie viel von diesem Rechner die Tests nehmen dürfen. Es ist auch dann das Budget dieses Rechners, wenn ein Host verwendet wird, denn ein Host hat sein eigenes.

- **Gleichzeitige Tests:** Weitere Tests warten in der Warteschlange.
- **CPU**, **Speicher** und **Zeit je Test:** Ein Test über seiner Zeit wird beendet. CPU und Speicher sind erst begrenzt, wenn du einen Wert setzt.

Neben jedem Wert steht der Standard. Gib `default` ein, um zu ihm zurückzukehren.

- {save} speichert. Ein abgelehnter Wert bleibt mit dem Grund im Formular.
- {back} verlässt das Formular. Bei Änderungen fragt es vorher.

`qargus test budget --help` nennt die Einzelheiten.
