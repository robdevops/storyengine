# App code

For the [games the player opens](README.md) whose story is Twee or waypoints.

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
  `|`, as `StorySettings`' `choices: joined` ([Twee games](twee.md)). A look or code
  stored by an older player keeps the old rule (two or more plain links
  make a choice) until the package is loaded again.
- **Speakers.** Used only if one of their names is a speaker's tag or `<<d>>`
  speaker in the story. A method whose `packed-switch` cases each return a
  colour (`"#rrggbb"`), with the fall-through the default colour, and a
  `String[]` of the same size filled in its class's static initialiser: the
  speaker names, in case order. A case can also load its colour string and jump
  to a return shared by the cases. With more than one such method (one for each
  kind of device, say), the one used is the one reached, within four calls, from
  a method that lays out rows (one calling `LayoutInflater.inflate`), else the
  first. A line with a speaker's tag is all bold in that colour, other story
  lines in the default colour; lines in brackets keep the player's system style.
  A speaker the code doesn't name gets a colour of the player's own. These
  speakers are used over the story's own `StorySpeakers`, and no name is shown
  before a line, as in the app. With speakers found, the pacing is the app's
  too: a line follows the one before after 1 s, plus 4 s per 120 characters of
  it (three times that in Japanese), plus 1 s; a choice 1 s, plus 1 s per whole
  30 characters of its question; the first line 2.5 s after a choice; any wait
  without its own busy line shows the strings file's one. Fast: a second each,
  waits 3 s. Choice buttons are bold, except in Russian. An ending is a button
  labelled with the strings file's `display_system_message`, which opens
  `dialog_game_over`, with `dialog_rewind_story` leading to the rewind points.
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
- **Pace.** A method that takes a `String`'s length as a double and divides by a
  constant 120 (a time per 120 characters). Its first double constant of more
  than 1 and less than 10, other than the 4 s per 120 characters, is the wait
  after a pick it starts from: 1.5 s in the apps of the first form, 2.5 s in
  those of the second (*Speeds*, in [Twee games](twee.md)). A `"ja"` it loads
  makes the per-character part three times as long in Japanese, a 0.1 s constant
  gives the app its Superfast speed, and a `<<slow>>` it loads its `<<slow>>`
  and `<<fast>>`. Where two methods give different paces none is kept; a game
  whose speakers were read but not its pace plays at the second form's.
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
  - While the page is hidden, or a screen of the app covers the story ([Screens
    a button opens](app-look.md#screens-a-button-opens)), rows that come play no
    sound; when the story shows again, they sound once, as the app lays them out
    then: a choice's own sound if a choice came, else a message's. The settings
    and dialogs do not cover it. The music follows its own rules
    ([Music](README.md#music)).
  - Game files stored by an older player keep its choice of sounds
    (by name, among those the code names for a Twee game) until the
    package is loaded again; a choice made and a typed answer are
    silent for them too. A package whose code takes more than 5
    seconds to read for its sounds is treated the same way: the
    reading stops, and nothing of it is kept.
