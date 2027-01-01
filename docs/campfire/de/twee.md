# Mehr zu Twee

[English](../twee.md) · [中文](../zh/twee.md) · [Français](../fr/twee.md) · **Deutsch** · [Español](../es/twee.md) · [日本語](../ja/twee.md) · [한국어](../ko/twee.md) · [Русский](../ru/twee.md)

Eine Chat-Geschichte besteht vor allem aus Nachrichten und
[Klammerzeilen](chat-format.md). Darunter liegt Twee, die Textform einer Geschichte aus
[Twine](https://twinery.org), und das meiste davon funktioniert auch in einer
Chat-Geschichte. Für die erste Geschichte brauchst du nichts davon. Alle Seiten stehen in
der [Übersicht](README.md).

## Abschnitte

- **`:: Name`** beginnt einen Abschnitt. Was nach dem Namen in `[tags]` oder `{…}` steht,
  wird übergangen, außer bei einem Abschnitt mit dem Tag `stylesheet`
  ([Aussehen](looks.md#a-style-sheet)).
- **Wo es losgeht:** bei dem Abschnitt, den Twine als Anfang markiert, sonst bei `Start`,
  sonst beim ersten.
- **`StoryTitle`** enthält den Titel. Fehlt er, gilt der Name der Datei.
- **`StoryInit`** läuft einmal vor dem Anfang, um Variablen zu setzen. Seinen Links wird
  nicht gefolgt.
- **`StorySettings`** enthält die [Einstellungen](chat-format.md#settings), eine pro Zeile.
- **Ein doppelter Name:** Der spätere Abschnitt ersetzt den früheren, und die Prüfung sagt
  es.
- **Eine Zeile mit `//` am Anfang** ist ein Kommentar und wird nie gezeigt.

## Links

| Link | Was passiert |
|---|---|
| `[[Text\|Ziel]]` | Eine Antwort, auch als einzige ein Knopf |
| `[[Ziel]]` | Eine Antwort, wenn es weitere gibt; allein geht es direkt zu Ziel weiter |
| `[[Ja^Laut und deutlich, Bob\|Ziel]]` | Der Knopf zeigt den Text vor dem `^`, verschickt wird der dahinter |
| `[[Text->Ziel]]`, `[[Ziel<-Text]]` | Dasselbe wie `[[Text\|Ziel]]` |
| `[[delay 1h30m\|Ziel]]` | Wartet wirklich so lange und geht dann weiter. Einfacher geht es mit `[wait 1h30m]` |
| `[[delay 1h30m^Bob ist unterwegs\|Ziel]]` | Dasselbe, mit `[Bob ist unterwegs]` als Status beim Warten |
| `[[delay 90s]]` | Wartet dort, dann geht der Abschnitt weiter. Nicht in einem `[if …]` |
| `<<textinput $name "[[OK\|Ziel]]">>` | Man tippt eine Antwort ein, die in `$name` bleibt; der Text davor in derselben Zeile ist die Frage. Einfacher geht es mit `[ask name Wie heißt du?]` |
| kein Link | Hier endet die Geschichte |

- **Eine Dauer** schreibst du als `30s`, `15m`, `2h`, `1h30m`, `1.5h` oder `1d`, von
  1 Sekunde bis 30 Tage. Ein Link wartet nur, wenn sein ganzer Text aus `delay` und einer
  Dauer besteht.
- **Eine eingetippte Antwort** ist eine Zeile mit höchstens 40 Zeichen, ohne Zeichen wie
  `*`, `_`, `<` und `[`. Eine dritte Angabe ist die Erwiderung anstelle des Texts der
  Frage: `<<textinput $pet "[[OK|Benannt]]" "Er heißt $pet.">>`. In einer Chat-Geschichte
  im Player darf eine Antwort 60 Zeichen haben und behält solche Zeichen, nur eckige
  Klammern werden zu runden, und als Erwiderung erscheint immer genau das, was eingetippt
  wurde. Die Antwort auf ein `<<textinput>>` ist immer Text, wie in Twine.
- **`never ask: $age, $email`** in `StorySettings` nennt Variablen, nach denen ein
  `<<textinput>>` nie fragt, etwa persönliche Daten: Es wird weggelassen, als hätte man
  abgelehnt.

## Besondere Abschnitte für Wiedereinstiege und Enden

`StoryCheckpoints` nennt Abschnitte, zu denen man von einem Ende zurückgehen kann, als
Links, deren Text auf dem Knopf steht. Zeilen mit `[checkpoint …]` tun dasselbe:

```
:: StoryCheckpoints
[[Anfang von Tag 2|daytwo]]
```

`StoryEndings` nennt die Abschnitte, mit denen die Geschichte endet, als Links, deren Text,
falls vorhanden, das Ende benennt. Die Geschichte endet, sobald die Zeilen eines solchen
Abschnitts verschickt sind, ohne seinen Links zu folgen. Eine Zeile `[ending …]` tut
dasselbe:

```
:: StoryEndings
[[Gerettet|saved]]
[[lost]]
```

## Variablen

Die meisten Geschichten kommen mit `[set …]` und `[if …]` aus
([Wenn](chat-format.md#if-lines-shown-only-sometimes)). Auch das hier funktioniert, sogar
mitten in einer Zeile:

- **Setzen:** `<<set $v = 1>>`, `<<set $v to "text">>`, `<<set $v = $v - 1>>`, `+=`, `-=`
  und mehrere, getrennt durch `;`.
- **Bedingungen:** `<<if $v is 1>> … <<elseif $v gt 2>> … <<else>> … <<endif>>` (auch
  `<</if>>`), in einer Zeile oder über mehrere, auch ineinander.
- **Operatoren:** `is`, `eq`, `==`, `===` und `=`; `is not`, `isnot`, `neq`, `!=` und
  `!==`; `gt`, `gte`, `lt` und `lte`, auch `>`, `>=`, `<` und `<=`; `and` und `&&`, `or`
  und `||`; `not` und `!`; `+`, `-`, `*`, `/`, `%` und Klammern. `not` bindet stärker als
  der Rest: `!$a == 1` ist `(!$a) == 1`.
- **Text, der eine Zahl ist**, gilt im Vergleich mit einer Zahl als diese Zahl: Nach einer
  eingetippten `10` ist `$age gt 9` wahr. `+` mit Text auf einer der Seiten hängt beides
  aneinander.
- **Nie gesetzt:** Eine solche Variable ist in einer Bedingung 0 und steht im Text so, wie
  sie geschrieben ist.
- **Anzeigen:** `$name` in einer Nachricht zeigt den Wert, `<<print $v + 1>>`, `<<= $v>>`
  oder `<<$v>>` einen berechneten.
- **`_name`** ist eine Variable, die nur bis zum nächsten Abschnitt gilt. Du zeigst sie mit
  `<<print _name>>`.
- **`<<silently>> … <<endsilently>>`** führt aus, was darin steht, und zeigt nichts.
- **`visited()`** ist, wie oft man in diesem Durchgang schon in diesem Abschnitt war,
  dieses Mal mitgezählt, und `visited("Flur")`, wie oft in einem anderen.
- **`either("cat", "dog")`** ist zufällig einer der Werte, und **`random(1, 6)`** eine ganze
  Zahl vom ersten bis zum zweiten.
- **`previous()`** nennt den Abschnitt, aus dem die Geschichte kam.
- **Listen:** `[1, "two", $v]` ist eine, und `$list[0]` ihr erster Eintrag.
  `<<set $list.push(4)>>` hängt einen hinten an, `<<set $list.unshift(4)>>` vorn. Eine
  Liste ist wahr, wenn sie Einträge hat.
- **`.toLowerCase()` und `.toUpperCase()`:** der Text eines Werts in Klein- oder
  Großbuchstaben.
- **`<<display "Name">>`** zeigt dort den Abschnitt Name, als stünde sein Text an dieser
  Stelle, bis zu 8-mal ineinander.
- Andere Makros werden übergangen.

## Was eine Chat-Geschichte übergeht

Dafür gibt es Klammerzeilen: `StorySpeakers`, `default speaker`, `StoryBusy`,
`StoryBusyLong`, `StoryWaiting`, `StoryStatus`, `<<beat>>`, `<<typing>>`, `<<slow>>` und
`<<fast>>`. Auch `<<img>>` und `<<audio>>` sind nichts für eine Chat-Geschichte: Schreib
`[picture gate.png]` und `[voice steps.mp3]`.
