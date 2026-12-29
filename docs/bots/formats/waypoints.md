# Stories in the waypoints/categories JSON format

One of the [supported formats](README.md). To add such a game, see
[Game packages](../game-packages.md).

A game package can hold its story as JSON files at the top of its `assets/`: for
each language `XX`, a `waypoints_XX.json` and a `categories_XX.json`, and, if it
has one, a `strings_XX.json`; and, for all languages, the app's `engine.js` and
`styles.json`, if it has them. The engine turns each language into a story as if
written in Twee, so everything, from endings to rewinds, works the same. The
files are read from the package, or a slim copy of it, as it is.

```
stories/garden/
  garden.apk            (assets/waypoints_en.json, categories_en.json,
                         strings_en.json, waypoints_de.json, …)
```

| File | What it holds |
|---|---|
| `waypoints_XX.json` | the story: each waypoint's entries (below) |
| `categories_XX.json` | the choices' buttons (below) |
| `strings_XX.json` | optional: an app's strings, from which the story's busy and waiting lines and its checkpoints are made (below) |
| `engine.js` | optional: the app's engine, which says which typed answers are personal data (below) (the web player also runs its pace) |
| `styles.json` | optional: the app's styles, whose keys are its speakers (below) |

- **Ids and title:** each language is a story, its id the game folder's name
  (for a package in the stories folder itself, [its
  app's](../game-packages.md#a-package-in-the-stories-folder-itself)), `_` and
  the language, in lower case: `garden_en`, `garden_de`. They are listed as one
  story, titled with the folder's name, unless the story's own `StoryTitle`
  names it: then by the title most of them have, on a tie the English one's.

`waypoints_XX.json` maps each waypoint's name to its entries, played in
order. The story starts at `Start`.

```json
{
  "Start": [
    {"type": "dialog", "js": "\"alice\""},
    {"type": "text", "js": "\"Hi, it's Alice. Can you hear me?\";"},
    {"type": "delay", "js": "30000"},
    {"type": "text", "js": "\"Still there?\";"},
    {"type": "choice", "js": "\"hear\""}
  ],
  "Yes": [
    {"type": "void", "js": "gameData.story.heard = true;"},
    {"type": "if_block", "js": "engine.visited() > 1"},
    {"type": "text", "js": "\"<i>Again</i>, Bob?\";"},
    {"type": "else_block"},
    {"type": "text", "js": "\"Great!\";"},
    {"type": "endif_block"},
    {"type": "waypoint", "js": "\"End\""}
  ],
  "End": [
    {"type": "text", "js": "\"Bye.\";"},
    {"type": "game_over", "js": ""}
  ]
}
```

`categories_XX.json` holds the choices: each category's actions are its
buttons, `title` the text and `identifier` the waypoint it leads to.

```json
[{"identifier": "hear", "actions": [
  {"identifier": "Yes", "title": "Loud and clear", "short": "Loud and clear", "full": "Loud and clear", "destructive": false},
  {"identifier": "End", "title": "Not a word", "short": "Not a word", "full": "Not a word", "destructive": false}]}]
```

The entries:

| Type | What it does |
|---|---|
| `text` | a line: `js` is a JavaScript string, `"…";`, with its escapes; text in italic tags is shown in italics, in bold tags in bold, and other tags are left out (a `<<` or `>>` is text). Strings and `gameData.story.v` joined with `+` work too |
| `dialog` | who speaks the next `text` entry, by ID, even past a delay or into the next waypoint; the lines after that are the story's own |
| `choice` | the category whose actions are the choices |
| `waypoint` | goes on to that waypoint once the waypoint's path is played, as the engine plays it: if anything shown follows it there (a line, a choice, a delay, another `waypoint`, an ending, music…), it is not taken, the last one with nothing shown after it deciding; what only sets variables after it runs first |
| `delay` | waits that many milliseconds, with the busy line, however short; then a `waypoint` with nothing shown after it is a timed jump, and text goes on after the wait |
| `if_block`, `else_if_block`, `else_block`, `endif_block` | conditions, which nest |
| `void` | `gameData.story.v = true`, `false`, `null` (not set), a string or a number; `v++`, `v--`, `+=` and the like |
| `game_over` | an ending, there |
| `text_input` | asks for a typed answer, kept in its `target`, `gameData.story.v`, then goes on to its `waypoint`: what its `js_unset` shows asks, its last line with the question, the lines before it posted first, and what its `js_set` shows is the reply ([`<<textinput>>`](../twee.md#links-what-happens-next)). One that stores personal data is never asked: the story goes on as if declined, and a line that would show the answer is left out. Personal data is a variable `engine.js` reads, as the engine reads what it sends on; with no `engine.js`, every answer is taken as personal. This is a rule of thumb, not the app's own: a name its engine only shows would be declined too, and an address sent without the engine reading it would be asked |
| `countdown` | a countdown of `js` milliseconds ([`<<countdown>>`](../twee.md#text)) |
| `urllink` | a web link, `js` its label, `\|`, then its address: posted as `label: address`, with `http://` before an address with no scheme, as the app opens it |
| `interface`, `endinterface` | the app's system interface, on and off: the choices between them are in capitals, as the app shows them; a waypoint reached both ways tests which, with `$__system` |
| `music`, `music_start`, `music_end` | music: left out, as chat plays none, and counted by `storyengine check` |
| `placement`, `netcheck` | the app's own services, not story: left out, and counted |
| any other type, like layout | left out, and counted by `storyengine check` |

Conditions take `gameData.story.v` (as `$v`), strings, numbers, `true`,
`false`, `null`, `==`, `!=`, `<`, `>`, `<=`, `>=`, `&&`, `||`, `!` and
`engine.visited()`, the waypoint's `visited()`, and
`engine.visited("Garden")`, that waypoint's (`0` for a name that isn't
one, which check reports). A comparison standing as a statement, in a
`void`, changes nothing, as in the app, and is noted. Values can also be
`engine.either(…)`, the engine's `either(…)`: one of its values, at
random, and `gameData.story.v.toLowerCase()` or `.toUpperCase()`, the
variable's text in lower or upper case. A single `&` between two tests,
each a comparison or a `!`, is `&&`, as JavaScript's result is true
where both are. `typeof gameData.story.v == 'undefined'` (or `===`,
`!=`, `!==`, with either quote) tests whether `v` is set, read as
`$v is 0`, where the story never gives `v` a value that would read so:
only strings that are neither blank nor `"0"` (which equals `0` here),
numbers that aren't 0 and `true`, never `false`, `null`, `""`, a value
it works out, `v++`, a typed answer (which can be `0`), a write it
can't read (as one in an `if`), one by an entry other than a `void`, or
one by `engine.js`; `storyengine check` notes how many variables are
read so. A
`text` entry that is only `;`, an empty statement, shows nothing, as in
the app.

**Speakers.** A `dialog` entry names the speaker of the next `text`
entry only, all its lines. Every other line is the story's own voice,
and posts plainly. `system`'s lines are in italics, as a line wholly in
square brackets is. Anyone else's start with their name in bold,
however many lines they have: `**Bob:** line`. The name is the ID
with its first letter in capitals.

Where who speaks depends on the path taken, the line picks its style as
it is played.

With a `styles.json`, a JSON object whose keys are the speakers' IDs
with a style, a `dialog` ID is matched as the app matches it: `system`
in any case is the system's voice, in italics; a key, as written, is
that speaker; and any other ID, which the app shows in no speaker's
style, is the story's own voice.

**Speakers' pictures.** A waypoints story in a package whose app shows
a picture beside each line, by its speaker, is shown in chat in another
way. The app's code is found by its shapes: a method putting numbers in
a map by string keys, at least half of them `styles.json` keys, each a
picture of the package (`resources.arsc`) or a number for none; and a
key `ID_typing` of a style's that the code gets from the map by name,
for a line in no style, which makes `ID` the default speaker. The style
the app looks up by name where it titles its notifications is the
story's service.

An iPhone app's `styles.json` names the pictures itself. The key it
does so under is found in the code: a method puts up the image named
by what it looks up under that key, or by what a method of the app's,
which storyengine runs, makes of that and the language. A style naming
`""` has no picture. The style of a line in none is the one with a key
on that the code tests before it sets what that first method gets
(`ID` again, for a style `ID_typing`). The code says nothing of a
service: it is the one speaker, if any, with the built-in mark of a
service's picture (below, and [GAMES-CAVEATS.md](../../../GAMES-CAVEATS.md)).

Then, in chat:

- A line in no style is the default speaker's, posted plainly: the only
  lines not in italics.
- A line of a style with no picture, as `system`'s, is in square
  brackets and italics, `_[Line lost.]_`, as the earlier games' system
  lines are.
- Any other speaker's line is in italics after their mark: the default
  speaker's name in bold, `**Alice:**`, from the strings file's value
  keyed by their ID, else the ID with its first letter in capitals;
  another's initials in bold, `**BO:**`, their picture's file name upper-cased
  where it has two or three letters (after any `_talking` or
  `_typing`), else a built-in emoji where storyengine knows the picture
  (by the SHA-256 of its file, or of the pixels of one out of an asset
  catalog), else the ID.
- These lines are heard as on a phone's speaker, a **call**: a call
  starts with such a line after a wait (a `delay` entry), the start or
  a rewind, and lasts till the next wait. As it starts, the default
  speaker's own picture is posted, captioned "incoming call", and each
  line of it after 🔊: `🔊 **BO:** _Bob answers._`. The service's lines
  and the system's are never on a call. Nobody types on a call: no
  "typing…" shows before its first line or any line while it lasts,
  though each waits as long as ever.
- Outside a call, a speaker's picture is posted, captioned with their
  mark's name or initials, the first time they speak in a playthrough;
  never on a call. A restart, a rewind or a past choice taken again
  starts a playthrough afresh.

`storyengine check -v` says when it is derived. A story with no such
code is shown as above.

**What is skipped.** A statement or condition the engine can't run,
like an array or a function other than `engine.visited()` and
`engine.either()`, is
skipped, and a condition taken as false. `storyengine check
stories/garden` checks each language, and says what it skipped and left
out as counts, like "skipped: 1 array assignments, as arrays aren't
supported", without the story's text.

**The strings file.** `strings_XX.json`, for the language of
`waypoints_XX.json`, is a flat JSON object of ids and their text. The
engine makes four special passages from it, as if the story had them:

- **`StoryBusy`:** the text of the one id like `story_…_is_busy`,
  for instance `"story_bob_is_busy": "[Bob has gone fishing]"`; an id
  ending `_is_busy_long` doesn't count.
- **`StoryBusyLong`:** the text of the one id like
  `story_…_is_busy_long`, posted at a delay of an hour or more.
- **`StoryWaiting`:** the text of the one id like
  `story_…_is_waiting_for_you`.
- **`StoryCheckpoints`:** where the one array of waypoint names set in a `void`
  (below) whose every waypoint's name is an id of the file has one, as
  `"Garden": "Morning"`, those are the labels, as the app looks them up, and
  `storyengine check` says so. Else `dialog_rewind_option_1`,
  `dialog_rewind_option_2` and so on, from 1 till one is missing, are the
  labels. Their waypoints come from the one array of waypoint names, of the same
  length as the labels, set in a `void`, as in `gameData.story.marks =
  ["Garden", "Shed"];`: label 1 is the first waypoint's, and so on. The passage
  is written as links, `[[label|waypoint]]`, as above; that array isn't counted
  as skipped. A label for `Start` replaces "Start of Story", and a waypoint
  listed twice is one checkpoint: its later labels are left out, and
  `storyengine check` says so.

Where two ids match for `StoryBusy` or `StoryWaiting`, as for two
characters, or no array or more than one fits the labels, that passage
isn't made, and `storyengine check` says why. Other ids are ignored. The
text is shown as written: a `[[`, `<<`, `$` or `::` in it is text, and
control characters are left out; a line wholly in square brackets is in
italics, as usual. A label has its `<i>` tags left out, and a `]]` or
`>>` broken by a space, as a choice's text has. A strings file that isn't
a JSON object of strings is skipped, and reported by `storyengine
check`; the story plays without it. One with no waypoints file in its
language is ignored, and `storyengine check` of the folder says so.
`storyengine check` lists what it made, as notes like "strings: made
StoryCheckpoints, 3 checkpoints".

Inside, a pause mid-waypoint becomes a passage of its own, named after
the waypoint and ` ~1`, ` ~2`…; an ending inside a branch, ` ~end`. A
waypoint whose name Twee can't take is named `~` and the name escaped.
