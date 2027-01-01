# Compiled ink packages

One of the [supported formats](README.md). To add such a game, see
[Game packages](../game-packages.md).

Some chat games are written in [ink](https://www.inklestudios.com/ink/)
and ship its compiled JSON in their Android package. The engine plays
such a story as it is interpreted, line by line, with no Twee made from
it: an ink runtime of its own reads the compiled parts, and a chat host
turns what they print into posts. Endings, checkpoints, rewinds, past
choices, fast mode and `kept:` work as for any story. Nothing about one
game is in the code: who speaks, which lines are directions to the app
rather than text, the story's day counter and the map are each found by
their shape in the package's own files, and a rule that finds nothing,
or more than one answer, makes nothing.

- **What is read:** the package is found as any game package is ([Game
  packages](../game-packages.md)). Each `.json` file up to four folders down in
  `assets/` that no other reader reads is sniffed: only its first 64 bytes are
  read. One that starts, after a byte order mark and spaces, with `{` and the
  key `"inkVersion"` is an ink part. Only a package with a part reads its other
  such files, whole: a flat object of at least 50 strings, in a language by its
  name, is a strings table, and the rest can hold a map (below). So a package
  with no ink reads no more than the sniffs. A file's language is the code after
  the last `-`, `_` or `.` of its name: `talk-en.json`, `strings_fr.json`.
- **Stories:** a story for each language that has both parts and a
  strings table, its id the folder's or package's, `_` and the
  language, its title the app's name in that language where the
  manifest has one. Parts in no language, or in a language with no
  table, are left out, and check says so.
- **What plays:** the part of ink such stories use: text, choices,
  diverts, conditions, variables, visit counts, random numbers and
  shuffles. A part that can't be read, or that uses functions, tunnels,
  threads, turn counts, lists, tags or rounding, leaves its story out,
  and check says why, naming each kind it met. A play is saved as its
  choices and replayed from them, so the story must play the same each
  time: its random numbers follow one fixed seed, and two plays with the
  same choices get the same ones.
- **Parts:** a story's parts play one after another: first those with
  no choice, by name (as a prologue is), then the others, by name. A part
  that reaches `done` goes on into the next, its globals carried over
  by name; the last part's `done` is an ending, as `end` is anywhere.
  Every `end` has an ending id made from the text around it, so the
  endings found keep counting when the package is updated.
- **A missing link:** a choice whose branch just stops, with nowhere to
  go on to, would end the play on an error. If the same choice goes on
  in the package's other languages, it is given their link. The knot
  must have the same choices there, leading to the same places, the
  other languages must agree on the link, and the knot it leads to must
  be in this language too. Nothing else is changed, saves carry on, and
  check says how many choices were mended and how many are left.

## Who speaks

The story's lines are read once, as written, for a speaker
convention: a line that starts with a capitalised word and `=`, as in
`Alice = Hi Bob!`. If at least half of its lines start so, with two or
three words each starting at least 1% of them, the most frequent is
the texter, the one the chat is with, and **every other line is the
reader's own**: one with another word or with none, the word and `=`
cut off. The texter's lines are posted with the texter's name as the
story writes it (`**Alice:** Hi Bob!`), and the reader's as their own
replies are, "**You**: On my way.", with no "typing…". Two words starting
the same number of lines, or no convention, make every line narration,
and check says so.

## Directions to the app

A line that is a word of three or more capitals and an argument, as
`PAUSE 10m DOZING`, can be a direction to the app rather than text. A
word is one only if it starts at least 5 lines and at least 95% of
them fit one of the shapes below, tried in order. Where a word stands
is learned too: on its own, after a speaker's `=`, or as a choice's
text; a use of it anywhere that holds under 5% of its uses, or one
that doesn't fit its shape, is posted as text and counted.

| Shape of the argument | What it is | What the chat gets |
|---|---|---|
| a length, `10m`, `30s`, `2h`, perhaps with a word in capitals after it, `10m DOZING` | a wait, with a status if it has the word | below |
| a time, `7:05` | the story clock set | nothing |
| one name, 90% of uses naming a picture of the package | a picture | the picture |
| one name, 90% of uses naming an `.mp3` of the package | a voice message | the clip |
| a whole number, 95% of uses after the texter's `=` | the texter typing | nothing: the bot's own typing and pace stand in |
| numbers or words in capitals | a music cue | nothing, counted |

The words themselves are the story's own, `PAUSE` or `HOLD` alike: a
story whose words differ but whose shapes are the same plays the same.
Lines are cleaned first: spaces and line breaks trimmed, tabs made
spaces, NULs dropped; an empty line is skipped.

## Waits, status and busy lines

- **A wait** takes its own length in the chat, scaled by
  `STORY_SPEED` and fast mode as any delay is.
- **A wait with a status**, as `PAUSE 10m DOZING`, is a delay that
  ends the turn. If the status is new, the delay posts a busy line
  last, in italics within square brackets, "_[Alice is dozing]_";
  the same status again posts nothing. The texter's next line ends the
  status, as coming back online, and posts nothing.
- **The busy text** comes from the story's strings table: the group of
  keys that has, after one prefix, a key for each status word in lower
  case (`presence-dozing`, `presence-errand`). If exactly one other key
  of the group has a text that ends in a space or `:`
  (`presence-shift`, "Alice is "), the line is that text and then the
  status's own in lower case ("Dozing" makes "Alice is dozing"); else
  it is the status's text alone. With no table, no such group or more
  than one, or a text with a line break in it, the wait posts no line,
  and check counts those.
- **A wait with no status** is a pause before the next line the chat
  posts, as `<<beat>>` is, up to an hour; a longer one, or one with no
  line after it before a question or an ending, is a delay, with no
  busy line (`busy: own only`, [Passages](../twee.md#passages)). A wait of 0 does
  nothing, and waits before a choice's reply move only the story clock.
- Every line of the bot's own about the story, its busy line, "_[The
  story is loading.]_" while a story is still being prepared, the first
  time it is played since a start, "_[The story was updated, so it goes
  on from Day 3.]_", "_[That checkpoint is gone; restarted from the
  start.]_" and
  "_[command unlocked: /story map]_",
  is posted the same way, in italics within square brackets. Busy lines
  a Twee story writes (`StoryBusy`) are posted as written.

## The story clock and days

A story can count days by its own clock, the time of day its waits and
clock lines make, as the app did. The engine keeps that clock apart from
the chat's real time:

- **The clock** starts at midnight of day 0, or, where the app's code
  gives a start (below), at that time of day, and runs on through the
  parts that have waits or clock lines; a part with neither leaves it
  alone, and its lines count toward no day. A clock line `h:m` sets it to that time
  of its day, or of the next day if that is earlier. A wait moves it
  on by its length; a wait over five minutes moves it k times as far.
- **Reading time:** the text the chat posts moves the clock on too, a
  minute for every 500 characters, as the app did. Each posting line
  but a typing line adds its length to a count, after the new-day rule
  below has looked at it, so the line itself is on the clock as it was;
  each time the count is over 500, 500 come off it and the clock gains
  a minute, so the rest carries on to the next line (500 characters
  move nothing, 501 a minute). A line counts after its speaker prefix
  (the prefix ends one space after its `=`), a picture or voice line
  with its head and name; the first line after a choice counts whole.
  Characters are counted as the app's strings count them, in UTF-16
  units: an emoji outside the Basic Multilingual Plane counts two. The
  app trims only spaces and line breaks from a line's ends and turns
  tabs into spaces, so a tab or another space character there counts.
  Waits, clock lines and cues count nothing, and neither do parts with
  no clock.
- **k** is 3 for a story with clock lines: a fixed number, measured
  from a game's own clock lines (`GAMES-CAVEATS.md`). A story with waits but no
  clock lines keeps its waits at their face value, k of 1. The five
  minutes and the reading time are fixed numbers too: the app's rules,
  which no story's content gives away.
- **A new day** starts at the first line the chat posts on a date of
  the clock later than any seen before: message, picture, voice or
  typing line alike.
- **The day counter:** a global the story reads, never sets, declares
  0, and compares or counts with, in a story with a clock, is its day
  counter, if exactly one is so. The engine adds 1 to it as each day
  starts, just after that day's first line, so that line sees the old
  value and the next the new one. A story with none, or more than one,
  has no counter, and check says why.
- **Floors:** a global declared 0 or more, that the story sets,
  compares only with numbers of 0 or more, prints, and takes numbers
  off, is an amount that never goes below 0: the engine sets it back to
  0 when it does, after each line. Other globals are left as they are.

## Day N checkpoints

In a story with days, the start is the checkpoint "Day 1", and each day
after it one of its own, "Day 2", "Day 3", reached where that day's
first line is posted. A turn that reaches a new day partway is cut
there, so the checkpoint starts its day. Where every choice of a
question starts the new day with its reply, as when no wait or clock
line comes between a choice and its reply, the checkpoint is the
question itself, so rewinding to it asks again; else it is just after
the choice. A rewind to a day plays its counter's step again, so the
story sees the right day.

Checkpoints are reached and kept from the start, but, as for every
story, `/story rewind` and the ending's ⏪ buttons offer them only once
the story has reached an ending ([**Rewinding**](../how-a-story-plays.md)).

## Dates and the app's own screens

What the app shows between the story's parts and days is posted as the
app's own lines, in italics and with no name, each after a pause of 7
seconds, at the story's speed:

- **Dates:** each part, and each new day, opens with its date and time
  in square brackets, "_[June 14, 2031, 8:40 AM]_", and a later day
  without the year, "_[June 15, 12:20 AM]_". On a "Day N" checkpoint it
  comes first, before the question where the checkpoint is one. The
  time is the story clock's. The months are the strings table's keys
  `…month…01` to `…12`, and the order of day, month and year is the
  language's.
- **Where the dates are from:** only the app's code has them. It is a
  .NET for Android app, whose assemblies are in a store,
  `lib/ABI/libassemblies.ABI.blob.so`, in the main APK or a split for a
  processor. In those that name ink's runtime, a date is six numbers in
  a row, a real year, month, day, hour, minute and second, given to a
  constructor. If there is one for each part, they are the parts'
  starts, in order. Otherwise, or with no month names, a new day after
  the first is posted as "_[Day 2, 00:20]_".
- **Screens,** if the package has a title screen in the story's
  language, one texture `…title…_LANG`: before the first part, the
  notice, the texture `…disclaimer…_LANG`; before the second, the first
  line of the table's `credits`; before the last, the table's
  `intro-distribution` with the name of the one logo, `Logo_NAME`, that
  `credits` doesn't name, the rest of `credits`, and the title with its
  picture, drawn over the one square texture beside it that is a full
  screen's. A screen whose files are missing, or ambiguous, is left out.
  The words of a screen that is a picture are posted as that picture.

## Pictures and voice messages

- **Pictures** are the package's XNB textures (32-bit color, 16-bit
  color, or PVRTC of 4 bits a pixel in an iPhone app), found by the name a
  picture line gives, case aside and a trailing `@…` cut off: the one
  texture of that name, from the folder that holds the most of the
  story's pictures; else, for `a-b`, the textures `a` and `b` in two
  folders, drawn as one, the top layer over the bottom one scaled to
  cover it; else the one `name_X` texture, a letter after the `_`,
  where no plain `name` exists. Several such textures and no plain one,
  or none at all, leave the line out, and check counts it. A texture is
  cropped to its pixels that aren't see-through, drawn on black and
  sent as a JPEG of at most 2 MB, read a few lines ahead of its line
  while other chats go on. The texter's picture is posted with the
  texter's name; the reader's, and a picture chosen as a reply, with
  "**You**:", and with the line just before it when the reader sent
  that themselves, from the reply keyboard or as their choice. A choice
  that is a picture is the button "📷", numbered when several show.
- **Voice messages** are the package's `.mp3` files, by the name a
  voice line gives: the one in the folder named after the story's
  language, else in `en`, else the one of that name. One from another
  language's folder is counted. Each is posted as a voice message of
  the texter's, on its own, never with a question's buttons: signalbot
  sends it as a voice message on Telegram, Signal and Discord. A clip
  over 2 MB, or no MP3, is not posted, and the log says so. The next
  line waits as long as the clip plays, up to a
  minute, at the story's speed.
- **Choices** are the ink's choices, as buttons, each with the reply it
  posts: the first message after it, said once as the reader's. A
  choice picked by typing its text, or words the model matches to it,
  posts none if the reply is only that text: the reader's message
  stands for it. A reply that says anything else is posted, as is any
  picked by a letter, a number or `/pick`.

## The journey map

A package can hold a map of the story's journey: a JSON file with
tables of points (each an integer id and `[tile, x, y]`) and one table
of paths between two of them (`"3-7"`), each drawn by a picture of its
name or made of other paths; a set of square map tiles numbered from 0;
the folder of path pictures; a global the story sets, to ten or more
point ids and never reads, that moves the reader on it; and perhaps a
strings-table key family naming the points, `place-3`. Each is found by
its shape: at least 90% of the paths' ends ids of one table, the tiles'
grid the width whose edges continue each other clearly better than any
other's, the path folder the one with pictures for at least 90% of the
paths. A package where any is missing, or ambiguous, has no map, and
check says why, by counts.

- **Posts:** the first move posts "_[command unlocked: /story map]_",
  then the map is posted after each move, captioned with what the
  strings table calls the point reached, and in full, every place reached, before the
  ending. `/story map` posts it at any time once the reader has moved,
  as for a map of an app's screen ([Maps](../pictures-and-maps.md#maps)).
- **Drawing:** the tiles around the journey, with the paths taken
  drawn over them in one dark colour, a dot at each place reached and a
  ring at the current one, the engine's own style; the positions and
  the tiles are the package's. A path with no picture is not drawn.
  Rewinds and past choices show the map as it was there.

## What is left out

- Music: its cues post nothing; check counts them.
- Subtitles for voice messages that only the app's code holds: the
  clips are posted without them, and check counts the clips taken from
  another language's folder.
- The app's picture effects, its scale, blur and tilt, and its fades:
  pictures are posted as they are.
- The app's own timing of bubbles, pictures and typing: the bot's pace
  stands in.

`storyengine check` says what it can't play: a part that can't run, no ending,
and, for a check alone, which plays a sample of 30 random plays, those that end
in an error, run out or stick; with none of these it prints `ok, interpreted, N
endings`. `storyengine check -v` counts what it learned: whether the parts'
dates were found, the app's own screens, the speakers' lines, each direction's
uses, the status words and where the busy text came from, the pictures and clips
found and left out, the questions where a day might not be stable, the day
counter, the floors, k and the map, and the sample's days, floors and endings on
a voice message. Neither shows any of the story's text.
