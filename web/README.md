# Story player for the browser

`player.html` plays a chat-style story game, of the kind whose Android
package carries an `engine.js` and per-language waypoint JSON files, from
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
| `*.mp3` (also `.ogg`, `.m4a`, `.wav`) | no | music (`music_start` values matched by name) and sound effects (incoming and outgoing message, button tap, menu open and close, matched by name) |
| `splash.*`, `background.*` | no | start screen and a faint chat background |
| `waiting_cursor*.png` | no | the typing indicator (else animated dots) |
| images named by a style's `avatar` | no | avatars (else a coloured circle with an initial) |

A language is offered only if it has both a waypoints and a categories
file. JSON files may start with a UTF-8 byte order mark.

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
- Audio starts after the first tap or key press, as browsers require.
