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
| `STORY_MEMLIMIT` | `64MiB` | the engine's memory limit |

A story's id is its file name without the extension, in lower case:
`relay.twee` is `/story relay`. Stories are read when the engine starts,
so restart signalbot after adding one.

### If signalbot says "server exited"

signalbot doesn't log an addon's errors, so run the engine by hand to
see why, with the bot's settings, and press Ctrl-D to end it:

```
sudo env STORY_STATE_DIR=/var/lib/private/signalbot/addons/story /opt/signalbot-addons/storyengine
```

The usual cause is a folder in `STORY_STATE_DIR` that the bot's user
can't write, such as one made with `sudo`: give it to the bot's user
with `sudo chown -R --reference=/var/lib/private/signalbot
/var/lib/private/signalbot/addons`. Running it by hand as root can make
root-owned files there too, so run that `chown` afterwards.

## How a story plays

- **Who plays:** stories are played in a DM with the bot. Each chat has
  its own playthrough: one story at a time, with its own place and
  variables.
- **Lines:** sent one at a time. Each waits the time to read it: 2
  seconds plus 200 words a minute, at most 12 seconds, while the
  bot shows "typing…"; so does the first line after a delay or a choice.
- **At a delay:** the story's `StoryBusy` passage is posted as a wait of
  30 seconds or more starts ("[Bob is busy]"), or "[user is away]"
  without one, as in the original app; a shorter wait is silent. The 30
  seconds are the story's own, before `STORY_SPEED`.
- **Styles:** a line wholly in square brackets, such as "[signal
  lost]", busy lines included, is posted in italics (`_[signal lost]_`);
  a tag pair such as `<green>…</green>` becomes bold (`**…**`). The
  model reading a typed answer gets the lines without that bold.
- **Notifications:** every post is silent (`silent` on the post op, where
  the network can: Telegram, Discord), except the first after a wait
  ends, a line, a question or an ending, which notifies. Answers to
  commands follow the `story` block's own `"silent": true`, if set.
- **At a choice:** the passage's last line asks the question, and the
  choices go on that same message (a passage with no line before its
  choices is asked with "What do you do?"). The story waits for a pick,
  however long that takes. `/story` asks an open choice again.
- **In a group:** only if the addon block's `chats` lets one play. Anyone
  there may choose, first come. A press shows who chose:
  "Alice ➜ Go left".
- **Endings:** at an ending, the chat is told how many of the story's
  endings it has found: only those a player can reach count.
- **Rewinding:** each ending offers 🔄 Restart and a ⏪ for each
  checkpoint the playthrough reached, in the story's order, so reaching
  Day 3 offers Restart, Day 2 and Day 3: as buttons, at most 5 to a row
  and 5 rows (the start and the latest 24 checkpoints), or `/story
  restart` and `/story rewind <label>` where there are none. A rewind
  starts again at that checkpoint with the variables as they were there,
  and keeps the checkpoints reached before it. `/story rewind` alone goes
  to the last checkpoint reached; with a label, to the reached one it
  names, case aside, or the one it is the start of; a label that names
  none lists those reached. A story with no checkpoint past the start
  restarts. Both also work during a story.
  Only the latest playthrough's ending buttons work: an older one's say
  "That button is out of date".

## Buttons

On networks with buttons (Telegram, Discord, Slack), the choices are
buttons on the message that asks the question.

- **The story list:** `/story` with no story on, or `/story list`, shows
  each story as a button with its title, which starts it (up to 25,
  packed into 5 rows; past that, and on Signal, a list of `/story`
  commands).

- **Labels:** each choice's text, or its number if a text is over 32
  characters or two are the same; the numbered choices are then listed
  in the message too. Past 5 choices, there are no buttons, only `/pick`.
- **After a choice:** by a press or `/pick`, the buttons become one
  highlighted "✓ Go left". Pressing it says "Already chosen"; a button
  from an earlier choice says "That choice has passed".
- **Stopping:** `/story stop`, `/story restart` or another story marks an
  open question "■ Stopped" or "■ Restarted".
- **Answers to presses:** a press that can't be done answers with text
  that signalbot shows the presser for a moment, such as "That choice has
  passed"; one that works answers nothing.
- **After a signalbot restart:** buttons keep working: signalbot saves
  which post has which buttons.

The engine decides by each chat's own context (`buttons`), never by
network name. On Signal there are no buttons: the question lists the
choices, numbered, with `/pick 1 · /pick 2`.

## Typed answers

While a story is on, the engine keeps a reply watch on the chat, so typed
answers come to it rather than the bot's model.

- **What it takes:** in a DM, every message (in a group, only replies to
  the story's messages that ask the bot). Commands are never taken.
- **At a choice:**
  - a choice's number, or its words (case and punctuation aside), picks
    it at once; so do words of 4 letters or more that start only one
    choice or are found in only one, or text holding a choice's words;
  - anything else goes to the bot's model (MCP sampling, charged to the
    chat) with the story's last 6 lines, the question and the numbered
    choices, and the model answers with the number it means, or 0. A
    number picks that choice. If the model sees none, or doesn't answer
    within a minute, the choice sharing the most words with the message
    picks (not counting words like "the" or "is"); with none, or a tie,
    it gets "↑ Pick one of the choices above, or type its number" (on
    Signal, "↑ Send /pick and a choice's number, or type the choice"),
    not the question again. The engine asks for up to 300 tokens, for models that
    think first; the addon block's `max_tokens` caps it, and too low a
    cap leaves such a model with no answer (signalbot's log says "finish
    length").
  - Where the question has buttons, the one picked shows "✓ Go left",
    and nothing more is posted. Elsewhere the pick is said in the chat:
    "➜ Go left". One model request per
    chat runs at a time.
- **No choice open:** no answer: the other side is busy, so the message
  sits there unread. In a paused story, it carries on, as `/story` does.
- **The watch:** each command, press and typed answer renews it, for up
  to the addon block's `watch_max` (48 hours is best). At the end, or on
  `/story stop`, it ends, and the chat's messages go to the model again.
  It survives a restart of signalbot or the engine: signalbot saves live
  watches in `mcp.json`, and the engine keeps the watch's ID in
  `story.json`. Past `watch_max`, `/story`, `/resume` or `/continue`
  carries on and starts it again.
- **Without `model`** in the addon block, only numbers and a choice's
  words, or part of them, or the most words shared with one, pick; other
  words get the pointer to the question.

## Long waits

The bot lets an addon post in a chat only within 24 hours of the chat
last using it: a command, a button press, or a typed answer to the
story.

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
    lines still to send, the last 6 lines sent (for the model), the open
    question's text and choices and the post that asked them, each
    checkpoint reached with its label and variables, the watch's ID, and
    timings;
  - the endings found, by story, the count of its plays, and the latest
    ending's post and the checkpoints its playthrough reached;
- outbox posts and ops the bot hasn't read yet, held for at most an hour.

`storyengine.log` (moved aside past 4 MiB) records stories loaded, with
how many problems each has ("story mystory: 2 problems; run storyengine
check"), starts, stops, pauses and endings found. It never holds a
story's text, a passage's name or anything a chat said: `storyengine
check` shows the problems.

## The protocol

The engine is an MCP server on stdio that speaks signalbot's addon
extension. Its tools, all for the bot alone:

| Tool | What it is |
|---|---|
| `story` | `/story`, a direct command (`{args}`) |
| `pick` | `/pick`, a direct command (`{args}`) |
| `press` | the buttons' `onPress` (`{press}`): its text, if any, is shown to the presser |
| `reply` | the reply watch's tool (`{text}`): a typed answer |

- **Posts:** lines, questions and endings are outbox posts. A question's
  post carries its choices as `buttons`, data `p<step>.<n>`, with
  `onPress: "press"`.
- **Marking a choice:** a `buttons` op naming the question's post
  (`post`) replaces its buttons with one, data `done`.
- **The watch:** `/story`, `/pick`, presses and typed answers carry a
  reply watch, `story.<n>`, one per playthrough, in their result, which
  renews it; `unwatch` ends it with the story.
- **Typing:** a `typing` op before each line's pause.
- **Endings:** the ending's post carries `restart.<run>` and
  `back.<run>.<i>` buttons, the run being the chat's count of plays, so
  an older ending's are refused, and `i` the checkpoint's place among
  those reached. `rewind.<run>` (the last checkpoint), and `rewind` and
  `restart` without a run, from older versions, still work.
- **The model:** a typed answer that isn't plain is read with
  `sampling/createMessage`, at most 300 tokens, temperature 0.
