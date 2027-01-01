# Der Player

[English](../player.md) · [中文](../zh/player.md) · [Français](../fr/player.md) · **Deutsch** · [Español](../es/player.md) · [日本語](../ja/player.md) · [한국어](../ko/player.md) · [Русский](../ru/player.md)

[campfires.ink/play](https://campfires.ink/play/) spielt eine Chat-Geschichte im Browser
ab, und nichts, was du darauf ziehst, wird hochgeladen. Die Android-App ist derselbe
Player. Diese Seite erklärt, was du beim Lesen damit tun kannst. Alle Seiten stehen in der
[Übersicht](README.md).

Er öffnet auch [einige kommerzielle Chat-Spiele](../games/README.md), aus deiner eigenen
Kopie.

## Eine Chat-Geschichte spielen

- **Dateien:** Eine Geschichte ist eine Twee- oder ink-Datei mit ihrem Ordner `media`
  (Bilder, Sprachnachrichten, Musik, Videos, Schriften). Zieh den Ordner auf den Player,
  eine `.zip` davon oder die Dateien selbst. Aus einem Ordner werden Medien aus seinem
  Ordner `media` und dessen Unterordnern gelesen, egal ob die Namen groß- oder
  kleingeschrieben sind, und `skin.css` aus beiden. Bei mehreren Geschichten fragt der
  Player, welche, und bei mehreren Sprachen einmal, welche Sprache; eine Seite oder App mit
  eigener Geschichte nimmt stattdessen deine Sprache, wenn sie sie hat. *Sprache* in den
  Einstellungen ändert sie jederzeit, die Geschichte und die Texte des Players zusammen,
  und du bleibst an deiner Stelle. Übersetzungsdateien und Medien kannst du auch später auf
  die offene Geschichte ziehen.
- **Tippfehler.** Beim Öffnen einer Geschichte nennt ein Hinweis Zeilen, die nach einem
  Tippfehler aussehen, jeweils mit einem Vorschlag, ein `[if …]` ohne `[end if]` und eine
  Geschichte, in der keine Zeile einen Chat öffnet. Eine Webseite aus Twine oder eine
  `.ink`-Datei wird nicht gelesen, und der Hinweis sagt, was du stattdessen exportierst.
  Eine Seite oder App mit eigener Geschichte zeigt davon nichts.
- **Die Zeit ist echt.** Wartezeiten laufen bei geschlossener Seite weiter, und nach dem
  Neuladen geht es an derselben Stelle weiter. Einen Knopf zum Überspringen gibt es nicht.
  Schaltest du *Wartezeiten* in den Einstellungen aus, dauert keine länger als 5 Sekunden.
  `show countdown: on` in der Geschichte zeigt die Restzeit einer Wartezeit, und
  `show time away: on` die Zeit, die du weg warst.
- **Antworten:** Tipp eine Antwort an oder schreib sie mit eigenen Worten. Auf
  einer Tastatur wählt die Taste A die erste, B die zweite und so weiter, auch wenn keine
  Buchstaben zu sehen sind. Passt dein Text zu keiner einzelnen Antwort, wird er nicht
  gesendet: Eine Zeile, die nur du siehst, fragt noch einmal.
- **Profile:** Tippst du auf ein Bild, in der Kopfzeile eines Chats oder neben einer
  Nachricht, öffnet sich das Profil dazu: das Bild, der Name und der Text, den die
  Geschichte bis dahin vergeben hat (`[profile Alice alice.png: …]`); bei einer Gruppe
  stehen dort ihre Mitglieder. Tippst du in der Kopfzeile auf den Namen, siehst du, wer
  im Chat ist, und seine Bilder. Ein Bild, aus einem Profil oder verschickt, öffnet
  sich im Vollbild und lässt sich vergrößern: mit zwei Fingern, doppelt tippen, dem Mausrad
  oder `+`, `-` und den Pfeiltasten. Der Knopf oben links, Escape und die Zurück-Taste des
  Geräts gehen jeweils einen Schritt zurück.
- **Zurückgehen** zu einem Wiedereinstieg, an dem du vorbeigekommen bist, kannst du nur an
  einem Ende. *Geschichte neu starten*, unter der Liste der Chats, führt jederzeit an den
  Anfang.
- **Fehler** in einer Geschichte, etwa ein Link, dessen Abschnitt fehlt, werden gemeldet
  und sind kein Ende. Nach einer Antwort kannst du die Frage noch einmal beantworten; nach
  einer Wartezeit hält die Geschichte dort an, bietet dieselben Wege zurück wie ein Ende
  und versucht es beim Neuladen noch einmal.
- **Erinnerungen** an eine offene Frage kommen zu den Zeiten der Geschichte, ohne Angabe
  nach 1 und 24 Stunden, als Zeile im Chat und als Mitteilung, wenn die eingeschaltet sind.
- **Musik** blendet von einem Stück ins nächste über, pausiert, solange die Seite nicht zu
  sehen ist, und beginnt beim ersten Tippen, wenn der Browser das verlangt. Nach dem
  Neuladen beginnt ein Stück, das einmal läuft, von vorn, wenn es vorher unterbrochen wurde.
- **Soundeffekte** (`[sound door.mp3]`) laufen einmal über der Musik, höchstens drei
  zugleich, sobald die Geschichte dort ankommt: Keiner kommt verspätet, nach dem Neuladen
  oder einer Pause. Ein laufender pausiert, solange die Seite nicht zu sehen ist. *Ton* in
  den Einstellungen schaltet sie aus. Vor dem ersten Tippen auf die Seite spielt ein Browser
  keinen ab.
- **Die Einstellungen** öffnest du mit dem Zahnrad über der Liste der Chats, bei manchen
  Designs darunter: *Ton* und *Musik* (jeweils nur bei einer Geschichte, die so etwas hat), *Mitteilungen*,
  *Nachrichtentöne*, *Vollbild* (nur in der Android-App), *Wartezeiten*, *Nachtmodus*,
  *Sprache* (nur bei einer Geschichte in mehreren Sprachen) und *Design* (nur bei einer
  Geschichte, die es wählen lässt).
- **Nachtmodus** steht am Anfang auf *automatisch*: dunkel oder hell nach dem `mode` der
  Geschichte oder sonst nach dem Gerät. Mit *an* und *aus* bleibt jede Geschichte dunkel
  oder hell. Eine Geschichte, die einen `mode` setzt und das Design nicht wählen lässt,
  bietet ihn nicht an.
- **Neue Nachrichten machen nur bei einer Geschichte mit eigenem `message sound` einen Ton**,
  ebenso ihre Mitteilungen, bis du *Nachrichtentöne* ausschaltest. Ist *Ton* aus, sind sie
  es auch; schaltest du sie ein, geht *Ton* mit an.
- **Designs:** *Standard*, zehn eigene (*Bubblegum*, *Paper*, *Wildflower*, *Night garden*,
  *Neon*, *Terminal*, *Riot*, *Brick*, *Orbit* und *Walnut*), acht nach dem Vorbild
  bekannter Chat-Apps (*uMessage*, *Whazzup*, *Bookface*, *InstaSham*, *WeGossip*,
  *Crapchat*, *Telegrim* und *Xitter*), jedes mit eigener Aufteilung und eigenem
  Hintergrundmuster, und das der Geschichte, wenn ihre Einstellungen oder eine `skin.css`
  in ihrem Ordner oder in `media` eins ergeben ([Ein Design](looks.md#a-skin)); eine
  Geschichte beginnt mit ihrem eigenen. Eine Geschichte kann
  [ein anderes wählen lassen](looks.md#lock-the-skin): Dann steht *Design* in den
  Einstellungen, und was du wählst, bleibt.
  Das [Stylesheet](looks.md#a-style-sheet) wirkt nur auf die Chats und lädt nichts von
  anderswo; das Zahnrad liegt dann außerhalb, oben rechts.
- **Ändert sich die Datei der Geschichte**, während du sie spielst, geht es an der letzten
  Stelle weiter, die es in der neuen Datei noch gibt.
- **Nicht abgespielt** werden `StoryExtras` und `StoryAfterEnd`, und aus ink [das, was
  nicht unterstützt ist](chat-format.md#files).

**Die Texte des Players selbst** folgen der Sprache der Geschichte: Englisch, Deutsch,
Französisch, Spanisch (eines für beide), Italienisch, Portugiesisch, Niederländisch,
Polnisch, Schwedisch, Türkisch, Russisch, Ukrainisch, Japanisch, Koreanisch und Chinesisch;
bei jeder anderen sind sie englisch. Der Startbildschirm, Fehler beim Laden einer
Geschichte und Hinweise für alle, die schreiben, bleiben englisch. Ebenso die kleinen
Wörter in eingetippten Antworten („not“, „the“): Der Player kennt nur die englischen.

## Mitteilungen

Ist die Seite offen, aber nicht zu sehen (ein anderer Tab, oder das Fenster ist
minimiert), erscheint eine Zeile, die nach einer Wartezeit kommt, als Mitteilung des
Browsers, ebenso die Erinnerung an eine offene Frage. Nicht gezeigt werden: deine eigenen
Zeilen, die Knöpfe an einem Ende und, bis auf die Fälle unten, alles, solange die Seite zu
sehen oder geschlossen ist.

- **In der Android-App** ([mobile/README.md](../../../mobile/README.md)) kommen sie auch
  bei geschlossener App, bei jeder Art von Geschichte und Spiel, und sind an, bis du sie
  ausschaltest.
- **Immer nur eine.** Nach einer Mitteilung kommt keine weitere, egal was eintrifft, bis
  die Seite wieder zu sehen war. Ausnahme sind Erinnerungen: An eine offene Frage oder nach
  einem Ende erscheint jede zu ihrer Zeit, anstelle der vorigen.
- **Ist die Seite zu sehen**, gibt es bei einer Chat-Geschichte eine Mitteilung für
  Nachrichten in einem anderen als dem offenen Chat, wenn ihre Sprechblase ohne Klick
  verschwindet. Sie bleibt, bis dieser Chat geöffnet wird.
- **Antippen** holt die Seite nach vorn und öffnet bei einer Chat-Geschichte den Chat der
  Nachricht.
- Der Titel nennt, wer spricht, oder die Gruppe (dann steht der Name vor dem Text), sonst
  die Geschichte, und der Text ist die Zeile ohne ihre Formatierung. Sie ist stumm in einer Chat-Geschichte ohne
  `message sound` und überall, wo *Nachrichtentöne* in den Einstellungen aus ist, wie am
  Anfang bei jeder Geschichte, die kein Chat ist.
- **Von Anfang an eingeschaltet** und für jede Geschichte einzeln gemerkt. Beim ersten
  Tippen in einer Geschichte fragt der Browser um Erlaubnis. Sagst du Nein oder hat der
  Browser keine Mitteilungen, steht es in den Einstellungen, und die Geschichte geht
  weiter. Ausschalten kannst du sie mit *Mitteilungen* in den Einstellungen.
- Sind sie erlaubt, erscheint beim Einschalten gleich eine zur Probe. Weigert sich der
  Browser, eine zu zeigen, nennt eine kurze Meldung den Grund.
- Ein Handy hält eine Seite an, kurz nachdem du eine andere App öffnest (ab Android 14
  schon nach 10 Sekunden), und eine angehaltene Seite schickt keine Mitteilungen. Bei einer
  Chat-Geschichte sagt es eine kurze Meldung, wenn du zurück bist. Die App betrifft das
  nicht: Sie übergibt ihre Mitteilungen dem Handy im Voraus.
- **Bei geschlossener Seite** kommen sie auf campfires.ink trotzdem, in Chrome auf
  Android und in den meisten Browsern am Computer: Die Website weckt den Browser zur
  richtigen Zeit und erfährt weder die Geschichte noch den Text. Eine Seite, die
  woanders liegt, zeigt keine: Wartezeiten laufen weiter, und die Zeilen sind da, wenn
  du sie wieder öffnest. In einem Tab, der nicht zu sehen ist, bremst der Browser die
  Zeitmessung, darum kann eine zu spät kommen. Aus einer Mitteilung heraus antworten
  kannst du nicht.
- **Chrome auf Android** zeigt Mitteilungen einer Seite nur über einen Service Worker:
  Auf deiner eigenen Website leg
  [`sw.js`](../../../web/README.md#notifications-and-no-connection) neben den Player.

## Als Web-App

Eine Web-App hat ein eigenes Symbol, öffnet sich ohne die Leisten des Browsers und läuft
auch ohne Verbindung, sobald eine Geschichte da ist. Du bekommst sie mit *Web-App
installieren* auf der Seite einer Geschichte (nicht in Firefox am Computer).

- **Auf Android und am Computer** ist es Campfires, eine App für alle Geschichten. Auf
  Android öffnen sich Links zu Geschichten auf campfires.ink dann darin.
- Links öffnen kann die Web-App ebenso wie die Android-App Campfires. In der Android-App
  schaltet *Links von campfires.ink öffnen* in den Einstellungen einer Geschichte das
  aus oder an (ab Android 12).
- **Auf dem iPhone und iPad** und in Safari auf dem Mac ist jede Geschichte eine eigene
  Web-App, mit ihrem Bild als Symbol. In Safari kann keine Seite sie installieren: Tippe
  auf *Teilen* und dann auf *Zum Home-Bildschirm* (am Mac *Ablage*, dann *Zum Dock
  hinzufügen*). Auf iPhone und iPad kommen Mitteilungen nur dort, ab iOS 16.4; eine
  Seite in Safari hat keine. Links öffnen sich immer im Browser.
- **Dein Stand zieht nicht mit um.** Was du im Browser gespielt hast, bleibt dort, und
  in der Web-App beginnt die Geschichte von vorn.

## Meine Bibliothek

Der Startbildschirm hat vier Tabs:

- *Du* zeigt jede Geschichte, die du geöffnet hast, die letzte zuerst.
- *Top* zeigt die Geschichten auf campfires.ink, deren Enden am häufigsten erreicht
  werden. Frühe Enden zählen nicht. Dafür teilt der Player der Bibliothek mit, welche
  Geschichte es war und wie viele Entscheidungen getroffen wurden, sonst nichts.
- *Neu* zeigt die neuesten. Ohne Verbindung sagen es beide und bieten *Erneut versuchen*
  an; zieh die Liste herunter, um sie neu zu laden.
- *Import* öffnet deine eigenen Dateien oder eine Geschichte über ihren Link.

*Meine Bibliothek*, unter der Liste der Chats und im Menü eines Spiels, zeigt jede
Geschichte, die du geöffnet hast, die letzte zuerst. Tipp eine an, um dort weiterzumachen,
wo du aufgehört hast. Mit *Öffnen …* unter *Import* wählst du die Dateien einer anderen; auf den
Bildschirm ziehen geht auch.

- Die Dateien jeder Geschichte bleiben in diesem Browser oder in der App, bis du sie mit
  dem Papierkorb daneben löschst. Deine Stelle darin bleibt selbst dann erhalten.
- Ein orangefarbener Punkt markiert eine Geschichte mit Nachrichten, die kamen, während
  eine andere offen war. In der App schickt nur die Geschichte Mitteilungen, die du zuletzt
  angesehen hast. Die anderen schicken keine und zeigen beim Öffnen, was neu ist.
- Auch eine Geschichte, die du über ihren Link auf campfires.ink spielst, steht hier, im
  Browser wie in der App. Im Browser öffnet sie sich unter ihrem Link und hat keinen
  orangefarbenen Punkt, und der Papierkorb entfernt nur den Eintrag.
- Eine Seite oder App für eine einzige Geschichte hat keine Bibliothek.

## Grenzen

- Dein Spielstand liegt nur in diesem Browser. Bei `file://` teilen sich in manchen
  Browsern alle lokalen Dateien den Speicher, und Safari bewahrt die geöffneten Dateien
  vielleicht nicht auf: Dann zieh sie bei jedem Besuch noch einmal darauf.
- Ton gibt es erst nach dem ersten Tippen oder Tastendruck, wenn der Browser automatisches
  Abspielen blockiert.
- Ist eine Geschichte in zwei Tabs offen, behält der zuletzt geöffnete den Spielstand.
