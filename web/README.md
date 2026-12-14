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
| `strings_XX.xml` | no | interface lines, as Android string resources: busy line, ending text, menu labels |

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
  plain links, `[[delay 2h|…]]` waits, `<<set>>`, `<<if>>`,
  `<<silently>>`, `visited()`, `either()`, `StoryInit`,
  `StoryCheckpoints` (rewind points) and `StoryEndings`. Lines wholly in
  `[brackets]` are shown as system lines in the middle.
- Speeds: Normal waits as written, with a short typing pause per line;
  Fast waits a second per minute written (30 seconds at most); Instant
  does not wait. A wait of 30 seconds or more shows the busy line
  (`StoryBusy`, else the strings file's "is busy" line).
- Music: these games have no `music_start`, so the package's music file
  (its only file of 500 KB or more that is not a sound effect) loops
  from the start, under the same music setting and pausing rules.
- Tap a past reply to choose again; the story is replayed to that point
  with the same random draws. A language change replays the choices made
  in the new language's story.
- Rewind points the app keeps in its own code (not in `StoryCheckpoints`)
  are not offered; "Back to the beginning" and tapping a past reply are.

## Limitations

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
