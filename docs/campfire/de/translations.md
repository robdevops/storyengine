# Übersetzungen

[English](../translations.md) · [中文](../zh/translations.md) · [Français](../fr/translations.md) · **Deutsch** · [Español](../es/translations.md) · [日本語](../ja/translations.md) · [한국어](../ko/translations.md) · [Русский](../ru/translations.md)

Eine Geschichte kann mehrere Sprachen haben. Beim Lesen erscheint sie in der eigenen, wenn
es sie gibt, und unter *Sprache* in den Einstellungen lässt sie sich wechseln, ohne die
Stelle zu verlieren. Alle Seiten stehen in der [Übersicht](README.md).

Es gibt zwei Wege, in Twee und in ink gleichermaßen:

- **Eine Geschichtsdatei pro Sprache:** Schreib die ganze Geschichte noch einmal als
  `gate_de.twee`, im selben Ordner.
- **Eine Übersetzungsdatei** neben der Datei der Geschichte, nur mit den übersetzten
  Zeilen.

Von einem Bild mit Text darin kann es eine Fassung pro Sprache geben, `gate_de.png`, die
anstelle von `gate.png` erscheint. Das geht auch mit Sprachnachrichten, Videos und Musik:
`steps_de.mp3`.

Ist deine Geschichte schon als Webseite veröffentlicht, gib der Datei der neuen Sprache
denselben Titel wie der ersten: Daran wird die Stelle beim Lesen erkannt. Die App-Seite
kümmert sich selbst darum.

## Eine Geschichtsdatei pro Sprache

Benenne jede Datei nach ihrer Sprache: `night-walk_en.twee` und `night-walk_de.twee`, oder
`night-walk.de.twee`, mit dem Kürzel nach dem letzten `_` oder `.`. Gib allen denselben
Titel. Die Kürzel sind `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`, `ru`,
`uk`, `ja`, `ko`, `zh` (oder `cn`) und `es-419` für lateinamerikanisches Spanisch. Die
Geschichte steht nur einmal in der Liste.

<a id="a-translation-file"></a>

## Eine Übersetzungsdatei

Sie heißt wie die Datei der Geschichte, mit deren vollem Namen am Anfang:
`night-walk_en.twee.fix.fr.json`.

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

- **`lang`** ist die Sprache der Übersetzung, und **`kind`** ist immer `translation`: Um
  eine Zeile zu verbessern, ändere die Geschichte selbst.
- **`id`** sagt, welche Zeile. `T:Start#2` ist die dritte Zeile des Abschnitts `Start`:
  Die Zeilen zählen ab 0, leere und Kommentare mit `//` zählen nicht. In ink ist es das
  dritte Stück Text dieses Knotens, wobei auch die von Antworten und Tags zählen, und
  `T:#N` ist eins aus dem Text vor dem ersten Knoten.
- **`en`** ist der Fingerabdruck der Zeile in der Datei der Geschichte, egal in welcher
  Sprache sie ist. So erscheint eine Zeile, die du später änderst, nicht mit ihrer alten
  Übersetzung. Am Anfang kann er leer bleiben (`""`), und das
  [Programm `storyengine`](../../../README.md#the-storyengine-program) trägt alle ein:

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.fr.json
  ```

- **`text`** ist die übersetzte Zeile. Eine Antwort behält ihren Abschnitt:
  `[[Un hérisson, sûrement|Some hedgehog, surely]]`.
- **`base`**, neben `lang`, ist für die Variante einer Sprache, die die Geschichte schon
  hat: Mit `"lang": "es-419", "base": "es"` kommt, was in der Datei fehlt, aus der
  spanischen Geschichte, nicht aus der ersten. Die ids und `en` beziehen sich weiterhin auf
  die erste.

Worauf es ankommt:

- Eine Zeile ohne Übersetzung, oder eine seitdem geänderte, bleibt wie in der Datei der
  Geschichte, und `storyengine check` sagt, wie viele das sind.
- Eine Klammerzeile behält ihr erstes Wort, ihre Datei, ihre Variable und ihre Dauer, und
  eine Zeile mit `[if …]` oder `[set …]` bleibt ganz gleich. Alles andere darf sich
  ändern: Bildunterschriften, Titel, Namen von Chats und Gruppen, Fragen, Orte,
  Wiedereinstiege, Status und Profiltexte.
- Die Datei der Geschichte muss ihre Sprache nennen (`_en`).
- Gibt es für eine Sprache eine Geschichtsdatei und eine Übersetzung, gilt die
  Geschichtsdatei.
