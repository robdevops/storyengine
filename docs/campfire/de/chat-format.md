# Das Chat-Format

[English](../chat-format.md) · [中文](../zh/chat-format.md) · [Français](../fr/chat-format.md) · **Deutsch** · [Español](../es/chat-format.md) · [日本語](../ja/chat-format.md) · [한국어](../ko/chat-format.md) · [Русский](../ru/chat-format.md)

Eine Geschichte als Chat: Jede Zeile ist entweder das, was jemand schreibt, `Alice:
Text`, oder steht in eckigen Klammern, für alles andere: ein Bild, eine Wartezeit, ein
Ende. Die Zeilen sind dieselben in Twee, also in Twine, und in
[ink](https://www.inklestudios.com/ink/), also in Inky.
Für die erste Geschichte ist [diese Anleitung](first-story.md) kürzer.

Alle Seiten stehen in der [Übersicht](README.md). Wie eine Geschichte aussieht, steht
unter [Aussehen](looks.md), alles zu anderen Sprachen unter
[Übersetzungen](translations.md).

Eine Twee-Geschichte ist eine Chat-Geschichte, wenn eine ihrer Zeilen einen Chat öffnet:
`[chat Alice]` oder `[group Nachbarn: Alice, Bob]`. Dasselbe sagt das übliche Feld für das
Format einer Geschichte, `"format": "campfire"` in ihren `StoryData`: Twine schreibt es
von selbst in eine Geschichte mit [unserem Format](twine.md), und ohne es läuft sie
genauso.

```
:: StoryTitle
Nachtspaziergang

:: Start
[chat Alice]
[day Tag 1, abends]
Alice: Bist du wach?
[picture gate.png: Sieh dir das an!]
[[Bestimmt ein Igel]]
[[Sieh mal nach|Los]]

:: Bestimmt ein Igel
Alice: Aber seine Laterne brennt.
[Alice schläft 8h]
[ending Eine ruhige Nacht: Nichts ist passiert.]

:: Los
Alice: Bleib dran.
[[Bin am Tor|Tor]]

:: Tor
[wait 25m]
[group Gartenteam: Alice, Bob]
Bob: Wer hat das Tor offen gelassen?
[ending Zu dritt]
```

In ink sind die Einstellungen Tags am Anfang der Datei, `title` ist der Titel. Auch dort
macht eine Zeile, die einen Chat öffnet, eine Chat-Geschichte daraus:

```
# title: Nachtspaziergang

[chat Alice]
Alice: Bist du wach?
* [Bestimmt ein Igel] -> quiet
* [Sieh mal nach] -> go

== quiet
Alice: Aber seine Laterne brennt.
[ending Eine ruhige Nacht: Nichts ist passiert.]
-> END

== go
Alice: Bleib dran.
* [Bin am Tor] -> gate

== gate
[ending Zu dritt]
-> END
```

<a id="messages-and-bracket-lines"></a>

## Nachrichten und Klammerzeilen

| Zeile | Was sie tut |
|---|---|
| `Alice: Bist du wach?` | Eine normale Nachricht. Ein Name gilt nur dann als sprechende Figur, wenn er irgendwo in der Geschichte in einer Zeile mit `chat`, `group` oder `joined` steht; vor jedem anderen ist die Zeile Text. Das Leerzeichen nach dem Doppelpunkt ist freiwillig, und eine Zeile, nach der nichts kommt, etwa weil ihre Variable leer ist, wird weggelassen |
| `You: Bin wach.` | Eine eigene Nachricht der lesenden Person: ein einzelner Knopf mit diesen Worten. Nach dem Antippen geht die Geschichte mit der nächsten Zeile weiter. `You: Ja^Ja, bin wach.` zeigt den Text vor dem `^` und verschickt den dahinter. Auch ein Bild geht, `You: [picture me.png]`, oder ein Ort, aber keine Sprachnachricht und kein Video. Nennt eine Zeile mit `chat`, `group` oder `joined` eine Figur namens You, ist es deren Nachricht |
| `[picture gate.png]`, `[picture gate.png: Schau!]` | Ein Bild und seine Bildunterschrift. Es kommt von der Figur, die zuletzt geschrieben hat, oder, nach einem Namen (`Bob: [picture gate.png]`), von dieser; genauso bei den nächsten drei. |
| `[voice steps.mp3]`, `[voice steps.mp3: Ich höre Schritte]` | Eine Sprachnachricht und ihr Text. Der Player zeigt ihn darunter |
| `[video fox.mp4]` | Ein Video; es kann eine Bildunterschrift haben wie ein Bild |
| `[location Nordtor]` | Ein Ort auf der Karte |
| `[chat Alice]` | Was folgt, steht im privaten Chat mit Alice |
| `[group Gartenteam: Alice, Bob]` | Was folgt, steht in dieser Gruppe mit diesen Leuten. Später führt `[group Gartenteam]` dorthin zurück |
| `[Bob joined]`, `[Bob left]` | Jemand kommt in die Gruppe oder geht. In einem privaten Chat wird so eine Zeile weggelassen, und die Prüfung sagt es |
| `[wait 8s]` | Eine Wartezeit. Ab 30 Sekunden zeigt sie in einem privaten Chat `[Alice ist beschäftigt]`: siehe *Die Beschäftigt-Zeile* |
| `[Alice schläft 8h]` | Ein eigener Status, der beim Warten zu sehen ist: beliebige Wörter mit einer Dauer am Ende. In einem privaten Chat sagt ein einfaches `[wait …]` von selbst „ist beschäftigt“; in einer Gruppe schreibst du `[Alice ist beschäftigt 25m]` |
| `[Alice ist offline]`, `[Alice ist beschäftigt]` | Ein Status ohne Dauer: Er wird ohne Warten gezeigt, in einem privaten Chat oder einer Gruppe |
| `[day Tag 2, abends]` | Ein neuer Tag, der angezeigt wird, und ein Wiedereinstieg mit diesem Namen |
| `[time 21:14]`, `[skip 3h]` | Stellt die eigene Uhr der Geschichte oder stellt sie vor, ohne Warten. Auch Wartezeiten stellen sie vor |
| `[ask pet Wie heißt der Igel?]` | Fragt nach einer eingetippten Antwort und merkt sie sich in `$pet` (in ink `pet`) |
| `[music chase.mp3]`, `[music chase.mp3 once]` | Ab hier läuft diese Musik, immer wieder; oder einmal, und dann wieder die Musik davor |
| `[music off]` | Ab hier keine Musik |
| `[sound door.mp3]` | Ein Soundeffekt, einmal zu hören, wenn die Geschichte hier ankommt, über der Musik, die weiterläuft. Angezeigt wird nichts |
| `[profile Alice alice.png: Gießt alles, was grün ist.]` | Was das Profil einer Figur oder Gruppe ab hier zeigt, in einem Player mit Profilen: das Bild, den Text nach dem Doppelpunkt oder beides. Was die Zeile nicht nennt, bleibt, wie es war: `[profile Alice night.png]` ändert nur das Bild, `[profile Alice:]` entfernt den Text. Sobald Alice in der Geschichte geschrieben hat, erscheint zu jeder solchen Zeile auch *[Alice hat das Profil aktualisiert]*; vorher nicht, denn so fängt das Profil an. Bei einer Gruppe erscheint das nie. Ein Name, der weder Gruppe ist noch in der Geschichte sprechen kann, hat kein Profil: Die Zeile wird dann als Status gezeigt |
| `[checkpoint Das Tor]` | Ein weiterer Wiedereinstieg, zu dem man von einem Ende zurückkann |
| `[ending Immer noch an: Niemand hat es gemerkt.]` | Ein Ende: sein Titel und, falls es sie gibt, seine letzten Worte |

- **Eine Dauer** ist `5s`, `20m`, `3h`, `1h30m` oder `1d`, höchstens 30 Tage.
- **Die Beschäftigt-Zeile** beim Warten nennt, mit wem der private Chat ist; eine Gruppe
  zeigt keine, außer du schreibst dort einen Status. Sie steht in der Sprache der
  Geschichte, erkennbar am Ende des Dateinamens (`_de`), oder ohne Angabe auf Englisch.
  Kam seit der letzten Nachricht der Figur ein Status, etwa `[Alice ist offline]`, steht
  der an ihrer Stelle. In `StorySettings` schaltet `busy: own only` sie ab, und mit `busy: every
  delay` erscheint sie auch bei kürzeren Wartezeiten.
- **Fett, kursiv und durchgestrichen** wie in Markdown: `**fett**` oder `__fett__`,
  `*kursiv*` oder `_kursiv_`, `~~durchgestrichen~~`. Das geht in Nachrichten,
  Bildunterschriften, Systemzeilen und den letzten Worten eines Endes; ein Knopf zeigt
  seinen Text ohne die Zeichen. Die Zeichen stehen direkt am Text, am Anfang eines Worts
  und am Ende eines Worts, darum bleiben `2*3*4` und `snake_case` unverändert. Die Tags
  `<b>`, `<i>` und `<s>`, jeweils geschlossen, tun dasselbe. In ink darf eine Zeile nicht
  mit `*` oder `~` beginnen (siehe
  [Zeichen, bei denen du aufpassen musst](#characters-to-take-care-with)): Ein Name davor
  genügt.
- **Soundeffekt oder Sprachnachricht?** `[sound …]` ist eine Tür oder Donner, den man beim
  Lesen hört; eine Aufnahme, die im Chat verschickt wird, ist `[voice …]`. Ein Effekt kommt
  nie zu spät: nicht nach einer Pause und nicht beim Zurückgehen. Die Uhr der
  Geschichte steht dabei still, also füg ein `[wait 3s]` ein, wo er erst ausklingen soll.
  Höchstens drei laufen zugleich.
- **Die Wörter am Anfang einer Zeile** (`picture`, `chat`, `ending`) sind in jeder Sprache
  englisch und kleingeschrieben. Ein Status geht in jeder Sprache: `[kein Netz 5m]`.
- **Antworten** schreibst du wie im jeweiligen Format: als Links in Twee, mit `*` und
  `+` in ink. Die gewählte erscheint als eigene Nachricht. In Twee zeigt `[[Geh heim^Geh
  heim, es ist spät.|Zuhause]]` den Text vor dem `^` und verschickt den dahinter. Eckige
  Klammern in einer eingetippten Antwort werden zu runden.
- **Auch eine einzelne Antwort ist ein Knopf.** `[[Bin am Tor|Tor]]` als einziger Link
  des Abschnitts wartet, bis man ihn antippt, genau wie ein einzelnes `* [Bin am Tor] ->
  gate` in ink. Ein Link ohne eigenen Text, `[[Tor]]`, geht direkt weiter, wenn er der
  einzige ist, wie `-> gate`. Soll es im selben Abschnitt mit der nächsten Zeile
  weitergehen, schreib `You: Bin am Tor`.
- **Eine Antwort kann ein Bild sein:** `[[picture gate.png|Tor]]` in Twee, `*
  [picture gate.png] -> gate` in ink, oder `picture gate.png: Unser Tor` mit
  Bildunterschrift.
- **Ein Schluss ohne `[ending]`-Zeile** zählt nur dann als eigenes Ende, wenn die
  Geschichte gar keine `[ending]`-Zeile hat.
- **Jeder Tag ist ein Wiedereinstieg**, ganz ohne eigene Zeile. Ein Ende einer Geschichte
  über drei Tage bietet also jeden späteren Tag an. Der erste Tag gehört nicht dazu: Ganz
  von vorn geht immer. Weitere setzt du mit `[checkpoint …]`, etwa vor der letzten
  Entscheidung. Direkt vor oder nach einer Zeile `[day …]` gibt es dem Wiedereinstieg
  dieses Tages nur einen anderen Namen.
- **Eine Rückblende oder Zeitreise:** `[day …]` nimmt beliebige Wörter und `[time …]` jede
  Uhrzeit, auch eine frühere: `[day Vor zehn Jahren]`, dann `[time 09:30]`. Die Nachrichten
  gehen in der erzählten Reihenfolge weiter, und was `[set …]` sich gemerkt hat, bleibt.
- **Erinnerungen** folgen auf eine unbeantwortete Frage, nach 1 Stunde und nach 24, auch in
  einer Gruppe. Sie nennen die Figur, die zuletzt geschrieben hat, in der Sprache der
  Geschichte: `[Alice wartet auf dich]`. Mit `reminders` ([Einstellungen](#settings))
  stellst du andere Zeiten ein oder schaltest sie ab.
- **In Twee** funktionieren Variablen, wartende Links und mehr auch in einer
  Chat-Geschichte, und einiges aus Twee wird übergangen: siehe [Mehr zu Twee](twee.md).

<a id="if-lines-shown-only-sometimes"></a>

## Wenn: Zeilen, die nur manchmal erscheinen

In Twee merkt sich eine Geschichte etwas mit `[set …]`, und `[if …]` zeigt Zeilen oder
Antworten nur, wenn etwas zutrifft. Jedes steht in einer eigenen Zeile:

```
:: Stein
[set has_key]
Alice: Darunter liegt ein Schlüssel.
[[Probier das Tor|Tor]]

:: Tor
[if has_key]
Alice: Es geht auf!
[[Hinein|Garten]]
[else]
Alice: Abgeschlossen.
[end if]
[[Geh heim|Zuhause]]
```

| Zeile | Was sie tut |
|---|---|
| `[set has_key]` | Merkt sich, dass es so ist |
| `[set trust to 3]`, `[set pet to "Rose"]` | Merkt sich eine Zahl oder einen Text; Text steht in geraden doppelten Anführungszeichen |
| `[set trust + 1]`, `[set trust - 1]` | Zählt zu einer Zahl dazu oder davon ab. Eine nie gesetzte Zahl beginnt bei 0 |
| `[if has_key]`, `[if not has_key]` | Was folgt, erscheint nur, wenn es gesetzt wurde, oder nur, wenn es fehlt |
| `[if trust > 2]`, `[if pet is "Rose"]` | Ein Vergleich: `is`, `is not`, `>`, `<`, `>=`, `<=`. Mit `and`, `or` und `not` verbindest du mehrere |
| `[else if trust > 0]` | Was erscheint, wenn nichts davor zutraf, das hier aber schon |
| `[else]` | Was erscheint, wenn nichts davor zutraf |
| `[end if]` | Der Schluss davon. Jedes `[if …]` braucht eins, im selben Abschnitt |

- **Ein Name** besteht aus Buchstaben, Ziffern und `_`, beginnt nicht mit einer Ziffer und
  hat kein Leerzeichen: `has_key`. Auch die Antwort auf `[ask pet …]` liegt in einem,
  darum funktioniert `[if pet is "Rose"]`. Um den Wert in einer Nachricht zu zeigen,
  schreib ein `$` davor: `Alice: Komm her, $pet!`
- **Ein `[if …]` kann in einem anderen stehen**, mit eigenem `[end if]`.
- Dahinter stecken `<<if $has_key>>`, `<<elseif>>`, `<<else>>`, `<<endif>>` und
  `<<set $has_key to 1>>` aus SugarCube, die du auch weiterhin schreiben kannst, sogar
  mitten in einer Zeile. Die aus Harlowe, `(if: $has_key)[…]`, funktionieren nicht.
- In ink nimmst du die von ink selbst: `VAR has_key = false` am Anfang,
  `~ has_key = true` und `{has_key: … - else: … }`.

<a id="settings"></a>

## Einstellungen

Sie stehen als Zeilen in `StorySettings` oder als Tags am Anfang einer ink-Datei. Auch das
Aussehen einer Geschichte stellst du hier ein ([Aussehen](looks.md)). Weitere, etwa
`kept`, stehen unter [Mehr zu Twee](twee.md). Die letzten drei sind aus, solange sie nicht
auf `on` stehen:

- `reminders: 1h, 24h`: wann nach einer Frage jede Erinnerung kommt, falls sie dann noch
  offen ist: bis zu 10 Zeiten ab einer Minute, mit Komma getrennt. `reminders: off`
  schickt keine. Ohne diese Zeile gelten genau diese beiden Zeiten.
- `music: rain.mp3`: Musik, die als Schleife unter der ganzen Geschichte läuft, bis eine
  Zeile `[music …]` sie wechselt.
- `skip delays: on`: Keine Wartezeit dauert länger als 5 Sekunden. Die eigene Uhr der
  Geschichte rückt trotzdem um die volle Dauer vor.
- `show countdown: on`, `show time away: on`: für einen Player, der die Restzeit
  einer Wartezeit zeigt oder die Zeit, die man weg war.

<a id="files"></a>

## Dateien

Eine Geschichte ist eine einzige Twee- oder ink-Datei, in der alles steht, auch ihr
Aussehen, und ein Ordner `media` mit Bildern, Sprachnachrichten, Musik, Videos und
Schriften. Eine andere Sprache kann eine eigene Datei sein:

```
stories/night-walk/
  night-walk_en.twee      oder night-walk_en.json, aus Inky exportiert
  night-walk_de.twee
  media/
    gate.png
    gate_de.png           in der deutschen Geschichte anstelle von gate.png
    steps.mp3
```

- **Bilder**, auch Profilbilder, sind PNG- oder JPEG-Dateien bis 2 MB,
  **Sprachnachrichten** und **Soundeffekte** MP3-Dateien bis 2 MB, **Musik** MP3-Dateien
  bis 20 MB und **Videos** MP4-Dateien. Eine fehlende, zu große oder falsche Datei wird
  weggelassen: Dann erscheint nur ihre Bildunterschrift oder, ohne eine, `[picture]`, und
  ein Hinweis oder `storyengine check` sagt, warum. Gelesen werden nur Dateien in `media`.
- **Aus Twine**: Nimm *Build → Exportiere als Twee* (Twine 2.6 oder neuer). Die Datei
  beginnt mit dem Abschnitt, den Twine als Anfang markiert, oder mit `Start`, wenn keiner
  markiert ist. Welches Geschichtsformat in Twine gewählt ist, spielt keine Rolle, denn der
  Player spielt die Geschichte selbst ab. Twines eigene Befehle *Spiele*, *Test* und *Als
  Datei veröffentlichen* kennen die Klammerzeilen, sobald [unser Format](twine.md)
  hinzugefügt ist; mit jedem anderen erscheinen sie als Text.
- **Aus Inky**: Nimm *File → Export to JSON*, denn eine `.ink`-Datei ist nicht lesbar. Eine
  `.json`-Datei, die keine exportierte ink-Geschichte ist, wird übergangen. Das läuft:
  Knoten (knots), Stiche (stitches), Antworten, Sammelpunkte (gathers), Variablen,
  Bedingungen, Sequenzen, Zyklen, Zufallsfolgen (shuffles), `RANDOM` und `SEED_RANDOM`.
  Funktionen, Tunnel, Threads, Listen und externe Funktionen laufen nicht, und
  `storyengine check` sagt es bei einer Geschichte, die sie hat. Der Zufall folgt den
  Regeln von ink: Eine Zufallsfolge zeigt jeden Teil einmal, bevor einer wiederkommt, und
  nach dem Neuladen geht es genauso weiter. Tags für fett, kursiv und durchgestrichen
  (`<b>`, `<i>`, `<s>`) und Zeichencodes wie `&amp;` in einer Zeile, Antwort oder Frage
  erscheinen wie in Twee. Haben eine Twee- und eine ink-Datei denselben Namen, wird die
  Twee-Datei gelesen.

<a id="characters-to-take-care-with"></a>

## Zeichen, bei denen du aufpassen musst

Eckige Klammern, Doppelpunkte, Umlaute und Buchstaben mit Akzent sind in beiden Programmen
unproblematisch. In Twine darf eine Zeile nicht mit `::` beginnen, und was wie ein Makro
(`<<`) oder ein Link (`[[`) aussieht, ist auch einer. In ink haben manche Zeichen eine
eigene Bedeutung; schreib ein `\` vor jedes, um es anzuzeigen:

| In einer Zeile | ink liest es als | Schreib |
|---|---|---|
| `#` | Anfang eines Tags, wird nicht gezeigt | `\#` |
| `//` | Kommentar: schneidet eine Webadresse ab | `\/\/` |
| `\|` | Fehler, außer in `{ }` | `\\|` |
| `{`, `}` | Code | `\{`, `\}` |
| `->` | Sprung zu einem Knoten | `\->` |
| `*`, `+`, `-`, `~` als erstes Zeichen | Antwort, Sammelpunkt, Code | `\*`, `\+`, `\-`, `\~` |

Eine Zeile darf nicht mit `==`, `TODO:`, `INCLUDE` oder `VAR` beginnen, auch nicht mit
einem `\`; mit dem Namen einer Figur davor geht es.

- **Die eckigen Klammern einer Antwort** gehören zu ink: `* [Sieh mal nach]` zeigt den
  Text auf dem Knopf. `* Sieh mal nach` tut das auch und wird nicht doppelt verschickt.
- **Die Variable für eine Antwort** musst du anlegen: `VAR pet = ""` für
  `[ask pet Wie heißt der Igel?]`.

Beginnt die Variable eines `[ask …]` als Zahl, mit `<<set $age = 0>>` in `StoryInit` oder
`VAR age = 0` in ink, bleibt eine Zahl als Antwort eine Zahl, und `$age + 1` zählt dazu. In
Twee wird jede andere Antwort als Text gemerkt; in ink bleibt die Variable, wie sie war. Die
Antwort auf ein `<<textinput>>` ist immer Text, wie in Twine.

## Was beim Lesen zu sehen ist

Der [Player](player.md) zeigt eine Liste der Chats und die Nachrichten in Sprechblasen,
daneben die Uhr der Geschichte; Bilder, Videos und Sprachnachrichten im Chat; Profile,
Musik, Soundeffekte und das eigene Aussehen der Geschichte. Schaltet die Geschichte es ein,
zeigt er auch die Restzeit einer Wartezeit und die Zeit, die man weg war.

Solange die Geschichte läuft, bleiben getroffene Entscheidungen bestehen. Ein Ende bietet jeden
Wiedereinstieg an, an dem man vorbeigekommen ist, und den Neustart.

Dieselbe Datei läuft in einem Chatbot, der manches davon weglässt: Wo das erklärt ist,
steht in der [Haupt-README](../../../README.md).

## Eine Chat-Geschichte prüfen

Der Player und der Editor zeigen Zeilen, die nach einem Tippfehler aussehen. `storyengine
check` findet mehr. Es gehört zum
[Programm `storyengine`](../../../README.md#the-storyengine-program):

```
storyengine check -v night-walk
```

Es meldet, was sich nicht abspielen lässt, Abschnitte, zu denen nichts führt, und, mit der
Zeile oder dem Knoten:

- ein Wort, das nach einem falsch geschriebenen Schlüsselwort aussieht (`[pictrue
  gate.png]`), mit einem Vorschlag, und ein Schlüsselwort, nach dem etwas fehlt;
- ein `[if …]` ohne `[end if]` und umgekehrt;
- `(if: …)` aus Harlowe und eine Geschichte aus Nachrichten, in der keine Zeile einen Chat
  öffnet;
- eine Webseite aus Twine oder eine `.ink`-Datei, und was du stattdessen exportierst;
- den Namen einer Figur, nach dessen Doppelpunkt nichts kommt;
- `[Bob joined]` oder `[Bob left]` in einem privaten Chat, gefunden beim 40-maligen
  Durchspielen der Geschichte;
- in Twee eine Zeile nach einem `[ending]`, die nie erreicht wird, oder eine Antwort direkt
  davor, die nie erscheint;
- eine Dauer, die keine ist, wie in `[wait 20 min]` oder bei `reminders`;
- einen Namen vor einem Doppelpunkt, der in keiner Zeile mit `chat`, `group` oder `joined`
  steht, falls er mehrmals vorkommt, einem Namen aus einer solchen Zeile ähnelt oder ein
  Bild oder Ähnliches nach sich hat: Jeder andere gilt als einfacher Text;
- ein Bild, eine Sprachnachricht, ein Video, Musik, einen Soundeffekt, eine Schrift oder
  einen Ton des Designs, der fehlt, zu groß oder von falscher Art ist;
- einen falschen Wert in einer Einstellung zum Design;
- in ink ein `[ask]`, dessen Variable nicht angelegt ist;
- eine Geschichte ohne `[ending]`-Zeile oder eine, in der niemand sprechen kann;
- eine Übersetzungsdatei, die es übergangen hat, mit dem Grund, und wie viele Zeilen einer
  Übersetzung in der ersten Sprache geblieben sind.
