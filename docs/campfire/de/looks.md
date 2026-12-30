# Aussehen

[English](../looks.md) · [中文](../zh/looks.md) · [Français](../fr/looks.md) · **Deutsch** · [Español](../es/looks.md) · [日本語](../ja/looks.md) · [한국어](../ko/looks.md) · [Русский](../ru/looks.md)

Wie eine Geschichte im [Player](player.md) aussehen kann, im Web und in der Android-App:
[ein Design](#a-skin) als Ausgangspunkt, eigene Farben und Töne, und wenn du mehr willst,
[ein Stylesheet](#a-style-sheet). Alle Seiten stehen in der [Übersicht](README.md).

<a id="a-skin"></a>

## Ein Design

Diese Einstellungen, in `StorySettings` oder als Tags am Anfang einer ink-Datei, geben der
Geschichte im [Player](player.md) ein eigenes Aussehen. Alle sind freiwillig:

```
skin: default
skin name: Gewächshaus
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| Einstellung | Was sie ist |
|---|---|
| `skin` | Das Design, mit dem die Geschichte beginnt: `default`, `bubblegum`, `paper`, `wildflower`, `nightgarden`, `neon`, `terminal`, `riot`, `brick`, `orbit`, `walnut`, `umessage`, `whazzup`, `bookface`, `instasham`, `wegossip`, `crapchat`, `telegrim` oder `xitter`. Bei jedem anderen Namen ist es das Standard-Design |
| `lock skin` | `on`: Beim Lesen lässt sich kein anderes Design wählen, und eine App oder Seite aus der Geschichte lässt die anderen weg ([Das Design sperren](#lock-the-skin)) |
| `mode` | Wie die Geschichte aussieht, solange *Nachtmodus* im Player auf *automatisch* steht, wie am Anfang. `light` oder `dark`: immer so. `time`: hell von 07:00 bis 19:00 nach der eigenen Uhr der Geschichte und nachts dunkel, je nach ihren Zeilen `[time …]` und Wartezeiten; eine Geschichte ohne `[time …]` richtet sich nach dem Gerät. Ohne diese Einstellung tut das jede Geschichte |
| `skin name` | Macht es zum eigenen Design der Geschichte, das unter diesem Namen neben den anderen steht. Die Einstellungen darunter tun das auch, ohne einen solchen Namen unter dem Titel der Geschichte. Es ist `skin` mit deinen Änderungen |
| `light NAME`, `dark NAME` | Eine der Farben unten, für hell oder dunkel: `rgb` oder `rrggbb`, ohne `#`, das in ink ein Tag beginnt |
| `bubbles`, `pictures` | Die Ecken der Nachrichten und der Profilbilder: `round`, `soft` oder `square` |
| `text font`, `title font` | WOFF2, WOFF, TTF oder OTF, bis 2 MB |
| `message sound`, `sent sound`, `choice sound` | Für eine ankommende Nachricht, eine gesendete und für erscheinende Antworten: MP3, bis 2 MB. Mit einem `message sound` ist die Einstellung *Nachrichtentöne* im Player von Anfang an eingeschaltet: Nachrichten und Mitteilungen sind zu hören. Ohne ihn bleiben sie stumm, bis man sie dort einschaltet |
| `layout` | `log`: eine einzige Textspalte statt einer Liste von Chats, ohne Kopfzeile, die Antworten darunter. Darin stehen die Nachrichten aller Chats der Reihe nach, darum passt es zu einer Geschichte mit einem Chat |

Die Farben: `background` (Hintergrund), `panel` (Leisten), `text` (Text), `muted`
(kleiner Text), `line` (Linien), `button` (Knöpfe), `bubble` und `bubble text`
(Nachrichten der anderen), `mine` und `mine text` (die eigenen beim Lesen), `accent` und
`accent text` (Knöpfe und Markierungen, die auffallen sollen), `active` (Links, und wer
online ist), `wait` und `wait text` (die Karte beim Warten).

Schriften und Töne werden nur aus `media` gelesen. Eine Einstellung, die nicht geht, wird
weggelassen, mit einem Hinweis beim Öffnen der Geschichte, und `storyengine check` sagt es
auch. Beim Lesen lässt sich jederzeit ein anderes Design wählen, und es bleibt gewählt,
außer die Geschichte sperrt ihr eigenes. Bilder von Figuren stehen in
[Zeilen mit `[profile …]`](chat-format.md#messages-and-bracket-lines).

<a id="lock-the-skin"></a>

## Das Design sperren

Mit `lock skin: on` behält die Geschichte das Design, mit dem sie beginnt: In den
Einstellungen des Players fehlt dann *Design*, und ein vorher gewähltes gilt nicht. Gesperrt
sind auch die eigenen Farben der Geschichte und `skin.css`, denn sie liegen über `skin`,
und der `mode`, falls es einen gibt: Dann fehlt in den Einstellungen auch *Nachtmodus*.

```
skin: neon
lock skin: on
mode: time
```

Eine Android-App dieser Geschichte, auf der Website oder mit
[`mobile/build.sh`](../../../mobile/README.md) erstellt, eine aus dem Editor exportierte
Webseite und eine Seite, erstellt mit
`node scripts/storyonly.js web/player.html STORY_FOLDER`, enthalten dann kein anderes
Design. Das macht die Seite des Players etwa ein Viertel kleiner. Bei mehreren Sprachen
muss jede Datei dasselbe Design sperren. Eine Seite, die Twine veröffentlicht, und eine
in der Bibliothek enthalten alle Designs, zeigen aber nur das gesperrte.

<a id="a-style-sheet"></a>

## Ein Stylesheet

Eine Datei namens `skin.css`, bis 256 KB, in `media` oder neben der Geschichte, gibt der
Geschichte ein eigenes Design mit diesem Stylesheet. So kann sie ganz anders aussehen als
ein Messenger. Keine Einstellung nennt sie: Ist sie da, gilt sie für jede Geschichte im
Ordner; gibt es beide, gilt die in `media`. [Ein Beispiel](../../../testdata/field-notes)
ist eine Seite aus einem Notizbuch. `skin.css` liegt über `skin`; wählt man beim Lesen ein
anderes Design, gilt es dort nicht. Seine Bilder und Schriften liegen in `media`. Ohne
`skin.css` gilt ein Twee-Abschnitt mit dem Tag `stylesheet`, in dem Twine sein eigenes
ablegt. Regeln in `@media (prefers-color-scheme: dark)` richten sich nach
*Nachtmodus* im Player und dem `mode` der Geschichte.

Diese Klassen sind die Teile, die du gestalten kannst, und sie bleiben. Elemente und
Attribute gehen auch, aber nur die hier genannten bleiben sicher:

| Klasse | Was sie ist |
|---|---|
| `.story` | Der ganze Bildschirm |
| `.chats`, `.chat-row` | Die Liste der Chats und einer davon |
| `.title`, `.search`, `.buttons` | Über der Liste: der Titel der Geschichte, das Suchfeld und die Knöpfe für Chats, Suche und Einstellungen |
| `.filters` | Die Knöpfe für alle Chats, die ungelesenen und die Gruppen, ab vier Chats |
| `.people` | Eine Reihe von Gesichtern, jedes öffnet seinen Chat, ab fünf Chats |
| `.chat`, `.header` | Der offene Chat und seine Kopfzeile mit dem Namen |
| `.scroll`, `.messages` | Was im Chat scrollt, und die Spalte der Nachrichten darin |
| `.turn`, `.turn-body` | Aufeinanderfolgende Nachrichten einer Figur, mit dem Bild und ohne es |
| `.message` | Ein Eintrag im Chat oder eine Zeile der Geschichte: `data-from` ist `me`, `other` oder `notice`, `data-name` sagt, von wem, und `data-kind` ist `say`, `picture`, `video`, `voice`, `location`, `typing`, `status`, `day` oder `gap` |
| `.name`, `.time`, `.photo` | In einer Nachricht: von wem sie ist, die Uhrzeit und ein Bild oder Video. Der Name ist in jedem Chat vorhanden, auch über den eigenen Nachrichten, zu sehen ist er aber nur bei den anderen in einer Gruppe |
| `.stamp`, `.sent` | Eine Uhrzeit zwischen Nachrichten, die fünf Minuten oder mehr auseinanderliegen, und ein Wort unter der letzten eigenen Nachricht |
| `.intro` | Eine Karte am Anfang eines Chats: Gesicht, Name und Profiltext |
| `.face` | Ein Profilbild, egal wo |
| `.typing` | Die Punkte, während jemand schreibt |
| `.choices`, `.question` | Was unter den Nachrichten steht, und die Überschrift über den Antworten |
| `.choice` | Eine Antwort |
| `.answer` | Das Feld für eine eingetippte Antwort. Hat eine Geschichte `[ask …]`, lass es sichtbar |
| `.wait` | Die Karte beim Warten |
| `.ending` | Die Knöpfe nach einem Ende |
| `.profile`, `.profile-photo`, `.bio` | Die Seite eines Profils, sein Bild und sein Text |

Nicht jedes Design zeigt `.search`, `.filters`, `.people`, `.name`, `.stamp`, `.sent` und
`.intro`: `display: block` oder `flex` blendet eins ein, `none` blendet es aus. Die Designs
selbst sind Stylesheets dieser Art, je ein Block im [Player](../../../web/player.html), und
gute Beispiele für den Anfang; sie verwenden die eigenen Namen der Seite für die Teile.

Am Computer oder Tablet erscheint eine Geschichte auf campfires.ink, auch in der
Bibliothek dort, in einem Handy. Diese Klassen sind Teile davon, für eigene Regeln, und
sonst nutzt sie nichts im Player:

| Klasse | Was sie ist |
|---|---|
| `.phone` | Das Handy. `--pt`, `--pr`, `--pb` und `--pl` geben an, wie weit das Gehäuse oben, rechts, unten und links über den Bildschirm hinausragt, `--case` und `--glass` die Ecken von Gehäuse und Bildschirm, und `--wide` und `--tall` die größte Bildschirmgröße (320 bis 440 Pixel breit) |
| `.phone-case` | Was vom Gehäuse gezeichnet wird, unter dem Bildschirm. `::before` und `::after` können etwas ergänzen |
| `.phone-screen` | Der Rand des Bildschirms |
| `.phone-room` | Was hinter dem Handy ist |

Sie können den Bildschirm weder verstecken noch verdecken. Auf einem Handy gibt es nur den
Bildschirm. Das Handy beginnt mit dem des `skin`, über dem es liegt. Diese Designs haben
ein eigenes:

| Design | Sein Handy |
|---|---|
| `bubblegum` | Ein rosa Klapphandy mit Geleetasten und Anhänger |
| `paper` | Ein Blatt aus weißer Keramik: das schlichteste |
| `wildflower` | Porzellan, bemalt mit Mohn, Kornblumen und Gänseblümchen |
| `nightgarden` | Schwarzer Lack mit goldenen Pfingstrosen, unter einem großen Mond |
| `neon` | Ein Abspielgerät aus den Achtzigern mit Griffen und Riemen; nachts Palmen und ein Gitter |
| `terminal` | Ein beiges Computerterminal: bei Tag bernsteinfarben, bei Nacht grün |
| `riot` | Punk: abgeplatzter Lack, Klebeband, Nieten und zerrissene Poster |
| `brick` | Ein Handy aus den Neunzigern mit Antenne, Tasten und einfarbigem Bildschirm |
| `orbit` | Eine Glasscheibe auf einem Rücken aus Titan, über einem Planeten |
| `walnut` | Eine Hi-Fi-Anlage der Siebziger in Nussbaum, mit Drehknopf und zwei Zeigerinstrumenten |

Die übrigen neun haben ein schlankes Handy in ihren Farben vor einer unscharfen Szene. Bei
diesen neun hat eine Geschichte mit eigenen Farben oder eigenem Stylesheet stattdessen ein
schlichtes dunkles Handy:

| Design | Hinter seinem Handy |
|---|---|
| `default` | Ein Lagerplatz an einem See; nachts brennt das Feuer |
| `umessage` | Ein aufgeräumter Schreibtisch am Fenster mit Eiskaffee und großer Pflanze |
| `whazzup` | Eine Familienküche mit Tee, Obst und Kinderzeichnungen am Kühlschrank |
| `bookface` | Ein Wohnzimmer, in dem eine Katze im Sessel schläft |
| `instasham` | Eine für Fotos hergerichtete Ecke und das Chaos daneben |
| `wegossip` | Ein Teetisch über einer chinesischen Stadt, mit Wassermelone |
| `crapchat` | Ein Jugendzimmer mit dem Logo des Designs als Plüschtier |
| `telegrim` | Ein Schreibtisch unterm Dach über verschneiten Dächern, mit Papierfliegern |
| `xitter` | Ein Schreibtisch in einer Redaktion mit dem Vogel des Designs als Plüschtier |

Die Farben gibt es als `var(--background)`, `var(--bubble-text)` und so weiter, mit einem
`-` für jedes Leerzeichen. Über einem anderen `skin` als `default` brauchen manche Regeln
`!important`. Eine Regel kann für die Klassen oben gelten, in `@media` oder `@supports`
oder ohne beides, und `@keyframes` und `@font-face` funktionieren; eine Regel in einer
anderen Regel nicht. Eine Datei nennst du wie in `url(stars.png)`: ein Bild, oder für
`@font-face` eine Schrift.

Alles andere wird weggelassen, mit einem Hinweis beim Öffnen der Geschichte: `@import`,
Webadressen, `data:`, `image-set()` sowie Klassen und IDs, die oben fehlen. Eine
Geschichte kann von irgendwem stammen. Darum kann ihr Stylesheet keinen anderen Computer
kontaktieren, der so von dir erfahren würde, und nichts ändern oder verdecken, was nicht
zur Geschichte gehört: Die Einstellungen bleiben immer erreichbar, oben rechts in der Ecke.

<a id="a-theme-file"></a>

## Eine Design-Datei

*Design exportieren* im [Editor](https://campfires.ink/de/write/) erstellt eine zip, die
einer anderen Geschichte dasselbe Aussehen gibt, und *Design importieren* liest eine:

- `theme.txt`: die Einstellungen für [ein Design](#a-skin), die die Geschichte hat, eine
  pro Zeile, `name: value`.
- `skin.css`: ihr Stylesheet, falls sie eins hat.
- Die Schriften, Töne und Bilder, die darin genannt sind.

Nur der Editor liest sie. Für eine Geschichte ohne den Editor kopierst du die Zeilen aus
`theme.txt` in `StorySettings` und die anderen Dateien in `media`.
