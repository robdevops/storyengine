# The chat format

A story told as a chat: each line is a message, `Alice: text`, or a
line in square brackets for the rest, a picture, a wait, an ending. The
lines are the same in Twee, so in Twine, and in
[ink](https://www.inklestudios.com/ink/), so in Inky.
For a first story, [this guide](first-story.md) is shorter.

All the pages are in the [index](README.md). How a story looks is in
[Looks](looks.md), and other languages in [Translations](translations.md).

A Twee story is one if a line of it opens a chat: `[chat Alice]`, or `[group
Neighbours: Alice, Bob]`. The standard field for a story's format, `"format":
"campfire"` in its `StoryData`, says so as well: Twine writes it by itself in a
story made with [our format](twine.md), and a story without it plays the same.

```
:: StoryTitle
Night walk

:: Start
[chat Alice]
[day Day 1, evening]
Alice: Are you awake?
[picture gate.png: Look at this!]
[[Some hedgehog, surely]]
[[Go and see|Go]]

:: Some hedgehog, surely
Alice: Its lantern is lit, though.
[Alice is asleep 8h]
[ending A quiet night: Nothing happened.]

:: Go
Alice: Stay on the line.
[[I'm right here|Gate]]

:: Gate
[wait 25m]
[group Garden keepers: Alice, Bob]
Bob: Who left the gate open?
[ending Three keepers]
```

In ink, the settings are tags that open the file, `title` its
title. It too is a chat story by a line that opens a chat:

```
# title: Night walk

[chat Alice]
Alice: Are you awake?
* [Some hedgehog, surely] -> quiet
* [Go and see] -> go

== quiet
Alice: Its lantern is lit, though.
[ending A quiet night: Nothing happened.]
-> END

== go
Alice: Stay on the line.
* [I'm right here] -> gate

== gate
[ending Three keepers]
-> END
```

## Messages and bracket lines

| Line | What it does |
|---|---|
| `Alice: Are you awake?` | A message. A name is a speaker's only if a `chat`, `group` or `joined` line anywhere in the story has it; before any other, the line is text. The space after the colon can be left out, and a line with nothing after it, as where its variable is empty, is not posted |
| `[picture gate.png]`, `[picture gate.png: Look!]` | A picture, and its caption. From whoever spoke last, or, after a name (`Bob: [picture gate.png]`), from them; so for the next three. |
| `[voice steps.mp3]`, `[voice steps.mp3: I can hear steps]` | A voice message, and its words. The player shows them under it |
| `[video fox.mp4]` | A video; it can have a caption, as a picture can |
| `[location North gate]` | A place on the map |
| `[chat Alice]` | What follows is in the private chat with Alice |
| `[group Garden keepers: Alice, Bob]` | What follows is in that group, of those people. Later, `[group Garden keepers]` goes back to it |
| `[Bob joined]`, `[Bob left]` | Someone comes into the group, or goes. In a private chat such a line is left out, and the check says so |
| `[wait 8s]` | A wait. From 30 seconds, in a private chat, it shows `[Alice is busy]`: see *A wait's busy line* |
| `[Alice is asleep 8h]` | A status of your own, shown while it waits: any words that end in a length. In a private chat, a plain `[wait …]` says "is busy" by itself; in a group, write `[Alice is busy 25m]` |
| `[Alice is offline]`, `[Alice is busy]` | A status with no length: shown, with no wait, in a private chat or a group |
| `[day Day 2, evening]` | A new day, shown, and a checkpoint of that name |
| `[time 21:14]`, `[skip 3h]` | Sets the story's own clock, or moves it on, with no wait. Waits move it too |
| `[ask pet Name the hedgehog]` | Asks for a typed answer, kept in `$pet` (in ink, `pet`) |
| `[music chase.mp3]`, `[music chase.mp3 once]` | From here on, this music plays, over and over; or once, and then the music before it again |
| `[music off]` | No music from here on |
| `[sound door.mp3]` | A sound effect, heard once as the story gets here, over the music, which goes on. Nothing is shown |
| `[profile Alice alice.png: Keeps the garden.]` | What the profile of a person or a group shows from here on, in a player that has profiles: the picture, the words after the colon, or both. What a line doesn't name stays as it was, so `[profile Alice night.png]` changes only the picture; `[profile Alice:]` takes the words away. Once Alice has written in the story, each such line also posts *[Alice has updated their profile]*; before that, it says nothing, as it is how they start out. A group's never does. A name that is no group's and can't speak in the story has none: the line is then shown as a status |
| `[checkpoint The gate]` | One more place an ending can go back to |
| `[ending Still on: Nobody found out.]` | An ending: its title, and its last words, if any |

- **Lengths** are `5s`, `20m`, `3h`, `1h30m`, `1d`, up to 30 days.
- **A wait's busy line** names who the private chat is with; a group shows none,
  unless you write a status there. It is in the story's language, by the end of
  its file's name (`_de`), or English with none. A status shown since they last
  spoke, like `[Alice is offline]`, stands in its place. In `StorySettings`,
  `busy: own only` shows none, and `busy: every delay` one at shorter waits too.
- **Bold, italics and strike** are Markdown's: `**bold**` or `__bold__`,
  `*italics*` or `_italics_`, `~~strike~~`. They work in messages, captions,
  system lines and an ending's last words; a button shows its words without the
  marks. The marks touch the words they style, at the start of one and the end
  of one, so `2*3*4` and `snake_case` stay as written. The tags `<b>`, `<i>` and
  `<s>`, each closed, do the same. In ink, a line can't start with `*` or `~`
  (see [Characters to take care with](#characters-to-take-care-with)): a
  speaker's name before them is enough.
- **Sound effect or voice message?** `[sound …]` is a door or thunder
  that the reader hears; a recording sent in the chat is `[voice …]`.
  Readers never hear one late: not after time away, nor on going back.
  An effect takes no story time, so add a `[wait 3s]` where it should
  finish first. Up to three play at once.
- **The words that start a line** (`picture`, `chat`, `ending`) are
  English in every language, in small letters. A status can be in any:
  `[signal lost 5m]`.
- **Choices** are the format's own: Twee's links, ink's `*` and `+`.
  The one picked is posted as the reader's message, and is the only way
  they speak: no line is written for them. In Twee,
  `[[Go home^Go home, it's late.|Home]]` shows the words before the `^`
  and posts those after it. Square brackets in a typed answer become
  round ones.
- **One reply alone is a button too.** `[[I'm right here|Gate]]`, the
  passage's only link, waits for the reader to tap it, as a lone
  `* [I'm right here] -> gate` does in ink. A link with no words of its
  own, `[[Gate]]`, goes straight on when it is the only one, as
  `-> gate` does.
- **A choice can be a picture:** `[[picture gate.png|Gate]]` in Twee, `*
  [picture gate.png] -> gate` in ink, or `picture gate.png: Our gate` with a
  caption. In a chat bot, which can't put a picture on a button, the pictures
  come first, then a button for each: `📷 Our gate`, or `📷 1`, `📷 2` with no
  captions.
- **An end with no `[ending]` line** counts as an ending of its own only
  if the story has no `[ending]` line at all.
- **Every day is a checkpoint**, with no line for it, so an ending of a
  three-day story offers each later day. The opening day makes none:
  starting again is always offered. `[checkpoint …]` adds others, for
  example before the last decision. Right before or after a `[day …]`
  line, it only gives that day's checkpoint another name.
- **A flashback, or a trip through time:** `[day …]` takes any words and
  `[time …]` any time of day, an earlier one too: `[day Ten years ago]`,
  then `[time 09:30]`. The reader's list of messages goes on in the order
  told, and what `[set …]` keeps stays as it is.
- **Reminders** follow an unanswered question, at 1 hour and at 24, in a group
  too. They name the last speaker, using the story's language: `[Alice is
  waiting for you]`. `reminders` ([Settings](#settings)) gives other times, or
  none.
- **In Twee, variables, links that wait and more** work in a chat story too, and some of
  Twee is ignored: see [More of Twee](twee.md).

## If: lines shown only sometimes

In Twee, a story remembers with `[set …]`, and `[if …]` shows lines, or
offers choices, only if something holds. Each is a line of its own:

```
:: Stone
[set has_key]
Alice: There's a key under it.
[[Try the gate|Gate]]

:: Gate
[if has_key]
Alice: It opens!
[[Go in|Garden]]
[else]
Alice: Locked.
[end if]
[[Go home|Home]]
```

| Line | What it does |
|---|---|
| `[set has_key]` | Notes that it is so |
| `[set trust to 3]`, `[set pet to "Rose"]` | Keeps a number or words; words are in double quotes |
| `[set trust + 1]`, `[set trust - 1]` | Adds to a number, or takes from it. A number never set starts at 0 |
| `[if has_key]`, `[if not has_key]` | What follows is shown only if it was set, or only if it wasn't |
| `[if trust > 2]`, `[if pet is "Rose"]` | A comparison: `is`, `is not`, `>`, `<`, `>=`, `<=`. `and`, `or` and `not` join them |
| `[else if trust > 0]` | What to show if nothing above held, and this does |
| `[else]` | What to show if nothing above held |
| `[end if]` | The end of it. Every `[if …]` needs one, in the same passage |

- **A name** has letters, digits and `_`, starts with no digit, and has no
  space: `has_key`. The answer to `[ask pet …]` is kept in one, so
  `[if pet is "Rose"]` works. To show one in a message, put a `$`
  before it: `Alice: Come here, $pet!`
- **An `[if …]` can be inside another**, with its own `[end if]`.
- These are SugarCube's `<<if $has_key>>`, `<<elseif>>`, `<<else>>`,
  `<<endif>>` and `<<set $has_key to 1>>`, which can still be written,
  also within a line. Harlowe's, `(if: $has_key)[…]`, don't work.
- In ink, use ink's own: `VAR has_key = false` at the top,
  `~ has_key = true`, and `{has_key: … - else: … }`.

## Settings

Lines of `StorySettings`, or tags that open an ink file. How a story looks is
set here as well ([Looks](looks.md)). Others, like `kept`, are in [More of
Twee](twee.md). The last three are off unless `on`:

- `reminders: 1h, 24h`: how long after a question is asked each reminder
  of it comes, if it is still unanswered: up to 10 lengths of a minute or
  more, a comma between two. `reminders: off` sends none. These two times
  are what a story with no such line has.
- `music: rain.mp3`: music that plays over and over under the whole
  story, until a `[music …]` line changes it.
- `skip delays: on`: no wait is over 5 seconds. The story's own clock
  still moves by the whole length.
- `show countdown: on`, `show time away: on`: for a player that shows how
  long a wait has left, or how long the reader was away.

## Files

A story is one Twee or ink file, which defines all of it, its look too,
and a folder `media` with its pictures, voice messages, music, videos and
fonts. Another language can be a file of its own:

```
stories/night-walk/
  night-walk_en.twee      or night-walk_en.json, exported from Inky
  night-walk_de.twee
  media/
    gate.png
    gate_de.png           shown in the German story in place of gate.png
    steps.mp3
```

- **Pictures**, profile pictures too, are PNG or JPEG files up to 2 MB, **voice
  messages** MP3 files up to 2 MB, as **sound effects** are, **music** MP3 files
  up to 20 MB, and **videos** MP4 files. A file missing, too large or of another
  kind is left out: its caption is posted alone, or `[picture]` if it has none,
  and a note, or `storyengine check`, says why. Only files in `media` are read.
- **From Twine**, use *Build → Export As Twee* (Twine 2.6 or later). The file
  starts at the passage Twine marks as the start, or at `Start` when none is
  marked. The story format chosen in Twine doesn't matter, as the player plays
  the story itself. Twine's own *Play*, *Test* and *Publish* know the bracket
  lines once [our format](twine.md) is added to it; under any other format they
  show them as text.
- **From Inky**, use *File → Export to JSON*, as an `.ink` file can't be read. A
  `.json` file that isn't an exported ink story is ignored. What plays: knots,
  stitches, choices, gathers, variables, conditions, sequences, cycles,
  shuffles, `RANDOM` and `SEED_RANDOM`; functions, tunnels, threads, lists and
  external functions don't, and `storyengine check` says so of a story that has
  them. Random picks follow ink's own rules: a shuffle shows each of its parts
  once before any comes again, and a play loaded again goes the same way. Bold,
  italic and strike tags (`<b>`, `<i>`, `<s>`) and character codes like `&amp;`
  in a line, a choice or a question are shown as in Twee. Of a Twee and an ink
  file with one name, the Twee one is read.

## Characters to take care with

Square brackets, colons and letters with accents are safe in both
editors. In Twine, a line can't start with `::`, and what looks like a
macro (`<<`) or a link (`[[`) is one. In ink, some characters have a
meaning of their own; write a `\` before each to show it:

| In a line | ink reads it as | Write |
|---|---|---|
| `#` | the start of a tag, not shown | `\#` |
| `//` | a comment: it cuts a web address short | `\/\/` |
| `\|` | an error, but in `{ }` | `\\|` |
| `{`, `}` | code | `\{`, `\}` |
| `->` | a jump to a knot | `\->` |
| `*`, `+`, `-`, `~` as the first character | a choice, a gather, code | `\*`, `\+`, `\-`, `\~` |

A line can't start with `==`, `TODO:`, `INCLUDE` or `VAR`, even with a
`\`; with a speaker's name before them, it can.

- **A choice's square brackets** are ink's: `* [Go and see]` shows the
  words on the button. `* Go and see` does as well, and is not posted
  twice.
- **An answer's variable** has to be declared: `VAR pet = ""` for
  `[ask pet Name the hedgehog]`.

An `[ask …]` whose variable starts as a number, `<<set $age = 0>>` in
`StoryInit` or ink's `VAR age = 0`, keeps an answer that is a number as
one, so `$age + 1` adds. In Twee any other answer is kept as text; in
ink it leaves the variable as it was. A `<<textinput>>`'s answer is
always text, as in Twine.

## What readers see

The [player](player.md) shows a list of chats and the messages in bubbles, with the
story's clock beside them; pictures, videos and voice messages in the chat; profiles,
music, sound effects and the story's own look; and, if the story turns them on, how
long a wait has left and how long the reader was away.

While a play goes on, choices already made stay closed. An ending offers the checkpoints
the play has passed, and to start again.

## In a chat bot

The same file plays on Signal, Telegram, Discord or Slack, with a bot of your own (see
the [main README](../../README.md)). A bot has less to show with:

- It leaves out profiles, music, sound effects, skins, the story's clock,
  `show countdown` and `show time away`. So let a message mention a sound that matters.
- It posts a voice message's words with it, or right after it.
- It posts only within a day of the reader's last message, so a reminder at a day comes
  at 23 hours, and a later one not at all.
- It posts a video only up to what the chat service takes.
- `StoryExtras`, `StoryAfterEnd`, `released`, `category` and `formerly` are for the bots
  only.

## Checking a chat story

The player and the editor point out lines that look misspelt. `storyengine
check` finds more. It is part of [the `storyengine`
program](../../README.md#the-storyengine-program):

```
storyengine check -v night-walk
```

It reports what can't be played, passages nothing leads to, and, with the line
or the knot:

- a word that is perhaps a misspelt keyword (`[pictrue gate.png]`), with
  a suggestion, and a keyword with something missing after it;
- an `[if …]` with no `[end if]`, and the other way round;
- Harlowe's `(if: …)`, and a story of messages with no line that opens a
  chat;
- a web page from Twine, or an `.ink` file, and what to export instead;
- a speaker's name with nothing after its colon;
- `[Bob joined]` or `[Bob left]` in a private chat, met in 40 plays of the story;
- in Twee, a line after an `[ending]`, never reached, or a choice just
  before one, never offered;
- a length that isn't one, as in `[wait 20 min]`, or in `reminders`;
- a name before a colon that no `chat`, `group` or `joined` line has, if
  it is used more than once, is like one that a line has, or has a
  picture or the like after it: any other is taken for plain text;
- a picture, voice message, video, music, sound effect, font or skin's sound
  that is missing, too large or not of its kind;
- a wrong value in a skin setting;
- in ink, an `[ask]` whose variable isn't declared;
- a story with no `[ending]` line, or where nobody can speak;
- a translation file it ignored, and why, and how many lines of a
  translation are left in the first language.
