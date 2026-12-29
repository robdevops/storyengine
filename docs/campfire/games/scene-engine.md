# Scene-engine games

One of the kinds of [game the player opens](README.md).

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
  the scripts can also name without the extension. A browser that plays
  Ogg Theora plays it in its own video element; one that does not
  (Chromium) has it decoded by the player itself, frame by frame, as the
  Theora I specification decodes it (a packet's Huffman-coded tokens,
  its blocks' prediction and motion, the inverse transform and the loop
  filter), and drawn at the clip's own frame rate on a canvas in the
  object's place, a late frame being decoded and skipped, the latest
  one drawn. The decoder draws the pictures only: a clip's sound track,
  if it has one, is not played on that path. A clip that cannot
  be decoded is left out, and the scene goes on as it would after it.
