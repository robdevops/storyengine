# Story engine: details

Back to the [README](../README.md).

## Settings

signalbot passes an addon server called `story` every `STORY_` variable
from its environment file.

| Variable | Default | What it does |
|---|---|---|
| `STORY_STATE_DIR` | set by signalbot (`addons/story` in its state directory) | where `story.json` and the log are kept |
| `STORY_DIR` | `stories` in `STORY_STATE_DIR` | the story files: `.twee`, `.tw` or `.txt`, one story each |
| `STORY_SPEED` | `1` | every pause and wait is multiplied by it: `0.05` to test a story quickly |
| `STORY_STARTER_ONLY` | `false` | `true`: in a group, only whoever started the story may choose |
| `STORY_MEMLIMIT` | `64MiB` | the engine's memory limit |

A story's id is its file name without the extension, in lower case:
`relay.twee` is `/story relay`. Stories are read when the engine starts,
so restart signalbot after adding one.

## How a story plays

- **Who plays:** each chat has its own playthrough: one story at a time,
  with its own place and variables.
- **Lines:** sent one at a time. Each waits a pause scaled to its length:
  1.5 seconds plus a little per character, at most 8 seconds.
- **At a choice:** the choices are posted, numbered, with `/pick 1 ·
  /pick 2`. The story waits for a pick, however long that takes.
- **In a group:** anyone may choose, first come, unless
  `STORY_STARTER_ONLY` is set. A press shows who chose:
  "Alice ➜ Go left".
- **Endings:** at an ending, the chat is told how many of the story's
  endings it has found.

## Buttons

On networks with buttons (Telegram, Discord, Slack), `/story`'s answer
is the story's panel.

- **While the story runs:** the panel has a 📍 Where am I? button.
- **At a choice:** its buttons become the choices. They're labelled with
  the choices' text, or their numbers if a text is over 32 characters.
- **After a choice:** the panel goes back to 📍.
- **Why a watch:** signalbot only lets an addon change an answer's
  buttons while that answer's watch is live. So `/story` starts a watch,
  for up to the addon block's `watch_max` (24 hours is best).
  - While it's live, replies to the story's messages go to the engine,
    which ignores them, rather than to the model.
  - Once it ends, or after a restart of signalbot, the buttons stay as
    they were. `/pick` still works, and `/story` makes a new panel.

The engine decides by each chat's own context (`buttons`), never by
network name. On Signal there are no buttons, so `/pick` is the way to
choose.

## Long waits

The bot lets an addon post in a chat only within 24 hours of the chat
last using it: a command or a button press.

- **Within that window:** a wait that ends in time plays as written.
- **Past it:** before a wait that would end later, the story posts a
  note: "The story goes on in 2 days. If nobody here has used it since,
  send /story then to carry on."
- **When the wait ends outside the window:** the story pauses. `/story`
  carries on at once, posting what was due.

## Restarts

A playthrough, with its place, its variables, the lines still to send
and when the next is due, is saved in `story.json`. After a restart,
each one carries on at its time. A step that came due while the engine
was down plays at start, one line at a time with the usual pauses.

## What it keeps

`STORY_STATE_DIR/story.json`, rewritten whole on each change:

- for each chat, by signalbot's pseudonym:
  - the playthrough: the story's id, the passage, its variables, the
    lines still to send, the open choices, timings, the starter's
    pseudonym and the panel's watch;
  - the endings found, by story;
- outbox ops the bot hasn't read yet, for at most an hour.

`storyengine.log` (moved aside past 4 MiB) records stories loaded and
their problems, starts, stops, pauses and endings found. It never holds
a story's text or anything a chat said.

## The protocol

The engine is an MCP server on stdio that speaks signalbot's addon
extension. Its tools, all for the bot alone:

| Tool | What it is |
|---|---|
| `story` | `/story`, a direct command (`{args}`) |
| `pick` | `/pick`, a direct command (`{args}`) |
| `press` | the panel's buttons' `onPress` (`{press}`) |
| `reply` | the panel watch's tool, which ignores what it's given |

- **The panel:** `/story`'s result carries the panel's buttons and its
  watch (`replies: true`).
- **Changing the panel:** a `buttons` op on that watch changes its text
  and buttons.
- **Posts:** lines, choices and endings are outbox posts.
- **Ending:** at an ending, `/story stop` or another story, the panel is
  closed and its watch ended with `unwatch`.
