# Deine erste Geschichte in zehn Minuten

[English](../first-story.md) · [中文](../zh/first-story.md) · [Français](../fr/first-story.md) · **Deutsch** · [Español](../es/first-story.md) · [日本語](../ja/first-story.md) · [한국어](../ko/first-story.md) · [Русский](../ru/first-story.md)

Eine Chat-Geschichte ist eine Liste von Nachrichten, geschrieben wie ein Drehbuch:
`Alice: Bist du zu Hause?`. Du brauchst einen Browser und musst nichts installieren.
Alle Seiten stehen in der [Übersicht](README.md).

Am schnellsten geht es mit [dem Editor](https://campfires.ink/de/write/), ganz ohne
Download: eine Karte der Geschichte, daneben ein Handy, das beim Tippen abspielt, was du
schreibst, und Knöpfe für jede Art von Zeile. Er öffnet sich mit der Startgeschichte, die
du gleich ändern kannst. Spring zu [Veröffentlichen](publishing.md), wenn deine fertig
ist, oder lies weiter: Die Zeilen sind überall dieselben. Was der Editor
sonst noch kann, steht unter [Der Editor](editor.md).

Alle Zeilen und Einstellungen stehen unter [Das Chat-Format](chat-format.md).
Ein längeres, fertiges Beispiel liegt im Repo: [in Twee](../../../testdata/between-floors)
mit Bildern, Tönen, Design und deutscher Übersetzung, und
[in ink](../../../testdata/between-floors-ink).

## 1. Hol dir die Startgeschichte

Lade die [Startgeschichte](https://campfires.ink/starter/story.zip) herunter und
entpacke sie. Du bekommst einen Ordner `starter` mit einer kleinen Geschichte auf
Englisch: ein Bild, Antworten, ein Wenn, eine Wartezeit und drei Enden.

Öffne [den Player](https://campfires.ink/play/) und zieh den Ordner `starter` darauf.
Die Geschichte läuft. Sie bleibt auf deinem Computer: Der Player lädt nichts hoch.
(Beides liegt auch in diesem Repo: `starter` und `web/player.html`.)

## 2. Ändere sie

Such dir eins aus:

- **Twine**, das eine Geschichte als Karte zeigt. Öffne
  [twinery.org](https://twinery.org) und wähle *Use in your browser*, dann
  *Bibliothek → Import* und `base-camp_en.twee`. Zeigt Twine alles auf Englisch, stell
  unter *Twine → Preferences* Deutsch ein. Zum Bearbeiten doppelklickst du auf ein
  Kästchen. Füg auch unser Geschichtsformat hinzu, wie unten beschrieben.
- **Ein Texteditor**, etwa der Windows-Editor: Öffne `base-camp_en.twee`.
- **[Inky](https://www.inklestudios.com/ink/)**, wenn du ink kennst: Öffne
  `base-camp.ink`. Siehe [In ink](#in-ink).

**Unser Format für Twine** färbt die Zeilen einer Geschichte ein, hat Knöpfe, die sie
schreiben, und lässt sie mit Twines eigenem Knopf *Spiele* laufen. Einmal hinzufügen
genügt: *Twine → Geschichtsformate → Hinzufügen*, mit dieser Adresse, dann *Benutze Als
Standard Geschichtsformat* wählen:

```
https://campfires.ink/campfire.js
```

Bei einer importierten oder schon begonnenen Geschichte stellst du es zusätzlich unter
*Geschichte → Details* ein. Bis dahin gehören die Knöpfe über einem Abschnitt zu einem
anderen Format. *Spiele* öffnet die Geschichte dann in einem neuen Tab. Twine hat ihre
Bilder und Töne nicht: Zieh den Ordner `media` der Geschichte einmal auf diesen Tab.
[Mehr dazu](twine.md).

In jedem Kästchen der Karte, einem Abschnitt, stehen solche Zeilen:

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …` ist etwas, das Alice schreibt. Die eigenen Nachrichten beim Lesen sind die
  Antworten, die man antippt.
- Eine Zeile in **einfachen** eckigen Klammern tut etwas: Sie öffnet einen Chat, zeigt
  ein Bild, wartet oder beendet die Geschichte.
- Eine Zeile in **doppelten** eckigen Klammern ist eine Antwort. `[[There are four]]`
  führt zum Abschnitt mit diesem Namen, `[[I'll find my torch|Torch]]` führt zu
  `Torch`. In Twine legt eine neue Antwort ihren Abschnitt selbst an. Eine Antwort mit
  eigenem Text ist auch dann ein Knopf, wenn sie die einzige ist; ein einzelnes
  `[[Torch]]` geht direkt zu `Torch` weiter.

Die erste Zeile einer Geschichte ist `[chat Alice]` oder, für eine Gruppe,
`[group Nachbarn: Alice, Bob]`.

## 3. Lass sie sich etwas merken: Wenn

In der Startgeschichte verläuft der Weg zum vierten Zelt anders, je nachdem, was vorher
geschah:

```
:: Torch
[set has_torch]
Alice: In your left boot, as always.
```

```
:: Fourth tent
[wait 5m]
[if has_torch]
[[Nobody. But the sleeping bag is warm|Empty tent]]
[else]
[[What? It's pitch dark in here|Too dark]]
[end if]
```

`[set has_torch]` merkt sich etwas; den Namen bestimmst du, ohne Leerzeichen. Jede
dieser Zeilen steht für sich, und zu jedem `[if …]` gehört ein `[end if]`. Auch
Nachrichten können dazwischen stehen. Zum Zählen gibt es `[set trust + 1]` und
`[if trust > 2]`. Den Rest findest du unter
[Wenn: Zeilen, die nur manchmal erscheinen](chat-format.md#if-lines-shown-only-sometimes).

## 4. Spiel sie ab

In Twine reicht beim Schreiben *Spiele*. Um die Geschichte aus Twine herauszuholen, nimm
*Build → Exportiere als Twee* und leg die Datei anstelle von `base-camp_en.twee` in den
Ordner `starter`. Im Texteditor genügt Speichern.

Zieh den Ordner noch einmal auf [den Player](https://campfires.ink/play/). Sieht eine
Zeile nach einem Tippfehler aus, sagt er es: *Did you mean [picture …]?* Zum Testen ohne
Warten schaltest du in seinen Einstellungen *Wartezeiten* aus.

Das war es schon. Der Rest dieser Seite ist für später, wenn du mehr willst.

## Weitere Zeilen

| Zeile | Wofür |
|---|---|
| `[group Nachbarn: Alice, Bob]` | Ein Gruppenchat |
| `[chat Alice]` | Zurück zu einem privaten |
| `[wait 25m]` | Eine Wartezeit: `10s`, `25m`, `3h` |
| `[Alice schläft 8h]` | Eine Wartezeit mit einem Status in deinen Worten |
| `[Bob ist offline]` | Ein Status ohne Wartezeit |
| `[kein Netz]` | Eine Systemnachricht: beliebige eigene Wörter in Klammern |
| `**fett**`, `*kursiv*` oder `_kursiv_`, `~~durchgestrichen~~` | Formatierter Text, überall in einer Nachricht (Markdown). Eine Zeile in ink darf nicht mit `*` oder `~` beginnen: Stell einen Namen davor, `Alice:` |
| `// Alice weiß es inzwischen` | Eine Notiz für dich, wird nie angezeigt |
| `[voice hum.mp3]`, `[video cat.mp4]`, `[location Das Tor]` | Andere Nachrichten |
| `[ask name Wie heißt du?]` | Eine eingetippte Antwort, später gezeigt mit `$name` in Twine, `{name}` in ink (dort musst du sie vorher anlegen: `VAR name = ""`) |
| `[[picture gate.png: Dieses Tor\|home]]`, in ink `* [picture gate.png: Dieses Tor] -> home` | Eine Antwort, die ein Bild ist |
| `[day Tag 2]` | Ein neuer Tag |
| `[profile Alice alice.png: Gießt alles, was grün ist.]` | Das Bild von Alice und der Text in ihrem Profil, ab hier (im Browser). Hat Alice schon geschrieben, steht im Chat auch „Alice hat das Profil aktualisiert“. Auch eine Gruppe kann ein Profil haben |
| `[checkpoint Das Tor]` | Ein Wiedereinstieg: Hierhin kann man von einem Ende zurückgehen |

- **Beschäftigt.** In einem privaten Chat zeigt ein `[wait …]` ab 30 Sekunden von selbst
  `[Alice ist beschäftigt]`. Schreib `[Alice ist beschäftigt]` nur für einen Status ohne
  Wartezeit oder, mit einer Dauer (`[Alice ist beschäftigt 25m]`), in einer Gruppe.
- **Jeder Tag ist ein Wiedereinstieg.** Nach einem Ende kann man zu jedem Tag außer dem
  ersten zurückgehen. Für eine andere Stelle, etwa kurz vor der letzten Entscheidung,
  füg ein `[checkpoint …]` ein.
- **Erinnerungen.** Bleibt eine Frage offen, kommt nach 1 Stunde und nach 24 Stunden
  `[Alice wartet auf dich]`. Mit `reminders: 25m, 6h` in den Einstellungen gelten andere
  Zeiten, mit `reminders: off` kommt keine.

Einstellungen stehen in einem Abschnitt namens `StorySettings`, eine pro Zeile; in ink
ist jede ein Tag am Anfang, etwa `# reminders: off`.

<a id="in-ink"></a>

## In ink

Noch einmal die Startgeschichte, etwas kürzer, so wie du sie in Inky schreiben würdest.

```
# title: Base camp

VAR has_torch = false

[chat Alice]
Alice: Uh... count the tents.
* [There are four] -> fourth_tent
* [I'll find my torch] -> torch

== torch
~ has_torch = true
Alice: In your left boot, as always.
-> fourth_tent

== fourth_tent
Alice: We brought three. Go and look.
[wait 5m]
{ has_torch:
    * [Nobody. But the sleeping bag is warm] -> empty_tent
- else:
    * [What? It's pitch dark in here] -> too_dark
}

== empty_tent
[ending Still warm]
-> END

== too_dark
[ending In the dark]
-> END
```

Das Wenn ist das von ink selbst. Nimm *File → Export to JSON* und zieh die `.json`-Datei
auf den Player, nicht die `.ink`-Datei.

## Bilder und Töne hinzufügen

Eine Geschichte ist eine Twee- oder ink-Datei mit ihren Medien. Häng an den Dateinamen
die Sprache der Geschichte an: `gate_de.twee`, `gate_de.json`. Gib ihr einen Ordner und
leg Bilder, Töne, Musik, Videos, Schriften und Stylesheet in einen Unterordner namens
`media`:

```
gate/
  gate_de.twee
  media/
    gate.png
    hum.mp3
```

- Bilder sind PNG oder JPEG und Sprachnachrichten MP3, jeweils bis 2 MB. Videos sind MP4.
- **Musik** läuft nur im Browser. `music: rain.mp3` in den Einstellungen läuft als
  Schleife unter der ganzen Geschichte. `[music chase.mp3]` wechselt sie ab dieser Zeile,
  `[music chase.mp3 once]` spielt ein Stück einmal, und `[music off]` beendet sie. MP3,
  jeweils bis 20 MB.
- **Soundeffekte**, auch nur im Browser: `[sound door.mp3]` ist einmal zu hören, über der
  Musik, und zeigt nichts an. MP3, jeweils bis 2 MB.
- Verwende nur, was du selbst gemacht hast oder verwenden darfst.

## Wähle ein Aussehen

Im Browser kann die Geschichte mit einem der [Designs](looks.md#a-skin) des Players
beginnen und eigene Farben, Formen, Schriften und Töne haben. Auch das sind
Einstellungen:

```
skin: whazzup
skin name: Dämmerung
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

`mode: time` macht die Geschichte tagsüber hell und nachts dunkel, nach ihrer eigenen Uhr
(`[time 23:40]`); mit `mode: dark` bleibt sie dunkel. Mit `lock skin: on` lässt sich das
Design beim Lesen nicht wechseln, und eine App aus der Geschichte enthält kein anderes.

Soll eine Geschichte gar nicht wie ein Messenger aussehen, gibt es `layout: log` und ein
eigenes Stylesheet: Nenn es `skin.css` und leg es in `media` oder neben die Geschichte,
dann wird es verwendet. Es kann auch das Handy um eine veröffentlichte Geschichte
gestalten. [Dieses Beispiel](../../../testdata/field-notes) ist ein Notizbuch. Alles
dazu steht unter [Aussehen](looks.md).

## Prüfen

- **Tippfehler:** Der Player sagt, welche Zeilen danach aussehen. `storyengine check -v
  gate` nennt auch fehlende Dateien und Abschnitte, die niemand erreicht; es gehört zum
  [Programm `storyengine`](../../../README.md#the-storyengine-program).
- **Ohne Warten:** Schalte *Wartezeiten* in den Einstellungen des Players aus. `skip
  delays: on` in den Einstellungen der Geschichte tut das für alle: Nimm es wieder heraus,
  wenn du fertig bist.

## Wie es weitergeht

- [Übersetzen](translations.md)
- [Veröffentlichen](publishing.md): auf campfires.ink ohne Website oder Konto, auf deiner
  eigenen Website oder als Android-App
- Sie läuft auch in einem Chatbot, auf Signal, Telegram, Discord oder Slack: Wie, steht
  in der [Haupt-README](../../../README.md).
