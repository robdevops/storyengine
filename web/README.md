# campfire engine for the browser

campfire engine is the web player and the [Android app](../mobile/README.md);
storyengine is the bot. `player.html` plays a chat-style story game, of the kind whose Android
package carries an `engine.js` and per-language waypoint JSON files, or,
for older games of this kind, a Twee story (`StoryData_XX.txt`), from
the game's own package. It also plays a Twee story of your own, and a chat
story from Twine or Inky (see Chat stories). It is a single file: no
server, no network, no libraries. Open it from disk (`file://`) in a current Chrome,
Firefox or Safari.

On a web server, `robots.txt` belongs in the root folder of the site:
crawlers look for it only there (`https://example.com/robots.txt`), and
it asks them to stay off the whole site. The page itself also asks not
to be indexed, for a copy in a folder of a larger site.

`og.png` is the picture shown when a link to the player is shared: put it
beside `player.html`. Many sites want its full address, which the page
can't know, so have the web server fill it in. In nginx, in the
`location` that serves the player from the site's root:

```nginx
sub_filter 'content="og.png"' 'content="$scheme://$host/og.png"';
```

`robots.txt` lets the sites' preview fetchers in; they don't index.

### Install it

This is switched off for now, at campfires.ink too: `PWA` in `player.html`
turns it on. While it is off the player registers nothing, and a browser that
had it installed drops its copy and keeps its stories and progress. Chrome on
Android then shows no notifications from the page. The rest of this section
is how it works when switched on.

On a web server with `https`, a browser can install the player like an
app, with an icon on the home screen and no address bar, and it opens
without a connection. Put `sw.js`, `player.webmanifest`, `icon-192.png`
and `icon-512.png` beside it; without them nothing changes.

- **Where.** The app opens the folder the files are in, so the player has
  to be what the server sends for that folder. <https://campfires.ink/play/>
  is set up so.
- **How.** Chrome on Android: menu, *Add to Home screen*, *Install*. Safari
  on iPhone: *Share*, *Add to Home Screen*. Chrome or Edge on a computer:
  the icon in the address bar.
- **On an iPhone** the installed app keeps its own storage, apart from
  Safari's: drop the story again there, and start in the app rather than
  move to it halfway.
- **New versions.** With a connection the page always comes from the server.
  The copy kept in the browser opens when there is none, or when the server
  takes longer than four seconds.
- **Saves.** The player asks the browser not to clear stories and progress
  when it runs short of room, when a story is dropped and when the app is
  installed. Chrome and Safari decide without a question, more readily for
  an installed app; Firefox asks the reader, once. Clearing the site's data
  still deletes them.
- **Notifications while it is closed** come only at
  <https://campfires.ink/play/>, whose `sw.js` has a server to wake it. When
  the player is hidden or closed, what is to come is kept on the device, and
  the server is given only the browser's push address and the times. Its push
  is empty: the words come from the device. Back in the player, the rest is
  called off. On an iPhone it takes the installed app and iOS 16.4 or later.
  Elsewhere the player has to be open, if only in the background.

A page that opens on its own `story.zip`, one made in Twine and the Android
app use none of this.

For a site of your own, change these at the top of `player.html`: the
browser tab's icon (`rel="icon"`), the page's name (`<title>`), and the
name, description and picture of a shared link (`og:title`,
`og:description`, `og.png`, 1200 by 630 pixels). The start screen's name
is its `<h1>`. Once a story is open, the tab shows the story's own title.
The app has its own icon and name: see [mobile/README.md](../mobile/README.md).

A third kind, games built on a native scene engine, keep their story as
a node graph and their screens as scenes and scripts; the player reads
those too (see Scene-engine games). A fourth kind, chat games made with
MonoGame whose story is compiled ink, draws everything in its own
program, which the player runs (see MonoGame games). A fifth kind, chat
games made in Unity whose story is chat node components, or a canvas of
nodes for each day, is drawn from the screens in the game's own files
(see Unity chat games).

Nothing from any game is built in. The engine, story, choices, styles,
strings, fonts, music and images all come from the package you drop in.

## The site, campfires.ink

`node scripts/site.js OUT` (Node 22) builds <https://campfires.ink> into the
folder `OUT`: the home page (`site/index.html`), the player for your own
stories (`play/`), the same on the starter story and on Between floors
(`starter/` and `example/`, each with its `story.zip`), and the format for
Twine. The nightly build publishes it from `main`. To look at it:
`python3 -m http.server -d OUT`. With `LIBRARY` set to where the
[stories library](../library/README.md) runs, it gets that library's pages
too; it isn't set up yet, so the nightly build leaves them out.

`write/` is the story editor: `site/write.html`, `write.css` and `write.js`,
with `twee.js`, which reads and writes Twee 3, `translate.js`, which keeps a
translation's words apart from the story's lines, and `shelf.js`, which keeps the
stories in the browser (IndexedDB, `campfires-editor`). Its live preview,
`write/play.html`, is this player with a hook at its end (`preview` in
`site.js`), given the whole story at each change; it keeps the reader's
place, and stores nothing. The publish page and the app builder read a story
from the same shelf when their address ends in `#story=ID`, and write its web
address and keys back there.

`write/page.html` is the player that *Export web page* puts a story in
(`single` in `site.js`, `asPage` in `write.js`): a zip of the story as base64,
in the script element `ownStory`. On a wide screen the phone around the player
gives its frame the page's own text, as the browser keeps a page opened from a file
out of a frame that shows another file.

*Test mode*, in the player's settings for a chat story, is how its test
readers tell the author what they think: `csNote` in `player.html` keeps
their notes in the browser and exports them as a `.json` file, and
`addJots` in `write.js` reads that file. `TestWebNotes` and `TestWriteNotes`
hold the two to one format.

## A player for your own stories only

`node scripts/storyonly.js web/player.html > index.html` writes a copy
that plays Twee, chat and ink stories and has no reader of a game's
package. With a `story.zip` beside it on a web server, it opens on that
story and offers no other ([Put it online](../docs/AUTHORS.md#put-it-online)).
`mobile/build.sh` makes the same cut for an app with a story in it.

The parts cut are marked in `player.html`: from `[GAMES` to `GAMES]`, each
in a comment on a line of its own, and any line ending `// GAMES`. A comment
from `[STORY-ONLY` to `STORY-ONLY]` holds what the cut copy has in their
place. When you add code only a game's package needs, put it between such
marks. The script stops when what is left uses something that was cut.

## A story format for Twine

`node scripts/twineformat.js web/player.html > campfire.js` writes the same
copy as a story format, so that Twine itself plays a chat story and colours
its lines. The nightly build puts it at
`https://campfires.ink/campfire.js`: give Twine that
address under *Twine → Story Formats → Add*. (For a copy of your own, use a
web server that compresses what it sends, as Twine waits two seconds for
it.) Then:

- **Editing**: bracket lines, speakers and links are coloured, and the
  buttons and menus above the passage write every kind of line there is:
  messages, choices, pictures, sounds, waits, ifs, chats, endings, bold
  words and more. A line is from whoever spoke last, and the part to write
  over is selected.
- ***Play* and *Test*** start the story afresh each time, and first list
  the lines that are perhaps misspelt. *Test* also turns *Delays* off, and
  *Test From Here* starts at the passage open. Twine has no pictures or
  sounds of the story: drop its `media` folder on the page, or use *Add
  pictures and sounds*. The browser keeps them for the next time.
- ***Publish to File*** makes one web page that plays the story, with the
  reader's place kept. Its pictures and sounds are looked for in a folder
  named `media` beside the page.
- **Style**: Twine's own *Stylesheet* is the story's `skin.css`, when it has
  no file of that name. Its *JavaScript* isn't run.

The format is plain Twine 2, and tells Twine its version (`version` in the
script): raise that when it changes, as Twine lists each version by itself.

## What to drop

Any of these, onto the drop area or through the buttons:

- the game's Android package: an `.apk`, or an `.xapk`, `.apks` or
  `.apkm` holding its split APKs (it is unpacked in the browser);
- a `.zip` of the split APKs, or a slim copy of the package;
- an `.obb` expansion file, dropped with its `.apk`;
- the game's iPhone package, an `.ipa`, or a slim copy of it (see iPhone
  packages);
- a Twee story file of your own, `.twee`, `.tw` or `.txt`: one whose
  name ends in a language, `_XX` or `.XX`, is that language's story, and
  one with none is the story in one language. It plays with the
  player's own look and rules;
- a chat story of your own (see Chat stories): its folder, a `.zip` of
  it, or its files;
- the videos of a Unity chat game, a `.zip` holding its `media` folder,
  once the game is open (see Unity chat games);
- a fan translation of a MonoGame game, a `.json` fix file
  (docs/FORMAT.md), with the game's package or once the game is open.

Drop the package itself. Of a dropped folder, only a chat story is read.

### iPhone packages

An `.ipa` is read as the Android package of the same game: the files of
its app's folder, `Payload/NAME.app/`, are taken for those in `assets/`,
`lle.js` for `engine.js`, `_jp` for `_ja`, and a Twee story's
`strings_XX.json` for its `strings_XX.xml`; a watch app inside it, and
drafts and older copies of the story, are left out. A JSON file in it can
have a comma after its last item. A 32-bit app, one whose executable has
no 64-bit code, is refused, as storyengine refuses it: `a 32-bit iPhone
app: campfire engine needs a 64-bit one`.

A Unity chat game's plays as its Android package does, with the same look
(Unity chat games).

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

What the app does only in its code is not had: labels it fills in,
panels it slides, lights it switches, its map and settings screens. Of
the code only its table of music (see App code) and what docs/FORMAT.md
says are read: its rewind points and its speakers' names, but no
speakers' colours. A game loaded before the player read that table keeps
the largest track throughout: load its package again. A font of the system, not
in the package, is replaced by the player's. A package whose layouts or
catalog are missing or can't be read plays in the player's own plain
look, with the app's fonts, music and sounds where it has them.

A scene-engine game's look is in its data files, so it is drawn from
them as an Android package's is, its atlas pages being `.png` in place
of `.pkm`.

Files are matched by name, in any folder of the package:

| File | Needed | Used for |
| --- | --- | --- |
| `engine.js` | yes | the story engine, run unmodified, its timing too (see How it plays) |
| `waypoints_XX.json` | yes, per language `XX` | the story |
| `categories_XX.json` | yes, per language | the choices (button and reply text) |
| `strings_XX.json` | no | interface lines: busy lines, ending text, rewind labels, menu labels, input prompts |
| `styles.json` | no | bubble colours, alignment, bold, upper case, avatars, name labels |
| `*.ttf`, `*.otf` | no | the story font |
| `*.mp3` (also `.ogg`, `.m4a`, `.wav`) | no | music (the large files; see Music) and sound effects (incoming and outgoing message, button tap, menu open and close, matched by name; with the app's code, only those it plays, see Sounds under App code) |
| `splash.*`, `background.*` | no | start screen and a faint chat background (with the app's look, its own; see below) |
| `waiting_cursor*.png` | no | the typing indicator (else animated dots) |
| images named by a style's `avatar` | no | avatars (else a coloured circle with an initial) |

Older games have no `engine.js`; their story is Twee, read by a port of
this repo's Go interpreter (`story/render.go`, `story/expr.go`):

| File | Needed | Used for |
| --- | --- | --- |
| `StoryData_XX.txt` | yes, per language `XX` (or `StoryData.txt` alone) | the story |
| `strings_XX.xml` | no | interface lines, as Android string resources: busy line, ending text, rewind labels, menu labels |
| `classes.dex` (and `classes2.dex`, …), `resources.arsc` | no | what the app keeps in its code (see App code) |
| `res/…`, `AndroidManifest.xml`, in the package and its split packages (`config.*.apk`) | no | the app's look (see The app's look) |

The audio, font and image files are used as above. When a package holds
another package (a watch app, say), the outer package's copy of a
file wins.

A language is offered only if it has both a waypoints and a categories
file (for a Twee game, a story file). JSON files may start with a UTF-8 byte order mark.

The files kept are stored in the browser (IndexedDB), so the page reopens
the game without dropping them again; "Load different files" in the menu
replaces them. Progress (the engine's player data and game data) is saved
in `localStorage` after every change, per game and language, so real-time
waits carry on across reloads.

With a game open in two tabs, the one opened last keeps the progress. The
other stores nothing, and once you look at it again it opens the game anew
from what was stored, and is then the one that keeps it. A tab opened
behind the one you are playing in takes nothing until you look at it.

## How it plays

- Messages appear when the engine says they are available, as the
  app's own engine times them, at every speed: its `delayForNode`
  times each node by the node itself (a line by its own length, at
  the engine's characters a second for the language), unmodified, so
  a game plays as in its app (the bot has one pace of its own for
  every story instead). Short gaps
  show a typing indicator; a scripted pause shows the strings file's
  "is busy" line and, for long waits, the time of the next message.
- Choices are buttons from the choice's category; the reply bubble shows
  the action's full text. Tap a past reply to go back and choose again.
- Text input asks for an answer and hands it to the engine.
- An ending shows the ending text with buttons to rewind to each chapter
  reached, or restart. A chapter is labelled by the strings file's value
  keyed by its own name, where there is one (as some apps look it up),
  else by `dialog_rewind_option_N` for its place in the list.
- The menu (gear) has speed (the engine's speeds; faster speeds also
  bring forward messages already on their way), rewind, language, music
  and sound (and, for a story with no app's settings, notifications),
  load different files, and reset progress. Going back to a
  chapter is locked as going back to a past choice is: for a game with
  an app's look, by the app's rule (once the story has reached an
  ending); for any other story, by its engine's own lock (a Twee story:
  once it has reached an ending; an engine that says when its game is
  over: once it is; an engine with neither: at any time).
  While locked, the chapter list is empty, past choices are not
  buttons, and the player refuses to go back. "Back to the beginning"
  and "Reset progress" stay. With the app's own settings (see *The
  app's settings*), the gear opens those, and the player's menu is a
  long press (or right click) on the gear away, or F2, or the button
  beside the phone's column when the window has room for it.

## Notifications

As the apps notify, while the page is open but hidden (another tab, or
the window minimised), an incoming line the story delivers after a
wait is shown by the browser's notifications (the Web Notifications
API), one until the page is in view again (see below); the player's own lines and an ending's row are not, nor anything
shown while the page is in view, nor the lines that came due while the
page was closed (on loading or restoring). The reminder of a question
left open, in a Twee story or a Unity one of day canvases, is notified
too.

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

- **In the mobile app** ([mobile/README.md](../mobile/README.md)) they
  come with the app closed, too, from every kind of story and game, and
  are on until turned off.
- **One at a time.** Unlike the apps, once a notification has been shown
  no other is, whatever comes in, until the page has been in view again.
  Reminders are the exception: of a question left open, or after an
  ending, each is shown when due, in place of the one before it.
- **With the page in view** a chat story notifies of a message to another
  chat than the open one, if its balloon goes away without a click. It
  stays until that chat is opened.
- **A tap** brings the page up, and in a chat story opens the message's
  chat.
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
  row (see *The app's settings*): grouped until another choice, as the
  apps start. The apps' dialogs choose between separate and grouped and
  have no "off": the browser's own setting for the page turns them off.
  A story with no such row (with an app's settings or not) has the
  player's menu's "Notifications" instead, off until turned on. Kept
  per game.
- Choosing asks for the browser's permission, from that tap (the app's
  code writing the setting when its settings open asks nothing);
  refused, or with no notifications in the browser, a toast says so and
  the story goes on.
- Once allowed, turning them on shows one at once, to try them. If the
  browser refuses to show one, a toast gives its reason.
- A phone pauses a page soon after another app is opened (Android 14 and
  later can do so after 10 seconds), and a paused page notifies of nothing. In a
  chat story a toast says so when the reader is back. The mobile app
  isn't affected: it hands its notifications to the phone ahead of time.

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

## Twee games

- The story plays as the Go engine plays it: lines, `<<choice>>` and
  plain links (two or more make a choice), `[[delay 2h|…]]` waits,
  `[[either(A, B)]]` (one of them at random), `<<set>>`, `<<if>>` (one
  left open ends with its passage), `<<silently>>`, `<<countdown 3000>>`,
  `visited()`, `either()`, `random(1, 6)` (a whole number from one to
  the other),
  `null` (read as 0), `StoryInit`, `StoryCheckpoints` (rewind points)
  and `StoryEndings`. Lines wholly in `[brackets]` are shown as system
  lines in the middle.
- As the apps that read Twee have them: a word an expression doesn't
  know is its own text (`<<set $place to garden>>`); in a set, `==`
  assigns and a name without its `$` is the variable
  (`<<set count = 2>>`); a variable never set prints as nothing
  (`<<print $name>>`), though it still counts as 0.
- Text that is wholly a number, a typed `10` say, is compared with a
  number as one (`$age gt 9`), as in Twine; two texts are compared as
  text, and `+` with a text on either side joins them.
- `<<display Name>>` (the name quoted or not) shows passage Name in its
  place, as if written there, up to 8 deep; one naming no passage shows
  nothing.
- `<<d alice>>…<<endd>>` makes its whole line alice's (that line only);
  a speaker `StorySpeakers` names is shown as a tag's speaker is, any
  other plain. `StorySettings`' `default speaker: alice` gives every
  other line with no speaker that one, unless it is wholly in brackets.
- `<<textinput $name "[[Done|Next]]">>` asks for a typed answer: the text
  before it on its line asks (shown over the answer field), the text
  after it ends the reply. The answer, cleaned (one line, no markup
  characters, at most 40 characters; an empty one is asked again), is
  kept in `$name`, shown as the reader's reply (the asking text, the
  answer, then the text after or a full stop), and the story goes on to
  Next. One in `<<silently>>`, or of a variable `StorySettings`'
  `never ask: $name, $age` lists, is left out, as if declined.
- A pause, a delay link with no passage after it (`^` and a busy line
  allowed), outside any `<<if>>` and `<<silently>>`, splits its passage
  there: what follows it plays after the wait.
- A passage header written `:: [[Name` is read as `:: Name`; one with no
  name is left out with its text. A link written `[[Go|[[Name]]` goes to
  Name.
- A link with no text, `[[|Bob_waits]]`, shows its passage's name, an
  underscore as a space.
- A `^` in a link's text splits it: the button shows the part before,
  and once picked the reply shows the part after, `[[Yes^Yes, I'll
  go.|Next]]`. In a delay, the part after is the busy line, shown in
  brackets as a line of the story: `[[delay 2h^Bob is away|Next]]`.
- Tags: `<br>` breaks the line, `<i>` (or `<em>`) the passage closes is
  italics, and any other tag it closes is bold. Such a tag, other than
  an HTML one, names the line's speaker, `<alice>…</alice>`: the line is
  shown all bold, in the speaker's colour (see App code). A speaker's
  tag opened in a line names that line's speaker over one left open
  from the lines before; closing it goes back to the earlier one, if
  still open. Tags in a link's text and its `^` reply are shown the same
  way, never as written.
- A `[[` with no `]]` on its line, a link broken by a typo, is left out
  with the text after it on that line (a macro after it still runs);
  with a doubled opener, `[[[[Go|A]]`, the link starts at the last one.
- End markers: a line that is only the words game over (written as one
  word, or joined by an underscore), or as Korean writes them, case,
  tags, bold, italics and the spaces between words aside, as the apps'
  code has it, or one of the story's `StoryEndMarker`
  lines, is never shown. The story ends at its passage, unless a link
  before it there is taken, which plays on; a link after it is never
  taken.
- The rules storyengine reads from the story's special passages
  (docs/FORMAT.md) apply as there: `StorySpeakers` makes only
  the tags it names speakers', each line starting with its speaker's
  name ("Alice: …"); `StorySettings` with `choices: joined` makes only
  links joined by `|` on one line a choice, any other link going
  straight on, the first one taken winning; the passage then plays
  only up to the end of its first line with a link outside any `<<if>>`.
  Where the app's code has
  its own rule for these two, speakers and joined choices (see App
  code), the app's is used. The story's other special passages apply
  as usual: `StoryEndings` (a passage named there ends the story, its
  links not taken) and `StoryCheckpoints`.
- Speeds, for an app's Twee (its pace or speakers read from its code,
  see App code): as the app. The app adds, after each line, a time
  worked from that line's length (UTF-16 units) to the time it posts
  the next at, of one of two forms its code tells apart (App code,
  Pace): 1 s + 4 s per 120 characters, 1.5 s after a pick and none at
  the start; or 2 s + 4 s per 120 characters, 2.5 s after a pick and
  1 s at the start. The per-character part is three times that in
  Japanese where the code tests for it. A delay starts when the app
  has reached its time (its busy line posted then) and the line after
  it comes as it ends; a choice's row comes 1 s + 1 s per whole 30
  characters of the line before. In the second form `<<slow>>` and
  `<<fast>>` make the time after their line three times or a third as
  long. Fast is 1 s a line and 3 s a delay; the second form also has
  Superfast, 0.1 s each. The story's `pace:` changes nothing here: the
  app's own pace wins. The typing row shows for a line due within 15
  s, as the app's spinner.
- Speeds, for a Twee story with no app: Normal waits as the bot does,
  so an author sees the same timing in both: a line comes once the
  line before it is read, its own length aside, at `StorySettings`'
  `pace:` if it gives one, else 2 s + 1/30 s (33.3 ms) a character of
  the line before (a Chinese or Japanese character 100 ms, a Korean
  syllable two characters' time), with no most, the first after a
  choice 2 s; `<<slow>>` and `<<fast>>` scale it by 3 and 1/3. A delay
  starts once the line before it is read, and the line after it comes
  as it ends; Fast waits a second per minute written (30 seconds at
  most); Instant does not wait. A wait of 30 seconds or more shows the busy line
  (`StoryBusy`, or `StoryBusyLong` for a wait written as an hour or more if
  there is one; else the strings file's "is busy" line, if it has one
  character's only); `StorySettings`' `busy: every delay` shows it at
  every wait. A question left open an hour shows `StoryWaiting` below
  it, and again at 23 hours. In both, `_speaker` is the speaker of the last line before.
- Lists: `<<set $seen to []>>`, `[1, 2]`, `$seen[0]` (nothing when out
  of range), and in a set `$seen.unshift($x)` or `$seen.push($x)` (a new
  list each time). A list prints as `[a, b]`, is true when it has items,
  and equals only a list with the same items. `$name.toLowerCase()` and
  `.toUpperCase()` work on text.
- `previous()` is the passage played before the current one (the parts
  of a passage split at a pause count as that passage); it is kept with
  the progress and its rewind points.
- A word opened with a typographic quote mark is read, as the apps read
  it, up to the next space, `>` or `)`, quote marks and all, as text.
  An `either(…)` the reader can't parse as an expression picks one of
  its items split at commas (plain quotes taken off, empty items at its
  end left out).
- An expression the player can't read never stops the story: a `<<set>>`
  with one is skipped, an `<<if>>` or `<<elseif>>` is false, and a
  `<<print>>` shows nothing. Each is noted once as a warning in the
  browser's console.
- `<<slow>>` and `<<fast>>`, each on a line of its own, until
  `<<endslow>>` or `<<endfast>>`: the lines between take three times, or
  a third of, their own time (the gap before each line, not the waits
  written in links). At Fast and Instant they change nothing.
- Music: these games have no `music_start`. The app's music table, if
  its code has one, picks the track (see App code); else the largest
  music track loops from the start. The music setting and pausing rules
  are as above.
- Tap a past reply to choose again; the story is replayed to that point
  with the same random draws. A language change replays the choices made
  in the new language's story.
- An ending offers the rewind points reached, and a restart.

## Chat stories

A Twee file, or an ink story exported to JSON, with a line that opens a chat
(`[chat Alice]`) plays as a chat app, by the rules of
[the chat format](../docs/FORMAT.md#the-chat-format). For writing one, see
[Write a chat story](../docs/AUTHORS.md). `testdata/between-floors` is a
full example: drop that folder on the page.

- **Files:** a story is one Twee or ink file and its `media` folder
  (pictures, voice messages, music, videos, fonts). Drop the folder, a
  `.zip` of it, or the files themselves. Of a folder,
  media is read from its `media` folder and the folders in it, whatever the case
  of the names, and `skin.css` from either. With several stories the player
  asks which one, and with several languages, which language, once; a page or
  app made with its own story takes the reader's own instead, where it has it.
  *Language* in the settings changes it at any time, the story and the
  player's own words together, and the reader's place is kept.
  Translation files and media can also be dropped later, on
  the story that is open.
- **Slips.** As a story is dropped, a note lists lines that are perhaps
  misspelt, with a suggestion for each, an `[if …]` with no `[end if]`, and a
  story with no line that opens a chat. A web page from Twine or an `.ink`
  file isn't read, and the note says what to export instead. A page or app
  made with its own story shows none of this to its readers.
- **Time is real.** Waits go on while the page is closed, and a reload
  goes on from the same place. There is no button to skip a wait. With
  *Delays* off in the settings, none is over 5 seconds.
  `show countdown: on` in the story shows how long a wait has left, and
  `show time away: on` how long the reader was gone.
- **Answers:** a choice can be tapped or typed in the reader's own words.
  On a keyboard, the key A picks the first, B the second and so on,
  though no letters are shown. Words that fit no single choice are not posted:
  a line only the reader sees asks again.
- **Profiles:** a tap on a picture, in a chat's header or beside a
  message, opens that person's: the picture, the name and the bio the
  story has given them so far (`[profile Alice alice.png: …]`); a group's has its
  members. A tap on the name in the header still lists the chat's people
  and pictures. A picture, a profile's or one sent, opens full screen and
  can be looked at closer: two fingers, a double tap, the wheel, or `+`,
  `-` and the arrow keys. The button at the top left, Escape and the
  device's back button go back a step at a time.
- **Going back** is offered at an ending only: to the days and
  checkpoints passed, or to the start.
- **Errors** in a story, for instance a link whose passage is missing,
  are told and are no ending. After an answer, the question can be
  answered again; after a wait, the play stops there, offers the ways
  back an ending has, and tries again on a reload.
- **Reminders** of an open question come at the story's times, 1 and 24
  hours if it gives none, as a line in the chat, and as a notification if
  those are on.
- **Music** fades from one piece to the next, pauses while the page is
  hidden, and starts at the first tap where the browser wants one. After a
  reload, a piece that plays once starts again if it hadn't ended.
- **Sound effects** (`[sound door.mp3]`) play once over the music, up to
  three at a time, as the story gets to them: none is played late, after a
  reload or time away. One that is playing pauses while the page is hidden.
  *Sound* in the settings turns them off. A browser plays none before the
  first tap on the page.
- **Settings** open with the gear over the list of chats: *Sound*,
  *Music* (only in a story that has some), *Notifications*, *Message
  sounds*, *Delays*, *Night mode* and *Theme*.
- **Night mode** is *Auto* at first: dark or light as the story's own `mode`
  has it, which can go by its clock, or else as the device has it. *On* and
  *Off* keep every story dark or light. A story that locks its skin and sets a
  `mode` doesn't offer it.
- **A message makes no sound** when it comes, nor does its notification,
  until the reader turns *Message sounds* on. A story with a `message
  sound` of its own starts with it on; without one, it is a short chime.
- **Skins:** *Default*, ten themes of our own (*Bubblegum*, *Paper*,
  *Wildflower*, *Night garden*, *Neon*, *Terminal*, *Riot*, *Brick*,
  *Orbit* and *Walnut*), eight inspired by chat apps people know
  (*uMessage*, *Whazzup*, *Bookface*, *InstaSham*, *WeGossip*,
  *Crapchat*, *Telegrim* and *Xitter*), each with a layout and a doodle
  of its own, and the story's own, if its
  settings or a `skin.css` in its folder or `media` make one
  ([A skin](../docs/FORMAT.md#a-skin)); a story starts
  with its own. What the reader picks is kept. A story
  can [lock its skin](../docs/FORMAT.md#lock-the-skin): *Theme* isn't in the settings then. The
  [style sheet](../docs/FORMAT.md#a-style-sheet) reaches the chats
  only and loads nothing from elsewhere; with one, the gear is then outside them, at
  the top right.
- **If the story file changes** while it is being played, the play goes on
  from the last place the new file still has.
- **Not played:** `StoryExtras` and `StoryAfterEnd`, and of ink what
  storyengine doesn't play.

**The player's own words** follow the story's language: English, German,
French, Spanish (one for both), Italian, Portuguese, Dutch, Polish,
Swedish, Turkish, Russian, Ukrainian, Japanese, Korean and Chinese; any
other gets English. They are the same as the bots' where both say a thing.
The start screen, errors in loading a story and notes to its author stay
in English. So do typed answers' little words ("not", "the"): the player
knows only the English ones, as storyengine does.

**Third party components**, the last line of the settings panel in every
game that opens it, lists what of others' work is in the page. A new one
is one line in `THIRD_PARTY`, with its licence in a block of the page.
Those whose block isn't there (the mobile app's) aren't listed.

The looks' fonts are in the page, Latin letters only: Figtree, Bricolage
Grotesque and Inter. [OFL.txt](OFL.txt) has their authors and licence,
and the page carries the same text, so it can be passed on alone.
Other letters use the device's font.

Playing ink stories is a port of ink's own runtime, under the MIT
licence. [Its notice](../internal/ink/LICENSE) is in the page too.

**In the code**, these parts lie together near the end of the page's
script: `INKPLAY` (ink), `CHATWORDS` (the player's words, one table: a test
checks each language has them all), `CHATS` (the story, no page needed), `PANEL` (the
settings panel, which any game can open with rows of its own), `LOOKS` and
`chatSkinRead`, `skinSheet` (a story's style sheet, made safe), `CHATLOOK` (the screens, drawn from a small model any game
can give) and `CS` (files, time, saving).

## App code

A Twee game's app keeps some of the game's rules in its compiled code.
When the package has it (`classes*.dex` with its `resources.arsc`), the
player reads it once, as the files are loaded, and keeps what it found
(a small `app-code.json` among the stored files, not the code itself).
Nothing is looked up by a game's names: each rule is found by the shape
of the code that holds it, and used only where it fits the story.

- **Music table.** A method that puts constant strings into a map, each
  with a raw resource id (`const-string`, `const`, `Integer.valueOf`,
  `put`). The resource table turns each id into its `res/raw` file. The
  table used is the one most of whose keys are passages. Its first key
  is the default track, unless the class's static initialiser stores a
  constant string that is one of its keys in a static field: that key's
  track is then the default. As in the app:
  - when a passage that is a key is played, its track starts. Playing
    happens when a choice is made, for everything up to the next choice,
    so the track changes then, before that passage's lines are due;
  - the track fades out and the new one in, two seconds each, and loops;
  - after a rewind, a reload or a language change, the track is the one
    of the latest passage that is a key, among the lines so far (those
    still on their way included), else the default.
  Without a table the largest track loops throughout.
- **An iPhone app's music table** is found in its 64-bit code and used
  the same way: either a dictionary the code builds of constant strings,
  each with the name of a music file, or, in an app written in Swift, a
  table in its data of passages, each with a number that counts the names
  of its music files in the order they are kept. The first of those names
  is then taken for the default track.
- **Choices.** A constant string that is a regular expression of two
  links joined by `\|`: the app makes a choice only of links joined by
  `|`, as `StorySettings`' `choices: joined` (above). A look or code
  stored by an older player keeps the old rule (two or more plain links
  make a choice) until the package is loaded again.
- **Speakers.** Used only if one of their names is a speaker's tag or
  `<<d>>` speaker in the story. A method whose `packed-switch` cases each return a
  colour (`"#rrggbb"`), with the fall-through the default colour, and a
  `String[]` of the same size filled in its class's static initialiser:
  the speaker names, in case order. A case may also load its colour
  string and jump to a return shared by the cases. With more than one
  such method (one for each kind of device, say), the one used is the
  one reached, within four calls, from a method that lays out rows
  (one calling `LayoutInflater.inflate`), else the first. A line with a speaker's tag is all
  bold in that colour, other story lines in the default colour; lines in
  brackets keep the player's system style. A speaker the code doesn't
  name gets a colour of the player's own. These speakers are used over
  the story's own `StorySpeakers`, and no name is shown before a line, as
  in the app. With speakers found, the
  pacing is the app's too: a line follows the one before after 1 s, plus
  4 s per 120 characters of it (three times that in Japanese), plus
  1 s; a choice 1 s, plus 1 s per whole 30 characters of its question;
  the first line 2.5 s after a choice; any wait without its own busy
  line shows the strings file's one. Fast: a second each, waits 3 s.
  Choice buttons are bold, except in Russian. An ending is a button
  labelled with the strings file's `display_system_message`, which opens
  `dialog_game_over`, with `dialog_rewind_story` leading to the rewind
  points.
- **Rewind points.** A `String[]` of constant strings filled in the
  method that also loads `dialog_rewind_option_1`. Its passages are
  offered once a line from them has been shown, labelled
  `dialog_rewind_option_N` by their place in that list (`_1` the start,
  `_2` the list's first). Rewinding keeps the lines up to the point's
  first choice and asks it again.
- **Macros in code.** A field holding a `Pattern` of `<<word (.+?)>>`,
  read by a method that takes its group through `Integer.parseInt` and
  gives it to a method of its own class taking an `int`: the story's
  `<<word 5>>` runs that method (an argument that is not a whole number
  is read as an expression). It runs in a small interpreter of the
  code: whole and floating-point numbers, wide ones included, `Math`,
  `Integer` and `String` calls, and the story's variables, read through
  a call given one `"$name"` string and written through the map the
  code gets them from. It stops after 10,000 steps; what it writes is
  kept only when it runs to its end. A macro the code doesn't define is
  still left out, as before.
- **Picture rows.** A method that lays out a row, takes a constant
  marker out of the line (`String.replace` with `""`), calls a method of
  its class returning an `Integer` and gives that to
  `setImageResource`, in a class that tests lines for the marker with
  `contains`: a line with the marker shows, as that row's layout has
  it (size, gravity, margins, the text's style), the picture the method
  returns for the story's variables (run in the same interpreter), then
  the rest of the line. A line with no picture shows its text alone; a
  line with nothing else shows the picture alone and sends no
  notification. The row sounds with the first sound the method names
  after the picture, if the code plays it.
- **Text alignment.** When a row's text layout is inflated and a
  `setGravity` constant follows before the next inflate or jump, story
  lines take that alignment (17: centred).
- **Pace.** A method that takes a `String`'s length as a double and
  divides by a constant 120 (a time per 120 characters). Its first
  double constant of more than 1 and less than 10, other than the 4
  s per 120 characters, is the wait after a pick it starts from: 1.5
  s in the apps of the first form, 2.5 s in those of the second (see
  Speeds, How it plays). A `"ja"` it loads makes the per-character part
  three times as long in Japanese, a 0.1 s constant gives the app its
  Superfast speed, and a `<<slow>>` it loads its `<<slow>>` and
  `<<fast>>`. Where two methods give different paces none is kept; a
  game whose speakers were read but not its pace plays at the second
  form's.
- **Sounds.** (Also for an `engine.js` game read with its look.) Only
  the `res/raw` sounds the code plays: each one whose id, `R.raw` field
  or name reaches the call that plays sounds (the settings' sound call,
  see *The app's settings*, else the call most methods give a sound),
  followed forward through each method's registers and joined where
  its branches meet (a jump back included: a tail the branches share
  hears each branch's sound). A sound the code only loads, or never names, is
  never played. The tap is the played sound that the most click
  listeners play (an `onClick`, or a handler taking one `View`). The
  first incoming-message sound by name is for a message (a Twee game's
  ending too), the last, if another, for a new choice; with none of
  its own, a choice sounds as a message, and so does every line,
  whichever side it is on. A sound named for a lost connection, if
  played, is for its own line: a line whose text, trimmed and in any
  case, equals the strings-file value of a string the code loads just
  before naming that sound, in a method that also compares strings (of
  the four nearest strings, the first with a value). Other rows shown
  with it still sound as they would, a choice among them. With a Twee
  game's app code, a busy line sounds as a message, once per wait (the
  app adds it as a row); only when the code plays a lost-connection
  sound but names no line for it does that sound mark the busy line.
  An `engine.js` game's busy line is silent. At the fastest reading
  speed a busy line is silent too.
  - A choice made plays only what its listener plays (the tap, in most
    apps): the app sounds a row only when its place is first laid out,
    and the choice made takes the place of the choices already shown.
    A typed answer plays nothing, as the code's listeners for it play
    nothing.
  - Sounds play at the volume the code gives the sound pool's `play`
    (1.0 in the apps seen), else 0.8.
  - When a click listener that plays the tap also dismisses a dialog,
    the buttons of the player's own dialogs (the ending, the rewind
    points, going back to a choice, starting again) play the tap too.
    A button that only closes one (*Close*, *Cancel*) taps only when
    the app's own close does: a click listener that dismisses and
    calls none of the app's interfaces, made in the same method as a
    listener that plays a sound, calls one of them (the dialog's
    answer) and dismisses, and that plays the tap.
  - While the page is hidden, or a screen of the app covers the story
    (see *Screens a button opens*), rows that come play no sound; when
    the story shows again, they sound once, as the app lays them out
    then: a choice's own sound if a choice came, else a message's. The
    settings and dialogs do not cover it. The music follows its own
    rules (see *Music*).
  - Game files stored by an older player keep its choice of sounds
    (by name, among those the code names for a Twee game) until the
    package is loaded again; a choice made and a typed answer are
    silent for them too. A package whose code takes more than 5
    seconds to read for its sounds is treated the same way: the
    reading stops, and nothing of it is kept.

## The app's look

A game's package also says how its story screen looks. When the
dropped package has its compiled resources (an `.apk`, or a `.zip` or
`.xapk` of it with its split packages), the player reads them once, as
the files are loaded, and draws the story the app's way. It keeps what
it found in `app-code.json`, and the pictures it uses as `skin~N` files.
A Twee game's look is of the first kind below (a Twee game's package
is never read for the second kind); an `engine.js` game's is used only
if it is of the second or third kind (see A look of the second
kind, A look of the third kind). Without such resources, or when the pictures are not all there
(a package without its density split, say), the player's own chat
look is used.

Everything is found by structure and by Android's own names, never by a
game's:

- **Resources.** The resource tables of the package and of its split
  packages (the same package name) are merged; for each resource the
  entry a phone in portrait would use is taken (no tablet, landscape,
  watch or TV variants; the density nearest a phone's, and its pictures
  sized by their density). Where a language has resources of its own,
  the default ones are taken (the look is read once for all languages).
  Layouts, drawables and the manifest are compiled XML, read in the
  browser; 9-patch pictures are drawn by the stretch areas and padding
  in their `npTc` chunk, each at its box's size in device pixels, so
  that no seams show where its parts meet; the frame too. A box over 16
  megapixels (past a 5K screen) is drawn smaller and stretched to fit. A picture that can't be read
  is left out, and the rest of the look is still used.
- **The story screen** is the layout with a `ListView` that stacks from
  the bottom: its margins and padding place the story. A picture after
  it covering the whole screen (both sizes `match_parent`, stretched by
  `scaleType` `fitXY` or being a 9-patch) is the frame, drawn over the
  story. A panel after it at the bottom whose
  first part holds an image button is the menu: only that part shows,
  at the bottom in the middle, and it opens the app's panel (see *The
  app's settings*), else the player's menu.
  Pictures after the list with an `onClick` (an `ImageView`, or the
  only child of a box with one) are buttons on the frame, if they are
  not `gone`, the code defines a method of that name taking a `View`,
  and the code doesn't only ever hide them (`setVisibility` on their
  id, or on the field it was stored in). Each is drawn at its view's
  size, in its box's padding, in the corner its `layout_gravity`
  names, over the frame. One whose method opens a dialog (makes a
  `Dialog`, or inflates a layout) opens the app's settings (see *The
  app's settings*), else the player's menu, with the tap sound; one
  whose method starts an `Activity` of the app's own (see *Screens a
  button opens*, below) opens that screen; the others are only drawn. Without either, a small menu button sits in the top corner.
- **Lights on the frame.** A group after the list made only of plain
  pictures (no `onClick`) is laid out by its `RelativeLayout` rules
  over the whole screen: margins (negative ones too), the parent's
  right or bottom edge, its centre, and `layout_above` / `layout_below`
  another picture (with both, a box spanning the gap, the picture
  centred in it, as `fitCenter`), turned by `rotation`. The code's other
  picture for them (the one it sets on the same ids with
  `setImageDrawable` or `setImageResource`) is shown while a choice of
  two or more waits, the layout's at all other times.
- **The rows** are the layouts the list's adapter inflates (the method
  that inflates the most layouts, or that also loads a font), told
  apart by what they hold: a text view (a line of the story), two or
  more buttons (a choice), a single button (the ending; of two, the one
  whose button looks different when pressed, the other showing a choice
  made; for three such rows, see Lines the code styles itself), an
  animation (the typing row: its frames fitted into its view's box by
  its `scaleType`, then scaled by `scaleX` and `scaleY`). Each is drawn
  with its
  layout's height, margins, padding, gravity, text size and colour, its
  background (a 9-patch drawn by its stretch areas) and, for buttons,
  the pictures of its selector's states, with the pictures beside them
  (`layout_weight`, mirrored by `scaleX`; as on Android, a button's
  padding is inside its share of the row). Pictures stacked above or
  below a row of buttons in its layout (an `ImageView`'s `src`, not
  `gone`) are drawn there as rules, at their view's size (the picture's
  for `wrap_content`), placed by its `scaleType`, and scroll with the
  story; the margins of the part holding the buttons are kept. Lines
  are spaced by the font's ascent and descent, as on Android (no line
  gap). A button's label also has Android's font padding (the font's
  bounding box past its ascent and descent, from its `head` and `hhea`
  tables, unless the layout turns `includeFontPadding` off), and a
  button whose row has no height of its own is at least 48 dp tall
  (Android's, or the layout's `minHeight`) and as tall as its picture.
- **The typing row** shows when the next line is due within the time
  the code compares just before loading the marker string its adapter's
  class tests rows for (15 s without one), whatever comes next. A look
  stored by an older player (before it read corners, lights and this
  limit) keeps the old rule until the package is loaded again.
- **Choices** are a row of their buttons in the story. Once one is
  picked, the row stays, drawn with the selector the code sets after a
  pick: the chosen button selected, the others not. If the app shows
  only the choice made (a single-button row), that is drawn instead.
  As in these apps, past choices are locked until the story first
  reaches an ending: their buttons still look pressed when tapped, but
  do nothing (a choice made is disabled; a tooltip says why). From then
  on, kept with the progress (through reloads, rewinds, restarts and
  language changes), tapping one plays the tap sound and asks `dialog_rewind_time` (`dialog_no`,
  `dialog_yes`) before going back to it; a picture laid over the
  choice-made row and hidden in its layout (in a `FrameLayout` with the
  button) is shown on it then. Choices missing from the loaded files
  are reported, as without the look.
- **Colours and font.** The adapter's colours are the ones its code makes
  from constants (`Color.rgb`): the one after a check for `[` or `]` for
  lines in brackets (centred), the one after a closing tag for lines
  with that tag, the last for other lines; else the text view's colour.
  A text colour the adapter sets (`setTextColor` of a colour made from
  constants, directly or through a field its class stored it in, or of
  an opaque colour constant) is
  that of the row it inflated last before it: so a choice made can have
  a colour of its own, else it has the story's.
  The font is the one the adapter loads from the package's fonts (its
  bold too, if there is one), the text size the strings file's phone
  font size (a name ending `font_size`), else the layout's. A button's
  text colour that would be hard to read on its picture gives way to
  black or white.
- **Background and splash.** The story's background is the bitmap of a
  layer list the code sets as a background (stretched, tiled or
  centred, as the bitmap says), else a drawable called `background`,
  else the app theme's window background. The launcher's theme's window
  background is the splash, shown on the start screen only.
- **Size.** The look is laid out in dp for a phone 411 dp wide: the
  story is a phone-shaped column as tall as the window (on a narrow
  window, as wide as it), centred, and everything scales with it. New
  rows fade in, as in the app.

### Lines the code styles itself

In some Twee apps the adapter styles each line by its own tests. When
its code has that shape, the player reads it, and these rules apply on
top of the ones above:

- **The tests.** After the adapter tests that a line starts with `[`
  and ends with `]`, the branch it runs for such a line gives the
  bracketed lines' style. Then comes a chain of branches, each opened by
  comparing the line's speaker (case aside) with a constant name, each
  ending at a jump. A branch gives that speaker's text colour (a
  `Color.parseColor` of a constant, set with `setTextColor`), its font
  (`setTypeface` of a field the adapter's class fills, in its
  constructor, with `Typeface.createFromAsset` of a font in the
  package), its gravity (`setGravity`) and its margins (a `setMargins`
  call with constant arguments, in device pixels, laid out here at 3.5
  device pixels per dp, the phone the look is drawn for). The branch
  after the chain gives every other speaker's style. What the code sets
  before the tests (font, margins, gravity) holds where a branch sets
  nothing. No speaker's name is shown, and nothing is made bold.
- **Runs.** A line is the last of its speaker's run unless the next row
  is a line of the same speaker (rows that show nothing aside; the
  typing row counts as another row). A branch's picture and margin set
  only under a test are those of the run's last line; the other lines
  get the picture the chain loads with no test, and that margin as 0.
  A line is redrawn when the next one arrives. A line's speaker here is
  the one the story names for it; a line with none, a bracketed one
  too, is in the run of the story's default speaker (`StorySettings`),
  as the app's code gives every line its default speaker unless one is
  named.
- **Text as Android lays it out.** Each font the code sets on lines is
  spaced by its ascent and descent (`hhea`) alone, each rounded to whole
  pixels of that phone at the text size; and on lines and the rows'
  buttons, each character's advance (`hmtx`, through `cmap`) is rounded
  to whole pixels the same way, the difference over a text spread as
  letter spacing, so lines fill and break about as in the app.
- **The picture behind a line** is the one the branch sets on the
  `ImageView` aligned to the text view's top and bottom (a 9-patch drawn
  over the whole text view, padding included); a branch that sets an
  Android colour (transparent) has none.
- **The rows.** The rows also include the layouts the adapter loads as
  constants. A single button with a picture aligned to its top and
  bottom in the same `RelativeLayout` has that picture as its own (and
  its gravity), never a rail. The row asking for a typed answer is the
  layout inflated just before the code loads a pattern containing
  `<<textinput`: it shows the text that asks, then the last string the
  code loads after the pattern (the one before that when nothing asks).
  A tap on it asks for the answer, without a sound. Of the other
  single-button rows, the ending's is the one whose button has its own
  `android:background`, not a picture aligned behind it; the other is
  the choice made, shown as soon as the choice is made, with no fade or
  sound. A row whose layout the code loads as a constant just before it
  inflates the lines' layout (one inflated through the same register)
  takes the colour the code sets after the speakers' chain, before the
  next layout is inflated; other rows keep their layout's colour unless
  the code sets one after inflating them.
- **The choices.** A box aligned to the buttons' box by `layout_alignTop`
  and `layout_alignBottom` holds pictures drawn behind the buttons: each
  takes its weight's share of the width, from the box's top margin down
  to the bottom, stretched as a 9-patch. The buttons' box keeps its
  margins, and each button its own margins and padding. The text colour
  is the one the code sets with `Color.parseColor` after inflating the
  row.
- **A choice tapped.** When one of the adapter's own listener classes
  fades a view out (`ViewPropertyAnimator.alpha(0)`) for a time it sets
  (a constant, or a field the class sets to one constant or another: the
  longest, the shortest at the fastest speed), a tap plays only the raw
  sound that listener loads, the choices fade out for that time, and
  then the choice is made. At the fastest speed, as the app's fast mode,
  new rows also come with no fade-in and no sound. Rows fade in, and the
  choices out, on an ease-in-out curve, as Android's default one.
- **Stacking.** If the app's own code (the adapter's package) calls
  `setStackFromBottom(false)`, rows stack from the list's top while
  there are fewer than fit; once they overflow, the newest stays in
  view.
- **Buttons on the frame** that the code hides (`gone`) and shows again
  by a test just after loading a constant string, one naming a passage
  of the story, stay hidden until the story has played that passage.

### Screens a button opens

A button on the frame whose method makes an `Intent` naming a class
(`const-class` passed to `Intent(Context, Class)`) and then starts it
opens that screen, when the class is an `<activity>` the manifest
declares and its `onCreate` calls `setContentView` with a constant
layout. Only the class the button's own method names counts: one the
screen itself starts (an app's way back to its start screen when its
data isn't loaded) does not. The button is a real button, labelled by
its `contentDescription`, and keeps its hiding until a passage.

- **What is kept, at load.** The screen's layout (the phone one, as for
  the rest of the look) as a tree of views, and its class's code,
  decoded. Its pictures: those of its image views, the drawables its
  code names by id, and, when its code looks pictures up by name
  (`Resources.getIdentifier`), the drawables whose names start with a
  string its code loads. Each picture is kept for every language the
  story has (the language's own resource, else the one with no
  language). A picture that is the same file in two languages is kept
  once. The pictures are read when the game loads and shown only when
  the screen first opens.
- **Drawn.** Over the whole phone, above everything, on black. A
  `FrameLayout` stacks its children in one cell, each placed by its
  `layout_gravity` (`match_parent` filling it), and so does any other
  view group (a `RelativeLayout` or `ConstraintLayout` loses its
  relative rules); a `LinearLayout` puts
  them in a row or a column, sharing what is left by `layout_weight`;
  margins (negative ones too) and padding as written. An `ImageView`'s
  picture is fitted by its `scaleType` (`fitCenter` when it has none);
  a `TextView` has its size, colour and gravity; a background is a
  colour, a picture, or a bitmap with `tileMode` repeated pixel for
  pixel. Text uses the font the code sets on it, else the system's.
- **What the code sets, as it opens.** The class's `onCreate` and then
  its `onResume` are run by a small interpreter of their instructions,
  on the story's variables at that moment, from each method's start
  (so a value a register keeps from an earlier, unrelated use is still
  there, as on the phone). Calls are modelled by their names and
  shapes, never by the app's own names. A call taking one `"$name"`
  string reads that story variable as text, as the app's engine keeps a
  bare word. The player keeps the bare words `null` and `false`, and the
  number 0, all as 0: each reads as the text `null` here, and `true` as
  `1`. A variable never set is Java's null. Then:
  `String.hashCode` and `equals` as Java's, so a `switch` on a string
  works; `HashMap` `put` and `get`; `StringBuilder` `append` and
  `toString`; `findViewById`; `getIdentifier` (the resource of that
  name and type, else 0); any call returning a `Bitmap` or a `Drawable`
  given a resource id is that picture; `setImageResource`,
  `setImageBitmap`, `setImageDrawable` (0, null or one of Android's own
  colours: no picture), `setText`, `setTypeface` of a font made by
  `createFromAsset`, and `setVisibility` on a view; a call taking one
  string that is a key of the story's strings file, and returning a
  string, is that string. Any other call gives a value not known; a
  test or switch on one is followed both ways, and a way that calls
  `finish` or starts another screen is left. The first way through
  both methods is what is drawn; when none is found within its limits
  (64 ways, 20,000 instructions), the layout is drawn as written.
  Instructions not modelled (arithmetic, array reads, comparisons) leave
  the register they write not known; a `throw` ends its way. Calls into
  the screen's own other methods are not followed, so a screen that does
  its work in a helper method is drawn as its layout.
- **Taps.** As on Android, only views with a click listener take a tap:
  one whose listener (an inner class of the screen that it makes, whose
  `onClick` calls `finish`) closes the screen, as do Escape and the
  browser's Back. Such a view is a button for the keyboard, labelled by
  its `contentDescription` (else "Back"). When no such view is found (a
  listener that is the screen itself, or a lambda, is not recognised), a
  tap anywhere closes it, and a hidden "Back" button serves the
  keyboard. Focus goes back to the button that opened it. Opening and
  closing play the player's tap sound (the app's button tap, which these
  apps play there); the music plays on, and the story's rows that come
  meanwhile sound when it closes (see *Sounds*, under *App code*).
- **Transition.** When the button's method asks for Android's own fade
  (`overridePendingTransition` with `android.R.anim.fade_in` and
  `fade_out`), the screen fades in, and fades out when the screen's
  `onBackPressed` or closing listener asks for it, with Android's
  durations and curves for those (500 ms decelerating in, 400 ms
  accelerating out). Other transitions are not drawn, and none when the
  browser asks for reduced motion.
- **Not drawn:** the phone's status bar and display cutout (the app
  hides the status bar; the player's screen starts at the top of its
  frame), transitions other than the fade, and a tablet's layout. A button the
  code hides keeps the box around it tappable in some apps; the player's
  hidden button is not.

### The app's settings

The app's own settings are drawn and run from its package, as it has
them: the dialog the menu button (or gear) opens, or the panel the grip
at the bottom slides up. All of it is found by the rules below and read
when the game loads; nothing of a game is written into the player, and
the texts (the credits among them) are the package's own, in full.

- **Where they are.** For a button on the frame whose method opens a
  dialog, that method (of the activity with it; if several have it, the
  one whose `onCreate` sets the story's layout). For the grip, the panel's layout (the menu, as
  above) and the activity whose `onCreate` sets the story's layout as
  its content: its constructor, `onCreate`, and the listener `onCreate`
  sets on the grip. From there the code is followed into the class's
  other methods, its inner classes, the dialog classes it shows (a
  class with `onCreateDialog`) and their view bindings (a class's own
  static `inflate`, or the `$$ViewBinder` class ButterKnife makes for
  one, which gives it its views and listeners), but not into Android's,
  Java's or other libraries'. A dialog none of whose buttons has a
  listener found this way is not opened: the player's own menu is.
  Kept with it: the layouts, pictures (for each language), strings (for
  each language), colours and sounds its code names by id, the
  window style each dialog is made with (its background, whether it
  floats, is full screen, dims what is behind it, or has no
  animation), and the call that plays a sound (the one most often given
  a sound's id).
- **Running it.** A small interpreter runs the kept methods, taking a
  single path through each: a value it can't know (a phone service's
  answer, say) reads as Java's default (0, false or null), and a branch
  goes the way that default sends it. Calls are modelled by their names and shapes:
  - views: `findViewById` (and a binding's lookup) on an inflated
    layout, and what the code sets on a view (text, a string resource,
    text size, typeface and bold, colour, background, picture,
    visibility, selected, enabled, tag, progress, its listeners);
    `getTop` and `getHeight` as drawn; `animate().translationY`;
    pre-draw listeners;
  - dialogs: a `Dialog` with a layout as its content and its style,
    `setCanceledOnTouchOutside`, `setCancelable`, its window's
    background and `setLayout`, `show`, `dismiss` and `cancel`, its
    cancel and dismiss listeners; a dialog class shown with `show`
    (its `onCreateDialog`, its `onCancel` and `onDismiss`);
  - Java's strings, number boxes, `Math`, `StringBuilder`, maps, lists
    and their iterators, the first value of a `Pair`, `Color`,
    `Typeface.createFromAsset`, `currentTimeMillis`; `getPackageName`
    is the app's own id, from its manifest; an `Intent` to view an
    address (its action `ACTION_VIEW`, or none given; the address from
    `setData` or what it was made with, after `Uri.parse`) with
    `startActivity` is a link;
  - a call taking one string that is a key of the story's strings, and
    returning a string, is that string (else the phone one of the keys
    ending in it); a call taking one `"$name"` string reads the story's
    variable;
  - the app's other code, by what it takes and returns: a call returning
    a boolean or a number reads a setting, named by the call's name
    without its `get`, `set`, `read`, `write`, `is`, `has`, `load`,
    `save` or `put` and the strings it is given; the matching call given
    a value writes it (kept per game in this browser). A call given a
    language the story has changes the language; one given the name of
    one of the engine's speeds changes the speed; other calls on the
    object that plays the sounds are skipped. A sound the run plays is
    heard only if the sound setting is on at that point of the run: a
    listener that taps and then turns sound off is heard, one that taps
    and then turns it on is not.
- **What the settings mean**, found when they first open, by running
  the rows' listeners (and the choices of the dialogs they show) without
  drawing or changing anything:
  - a row whose listener reads a setting and writes the other value is a
    toggle. Of the toggles shown, the one that calls the sound object
    by a name of music (else the first that calls it) is **music**,
    another that shows no dialog is **sound**: they are the player's
    music and sound settings;
  - the row whose listener, or a confirmation it shows, changes the
    speed, or a toggle that shows a confirmation, is **fast mode**: on
    is the engine's second speed, off its first;
  - the setting the slider's listener writes when let go is the
    **text size** of the story, in sp: the story's text takes it at
    once and keeps it over a reload (a value outside 6 to 48 sp is not
    taken as a size, and the story keeps its own);
  - a setting the dialog reads that no row writes, and that shows or
    hides rows, is whether the story has **reached an ending** (the
    player's own test). The rows it hides, but fast mode, go back to a
    rewind point: the app's list of points is the story's chapters
    reached, and the choice in the app's dialog rewinds to that chapter.
    A tap on such a row before an ending does nothing;
  - a button drawn with no words of its own (only a picture) is named
    for a screen reader by what it was found to do: music, sound
    effects, fast mode, or close (a listener that only dismisses its dialog, with a sound or not);
  - a language button for a language the story lacks is hidden;
  - a setting the choices of a row's chain write with two values, in a
    chain that asks for Android's notification permission (else one
    named for notifications), is the app's **notifications**. Its value
    picks grouped (1) or separate (0); named for separate ones, 1 picks
    separate; named for turning them on (enabled, allow, show or on, and
    not for a grouped style), 1 turns them on (grouped) and 0 off. The
    row runs the app's own dialog; the choice is kept per game, and the
    tap that makes it asks the browser's permission when it has not
    been given (a toast says so when the browser refuses it or has no
    notifications). Unset, it is grouped, as each app starts. See
    "Notifications" above;
  - a call with no result of the app's other code, from a choice of a
    dialog the settings show (not a rewind's), given a string that
    names a passage of the loaded story (but its start), directly or in
    a method of the app's that the kept code calls (kept on its own for
    this: its own callees are not followed; there the call naming the
    passage may answer whether it went), **goes to that passage**, once
    the story has reached an ending (before, the app's own code shows
    something else from the row). As the apps do, the lines not yet due
    are dropped, then an ending's row last, or a choice or question
    left open there (the ending's flag stays through a restart or a
    rewind, so the jump can be made from the middle of the story too),
    and the story goes on from that passage, saved. The jump is kept
    with the choices: a reload keeps it, and a rewind to a choice after
    it or a change of language makes it again after the same choices,
    at the same line of the same passage (or sooner, at a choice or an
    ending, so a language whose lines differ keeps its ending's lines);
    a rewind to a choice or chapter before it, or a restart, leaves it
    out. Settings kept by an older player lack those methods: a choice
    of theirs that calls the app's other code asks for the files to be
    loaded again;
  - a row (or a choice of a dialog it shows) whose code does none of
    this but calls the app's other code is drawn as the app draws it,
    marked disabled, and tapping it says it needs the phone app;
  - a row (or a choice of a dialog it shows) that opens a link opens it
    in a new tab, the address as the app's code builds it (its own
    helpers run, strings joined, its own id put in): a web address as
    it is, a store link as the same page of the store's web site
    (`market://details?id=…` as
    `https://play.google.com/store/apps/details?id=…`, `market://search?q=…`
    as `https://play.google.com/store/search?q=…`). Any other store link
    says it needs the store, and any other link or screen of the app
    says it needs the phone app. Settings kept by an older player
    (before it read the app's id) have no id to put in a link, so a link
    built with it asks for the files to be loaded again.
- **Drawn.** A dialog is drawn over the phone as Android draws a dialog
  window: a floating one centred over a dim (0.6), in Android's own frame
  (approximated by a thin grey line) unless its style or code gives it a
  background, at most the screen less 16 dp each side (past that, the
  first scroll view tall enough gives up the difference and scrolls, as
  Android fits a dialog's scroll view); one whose style is full screen, or that the code
  sizes to the whole screen, over all of it. It opens with Android's
  dialog animation (200 ms, a fade and a scale from 0.9) unless its style
  has none, and the browser doesn't ask for reduced motion. Views are
  laid out as Android lays them out: a `FrameLayout` (or any other
  group) stacks its children by `layout_gravity`; a `LinearLayout`
  shares what its views leave by weight, padding inside the share, and
  one inside a box as wide as its content is as wide as its views at
  their own size; a `RelativeLayout` places its children by their rules
  (the parent's edges and centre, `layout_below`, aligned to a
  sibling's edges; a side set by an edge rule holds over a centre
  rule, which places a view only where neither side is set); a view of
  fixed size clips its children; a
  `wrap_content` view is at least its background picture (a `Button`
  also at least 88 dp wide and 48 dp tall, its text in capitals unless the layout says
  not); padding comes from a 9-patch background where the layout gives
  none; a selector by the view's state (pressed, selected); an
  `ImageView` with a 9-patch fitted to it (`fitXY`) stretches it as a
  9-patch; a `SeekBar` is its thumb on a 2 dp track, inset 16 dp each
  side; an `EditText` is a text field, its text 18 sp over a line, its
  input type's capitals and keyboard. A floating window is as wide as
  its content, and a `RelativeLayout` with a child that fills its width
  takes all the width it may, so a dialog whose layout's boxes fill
  their parents down to such a `RelativeLayout` is the width of the
  screen (less the 16 dp each side only where its window has Android's
  frame rather than a plain colour).
- **The grip's panel** is drawn in the menu's box, under the grip as
  drawn before: the box shows as much of the panel as the code's
  translation leaves on the screen (the first one, as the activity sets
  it before drawing, being the box as drawn before), and the code's
  animation (300 ms, ease in and out) slides it. Moved up past its whole
  height, the panel leaves the screen's bottom. The grip shows the
  picture of its box the code leaves shown. Its rows take taps only
  while shown. What the panel shows is set up again from `onCreate`'s
  own calls that only set its views, each time it opens.
- **Taps and keys.** Only views with a click listener take a tap, and
  are buttons for the keyboard; a tap on a view with none (a picture or
  label drawn over a button) goes on to the view under it, as on
  Android. A tap outside a floating dialog cancels it unless the code
  says not. Escape and the browser's Back cancel the top dialog, one at
  a time, unless the code makes it not cancelable (Back then leaves it
  open); with no dialog open, Escape slides the grip's panel down. Tab
  stays among the top dialog's controls. The slider takes a drag and
  the keys (the arrows by a twentieth of the bar, as Android steps it,
  Page Up and Page Down by a fifth, Home and End to its ends; a code
  that keeps the bar to steps of its own is moved on to its next), telling
  the code of the progress as it moves and when let go (a key held and
  let go is one drag).
- **First run.** When the story screen's `onCreate` reads a flag kept on
  the device whose default is true and, when it is set, starts an alpha
  animation on a view (with its length, repeat count and repeat mode)
  whose listener moves the screen's `ViewAnimator` on: on a game's first
  opening the first panel of that animator covers the story, its
  pictures centred and fitted to the screen, and the view fades as the
  code has it (each repeat reversing, for the reverse mode). Then its
  pictures fade out and the story fades in, for the lengths of the
  listener's own fades. A tap skips it. After it, if the listener calls
  one of the screen's methods (taking a flag or a number) after testing
  the story's size, and nothing has been answered yet, that method runs
  in the settings interpreter: its dialog opens as the app's. Whether
  the opening was shown is kept per game in the browser; *Reset
  progress* makes the next opening a first run again.
- **Not drawn or not possible here:** links of a scheme with no web page,
  the app's sync of its settings to other devices, Android's exact
  dialog frame, the status and navigation bars, and tablet layouts. A
  package whose settings were not found keeps the player's menu behind
  its button.

### Rows that open the app's windows

Some rows of the story's list open the app's own dialogs when tapped.
Their listeners are found in the list's adapter (its inner classes with
a click method), kept with the settings' code (the same rules) and run
by the same interpreter when the row is tapped, the dialogs they show
drawn as the settings' are:

- **The typed answer's row**: the listener whose tap inflates a layout
  with a text field. The row is the layout the adapter inflates last
  before it makes that listener, drawn from the layout; its first text
  view shows the text the code makes there (the strings it loads, each
  the story's string when it names one, joined), in the colour the code
  sets on it (a constant, or `Color.rgb` of constants, kept in one of
  the adapter's fields) and the size a story's string gives when the
  code reads that string as a number for the text size. A tap runs the
  listener: its dialog, its text field typed in (in the font the
  field's layout sets, `android:fontFamily` or `android:typeface`, else
  Android's default sans-serif, as the window's text), its buttons. The call
  with no result given the typed text and the question's node (or a
  field of it) sends the answer, as the player's own input does. A
  typeface the adapter keeps is the font the look's lines are in. The
  row is used only where the player has no row of its own for the
  question and every string of its text is the story's or has no
  letters; the player's input stays otherwise.
- **A look of the third kind's ending and choices made** (where the
  list's nodes are known): the listener made with the adapter alone is
  the ending row's, the one made with the adapter and a node is a choice
  made's. The ending's button is drawn as the layout's single-button
  row (a `<shape>` of the button's selector read as for the second
  kind), its label the strings' display system message (the phone one
  of the keys ending in it); a tap runs the listener, whose dialog
  offers the app's choices (its links, and the rewind points as the
  settings' rewind row offers them). A choice made, once the story has
  reached an ending, shows the layout's picture beside its text (the
  code shows it then), and a tap runs its listener with the row's node
  (its getters read the node's values by name): its confirmation's yes
  goes back to that choice, a call naming the choice's value and rewind
  key being the engine's going back. Without such listeners the
  player's own panel and confirmation stay.

### A look of the second kind

Some `engine.js` apps draw the story natively, in a list that stacks
from the top. The player reads such a look by the same rules where
they apply (resources, pictures, 9-patches, the typing row and its
limit, the choices' row, the ending's button, sizes in dp), and by
these:

- **The story screen** is the layout with a `RecyclerView` (or a
  `ListView` without `stackFromBottom`) filling its screen, with a view
  after it, or after a box holding it, that also fills the screen and
  has a background picture: that view is the frame, drawn over the
  story, and its image buttons (not invisible or gone) are buttons on
  it, placed by their `RelativeLayout` rules; the first opens the
  app's settings, as above. The screen's own background is the page's. Rows stack
  from the top, and the story keeps scrolled to its end.
- **The adapter** is the method that inflates the most row layouts,
  directly or through a view binding (a class's own static `inflate`,
  which inflates the layout); the font is the one its class loads.
  Views take the attributes of their `style` too.
- **A story line's row** holds two or more panels (a box with a single
  text view), with a box holding a picture before them and after them,
  the avatars' places, drawn over the panels when raised
  (`elevation`). As the app's code does, one panel shows: a line whose
  row before is not a line, or a line of another style (the node's
  `styleKey`), starts a group with the panel that has a top margin and
  the avatar of its style; the panel with a left margin continues a
  group of the default speaker (no style), the one with a right margin
  one of a named speaker, and the one with no margin is for the system
  style's lines, never with an avatar. The background the adapter's
  class sets that is none of the panels' is the starting panel's for a
  named speaker. A style's `avatar` names a drawable; it is drawn on the
  left if the left box has that picture in the layout, else on the
  right, as the app's code does. The text has its style's colour and alignment (`bold` is
  not used: these apps don't); `<i>` is slanted.
- **A panel** is at least as tall as its picture, as on Android, with
  the picture's 9-patch padding where the layout sets none. Lines are
  spaced by the font's ascent and descent.
- **A choice made** (or an answer typed) is the row with one panel and,
  after it, a box with the player's picture and, below it, a sign: the
  text is the action's full text in the player's style. The sign shows,
  and a tap goes back to the choice, once the story has reached an
  ending (the engine's game-over state); until then the row is locked.
- **The choices** are the row of two or more buttons, each with its own
  picture; the text turns the colour its colour list gives while
  pressed.
- **The typing row** shows when the next line, choice, input or ending
  (not a delay, music or style node) is due within the limit; its
  picture sits at the top of its row, in its view's box scaled about the
  box's centre.
- **The ending's button** may have a `<shape>` background: its gradient
  (by angle), fill, stroke and corners are drawn.
  Its label is the strings file's `display_system_message`, or a key
  ending in `_display_system_message` when the plain key is missing.
- **The busy line** (the player's own addition) is drawn in the system
  panel.

### A look of the third kind

Other `engine.js` apps draw the story in a list below a header: a bar
of the app's own views (values its code keeps up to date, animations)
over the list, with, in some, a layer of pictures the code fades in
and out behind it. The player reads such a look by the rules above
(rows, pictures, 9-patches, the choices' row, sizes in dp), and runs the
app's own code that goes with it:

- **The story screen** is the layout whose list (a `RecyclerView`, or a
  `ListView` without `stackFromBottom`) has, before it, a view with a
  background, no taller than the list's top margin (its own or that of
  a box it is in). That view is the header. Failing that, a view of
  `wrap_content` height counts by its background picture's height, as
  Android measures it: alone, or as the first of a column whose other
  views (a shadow, say) lie over the list's top; the whole column is
  then the header. In such a header a picture of `wrap_content` size has
  its own size, a box is at least as tall as its background picture,
  and a `RelativeLayout` centres a view without its margins on that
  axis, and not on an axis where it is aligned to an edge; a view of the screen that
  fills it, is invisible and holds only pictures is the layer behind
  the list. Both are drawn from their layouts (`RelativeLayout` rules,
  `LinearLayout` rows and weights, text views, image buttons with their
  pressed picture). The header's image button whose handler opens a
  dialog opens the app's settings, as above; the header's other buttons
  are drawn but do nothing.
- **The code** is found by shape, from the screen's class (the one that
  sets the screen's layout) and the list's adapter: the adapter's
  binder and the two methods it calls for a text row (the row's text,
  given the cell and the node, and its colour, given the node), the
  method that makes the app's node of the engine's object (one that
  reads three or more of its keys), the engine object's method taking
  the saved game (it reads a JSON object and posts messages), its method
  taking the new nodes and an index, its method run before a rewind,
  the maps it fills from the package's `.json` files, the screen's test
  of a node (a row it leaves out) and its methods taking a message of
  one of the app's classes. The code they call is kept with the look,
  up to a budget, with the frame animations and pictures it names.
- **Running it** follows the app: at load the screen object, the engine
  object and the adapter are made, the saved game is given to the
  engine object's method, and the screen's resume method and its
  handlers of messages with no data run. Each time the story moves, the
  new nodes go to the engine object's method and the saved game to its
  other one; a rewind or restart first runs its rewind method; a change
  of speed runs the screen's message handlers with no data again (they
  read the speed). A message posted on the app's bus goes to the
  screen's handler for its class. Views are those of the header and the
  layer (by id), handlers' delayed posts are timers, an animation list
  is its frames, a fade is a fade of the view, a link opens in a new
  tab. The engine object's own bridge to the engine is answered by the
  player's engine, by the call's name (the game speed, say); a map of
  the game's words it fills elsewhere reads the strings file. Calls
  into other classes answer nothing. A run that fails stops there.
- **A row** is the app's: a node its test leaves out has none; a node
  the adapter draws in its text cell (by running its view type and its
  cell maker) gets the text its code gives (typed out character by
  character when its code does it, at the normal speed only), in the
  colour its code gives, upper case where its binder makes it so. A
  choice made, or an answer typed, is drawn in the layout's past-choice
  row (its gravity, margins, picture and text colour; a choice made in
  the colour the colour method gives, where the binder's part for that
  row calls it). The choices, typing row and ending are drawn as for
  the other kinds, but where the binder's part for the choice row gives
  a flagged node's buttons the colour method's colour and capitals
  (the flag it reads before upper-casing a line), a flagged choice's
  buttons get them too. The ending's row and a choice made's taps open
  the app's own dialogs (see *Rows that open the app's windows*). A null reference counts as zero in the code's
  tests, as on the device. A view the code shows again keeps its own
  layout (a row of views stays a row).
- **A binder that does everything itself.** Some adapters call no
  methods of their own for a line's text and colour: their binder
  tests which holder a row has and sets each view itself (colours,
  backgrounds, pictures, padding, gravity, visibility, text). Then the
  binder itself is run for every row:
  - the holders are the classes the binder tests for, each one's views
    found by id as its view binder class (`Holder$$ViewBinder`) stores
    them in its fields; the node is the class the binder casts the
    list's items to; the engine object is the class of the app's own
    whose instance, got by its static method given a `Context`, the
    binder calls;
  - for a row, the adapter's `onCreateViewHolder` is run for the row's
    view type: its `inflate` makes views from the layouts it names
    (drawn as Android lays them out: rows and columns, frames stacking
    their views, a picture of `wrap_content` size at its own size and
    not shrunk, the text taking what is left, `<shape>` pictures read
    as for the second kind), and the holder's view binding fills its
    fields; then `onBindViewHolder` is run on it for the row's place.
    What it sets on the views is the row: `setTextColor` (also of
    `Color.rgb`), `setBackground` of a resource's drawable (a 9-patch
    giving the view its padding, as on Android), `setImageDrawable`,
    `setPadding` (in device pixels, at 3.5 to a dp), `setGravity`,
    `setVisibility` and `setText`;
  - a map the engine object fills with what its bridge returns, given
    nothing, is filled by running that code when first read; the
    bridge's JavaScript text calling the engine (`engine.f()`) is
    answered by the player's engine, its objects and arrays read as
    they are; the engine object's game-over state is the player's (its
    getter the binder calls that only reads the boolean field that a
    setter of its own, also called by the binder, writes);
  - the rows the list leaves out: as the screen's test of a node, or,
    where the screen has no such method, the node types the method
    building the list tests (its node's int getter equal to a constant,
    or zero) to go back to its loop without adding the node; a node of
    a type it tests before the node's time is passed over when the
    typing row looks for the next node due;
  - the player's rules answer taps: a choice's buttons, in the layout's
    order, are its actions; a choice made the binder gives a click
    listener goes back to it once the story has reached an ending; a
    visible text field asks for the typed answer in the row (Enter
    sends it; an empty one shows, in a toast, the strings file's value
    of the key the app's key listener looks up for its toast), in place
    of the player's own; the ending's button opens the ending; the
    field is in the font its layout sets (`android:fontFamily`, else
    `android:typeface`), else Android's default sans-serif, not the
    lines' typeface;
  - the app's settings and other dialogs are read with their `<shape>`
    pictures too (a layer list's item drawn inline included);
  - when the code can't run for a row, the player's own row is drawn.

## Scene-engine games

Some apps are a native engine's: no `engine.js` and no Twee, but a data
folder (`assets/data/…`) with the story as a node graph, its strings as
spreadsheets, and its screens as scenes with scripts. Such a game is
recognised by a `narrative.nge` file; it is read from its package (the
scenes name their files by path).

| File | Used for |
| --- | --- |
| `data/game.cfg` | the startup scene, the languages and their folders |
| `data/narrative/[XX/]narrative.nge` | the story, per language (an XML node graph; a bare `&` is tolerated) |
| `data/texts/[XX/]Localization.xml` | interface strings (Excel 2003 XML), the root file under each language's |
| `data/texts/[XX/]fonts.cfg`, `*.ttf` | the font and its size, per language |
| `*.scene`, `*.script` | the screens and what they do |
| `*.pkm` with `*_alpha.pkm` and `.map` indexes, `*.png` | pictures (ETC1 atlases, decoded in the browser) |
| `*.particles` | particle effects |
| `*.ogg`, `*.mp3`, `*.caf` | music and sounds, named by the scripts (an iPhone app's `.caf` sounds, IMA 4:1 or plain, are unpacked to WAV) |
| `credits.xml` beside the credits scene | the credits |
| `game.xml` | the game's name |

- **The story** is walked as the engine walks it: a connection's input
  is its source and its output the target; a condition takes its second
  output when it holds, else its first; a node with several outputs
  takes one at random; a variable node sets, subtracts or adds; a wait
  node waits its own delay (seconds), a text line its delay (half
  seconds; 500 ms minimum). Either delay begins after the previous
  text's typewriter run, 10 ms per UTF-8 byte (the player draws text
  whole, with no typewriter effect or sound). The default nodes give the
  start, end and wait lines and the notifications' times. Checkpoints
  are the chapters. A question is its line, then its answers. Fast mode
  skips waits, and it and rewinding open once an ending is reached, as
  in the app.
- **The screens** are the scenes, drawn in their design box (768
  wide, 1280 high, made taller up to 16:9 on a taller screen, and
  centred: a screen taller than 16:9 has bars above and below; the
  scripts are told it is a wide screen when it is at least 16:9):
  objects with their pictures,
  texts, parents (a child is placed in its parent's space, y up),
  depth (the lower Z, the nearer), keyframed tracks, groups and
  particle effects. The startup scene is the story screen; the story
  list sits at the depth of its row templates, which give the line
  font, the dividers, the two answer buttons, the past answer, the end
  button and the scroll mark. Other scenes open over it as dialogs, the
  scene under them darkened by the configuration's background fade
  (`scenes.background_fade` in `game.cfg`, an opacity of black; a
  scene's own `#background_fade` before it).
- **The scripts** run in a small interpreter: events, functions,
  actions bound to objects (and to numbered arrays of them), variables
  of the scene, the game and the call, timers, fades and animations,
  pictures and texts set by the script, sounds and music (see below). The calls the
  engine makes into the story screen's script (a node shown, a wait
  done, an answer given, an ending, a rewind) are made at the same
  points, and the script's calls into the story (run, answer, language,
  checkpoints) are answered by the player's walker. Reporting calls do
  nothing.
- **A label's characters** the language's font lacks are not drawn
  (the engine draws nothing for them), so where the app lays a picture
  of a label over its text, the picture shows alone.
- **Music** is the scripts': a scene's background music starts at the
  beginning of its track, or at a random point of it where the scene
  sets its random-seek variable, as the engine starts it; a script's
  `music` call starts its track from the beginning, and where the call
  gives a fade-in or fade-out time (its fourth and fifth values, in
  seconds), the track playing fades out over the fade-out time and the
  new one then fades in from silence over the fade-in time, one after
  the other, the new one fading up to full volume (the call's first
  value, its volume, and its last value, with which the engine would
  overlap the two, are not read). Without them it changes as any other track
  change. The music setting turns it all off.
- **Looping sounds** a script starts play until a script stops them,
  and stop when the game does. They pause, keeping their place, while
  the page is hidden, the start screen is open or sound is off, and go
  on when all of that ends.
- **A video** is a scene object named for its file (`name.ogv`), which
  the scripts may also name without the extension. A browser that plays
  Ogg Theora plays it in its own video element; one that does not
  (Chromium) has it decoded by the player itself, frame by frame, as the
  Theora I specification decodes it (a packet's Huffman-coded tokens,
  its blocks' prediction and motion, the inverse transform and the loop
  filter), and drawn at the clip's own frame rate on a canvas in the
  object's place, a late frame being decoded and skipped, the latest
  one drawn. The decoder draws the pictures only: a clip's sound track,
  if it has one, is not played on that path. A clip that cannot
  be decoded is left out, and the scene goes on as it would after it.

## MonoGame games

A chat game made in C# with MonoGame for Android, its story in compiled
ink (docs/FORMAT.md, Compiled ink packages), has no layouts to read: its
screens, chat, map, menus and timings are all in its program. So the
player runs the program itself, from the package, and it draws as it
does on a phone. Nothing of it is in the player.

| File | Used for |
| --- | --- |
| `lib/*/libassemblies.*.blob.so` | the game's program and the ink runtime it uses, as .NET code (IL) |
| `assets/Content/**.xnb` | pictures and fonts |
| `assets/Content/**.json` | the story and the interface's texts, `NAME-XX.json` per language |
| `assets/Content/**.mp3` | music, sounds and voice messages |

The program is in the package's split for a kind of processor
(`split_config.arm64_v8a.apk`, say; any kind will do), so the whole
`.xapk`, `.apks` or `.apkm` is needed; the player says so when it is
missing. An older package, its program in `assemblies/*.dll`, isn't played.

- **The program** is found by what it refers to: the assembly made with
  the MonoGame framework, its activity, and the ink runtime it names.
  Each method's code is turned into JavaScript the first time it is
  called. The parts of .NET, MonoGame and Android it uses are the
  player's own, and only the ones such a game needs: a call to
  any other ends what the game was doing at that moment, and is named in
  the browser's console.
- **The screen** is drawn with WebGL, as wide as the page on a phone; a
  wider page shows it 9:16, in the middle. Its size is set when the game
  starts, so a page turned or resized later scales it. Taps, drags and
  the wheel are touches, Page Up, Page Down and the arrow keys scroll,
  and Escape is Android's back button.
- **The player's own menu** (hold the screen for a second, or F2) has
  the translations, the sound, the notifications, a reset of the
  progress and other files.
  Everything else, the language and the speed included, is in the
  game's own settings.
- **Saves** are the game's own files, kept in this browser. A story that
  runs in real time goes on by the clock while the page is closed, as in
  the app.
- **Notifications** (see above) are the game's own, off until turned on
  in the player's menu: when the page is hidden the game sets its alarms
  as it does when a phone puts it away, each a timer of the page's here,
  which runs the game's own code for it when due, and what that makes is
  shown with the game's title and text. The game cancels them when the
  page is back. The first is of the story's next message; one after it,
  with the story at a stand till the reader is back, counts as a
  reminder. With the page closed there are none.
- **Fan translations** join the languages in the game's own settings. The
  fix file is applied as storyengine applies it, and the texts it leaves
  out stay in the language it was made from. The first start is in a
  translation whose language is the browser's, if the game has none
  itself. Voice messages, and pictures with words in them, are those of
  the language it was made from; letters the game's font lacks are drawn
  in the system's font at the game font's size; the language's small
  picture in the list is its code on a plain disc.

## Unity chat games

A chat game made in Unity with IL2CPP whose story is a graph of chat node
components (docs/FORMAT.md, Stories in Unity builds with chat node
components) keeps its screens as scenes and prefabs, not in its code, so
the player lays those out and draws them itself. Only the parts of the
package it needs are read from it.

| Read from the package | Used for |
| --- | --- |
| the scenes and prefabs of the chats | the screens: places, layout groups, masks, colours, gradients, shadows, the theme, the scaling to the window |
| sprites, vector ones too, and textures (ETC1 and ETC2, crunched too, EAC, PVRTC, ASTC and plain) | pictures, avatars, icons and the panels' stretching parts |
| the fonts behind its TextMeshPro ones | text, sizes, spacing and line height as each label sets them |
| the texts of I2 Localization | the lines and the screens' labels, in any of its languages |
| the sound clips | the sounds the screens name, ringing, voice messages and calls |
| the videos in its `StreamingAssets` | those the story sends |

- **The story** plays by the rules storyengine has (docs/FORMAT.md),
  written again in JavaScript: the same lines, answers and
  endings. Only the times differ in kind: storyengine posts one line
  after another, while here each chat runs at its own pace, several at
  once, with waits as long as the game's. A chat offers its answers once
  nothing more is coming in it. The game goes on while the page is
  closed; the menu can skip a wait longer than 20 seconds.
- **The screens:** the list of chats with what is unread; a chat or
  group, with its header, bubbles, typing, answers, pictures, videos,
  voice messages, texts and links; the note of a new message; a phone or
  video call coming in and going on; a picture, a video or a text in
  full; a person's profile. Their buttons do here what
  they do in the game, found by the names of what they call. The bar's
  button for the reader's own profile opens the player's menu.
- **A person's profile** has their picture and status, first the
  character's own, then the latest the story gave, and what they sent in
  a chat or put there. What the story puts there without a word gives no
  note, and is seen once the profile is open to all; one that isn't, with
  nothing to see, has the game's own notice that it is private. A save
  from before the profiles were filled gets what its chats hold and what
  the story had put there by then. The story of a game kept by such a
  page is read again once from the kept package.
- **Video files** the package lacks, those the app gets later, are never
  asked for from the net: zip the game's `media` folder
  (docs/FORMAT.md says how it is laid out) and drop the `.zip` once the
  game is open. It is kept in this browser with the game. Where a video
  is missing its line says so, and its subtitles are shown.
- **Its sounds** are Vorbis without the tables needed to decode it, which
  Unity keeps in its own library. The player finds them there, in the
  package, and writes an Ogg file in memory. Where the browser can't play
  that, or the library is missing, subtitles are shown at their pace.
- **Its music** has a switch of its own, *Music*, in the player's menu
  beside that for sounds. It turns off:
  - the game's looping theme, which plays from the opening of the game
    until the first chat is opened, then fades out by the time the game
    gives for it. The game plays it on its start screen, which the player
    leaves out. It waits for the first tap where the browser asks for one;
  - the cue of an episode's end, and any other the game plays by its
    source for music;
  - a loop the game leaves on the line when a call's video has ended: the
    call stays open with it until the reader hangs up.

  All of it pauses while the page is hidden. The sound of a disturbance
  (a glitch) in a chat goes with the other sounds: it is heard once, when
  that chat is on the screen and no call is on. The picture's distortion
  that goes with it is not drawn, and the story doesn't wait for it.
- **Side scenes:** a forum, a found phone, a folder of recordings, a live
  stream with cameras, a sound from afar, a screen to choose things to
  send on, a shared desktop and a page of uploads that a chapter sends
  the reader to are played here too, on the game's own screens, by the
  scene's own graph of lines and answers and the events its things raise.
  - Such a scene opens when the story opens it. If a call is on, the page
    is hidden or more than a minute has passed, a note says so instead.
    The menu's *More of the story* opens each scene the story has shown.
  - The story waits where the game's does, until what is asked for has
    been done there: a login, a thread read to its end, a code, a chat or
    a picture found. *Skip this puzzle*, in the same menu, goes on without
    it. A scene that can't be read is passed as before, and so is
    everything in the player's plain look.
  - Where the reader is in each is kept with the game. A save from before
    these scenes were played goes on from where it was, and what the story
    had sent to them by then is made up for.
  - A phone's own messages are the story's: what is answered on the phone
    is answered in its chat, and the other way round.
  - Waits in a forum's thread run in real time, and go on while the
    scene is closed. A chat on the phone that was left partly read is
    taken up where it was, where the game starts it over. The phone's
    links to shops and websites do nothing, and its picture is not
    distorted.
  - Recordings are heard with their subtitles, and each heard to its end
    goes on with the story. A camera's picture stays till another is
    chosen. A sound from afar is heard over the chat it belongs to, while
    that chat is open.
  - On the screen where things are chosen to send, what was asked for goes
    on with the story and anything else gets the story's own reply, and
    can be tried again.
  - A shared desktop goes on as the reader taps what it asks for, and its
    lines are the chat's too. A page of uploads opens from its link in
    the chat; nothing waits for it.
- **Not played:** the other side scenes and levels, and the puzzles
  docs/FORMAT.md says are passed.
  The chat says "Mini-game skipped." or "Puzzle skipped." A typed answer
  is asked for in the player's own form.
- **A language** picked in the menu changes the screens, names and what
  comes next; messages already in a chat stay as they came.
- **Notifications** (see above) are off until turned on in the player's
  menu. One names who wrote and gives the message, or, for a picture and
  the like, the game's own words for it; an incoming call has the
  caller's name and the game's words for a call. When several come at
  once it is of the last one's chat and sender. Notes that a level was
  passed, what such a level leaves, and the news of a profile or a group
  give none. A click opens the chat; a call that came while the page was
  hidden waits there, to be tapped.
- **The map** is the game's own scene of it, with its camera's height and
  bounds, its places, their marks, and the card each opens. A place is
  there once the story has opened it, with the game's note that it is
  new; the note, the bar's button for the apps and the player's menu
  lead to it. Drag to move, pinch or turn the wheel for a closer look. A
  save from before the page had a map gets the places by what its chats
  hold. Where the story waits for the reader to look at the map, it goes
  on without.
- **The makers' merchandise** has a place of its own on that map, there
  with the first other one, as in the game. The button on its card opens
  their website in a new tab, and only when it is tapped. The address is
  the package's own for the language chosen, and only one of https is
  used; without it the place is left out. The in-app shop, for coins,
  purchases and adverts, stays out.
- **An updated game:** a play saved in another version of the game might
  not fit the new one, so the player asks whether to start again or keep
  playing. If the game can't go on from it, it offers a fresh start; the
  save stays until one is chosen.
- **The code for the next game**, where the package holds what it is made
  from, comes at the story's end in the last chat; a tap copies it. After
  that the player's menu shows it too, with *Copy*.
- **Themes** are picked in the player's menu, by the names the game has
  for them: those of the game's list that are not marked premium and are
  offered in its shop. One changes the colours, pictures and settings of
  the screens as the game's own data says, and is kept with the save.
  Another panel can offer them too: `uniThemes()` lists them,
  `uniSetTheme(id)` picks one, and `uniThemeRow(row)` adds the menu's row.
- A package that lacks one of these screens, or has it in another shape, is
  played in the player's own look for chat stories (see Chat stories),
  with the game's own pictures, sounds and films, as far as they are there.
  Its settings panel also has the game's languages and *Start the story
  again*. Without the theme, the map, the note of a new message or the
  sounds, the game's own screens are used without them.

### Stories with a canvas for each day

A chat game made in Unity whose story is SceneCanvas graphs
(docs/FORMAT.md, Stories in Unity builds with SceneCanvas graphs) is read
and drawn with the same code, with these differences.

- **The screens** are one scene, and it says itself what its parts do: a
  button's events, what is called when a part is turned on, and the
  animators with their clips are read from it and followed. What they
  call in the game's own code is matched by its name: skip a wait, answer,
  go back to the last safe point, see older or later messages, the
  settings (sound, music, language, colour), the credits, start over.
  Its opening picture is shown once each time the page is opened.
- **Time:** waits are as long as the game's and go on while the page is
  closed. The game's own button skips one, as does the player's menu.
- **The player's menu** (a long press, a right click or F2) has the
  language, sound, music, notifications, different files and a reset,
  and, once the story has been to an end, each day and each question so
  far to go back to.
- **Notifications** are off until turned on (see *Notifications*). The
  player offers them once, at the first wait of a minute or more; the
  switch in its menu changes the answer.
  A choice left waiting for 25 minutes is reminded of in the game's words.
- **Music:** the scene's pieces, one after another, from the first tap.
- **A language** picked changes the whole talk, old messages too.
- **Left out:** adverts, purchases, links to shops and sites, the
  statistics, vibration and the glitch over the picture.
- **A build without these screens** is still played, in a plain look of
  the player's own.
- What the game's code does with some of the parts can't be read from
  the scene, and is a guess: that a colour picked tints the background,
  that the bar of a wait runs down, that the buttons after the credits
  come up when these end.

## Limitations

- Unity chat games: tried with one game of each kind so far. In the one
  of chat node components, the in-app shop, its start
  screen and the apps on its made-up phone other than the map are not in
  the player, nor the music of its puzzles and of the scenes beside its
  chats, nor its screens' animations and shader effects. Only textures of the kinds above are drawn. Voice messages
  need a browser that decodes Ogg Vorbis (Safari only in recent
  versions).

- MonoGame games: only Android packages whose program is .NET code in an
  assembly store, not one compiled ahead of time only, and tried with
  one game so far. A program that uses more of .NET or MonoGame than the
  player has might stop, or go on without it. Other compiled ink
  packages play in storyengine's chat only.
- A look of the third kind: the app's code runs without its error
  handlers (a call that fails ends that run of it), and its debug
  buttons are not shown.
- App code: only the shapes above are recognised; a game whose app
  keeps its rules another way gets the player's own rules. The header's
  lights are not read.
- The app's look of the second kind: a speaker's starting panel and
  avatar side are taken from the shapes above, which may not hold for
  every such app; countdowns, images and other node types the player draws its own
  way (a link is drawn in a line's panel), and its sounds are the ones
  its code plays, given to rows as for a Twee game's app, a busy line
  apart (*Sounds*, under *App code*), not by the app's own rule for
  each row. The text is at the system's font scale 1. Lights, corner icons and other decorations outside the
  story list and its rows are not drawn (a screen a button opens is,
  as above, and so are the app's settings); a choice made is drawn in
  the story's colour. The app's code is read up to a fixed number of
  instructions; a look whose adapter lies beyond them has no font or
  colours of its own.
- Scene-engine games: a video the browser cannot play is decoded by the
  player, which takes time on a slow phone (frames are then skipped); a
  language whose font is not among the files is drawn in the system
  font; the e-mail form is never opened and links with no address do
  nothing; the row and divider layout and the credits' columns are
  read from the templates and may differ a little from the app. How
  the engine fits its design box to a screen taller than 16:9 is not
  in its files, so such a screen shows bars; whether the background
  fade is the dialogs' darkening is read from its name, not seen in
  the app. Where a credits script leaves its limits, gap or speed
  unset, the player uses the design box's bottom and top, the text's
  own height and one unit a tick.
- Twee: a line starting with `//` is a comment and shows nothing, as
  in the apps that read Twee, so a line opening with `//italic//` markup
  is dropped too.

- Notifications only while the page is open: a closed page shows none
  (waits keep counting, and the lines are there when it is reopened),
  so a scene-engine game's reminders after an ending, days apart in the
  app, come only while the page stays open in the background.
  A hidden tab's timers are slowed by the browser (Chrome runs them at
  most once a minute after a while), so a notification can come late.
  There are no buttons to answer from a notification. Chrome on Android
  shows a page's notifications only through a service worker, so there
  it has none while that is switched off (see *Install it*), and its switch
  for them says so.
- Avatars need image files whose names match the style's `avatar` value;
  Android packages often keep them in compiled resources, which are not
  read.
- Node types the engine leaves to the native app (`netcheck`,
  e-mail sending, `placement`, interface effects) do nothing here; emails are
  never sent.
- Progress lives in this browser only. On `file://`, some browsers share
  storage between all local files, and Safari may refuse to keep the
  dropped files, in which case drop them again on each visit.
- Audio starts after the first tap or key press if the browser blocks
  autoplay.

## Checking the player

The code that runs MonoGame games has tests, in `webnet_test.go` at the
top of the repo: they run it in Node, where there is one, on programs and
translations made up in the test. `webuni_test.go` does the same for Unity chat games:
a made-up build is played by storyengine and by the player, and must give
the same lines and answers; its pictures, layouts and sounds are checked
too. `webdays_test.go` does so for a story with a canvas for each day, and
reads an animation made up in the test. The rest has no automated tests: a
change is checked by hand, in a headless Chromium (Playwright) at a phone's size: each game
is loaded through the file picker, played at the fastest speed with
choices picked at random (a typed answer gets `Alice`) to several
choices and, where it can be reached, to an ending, with no error in
the console or the page; screenshots of the games played before the
change are compared with ones taken after it. Reaching an ending with
no error does not show that a branch went the right way or that a rule
read from code was used, so a rule is also checked on its own: on a
made-up story, with Alice and Bob and invented text, where it can be
built (a node graph's conditions, the Twee language), and otherwise by
running the code read from a package on chosen values and comparing
what it gives with what the app's rule gives (a code macro's numbers,
a row's colour). Such checks live outside this folder.
