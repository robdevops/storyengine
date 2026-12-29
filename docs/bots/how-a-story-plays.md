# How a story plays

The exact rules of a play in a DM: pace, delays, questions, reminders, endings,
rewinds. For what to send, see [Playing](playing.md). All the bot pages are in the
[index](README.md).

- **Who plays:** stories are played only in a DM with the bot; a group
  can start one there (**From a group**, below). Each DM has its own
  playthrough: one story at a time, with its own place and variables.
- **Lines:** sent one at a time. The wait before a line is the time to read the
  line before it, the one on screen, whatever the new line's own length, as the
  apps time it: a reply is typed while the last message is read, and people type
  at all speeds. Every story plays at one pace, whatever its app's own: 2
  seconds plus a thirtieth of a second (33.3 milliseconds) a character, with no
  most, a Chinese or Japanese character taking 100 milliseconds and a Korean
  syllable two characters' time. Of it and 1.5 seconds plus 40 milliseconds a
  character, it is the longer at an average message's length (about 53
  characters, measured over stories of each kind the engine plays; the two meet
  at 75). The old 8-second most belonged to the other and is gone: the apps that
  time a line by its length have none. A story's author can give it another
  (`pace:` in `StorySettings`), which overrides it. The web player plays each
  game at its own app's pace instead. The first line of a passage after a
  choice or with no line before it waits the pace's first wait (2 seconds, the
  pace's fixed part); one reached by a link goes on as one passage, waiting for
  the line before it to be read. A delay starts once its passage's last line is
  read, and the next passage's first line comes as it ends, with no gap, as the
  apps post it; "typing…" shows in the delay's last 15 seconds (none in fast
  mode, or in a story with voices, whose next line might start a call).
  `storyengine check -v` says the pace in use. Before any other line the bot
  shows "typing…" for the wait's last part only, as long as that line takes to
  type, timed as reading it would be (the same pace): after a long line and
  before a short one, the wait is idle at first and "typing…" starts near its
  end; before a line as long or longer, it shows for the whole wait. The wait
  itself is unchanged. Typing longer than 9 seconds shows "typing…" again 9
  seconds in, as the bot shows it for 10 at most. A line after a `<<typing>>`
  ([Text](twee.md#text)) takes its own wait instead, measured from the line
  before it, idle and then "typing…", whatever either line's length, even as a
  passage's first line after a delay. A line due past the posting window shows
  none: it waits for `/story`. Nor does a system line, wholly in square brackets
  ("[Bob is away]"), which nobody types: it comes 2 seconds after the line
  before. A line of the story's player speaker (`player speaker:` in
  `StorySettings`) is the reader's own: posted as a chosen reply is, "You:
  Hello, Bob.", with no "typing…", after the same wait as any other line there
  (the time to read the line before), and the line after it waits the pace's
  first wait, as after a choice. One just before a choice is posted on its own,
  and the choice is asked as one with no line before it.
- **At a delay:** the story's `StoryBusy` passage is posted as a wait of
  30 seconds or more starts ("[Bob is busy]"), or "[user is away]"
  without one, as in the original app; a shorter wait is silent. The 30
  seconds are the story's own, before `STORY_SPEED`. A story whose
  `StorySettings` has `busy: every delay`, as a waypoints story has, posts
  it at every delay; one with a `StoryBusyLong` posts that at a delay of
  an hour or more. `StoryBusy` and `StoryWaiting` are rendered with
  `_speaker`, the speaker of the last line posted, by its tag or `<<d>>`
  ID in lower case, so they can name who is busy or waiting.
- **Styles:** a line wholly in square brackets, like "[signal
  lost]", busy lines included, is posted in italics (`_[signal lost]_`);
  a tag pair like `<green>…</green>` becomes bold (`**…**`). The
  model reading a typed answer gets the lines without that bold. A line
  in a speaker's tag, one `StorySpeakers` names, starts with the name in
  bold (`**Alice:** line`), and the model gets it as "Alice: line".
- **Notifications:** every post is silent (`silent` on the post op, where
  the network can: Telegram, Discord), except the first after a wait
  ends, a line, a question or an ending, and reminders of a question,
  which notify. Answers to
  commands follow the `story` block's own `"silent": true`, if set.
- **At a choice:** the passage's last line asks the question, and the
  choices go on that same message (a passage with no line before its
  choices is asked with a short question of the bot's own). The story waits for a pick,
  however long that takes. `/story` asks an open choice again.
- **At a typed question** ([`<<textinput>>`](twee.md#links-what-happens-next)):
  its asking text is posted with "…" and "(Type your answer.)". The chat's next
  message is the answer, kept without markup and cut to 40 characters, and said
  back as the reader's reply ("You: My name is Alice."); a message with nothing
  left in it, a press or `/pick` is pointed back to the question. Reminders come
  as for a choice, and `/story` asks it again.
- **Reminders:** as in the original app's "[… is waiting for you.]", a
  question left unanswered gets a reminder an hour after it was posted,
  and another 23 hours after it: the story's `StoryWaiting` passage,
  rendered with the play's variables, or "[Waiting for your answer.]",
  in italics, notifying. Neither is posted outside the posting window
  ([Long waits](waits-and-restarts.md#long-waits)): one that would fall past its end is dropped, never
  moved; if the first would, neither comes. A typed
  answer that picks nothing renews the window, which can let one come.
  Asking the question again (`/story`) starts them afresh; an answer, a
  stop, a restart or a rewind ends them. They are saved with the
  playthrough, so they come after a restart too; if both came due while
  the engine was down, only one is posted.
- **After an ending:** a story's `StoryAfterEnd` posts, as its app's
  reminders to play again, each so long after the ending, rendered with
  the play's variables as it ended, in italics if bracketed, notifying.
  One due at night, from 22:00 to 08:00 in the bot's time zone (`TZ`),
  waits till 08:00. None is posted outside the posting window, which
  runs from the play's last use, or the chat's last `/story` or pace
  button since: one that would fall past its end (after any wait for
  the morning) is dropped, never moved, and so is every one after it.
  Starting a story,
  a restart, a rewind or a past choice taken again ends them, as playing
  again cancels the app's, as does `/story stop` with no story on. They
  are saved with the chat, so they come after a restart too; if several
  came due while the engine was down, only one is posted.
- **Fast mode:** as in the original app. Once the chat has reached an
  ending of the story on (or the one that last ended; with neither, of
  any), `/story fast`
  turns it on for the chat, and `/story normal` (or `/story slow`) off;
  before any ending, `/story fast` says "Fast mode opens once you've
  reached an ending". Each ending offers it too: a "⏩ Fast mode"
  button, or "▶️ Normal pace" when it is on, after 📚 Library (on
  Signal, a line saying the command). In fast mode every line comes 1.5
  seconds after the one before, rather than the time to read it, and
  every delay lasts 3 seconds (a shorter one as written); the busy line
  is still posted for a delay of 30 seconds or more, by the story's own
  delay, and "typing…" still shows. `STORY_SPEED` scales both. Turned
  on during a delay, it cuts what is left of it to 3 seconds. It is
  saved for the chat, and plays fast only a story whose ending the chat
  has reached.
- **From a group:** a story never plays in a group. There, `/story`
  (`/resume`, `/continue`, `/story list`) and starting a story (`/story
  <name>`, `/story start <name>`, a button of an old list there) go on
  in the sender's DM: the answer in the group is empty, and the list, or
  "Starting 📖 Title" / "Resuming 📖 Title", is posted in the DM, with a
  report. A name that is no story's, or more than one's, sends the list
  there, led by why. Once the report says the post went, the command
  gets 📩 (👌 on Telegram, whose reactions lack it; none for a button),
  and a story started waits for that: nothing else goes to the DM before
  it, then the story starts there as `/story` would. When the DM post
  fails (Telegram: a bot never started by that user; Discord: server
  members' DMs switched off), the group gets how to open the DM:
  "{Alice}, I can't message you first: open
  https://t.me/<bot>?start=story and press Start." (its Start button
  sends `/story`), on Discord the bot's profile link, "press Message and
  send /story", on Signal and Slack "send me /story in a DM"; the story
  waits in the DM for `/story` there, and a list leaves nothing kept.
  Without signalbot's DMs from groups, the group gets "Stories play in a
  DM: send me /story there."; for someone the bot can't DM at all (no DM
  for them in the call: anyone not allowed to DM the bot, in a group or
  channel `chats` doesn't list by ID; a Telegram anonymous admin),
  "Stories play in a DM, and I
  can't open one with you: ask the bot's admin." The same asked again
  within a minute is one post. Every other story command, `/pick`, and a
  typed reply in a group get no answer, and any other button there "That
  button is out of date.". A report lost to a restart leaves a story
  started this way waiting for `/story` in the DM. A DM post the outbox
  refuses leaves the DM as it was, and the group is told so, and
  to try later; one held for the DM's rate and dropped before
  it went (held over a day, or its story stopped first) is as a lost
  report. A group's playthrough from an older version is stopped at
  start: its question shows "■ Stopped", its watch ends, its posts not
  yet sent are dropped, and nothing is posted there.
- **Endings:** at an ending, the chat is told how many of the story's endings it
  has found: only those a player can reach count, and any other passage the chat
  has ended at, like one whose links are all in branches, while it still can end
  the story ([Endings](twee.md#links-what-happens-next)).
- **Rewinding:** each ending offers 📚 Library, which posts the story list again,
  and a ⏪ for each checkpoint the playthrough reached, in the story's order, so
  reaching Day 3 offers Library, Day 2 and Day 3: as buttons, at most 5 to a row
  and 5 rows (Library, the fast mode button, and the latest 23 checkpoints), or
  `/story restart` and `/story rewind <label>` where there are none. A 🔄 Restart
  button on an older ending still restarts. A rewind starts again at that
  checkpoint with the variables and visit counts as they were there, and keeps
  the checkpoints reached before it. `/story rewind` alone goes to the last
  checkpoint reached; with a label, to the reached one it names, case aside, or
  the one it is the start of; a label that names none lists those reached. A
  story with no checkpoint past the start restarts. During a story, both work
  once the chat has reached an ending of it, like past choices and fast mode.
  This follows the original apps, whose rewind list opens with their first
  ending. Before, `/story rewind`, with a label or without, says "Rewind opens
  once the story reaches an ending." (naming no checkpoint), and so does a
  `rewind` or `back` button press, and the story carries on as it was. The
  endings found are saved with the chat, so the rewind stays open for the story
  there, in later playthroughs and after a restart of the engine; there is no
  setting to change this. An ending counts for the whole game: one reached in
  any of its languages (the stories listed as one entry) or extra stories, or
  the story an extra story belongs to, opens rewinds, past choices and fast mode
  in all of them, as an app keeps one flag for its story whatever the language
  or episode. `/story restart` works at any time. Variables a story keeps across
  playthroughs (`kept:` in `StorySettings`) are not rewound: a restart, a rewind
  or a past choice starts with them as the chat's latest playthrough of the
  story last set them, as a game remembers its endings whatever save is loaded.
  Nothing resets them. Only the latest playthrough's ending buttons work: an
  older one's say "That button is out of date".
- **Extra stories:** each ending of a story with extra stories
  (`StoryExtras`) offers each, at most 5, after its rewinds: a "▶️
  Title" button, with fewer rewinds to keep to 5 rows of 5, or, without
  buttons, the line that offers it, else "▶️ Title", and the command
  that starts it: `/story "Title"`, with the language code of the
  ending's story where the title alone would start another language's,
  else `/story <id>`. Like the ending's other buttons, only the latest
  ending's works, and only while no playthrough has started since. An
  extra story plays as a story of its own: it starts afresh, with none
  of the story's variables, its endings found and its fast mode are its
  own, and its rewinds go back only within it. The chat still has one
  playthrough at a time: starting it, like starting any story, ends the
  one on, and the story's ending's rewinds with it.
