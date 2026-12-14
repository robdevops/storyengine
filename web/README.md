# Story player for the browser

`player.html` plays a chat-style story game, of the kind whose Android
package carries an `engine.js` and per-language waypoint JSON files, or,
for older games of this kind, a Twee story (`StoryData_XX.txt`), from
the game's own files. It is one self-contained file: no server, no
network, no libraries. Open it from disk (`file://`) in a current Chrome,
Firefox or Safari.

Nothing from any game is built in. The engine, story, choices, styles,
strings, fonts, music and images all come from the files you drop in.

## What to drop

Any of these, onto the drop area or through the buttons:

- the game's Android package (`.apk`), a `.zip` of it, or an `.xapk`
  holding it (it is unpacked in the browser);
- a folder of its extracted files;
- the files themselves.

Files are matched by name, in any folder:

| File | Needed | Used for |
| --- | --- | --- |
| `engine.js` | yes | the story engine, run unmodified |
| `waypoints_XX.json` | yes, per language `XX` | the story |
| `categories_XX.json` | yes, per language | the choices (button and reply text) |
| `strings_XX.json` | no | interface lines: busy lines, ending text, rewind labels, menu labels, input prompts |
| `styles.json` | no | bubble colours, alignment, bold, upper case, avatars, name labels |
| `*.ttf`, `*.otf` | no | the story font |
| `*.mp3` (also `.ogg`, `.m4a`, `.wav`) | no | music (the large files; see Music) and sound effects (incoming and outgoing message, button tap, menu open and close, matched by name) |
| `splash.*`, `background.*` | no | start screen and a faint chat background |
| `waiting_cursor*.png` | no | the typing indicator (else animated dots) |
| images named by a style's `avatar` | no | avatars (else a coloured circle with an initial) |

Older games have no `engine.js`; their story is Twee, read by a port of
this repo's Go interpreter (`story/render.go`, `story/expr.go`):

| File | Needed | Used for |
| --- | --- | --- |
| `StoryData_XX.txt` | yes, per language `XX` (or `StoryData.txt` alone) | the story |
| `strings_XX.xml` | no | interface lines, as Android string resources: busy line, ending text, rewind labels, menu labels |
| `classes.dex` (and `classes2.dex`, …), `resources.arsc` | no | what the app keeps in its code (see App code) |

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

## How it plays

- Messages appear when the engine says they are available. Short gaps
  show a typing indicator; a scripted pause shows the strings file's
  "is busy" line and, for long waits, the time of the next message.
- Choices are buttons from the choice's category; the reply bubble shows
  the action's full text. Tap a past reply to go back and choose again.
- Text input asks for an answer and hands it to the engine.
- An ending shows the ending text with buttons to rewind to each chapter
  reached, or restart.
- The menu (gear) has speed (the engine's speeds; faster speeds also
  bring forward messages already on their way), rewind, language, music
  and sound, load different files, and reset progress.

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

## Twee games

- The story plays as the Go engine plays it: lines, `<<choice>>` and
  plain links (two or more make a choice), `[[delay 2h|…]]` waits,
  `[[either(A, B)]]` (one of them at random), `<<set>>`, `<<if>>` (one
  left open ends with its passage), `<<silently>>`, `visited()`,
  `either()`, `null` (read as 0), `StoryInit`, `StoryCheckpoints`
  (rewind points) and `StoryEndings`. Lines wholly in `[brackets]` are
  shown as system lines in the middle.
- A `^` in a link's text splits it: the button shows the part before,
  and once picked the reply shows the part after, `[[Yes^Yes, I'll
  go.|Next]]`. In a delay, the part after is the busy line, shown in
  brackets as a line of the story: `[[delay 2h^Bob is away|Next]]`.
- Tags: `<br>` breaks the line, `<i>` (or `<em>`) the passage closes is
  italics, and any other tag it closes is bold. Such a tag, other than
  an HTML one, names the line's speaker, `<alice>…</alice>`: the line is
  shown all bold, in the speaker's colour (see App code).
- Speeds: Normal waits as written, with a short typing pause per line;
  Fast waits a second per minute written (30 seconds at most); Instant
  does not wait. A wait of 30 seconds or more shows the busy line
  (`StoryBusy`, else the strings file's "is busy" line).
- Music: these games have no `music_start`. The app's music table, if
  its code has one, picks the track (see App code); else the largest
  music track loops from the start. The music setting and pausing rules
  are as above.
- Tap a past reply to choose again; the story is replayed to that point
  with the same random draws. A language change replays the choices made
  in the new language's story.
- An ending offers the rewind points reached, and a restart.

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
  is the default track. As in the app:
  - when a passage that is a key is played, its track starts. Playing
    happens when a choice is made, for everything up to the next choice,
    so the track changes then, before that passage's lines are due;
  - the track fades out and the new one in, two seconds each, and loops;
  - after a rewind, a reload or a language change, the track is the one
    of the latest passage that is a key, among the lines so far (those
    still on their way included), else the default.
  Without a table the largest track loops throughout.
- **Speakers.** A method whose `packed-switch` cases each return a
  colour (`"#rrggbb"`), with the fall-through the default colour, and a
  `String[]` of the same size filled in its class's static initialiser:
  the speaker names, in case order. A line with a speaker's tag is all
  bold in that colour, other story lines in the default colour; lines in
  brackets keep the player's system style. A speaker the code doesn't
  name gets a colour of the player's own. With speakers found, the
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
- **Sounds.** Only the `res/raw` sounds the code uses (by id, by an
  `R.raw` field or by name): the first incoming-message sound by name
  for a message (a made choice and an ending too), the last, if
  another, for a new choice, the button tap for a tap, and a
  sound named for a lost connection, if used, for the busy line. An outgoing sound
  plays only if the code uses one.

## Limitations

- App code: only the shapes above are recognised; a game whose app
  keeps its rules another way gets the player's own rules. The colour of
  lines in brackets, the header's lights and the app's notifications
  are not read.
- Twee: a line starting with `//` is a comment and shows nothing, as
  in the apps that read Twee, so a line opening with `//italic//` markup
  is dropped too.

- No notifications: the page has to be open (or reopened) to see new
  messages; waits keep counting while it is closed.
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
