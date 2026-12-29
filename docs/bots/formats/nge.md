# Stories in the `.nge` node-graph XML format

One of the [supported formats](README.md). To add such a game, see
[Game packages](../game-packages.md).

Some game packages keep their story as a graph of nodes in XML, in
`.nge` files in folders of `assets/`, a file for each language, with
the interface's strings and the engine's settings beside them. The
format is one app engine's own and has no public name; "node graph"
alone is a general term for any story stored as nodes and the
connections between them, and other games use other node graphs. A
package's files:

```
assets/x/plot/story.nge             the root language's story
assets/x/plot/de/story.nge          German
assets/x/plot/fr/story.nge          French
assets/x/words/Localization.xml     the default strings
assets/x/words/de/Localization.xml
assets/x/game.cfg                   the engine's settings
```

The engine reads such a package as it reads one of Twee files, turning
each language into a story as if written in Twee, so endings, rewinds
and checkpoints work the same.

- **Files:** the `.nge` files, up to four folders deep, of the name most
  of them have; another, like a test graph, is left out with a note. The
  one in the folder nearest the top is the root language's, the others
  are in its folders, one for each language.
- **Languages:** `game.cfg`'s lines
  `localization.language.CODE.path=x/words/FOLDER` name each
  language's strings folder, the last line for a language winning; the
  root strings folder is the `default` language's, else the one most
  folders are in. A story folder is in the language whose strings folder
  has its name, the first line naming it deciding, and the root file in
  the first language whose strings folder is the root one, with no
  folder of its own (the `default` aside). Without a `game.cfg`, a
  folder's name is its language, `jp` being `ja` and `cn` `zh`, and the
  root file is English, unless a folder is; then it has no language.
- **Ids and title:** as for a game's other files: the folder's name, or
  the package's id, `_` and the language, `bob_de`. The title is the
  app's name, from its manifest, as for a waypoints story.

The file is `<narrative>` with `<settings>`, `<nodes>` and
`<connections>`. Each node is an element named after its kind, with an
`id`, and its own children: `<text value="…" color="N">` lines, a
question's `<answer1 value="…">` and `<answer2 …>`, a variable's
`<variable name="…" value="N">` and `<operator value="…">`. A
`<connection inputID="A" inputSocket="S" outputID="B">` leads from node
A's output socket S to node B: the format names the node a connection
leaves its "input". The XML is read leniently, a bare `&` being text,
as the apps' own reader takes it.

| Node | What it does |
|---|---|
| `startNode` | where the story starts, `Start` |
| `narrativeNode` (also spelt with one r) | its texts, a line each; an empty one shows nothing |
| `questionNode` | its text, a line, then a choice of its answers: the first goes on by socket 0, the second by socket 1 |
| `waitNode` | a delay of its `delay`, in seconds, rounded up, at least a second; a text of its own is its busy line; with several ways on, one at random after it |
| `variableNode` | `=` sets the variable to the value, `<` takes the value away, and any other operator adds it, as the apps' engine does |
| `conditionNode` | compares the variable with the value, by `=`, `!=`, `<`, `<=`, `>` or `>=`: true goes on by socket 1, false by socket 0; an unknown operator is false, and check reports it |
| `checkpointNode` | goes on; a checkpoint (below) |
| `endNode` | an ending |
| `defaultTextNode` | lines shown for other nodes (below) |
| `defaultNotificationNode` | the app's reminders (below) |
| any other node | goes on |

A node with several ways on, other than a question or a condition,
takes one at random, as the apps' engine does, and one with none ends
the story there. Variables are whole numbers, 0 until set. A line in
a colour of the `<mapColors>` other than its kind's own, from
`<nodeTextColors>`, is in a tag of its colour, `<c3>…</c3>`, so shown
in bold, unless `StorySpeakers` names `c3`. A text's `delay` counts
half-seconds, 1 s if it has none: one of five seconds or more is a
`<<beat>>` before its line (an empty text's before the next line of
the passage), the designer's pause; a shorter one is about the
engine's own pause to read a line, and left to it. These stories
play at the bot's one pace, as every story does. A text's
`alignment` is left out, and a node's `title`
and the texts of variable and condition nodes, the editor's notes, are
never shown: check counts the notes.

A variable, condition or wait node, or one with no lines, is played in
the passage that leads to it, up to 256 such nodes in a passage: past
that, one is reached by a link to a passage of its own, so nodes that
many branches share are not copied for each. Another node is a passage
named `n` and its id, `n42`.

**Default nodes.** Output socket S of a `defaultTextNode` leads to the lines
shown for nodes of the kind the apps' engine numbers S + 1: the start is 1, an
ending 2, a narrative 3, a checkpoint 4, a question 5, a wait 6, and so on. Its
nodes are no passages of their own, nor reported as unreachable. The start's
lines are posted as the story starts, an ending's at each ending, and a
checkpoint's at each checkpoint, their conditions and variables as in the story;
the wait's lines are `StoryBusy`, and, as the app shows them at every wait, the
busy line is posted at every delay (`busy: every delay`). A
`defaultNotificationNode`'s socket for a question leads to the reminders of a
question left unanswered: the first is `StoryWaiting`. Its socket for an ending
leads to the reminders the app schedules as an ending is reached: they are
`StoryAfterEnd`, each text with words a post, after its own `delay` and those of
the texts before it, added up, following each node's first way on; one due with
the one before, no delay between, joins its post. Its others are left out, as
chat posts none, and check counts them.

**Checkpoints.** The checkpoint nodes, in the order a walk from the
start first reaches them, are `StoryCheckpoints`, labelled from the
strings tables (`Localization.xml`, a spreadsheet's XML, each row's
first cell a key and its second the text): by the keys of the one
prefix that, followed by a node's id, names more checkpoints than any
other, and half of them or more, as in `mark_42`. The language's table
is read first, then the default one. `Start` is labelled by the key of
its own id, or else of the first node of the start's default lines,
if there is one. A checkpoint with no label is left out, and check
says so.
