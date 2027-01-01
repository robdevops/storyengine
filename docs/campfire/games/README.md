# Commercial chat games in the player

Besides chat stories, the player opens some commercial chat games, from
your own copy of the game. Nothing from any game is built in: the
engine, story, choices, styles, strings, fonts, music and images all
come from the package you drop in. The player at campfires.ink opens no
games: use the Android app, or your own copy of the [player's
page](../../../web/README.md). All the Campfires pages are in the
[index](../README.md). [GAMES.md](../../../GAMES.md) lists the games
tried.

The kinds of game it plays:

- **With an `engine.js`:** a chat-style game whose Android package carries an
  `engine.js` and per-language waypoint JSON files.
- **[Twee games](twee.md):** older games of this kind, their story in Twee
  (`StoryData_XX.txt`).
- **[Scene-engine games](scene-engine.md)**, built on a native scene engine: their story
  is a node graph and their screens scenes and scripts.
- **[MonoGame games](monogame.md)**, whose story is compiled ink. They draw
  everything in their own program, which the player runs.
- **[Unity chat games](unity.md)**, whose story is chat node components, or a canvas of
  nodes for each day. They are drawn from the screens in the game's own files.

How the first two kinds look comes from the app itself:

- [App code](app-code.md): the music, speakers, pictures, sounds and rules read from it
- [The app's look](app-look.md): its story screen, drawn as it draws it
- [The app's settings](app-settings.md)
- [Other looks](other-looks.md): two more kinds of story screen

## What to drop

Any of these, onto the drop area or through the buttons:

- the game's [package](#which-games-are-opened-where): an `.apk`, an `.ipa` ([iPhone
  packages](#iphone-packages)), or an `.xapk`, `.apks` or `.apkm` holding its split
  APKs (it is unpacked in the browser);
- a `.zip` of the split APKs, or a slim copy of the package;
- an `.obb` expansion file, dropped with its `.apk`;
- a Twee story file of your own, `.twee`, `.tw` or `.txt`: one whose
  name ends in a language, `_XX` or `.XX`, is that language's story, and
  one with none is the story in one language. It plays with the
  player's own look and rules;
- a chat story of your own ([The player](../player.md)): its folder, a `.zip` of
  it, or its files;
- the videos of a Unity chat game, a `.zip` holding its `media` folder,
  once the game is open ([Unity chat games](unity.md));
- a fan translation or corrections to a language, a `.json` file of the
  texts it changes, with the game's package or once the game is open.

Drop the package itself. Of a dropped folder, only a chat story is read.

### Fan translations

*Fan translations*, under *Import* on the start screen of the player and of
the Android app, takes the address of a collection of them: an `https`
address with an `index.json`, as the bots' `STORY_TRANSLATIONS`,
or a GitLab project's page. It is empty at first, and then nothing is fetched.

A game gets its translations and corrections when its package is opened, and
keeps them in the browser, so it plays without a connection. For one already
in the library, open the package once more: the place in the story is kept. A
file you drop yourself comes before one from the collection, and a text that
doesn't fit this version of the game stays as it was. The site and the page
that the editor exports have no such field: they play authors' own stories,
whose translations are files beside the story.

### Which games are opened where

[GAMES.md](../../../GAMES.md#what-the-web-player-and-app-open) lists, for
each game, the devices the player opens it on. Now that is only an Android
phone or tablet, in the app or the browser: any copy, for Android or iPhone,
of games no longer available for purchase on modern Android, and the official
Android package of one that is. No game is opened on an iPhone, an iPad or a
computer. What counts is the device the player runs
on. The game is told by its app id, and a game kept in the library from
before is looked at again each time it starts.

Where the list says *official*, only the game's Android package is opened,
signed with the certificate of its maker and unchanged since. The player
checks this in the browser as it reads the package; nothing is sent
anywhere. A slim copy has no signature, so only its app id is looked at.
Of a `.zip`, `.xapk`, `.apks` or `.apkm`, every APK in it is checked.

Of any such file, loose files beside the packages are left out, but for
videos and `.obb` files. A package that isn't opened gets a line that says
why.

Stories of your own, `.twee`, `.zip` or a folder, open everywhere.

### iPhone packages

They are opened where the [list](#which-games-are-opened-where) says *any*. An `.ipa` is read as the Android package of the same game: the files of
its app's folder, `Payload/NAME.app/`, are taken for those in `assets/`,
`lle.js` for `engine.js`, `_jp` for `_ja`, and a Twee story's
`strings_XX.json` for its `strings_XX.xml`; a watch app inside it, and
drafts and older copies of the story, are left out. A JSON file in it can
have a comma after its last item. A 32-bit app, one whose executable has
no 64-bit code, is refused: `a 32-bit iPhone
app: campfires needs a 64-bit one`.

In an app downloaded from the App Store
the compiled code is encrypted, and the player reads no encrypted code; the
story, the pictures, the sounds and the layouts are not encrypted. So of
such a copy:

- a game whose story is in files of its own (the tables below) plays from
  those files, without what is read from the code. The largest track plays
  throughout, and in a Twee game whose app makes a choice only of links
  joined by `|`, other links are offered as choices too. For four games
  what is lost of these rules, their checkpoints, their busy lines and who
  speaks is built in, and for one of them its music and a picture too;
- a Unity game plays as from any other copy when the descriptions of its
  classes lie outside the encrypted part, as they do with a newer engine;
  otherwise it is refused;
- a game made with MonoGame is refused: the player runs the game's own
  program, which an iPhone app holds only encrypted.

A Unity chat game's iPhone package plays as its Android one does, with the
same look ([Unity chat games](unity.md)).

The look of any other is drawn from the app's own files, as an Android
package's is:

- its compiled layouts (`Main.storyboardc` and the `.nib` files of its
  list's rows, in the `NIBArchive` form) give the places, sizes, colours
  and fonts of the screen, the lines, the choices and the buttons. They
  are laid out again for the player's window by the layouts' own rules;
  where those don't settle a place, it is the one the layout was drawn
  with;
- its pictures come from the asset catalog, `Assets.car`, the sharpest
  made for a phone, with their stretching parts, or from loose `.png`
  files, Apple's own form of PNG too.

What the app does only in its code is not had: labels it fills in, panels it
slides, lights it switches, its map and settings screens. Two games' maps are had:
the player keeps, as hashes, which of the app's own views and pictures the map
screen shows for each value of a story variable, or of two where it shows two
people, and draws the screen from the package when the app's map button is
pressed (a game loaded before the player could do this has no map button: load
its package again). Of the code only its
table of music ([App code](app-code.md)), its rewind points and its speakers'
names are read, but no speakers' colours. A game loaded before the player read
that table keeps the largest track throughout: load its package again. A font of
the system, not in the package, is replaced by the player's. A package whose
layouts or catalog are missing or can't be read plays in the player's own plain
look, with the app's fonts, music and sounds where it has them.

A scene-engine game's look is in its data files, so it is drawn from
them as an Android package's is, its atlas pages being `.png` in place
of `.pkm`.

### The files read

Files are matched by name, in any folder of the package:

| File | Needed | Used for |
| --- | --- | --- |
| `engine.js` | yes | the story engine, run unmodified, its timing too ([How it plays](#how-it-plays)) |
| `waypoints_XX.json` | yes, per language `XX` | the story |
| `categories_XX.json` | yes, per language | the choices (button and reply text) |
| `strings_XX.json` | no | interface lines: busy lines, ending text, rewind labels, menu labels, input prompts |
| `styles.json` | no | bubble colours, alignment, bold, upper case, avatars, name labels |
| `*.ttf`, `*.otf` | no | the story font |
| `*.mp3` (also `.ogg`, `.m4a`, `.wav`) | no | music (the large files; see [Music](#music)) and sound effects (incoming and outgoing message, button tap, menu open and close, matched by name; with the app's code, only those it plays, see *Sounds* in [App code](app-code.md)) |
| `splash.*`, `background.*` | no | start screen and a faint chat background (with the app's look, [its own](app-look.md)) |
| `waiting_cursor*.png` | no | the typing indicator (else animated dots) |
| images named by a style's `avatar` | no | avatars (else a coloured circle with an initial) |

Older games have no `engine.js`; their story is Twee, read by a port of
this repo's interpreter in Go (`story/render.go`, `story/expr.go`):

| File | Needed | Used for |
| --- | --- | --- |
| `StoryData_XX.txt` | yes, per language `XX` (or `StoryData.txt` alone) | the story |
| `strings_XX.xml` | no | interface lines, as Android string resources: busy line, ending text, rewind labels, menu labels |
| `classes.dex` (and `classes2.dex`, …), `resources.arsc` | no | what the app keeps in its code ([App code](app-code.md)) |
| `res/…`, `AndroidManifest.xml`, in the package and its split packages (`config.*.apk`) | no | [the app's look](app-look.md) |

The audio, font and image files are used as above. When a package holds
another package (a watch app, say), the outer package's copy of a
file wins.

A language is offered only if it has both a waypoints and a categories
file (for a Twee game, a story file). JSON files can start with a UTF-8 byte order mark.

The files kept are stored in the browser (IndexedDB), so the page reopens
the game without dropping them again. *My library* in the menu lists every
game and story kept and opens [more](../player.md#my-library). Progress (the engine's player data and game data) is saved
in `localStorage` after every change, per game and language, so real-time
waits carry on across reloads.

With a game open in two tabs, the one opened last keeps the progress. The
other stores nothing, and once you look at it again it opens the game anew
from what was stored, and is then the one that keeps it. A tab opened
behind the one you are playing in takes nothing until you look at it.

## How it plays

- Messages appear when the engine says they are available, as the app's own
  engine times them, at every speed: its `delayForNode` times each node by the
  node itself (a line by its own length, at the engine's characters a second for
  the language), unmodified, so a game plays as in its app. Short gaps show a
  typing indicator; a scripted pause shows the strings file's "is busy" line
  and, for long waits, the time of the next message.
- Choices are buttons from the choice's category; the reply bubble shows
  the action's full text. Tap a past reply to go back and choose again.
- Text input asks for an answer and hands it to the engine.
- An ending shows the ending text with buttons to rewind to each chapter
  reached, or restart. A chapter is labelled by the strings file's value
  keyed by its own name, where there is one (as some apps look it up),
  else by `dialog_rewind_option_N` for its place in the list.
- The menu (gear) has speed (the engine's speeds; faster speeds also bring
  forward messages already on their way), rewind, language, music and sound
  (and, for a story with no app's settings, notifications), *Message sounds*,
  *My library* and *Reset progress*. Going back to a chapter is locked as going
  back to a past choice is: for a game with an app's look, by the app's rule
  (once the story has reached an ending); for any other story, by its engine's
  own lock (a Twee story: once it has reached an ending; an engine that says
  when its game is over: once it is; an engine with neither: at any time). While
  locked, the chapter list is empty, past choices are not buttons, and the
  player refuses to go back. The buttons to start over and to reset the progress
  stay. With the app's own settings ([The app's settings](app-settings.md)), the
  gear opens those, and the player's menu is a long press (or right click) on
  the gear away, or F2, or the button beside the phone's column when the window
  has room for it.

## Notifications

As the apps notify, while the page is open but hidden, an incoming line the
story delivers after a wait is shown by the browser's notifications (the Web
Notifications API). What holds for every story is in [The
player](../player.md#notifications). For games:

- The reminder of a question left open is notified in a Twee story and a Unity
  one of day canvases.

A scene-engine game's reminders after an ending are notified as its app
schedules them when it goes to the background: from the ending's line
(or from the moment the page is hidden, if later) plus two seconds, the
texts of the story's default end node and the nodes after it, each at
its own delay added to those before it (a text's delay in half seconds,
as for a line). They are armed each time the page is hidden at an
ending and dropped when it comes back into view, so a reminder already
shown comes again only after the page has been in view; with the page
closed there are none (see *Limitations*). The browser shows them at
the app's times, day or night.

- **Separate**: the notification is of the line that came in, the last
  one when the browser's slowed timers bring more at once.
- **Grouped** (the apps' default): it lists the lines that came in
  together, the last four of them, its title counting them up to five.
- The title is the line's speaker (a StorySpeakers name, or the speaker
  an app's code names), else the app's label, else the story's title
  (an app whose notifications carry a name from its own strings is
  titled with its label: that name is not read); the text is the line
  without its markup; the icon is the app's launcher icon (the picture
  of the manifest's icon Android would pick for a phone). It is silent
  unless *Message sounds* is on in the settings, which it isn't until
  the reader turns it on, or in a chat story with a `message sound`.
- A click on one comes back to the page; coming back closes it,
  as the apps clear theirs.
- The setting is the app's own when its settings have a notifications
  row ([The app's settings](app-settings.md)): grouped until another
  choice, as the apps start. The apps' dialogs choose between separate
  and grouped and have no "off": the browser's own setting for the page
  turns them off. A story with no such row (with an app's settings or
  not) has the player's menu's "Notifications" instead, on until turned
  off. Kept per game.
- The first tap in a game asks for the browser's permission, and so does
  choosing (the app's code writing the setting when its settings open
  asks nothing); refused, or with no notifications in the browser, a
  toast says so and the story goes on.

## Music

The music follows the game's Android app, using the package's own
tracks (in an `.apk` they are in `res/raw/`):

- One track plays at a time, looping, at full volume. Files of 500 KB or
  more that are not sound effects count as music tracks.
- The latest `music_start` anywhere in the story so far picks the track,
  as soon as its waypoint is entered, even before its messages arrive.
  Its value is matched to a file name: lower case, `-` read as `_`,
  leading digits ignored. As in the app, the first node of the story is
  not checked, `music_end` changes nothing, and a value that names no
  file leaves the music as it was.
- Before any `music_start` (and after a rewind past all of them) the last
  track picked keeps playing; it is remembered per game across reloads.
  With none picked yet, the default track plays from the start. The app
  sets its default in its code, so the player uses a rule: the track of
  the lowest-numbered `music_start` value (one starting `01`, for
  example), else of the most used one, else the only music file.
- A change of track fades out and in, two seconds each.
- Music plays while the story is on screen and the music setting is on
  (on by default, kept across reloads). It pauses, keeping its place,
  while the page is hidden or the start screen is open, and resumes
  there. Like the app, a reload starts the track from the beginning.
- "Reset progress" forgets the picked track, as a fresh install would.
- An `engine.js` game with a look of the third kind whose app's code
  has a single table of tracks (keys and the tracks they play, read as
  for a Twee game's app): a `music_start` value plays the track its key
  names (compared lower case, `-` read as `_`), and a value that is not
  a key leaves the music as it was. Where the table has a key named
  `default`, its track is the default track, as in the app.

## Limitations

- Unity chat games: tried with one game of each kind so far. In the one of chat
  node components, the in-app shop, its start screen and the apps on its made-up
  phone other than the map are not in the player, nor the music of its puzzles
  and of the scenes beside its chats, nor its screens' animations and shader
  effects. Only textures of the kinds in [Unity chat games](unity.md) are drawn.
  Voice messages need a browser that decodes Ogg Vorbis (Safari only in recent
  versions).

- MonoGame games: only Android packages whose program is .NET code in an
  assembly store, not one compiled ahead of time only, and tried with one game
  so far. A program that uses more of .NET or MonoGame than the player has might
  stop, or go on without it. Other compiled ink packages play only in a chat
  bot.
- A look of the third kind ([Other looks](other-looks.md)): the app's code runs without its error
  handlers (a call that fails ends that run of it), and its debug
  buttons are not shown.
- App code: only the shapes [listed there](app-code.md) are recognised; a game whose app
  keeps its rules another way gets the player's own rules. The header's
  lights are not read.
- The app's look of the second kind: a speaker's starting panel and avatar side
  are taken from the shapes in [Other looks](other-looks.md), which might not hold
  for every such app; countdowns, images and other node types the player draws
  its own way (a link is drawn in a line's panel), and its sounds are the ones
  its code plays, given to rows as for a Twee game's app, a busy line apart
  (*Sounds*, in [App code](app-code.md)), not by the app's own rule for each
  row. The text is at the system's font scale 1. Lights, corner icons and other
  decorations outside the story list and its rows are not drawn ([a screen a
  button opens](app-look.md#screens-a-button-opens) is, and so are the app's
  settings); a choice made is drawn in the story's colour. The app's code is
  read up to a fixed number of instructions; a look whose adapter lies beyond
  them has no font or colours of its own.
- Scene-engine games: a video the browser cannot play is decoded by the
  player, which takes time on a slow phone (frames are then skipped); a
  language whose font is not among the files is drawn in the system
  font; the e-mail form is never opened and links with no address do
  nothing; the row and divider layout and the credits' columns are
  read from the templates and can differ a little from the app. How
  the engine fits its design box to a screen taller than 16:9 is not
  in its files, so such a screen shows bars; whether the background
  fade is the dialogs' darkening is read from its name, not seen in
  the app. Where a credits script leaves its limits, gap or speed
  unset, the player uses the design box's bottom and top, the text's
  own height and one unit a tick.
- Twee: a line starting with `//` is a comment and shows nothing, as
  in the apps that read Twee, so a line opening with `//italic//` markup
  is dropped too.

- Notifications only while the page is open, but in the mobile app,
  where they come with it closed too: in a browser a closed page shows
  none (waits keep counting, and the lines are there when it is
  reopened), so a scene-engine game's reminders after an ending, days
  apart in the app, come only while the page stays open in the
  background. A hidden tab's timers are slowed by the browser (Chrome
  runs them at most once a minute after a while), so a notification can
  come late. There are no buttons to answer from a notification. Chrome
  on Android shows a page's notifications only through a [service
  worker](../../../web/README.md#notifications-and-no-connection).
- Avatars need image files whose names match the style's `avatar` value;
  Android packages often keep them in compiled resources, which are not
  read.
- Node types the engine leaves to the native app (`netcheck`,
  e-mail sending, `placement`, interface effects) do nothing here; emails are
  never sent.
- Progress lives in this browser only. On `file://`, some browsers share
  storage between all local files, and Safari might refuse to keep the
  dropped files, in which case drop them again on each visit.
- Audio starts after the first tap or key press if the browser blocks
  autoplay.
