# Unity builds with SceneCanvas graphs

One of the [supported formats](README.md). To add such a game, see
[Game packages](../game-packages.md).

Some chat games are made in Unity with a node-graph kit whose story is a
`SceneCanvas` object for each day: a graph of nodes, each a script class, in the
order the canvas lists them (its `windows`), each line an I2 Localization term
translated into the game's languages. The engine reads such a game as a story as
if written in Twee, one story for each language, so endings, rewinds and
checkpoints work the same. How the build and its terms are found is the Unity
read's ([Unity builds](unity.md#stories-in-unity-builds)); this page is how the
graphs become a story.

- **Passages:** a day's start is `Start` for the first day and `d2`,
  `d3`… for the others; a node that shows a line is `d` and its day,
  `n` and its index in the canvas, `d2n417`. A death's retry of a node
  is the node's name and `r`, and a choice's wait before a node its
  name and `w`. The canvases' titles and other names are never read.
- **Who speaks:** the chat's contacts are `c1`, `c2`… in the order the
  game keeps them, named in `StorySpeakers` by the game's own names,
  read when the story is read. With one contact speaking, it is the
  `default speaker`; with more, each line is in its speaker's tag.
- **Flags:** the game's optional items are `$o1`, `$o2`… in the order
  of its list of them, false until obtained.

| Node | What it does |
|---|---|
| `StartNode` | a day's start: its first line comes at once, with no wait or "typing…" |
| `TextNode` | its line, then on |
| `DecisionNode` | its line, then a choice of its two options, both kept when they lead to the same node; one with no text is "…" |
| `DeathNode` | its line, then the retry of the node it leads to, the flags kept, as the game's retry is |
| `NextChapterNode` | its line, then the next day's start, the day the canvas leads to |
| `EndNode` | its line, in brackets, said by no one: an ending |
| `ObtainOptiStoryNode` | `<<set $o3 to true>>`, then on |
| `OptionalStoryNode` | `<<if $o3>>` its other way on `<<else>>` its way on `<<endif>>`; with no item, its way on |
| `StatisticAddNode`, `StatisticCalculationNode` | on: statistics are left out, and counted |
| `AddContactNode`, `SwitchContactNode` | on: the contact panels are left out, and counted |
| a content node | read only as the line of the node that holds it |
| any other node | on, and counted |

A node that shows no line is played in the passage that leads to it,
up to 64 in a row and 256 in a passage, past which it is a passage of
its own; logic nodes that lead round to themselves are cut, and
counted. The lines of deaths, of a day's end and of the endings, which
the game shows only as phone notifications, are posted as the others
are, as a notification would arrive in the chat.

**Timing.** Each line comes as the game times it, with a `<<typing>>`
([Text](../twee.md#text)), and the story's pace is zero. A node's wait is its
hours, minutes and seconds, a part that isn't a number or is below 0
being 0, at most 30 days. Its typing time is the game's: 0.45 s and
0.065 s for each UTF-16 unit of the line in the story's language, plus
the node's own extra, at least 0.25 s and at most 4 s more than the
extra, worked out in single precision as the game does. A line the
contact types comes its wait and typing after the line before it,
"typing…" shown from 0.2 s into its typing; a death's, a day's end's
and an ending's come their wait and typing after it with no "typing…",
as the game shows none for them. A wait the game shows as the contact
busy, of 10 seconds or more or of any minutes or hours, is a delay
before the line, `[[delay 40s|d1n5]]`, and its line comes its typing
after it ends: real time, as every delay is, with the busy line at a
delay of 30 seconds or more, as for every story. A choice that leads to
a line after such a wait leads to its `w` passage, the delay alone. A
retry comes its typing after the death's line, with no wait. A line
whose term the language lacks is left out, with its wait, and counted.

**Days and endings.** Each day's start is a checkpoint, `Day 1`,
`Day 2` and on, so once an ending is reached the story can be rewound to a
day, its flags as they were on reaching it: those of later days are
dropped too, where the game's own day replay keeps every day's but
its own. A canvas's next day is followed only from its
`NextChapterNode`, so a last day's link back to the first, with none,
is never followed. The endings have no names.

**The game's words.** The reader can give the story the game's own
words, from its terms in the story's language, for three of the
engine's small texts: the busy line, `StoryBusy`, and the reminder of a
question unanswered, `StoryWaiting`, each in brackets, shown as
written but for tags; and the word before a day's number in its
checkpoint's label, `Round 2` for a word "Round". Without them the
engine's own are used: `[user is away]`, its reminder and `Day 2`.

A Unity build's reader takes them, in every language, from the I2
terms the game shows them with, chosen by key and never by their text:
the busy line from the contact's away text (the one `Others` term
whose key ends in ` AwayText`), else the game's away status; the
reminder from its reminder notification; the day word from the header
of its day statistics. A term the language lacks falls back as the
source says, as a line's does. A word is taken only if it is one line,
not blank, at most 80 characters (40 for the day word), with no `[[`,
`<<` or `>>`, the day word one word with no digit, and the others
wholly in brackets once put in them; else the engine's own stays, and
the story's notes say which and why, with code names only.

`storyengine check` counts what was left out, by kind, and the links
it could not follow, and shows none of the game's text.
