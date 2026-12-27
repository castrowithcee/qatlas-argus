---
title: Der Rahmen
keywords: [Rahmen, Reiter, Menü, Aktionen, Header, Aktionsleiste, Maus, Tasten, Meldungen]
---
# Der Rahmen

Jede Seite steht unter denselben Zeilen: dem Header, den Bereichen, einer zweiten Zeile mit Reitern, wo der Bereich welche hat, und der Leiste mit den Aktionen der Seite.

- {next} und {prev} bewegen den Fokus von Zeile zu Zeile, ebenso {down} und {up}. In einer Zeile gehen {left} und {right} durch die Reiter.
- {menu} listet alle Seiten. Wähle eine mit {enter} oder einem Klick.
- {keys} listet die Aktionen, die gerade möglich sind, jede mit Taste und einem Satz. {search} filtert sie, {enter} führt eine aus.
- Die Leiste oben nennt die wichtigsten davon und den Rückweg. Was nicht hineinpasst, steht in dieser Liste.

**Header:** Neben dem Namen steht die laufende Version. Ist ein neueres Release bekannt, steht an ihrer Stelle der Hinweis „Update v1.4.0 → v1.5.0“, und {update} oder ein Klick darauf installiert es nach einer Rückfrage. Rechts steht nur, was gerade zählt: der verwendete Host, laufende und wartende Tests, zuletzt fehlgeschlagene Rezepte, eine nicht lesbare Quelle, Probleme dieses Rechners, eine Installation oder ein fälliger Neustart und die Anzahl der Meldungen. Ein Klick auf einen Zustand öffnet seine Stelle. qargus prüft diesen Rechner beim Start und etwa einmal je Stunde im Hintergrund. Der Zustand zählt die Fehler und Warnungen, auch wenn ein anderer Host verwendet wird, und ein Klick darauf öffnet die Prüfung.

**Maus:** Ein Klick markiert eine Zeile, ein Doppelklick wirkt wie {enter}. Auf der Übersicht und beim letzten Lauf eines Projekts öffnet ein Klick. Das Mausrad bewegt die Markierung oder rollt den Text unter dem Zeiger, und Bildlaufleisten lassen sich ziehen. Was sich anklicken lässt, leuchtet unter dem Zeiger auf, und ruht er auf einer Schaltfläche, steht dort, was sie tut, samt ihrer Taste. Ein Rechtsklick, alt+Klick oder langes Drücken auf eine Zeile markiert sie und zeigt, was mit ihr gerade möglich ist; jede dieser Aktionen steht auch in der Liste unter {keys}. In den Einstellungen schaltest du die Maus, nur den Rechtsklick oder die Tooltips aus.

**Tasten:** {save} speichert ein Formular, {delete} oder d entfernt das Markierte. In einer Rückfrage stehen die Antworten unten rechts, die Hauptantwort zuletzt.

**Textfelder:** ctrl+a wählt alles aus, ctrl+c kopiert, ctrl+x schneidet aus, ctrl+v fügt ein, was in qargus kopiert wurde, ctrl+z nimmt zurück und ctrl+y stellt wieder her. Umschalt mit den Pfeilen wählt aus, die Maus auch. Beim Tippen tut ctrl+c ohne Auswahl nichts. Sonst beendet es qargus.

**Meldungen:** Was gerade passiert ist, erscheint kurz und verschwindet von selbst. Ein Klick schließt es. Ein Fehlschlag bleibt danach in den Meldungen, ebenso eine Warnung, die zu keiner Seite gehört, ein Erfolg nicht. {messages} oder ein Klick auf ihre Anzahl im Header öffnet sie; nach einem Neustart sind sie weg.

`qargus --help` listet die Befehle.
