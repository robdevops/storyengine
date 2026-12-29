# Der Editor

[English](../editor.md) · [中文](../zh/editor.md) · [Français](../fr/editor.md) · **Deutsch** · [Español](../es/editor.md) · [日本語](../ja/editor.md) · [한국어](../ko/editor.md) · [Русский](../ru/editor.md)

Unter [campfires.ink/write](https://campfires.ink/de/write/) schreibst du eine
Chat-Geschichte im Browser: eine Karte der Geschichte, daneben ein Handy, das beim Tippen
abspielt, was du schreibst, und Knöpfe für jede Art von Zeile. Er öffnet sich mit der
Startgeschichte, die du gleich ändern kannst. Die Zeilen selbst erklärt
[Deine erste Geschichte in zehn Minuten](first-story.md).
Alle Seiten stehen in der [Übersicht](README.md).

*Testen*, ein Bereich unter dem Handy, der sich zuklappen lässt, ist zum Ausprobieren da:
Setz die Variablen der Geschichte von Hand, überspring das Warten und lass dir auf der
Karte den Abschnitt zeigen, der gerade läuft.

Auf der Karte zeigen die Symbole an einem Abschnitt, was darin steckt: Bilder, Videos,
Sprachnachrichten, Standorte, Töne, Musik und Wartezeiten, dazu die Variablen, die er
setzt (ein Lesezeichen) oder nutzt (eine Gabelung), und wer spricht. Halt den Mauszeiger
auf eines, um zu lesen, was es ist. Ein Klick auf eine leere Stelle der Karte legt alle
offenen Abschnitte in die Leiste darunter.

Jeder neue Abschnitt bekommt die nächste Farbe der Palette. Mit *Farbe* gibst du ihm eine
andere. Enden sind immer schwarz, und Schwarz ist nur für sie.

## Eine Geschichte speichern und mitnehmen

- Deine Geschichten werden beim Tippen in deinem Browser gespeichert, und sonst nirgends,
  bis du sie veröffentlichst. *Projekt exportieren (zip)* im Menü speichert eine als
  Datei, mit Bildern und Tönen; *Importieren* öffnet sie auf einem anderen Computer.
- *Veröffentlichte Geschichte öffnen* holt eine deiner Geschichten mit deinem Passkey oder
  deiner Schlüsseldatei aus der Bibliothek. So machst du auf einem anderen Computer weiter
  oder wenn die Daten des Browsers weg sind. Veröffentlichst du sie wieder, behält sie
  ihren Link. Hast du auf einem anderen Computer eine neuere Version veröffentlicht,
  öffnet sich diese. Gibt es in diesem Browser dazu unveröffentlichte Änderungen, wählst
  du, und nichts geht verloren: Die Version aus der Bibliothek öffnet sich neben deiner,
  und die bleibt unter *Meine Geschichten*.
- *Importieren* öffnet alles, was der Editor ausgibt: die zip eines Projekts, eine
  `.twee`-Datei (auch aus Twine oder einem Texteditor), eine exportierte Webseite
  (`.html`) und die Android-App (`.apk`) einer Geschichte. *Twee exportieren* ergibt eine
  Datei für Twine, das die Abschnitte dort zeigt, wo du sie hingelegt hast.
- *Webseite exportieren* ergibt eine einzige `.html`-Datei mit Player, Geschichte, Bildern
  und Tönen. Sie öffnet sich per Doppelklick, ohne Verbindung, und läuft auf jedem
  Webspace und jeder Spieleseite. Das Menü zeigt ihre Größe. Bei viel Video veröffentliche
  die Geschichte lieber: Eine Seite muss vollständig laden, bevor die Geschichte beginnt.

<a id="translate"></a>

## Übersetzen

*Übersetzungen* im Menü bringt die Geschichte in andere Sprachen: oben das Original,
darunter ein Feld für den Titel und jede Nachricht, jede Antwort und jeden Namen, dazu die
Vorschau in dieser Sprache. Änderst du die Geschichte später, musst du nur die geänderten
Zeilen prüfen; fehlt zu einer die Übersetzung, erscheint sie wie im Original. Importieren
lässt sich eine übersetzte `.twee`-Datei oder [eine
Übersetzungsdatei](translations.md#a-translation-file), und *Twee exportieren*
ergibt eine, die du zum Übersetzen verschicken kannst. Alle Sprachen kommen in die zip, in
die veröffentlichte Geschichte und in die App.

## Notizen vom Testlesen

*Testnotizen* im Menü zeigt, was beim Testlesen notiert wurde. Veröffentliche die
Geschichte, gern *Nicht gelistet*, und verschick den Link. Wer testliest, schaltet in den
Einstellungen des Players *Testmodus* ein, tippt Nachrichten an, um etwas dazu zu
notieren, und speichert mit *Notizen exportieren* eine Datei, die du geschickt bekommst.
Importier sie hier: Jede Notiz steht bei ihrem Abschnitt, mit der Nachricht und den
Variablen, wie sie in dem Moment waren. *Erledigt* entfernt sie, auch aus Dateien, die du
später von derselben Person bekommst, und *Zuletzt Erledigtes zurückholen* macht das
rückgängig. Notizen gehören nie zur veröffentlichten Geschichte.

## Einfache Twee-Geschichten

Auch eine Twee-Geschichte ohne Chat, nur mit Zeilen und Links, lässt sich importieren. Die
Vorschau spielt sie so ab wie campfire engine: links ihre Zeilen, rechts deine Antworten.
Zum Veröffentlichen brauchst du vorher eine Zeile `[chat Alice]`: Veröffentlichte
Geschichten werden als Chat erzählt.

## Nebeneinander

In einem breiten Fenster können mehrere Abschnitte zugleich offen sein. Zieh einen am
Namen oder an der Werkzeugleiste zur Seite, wohin du willst: Beim Loslassen rückt er an
den nächsten Platz neben den anderen. Ist der Platz belegt, tauschen die beiden.

## Seitenleiste

Ein Bereich am rechten Rand, etwa *Design* oder *Suchen*, schließt sich mit dem × oder
mit einem Klick auf eine leere Stelle der Karte. Ein weiterer Klick dort minimiert die
offenen Abschnitte.

## Auf dem Handy oder Tablet

Tipp auf einen Abschnitt, um ihn auszuwählen, und zieh ihn dann, um ihn zu verschieben;
doppelt tippen öffnet ihn. Oder halt einen beliebigen gedrückt und zieh ihn gleich weiter;
hebst du den Finger, ohne zu ziehen, wird er zusätzlich zu den anderen ausgewählt. Ein
Finger bewegt die Karte, zwei zoomen sie.
Ist die Tastatur offen, schrumpft der Abschnitt auf den Platz darüber, damit die Knöpfe
unter dem Text zu sehen bleiben.

## Design

*Design* legt Farben, Schriften und Töne fest, und [eine
Design-Datei](looks.md#a-theme-file) bringt sie in eine andere Geschichte.
