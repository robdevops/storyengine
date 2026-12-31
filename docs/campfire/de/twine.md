# Twine

[English](../twine.md) · [中文](../zh/twine.md) · [Français](../fr/twine.md) · **Deutsch** · [Español](../es/twine.md) · [日本語](../ja/twine.md) · [한국어](../ko/twine.md) · [Русский](../ru/twine.md)

[Twine](https://twinery.org) zeigt eine Geschichte als Karte aus Kästchen. Mit unserem
Geschichtsformat spielt es eine Chat-Geschichte ab und färbt ihre Zeilen ein. Wie du eine
schreibst, steht unter [Deine erste Geschichte in zehn Minuten](first-story.md). Alle
Seiten stehen in der [Übersicht](README.md).

## Unser Format hinzufügen

**Unser Format für Twine** färbt die Zeilen einer Geschichte ein, hat Knöpfe, die sie
schreiben, und lässt sie mit Twines eigenem Knopf *Spiele* laufen. Einmal hinzufügen
genügt: *Twine → Geschichtsformate → Hinzufügen*, mit dieser Adresse, dann *Benutze Als
Standard Geschichtsformat* wählen (zeigt Twine alles auf Englisch, stell unter *Twine →
Preferences* Deutsch ein):

```
https://campfires.ink/campfire.js
```

Bei einer importierten oder schon begonnenen Geschichte stellst du es zusätzlich unter
*Geschichte → Details* ein. Bis dahin gehören die Knöpfe über einem Abschnitt zu einem
anderen Format. *Spiele* öffnet die Geschichte dann in einem neuen Tab. Twine hat ihre
Bilder und Töne nicht: Zieh den Ordner `media` der Geschichte einmal auf diesen Tab.

Mit jedem anderen Format erscheinen die Klammerzeilen als Text.

## Was es tut

- **Bearbeiten**: Klammerzeilen, sprechende Figuren und Links sind farbig, und die Knöpfe
  und Menüs über dem Abschnitt schreiben jede Art von Zeile: Nachrichten, Antworten,
  Bilder, Töne, Wartezeiten, Wenn-Zeilen, Chats, Enden, Fettes und mehr. Eine Zeile kommt
  von der Figur, die zuletzt gesprochen hat, und was du überschreiben sollst, ist markiert.
- **Fehler** werden beim Tippen rot: eine Zeile, die nach einem Tippfehler aussieht, ein
  `[if …]` ohne `[end if]` und `Me:` statt `You:`. Alle anderen Wörter in Klammern sind
  eine Systemnachricht.
- ***Spiele* und *Test*** beginnen die Geschichte jedes Mal neu und nennen zuerst die
  Zeilen, die nach einem Tippfehler aussehen. *Test* schaltet außerdem *Wartezeiten* aus,
  und *Teste Ab Hier* beginnt mit dem offenen Abschnitt. Twine hat keine Bilder oder Töne
  der Geschichte: Zieh ihren Ordner `media` auf die Seite oder klick auf *Add
  pictures and sounds*. Der Browser merkt sie sich.
- **Die Leiste unter der Geschichte** nennt bei *Spiele* und *Test* den laufenden
  Abschnitt, damit du weißt, welchen du verbessern musst. Ihre Knöpfe starten diesen
  Abschnitt oder die ganze Geschichte neu, überspringen das Warten und zeigen die
  Variablen, die du dort ändern kannst.
- ***Als Datei veröffentlichen*** ergibt eine einzige Webseite, die die Geschichte abspielt
  und sich die Stelle beim Lesen merkt. Ihre Bilder und Töne sucht sie in einem Ordner
  namens `media` neben der Seite.
- **Gestaltung**: Twines eigenes *Stylesheet* ist die `skin.css` der Geschichte, wenn sie
  keine Datei mit diesem Namen hat. Ihr *JavaScript* wird nicht ausgeführt.

## Eine Geschichte aus Twine herausholen

- *Build → Exportiere als Twee* (Twine 2.6 oder neuer) ergibt die `.twee`-Datei, die der
  Player, der Editor und die Seiten zum Veröffentlichen und für Android-Apps annehmen,
  zusammen mit dem Ordner `media` der Geschichte.
- Die Datei beginnt mit dem Abschnitt, den Twine als Anfang markiert, oder mit `Start`, wenn
  keiner markiert ist.
- Welches Geschichtsformat in Twine gewählt ist, spielt für diese Datei keine Rolle: Der
  Player spielt die Geschichte selbst ab.
- *Build → Als Datei veröffentlichen* ergibt
  [die eine Webseite](publishing.md#put-it-online).
