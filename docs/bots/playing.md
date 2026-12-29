# Playing

What a reader sends, and what they get. The exact rules are in
[How a story plays](how-a-story-plays.md) and
[Buttons and typed answers](buttons-and-answers.md). All the bot pages are in the
[index](README.md).

## The commands

```
/story               list the stories, or carry on with the one you're in
/resume, /continue   carry on with the story you're in
/story relay         start a story by its id (or carry on with it)
/story name [language]  start a story by its title (quotes optional), in a language it has
/story start name [language]  the same as /story name
/story rewind        go back to the last checkpoint, like the start of a day
/story rewind Day 2  go back to a checkpoint reached, by its label
                     (both open once you've reached an ending of the story)
/story restart       start this story again, at any time
/story reset         erase all progress for the story you're in
/story reset name    erase all progress for the named game in this DM
/story fast          fast mode, once you've reached an ending (/story normal ends it)
/story map           show the story's map, once it opens (stories whose app has one)
/story map A         show a place on it, by its letter or name, with its pictures (stories whose map has them)
/story profile       list your contacts (stories whose app keeps profiles)
/story profile Alice show a contact's picture, status and what they gave you
/story evidence      list what you've been given, the latest 40 (all with "all")
/story evidence 3    show one of those again, by its number
/story stop          stop the story (also /story end, /story cancel, /story quit)
/pick b              choose option b
```

In a group, only `/story` (or `/story list`) and starting a story work:
the bot reacts 📩 (👌 on Telegram) and the list or the story comes to you
in a DM; other story commands get no answer there.

Unity games support starting over with `/story restart`. Checkpoint rewinds and
revisiting past choices are unavailable for Unity games whose story is their
code; a Unity game of SceneCanvas graphs or of chat node components has both
after an ending, as a Twee story does.

- **Resetting:** `/story reset The Relay Station` or `/story "The Relay Station" reset`
  clears the game’s saved
  milestones, endings and rewind history for this DM, including its languages
  and extras. `/story reset` alone does it for the story you're in. If the
  game is running, reset stops it. Start it again from `/story`
  for a fresh playthrough. A title that itself starts or ends with the word
  reset starts its story; reset before or after it erases that story's progress.
- **Starting:** on Telegram, Discord and Slack, `/story` shows the
  stories as buttons; tap one to start it. `/story "The Relay Station"`
  or `/story relay` answers
  "Starting 📖 Title"; `/story` with a story on picks it up again,
  "Resuming 📖 Title". Sent in a group, it goes on in your DM with the

## Starting, languages and starting over

- **Starting:** on Telegram, Discord and Slack, `/story` shows the
  stories as buttons; tap one to start it. `/story "The Relay Station"`
  or `/story relay` answers
  "Starting 📖 Title"; `/story` with a story on picks it up again,
  "Resuming 📖 Title". Sent in a group, it goes on in your DM with the
  bot; on Telegram, if you've never started the bot, the group gets a
  link instead that opens it, and its Start button runs `/story`.
- **Languages:** a story is one button, however many languages it is in, with
  the flag of the language it starts in beside it, 🇬🇧 for English unless you've
  picked another. Tap the flag for a menu of the languages, each with its flag
  and name; tap one to pick it. On Telegram, each story gets its own row with
  the language flag beside the title when translations are available. Update
  Signalbot before StoryEngine for lists over five rows. On Signal, the list
  names each story by title:

  ```
  📚 Stories:
  Alice and Bob
  The Relay Station

  To start, type:
  /story name
  ```

  `/story "Alice and Bob" de` starts it in German, and starts stories in German
  from then on; without a language, in the one picked last. On Signal, a story
  in several languages named without one asks which, until you've picked one it
  has. Reply with just the code, like `en`. With a story on, any other reply
  still answers that story. Send `/story continue` or `/story` to resume. Send
  `/story stop` or `/story end` to stop playing. From a group, `/story name`
  starts it in English in your DM. A story already on keeps its language.
- **Resetting:** `/story reset The Relay Station` or `/story "The Relay Station" reset`
  clears the game’s saved
  milestones, endings and rewind history for this DM, including its languages
  and extras. `/story reset` alone does it for the story you're in. If the
  game is running, reset stops it. Start it again from `/story`
  for a fresh playthrough. A title that itself starts or ends with the word
  reset starts its story; reset before or after it erases that story's progress.
- **Disappearing messages:** on Signal, with them off, the first story
  you start asks "Do you want to enable disappearing messages?". Answer
  `a` (yes, after 1 week) or `b` (no), the way you answer a story, and
  the story starts. It's asked until the chat says yes or no, and
  lapses after 5 minutes. Needs a Signalbot that can set the timer.

## Choices and typed answers

- **Choices:** on Telegram, Discord and Slack, the choices are buttons on the
  message that asks the question; after a tap, they stay, the choice made marked
  ✓. On Telegram, stories with outgoing dialogue use the reply keyboard when all
  choices resolve to spoken lines. Storyengine reads through silent branches. If
  any option is an action or starts with a visible story event, the whole menu
  uses inline buttons. A keyboard takes up to five keys of 128 characters each
  with a compatible Signalbot build. If a combined reply is too long, its first
  line is offered and the remaining dialogue follows in order. The keys send the
  player's message directly. If a staged line's key can no longer be shown, the
  bot posts the line itself and the story goes on. Outgoing lines posted by the
  bot use the bold **You**: prefix. Without the reply keyboard, the other side's
  lines start with the speaker's name in bold too (**Alice:**), where the game
  names them. A story whose replies are edited in place has the names with the
  keyboard too. Set `STORY_KEYBOARD=on` to use reply keys on ordinary menus too,
  or `off` to disable reply keys. On Signal, the message lists the choices,
  lettered a, b, c and in italics. Reply with a letter, or in your own words.
  `/pick` and the letter works everywhere too.
- **Typed answers:** an answer can also just be typed. "2" (the second line as
  listed) or a choice's words pick it at once; anything else, the bot's model
  reads and picks the choice you meant. Where the choice is answered with a line
  of your own that differs from what you typed (a letter, its listed words), the
  bot posts that line, as after a tap, so no line of the story is missed. If it
  isn't one of them, the bot points you to the question above.
- **Buttons:** a press that can't be done, like of a choice that has
  passed, says why for a moment, to whoever pressed it; one that works
  says nothing. Buttons keep working after signalbot restarts.

## Between lines

- **Typing:** after each message, the next waits until you've had time
  to read it, at one pace for every story (2 seconds and a thirtieth of
  a second a character), and the bot shows "typing…" before it, as if
  someone were writing the reply: for as long as the next message takes
  to type, so after a long message and before a short one there is a
  quiet moment first.
- **Delays:** whenever the story waits 30 seconds or more, it posts the
  story's busy line, like "[Bob is busy]", or "[user is away]"; a
  shorter wait is silent. Messages typed then get no answer: the other
  side is busy.
- **Styles:** a line wholly in square brackets, like "[signal lost]",
  is shown in italics, and text the story marks with a tag pair, like
  `<green>…</green>`, in bold.
- **Notifications:** on Telegram and Discord, the story's messages come
  silently, except the first one after a wait, so your phone buzzes when
  the other side is back, and reminders. Signal and Slack can't send silently.
- **Long waits:** the bot can post in a chat only within a day of someone using
  the story there: a command, a press or a typed answer. When a wait runs past
  that, the story says so and pauses, and `/story` carries on from where it was.
- **Reminders:** a question left unanswered gets a reminder an hour
  later, and another a day later, like "[Bob is waiting for you.]",
  which notifies. A story can also remind you to play again after an
  ending, as its app did (`StoryAfterEnd`), never at night (22:00 to
  08:00, the bot's time). A reminder of either kind that would come
  after the bot is allowed to post (a day from your last use) is dropped, never
  moved. Playing again or `/story stop` ends them.

## Endings, and going back

- **Endings:** a story can end in several ways. At each ending the bot says how
  many of them this chat has found, and offers 🔄 to restart and ⏪ to rewind to
  each checkpoint this playthrough reached, like the start of Day 2 and of
  Day 3: buttons, or `/story restart` and `/story rewind <label>` on Signal.
  Only the latest ending's buttons work. As in the apps, rewinding opens once
  you've reached an ending of the story, a death or the finish, and then stays
  open, in this chat, for every later playthrough. An ending of any of a game's
  stories counts for all of them, its other languages and its extra stories, as
  these locks do for past choices and fast mode; before, `/story rewind` says
  "Rewind opens once the story reaches an ending." and the story carries on.
  `/story restart` works at any time.
- **Changing a past choice:** a question's buttons stay after you
  choose, the choice made marked ✓. Once you've reached an ending of the
  story, tap any past choice, for up to a week, to go back to that
  question and take it instead. The story first posts "⏪ Back to here: ✓
  <your choice>" as a reply to that question, so tapping the quote jumps
  back to it in the chat.
- **Fast mode:** once you've reached an ending of a story, `/story fast`
  or the ending's ⏩ button plays it fast: a line every 1.5 seconds, each
  delay 3 seconds. `/story normal` or ▶️ goes back.
- **Extra stories:** a story can name other stories that start at one
  of its passages, like a bonus episode: each is listed as a story of
  its own, just after it, started afresh, with its own endings found.
  Each ending of the story offers them: a ▶️ button, or the command that
  starts one.

## The list of stories

- **Order:** the list is in order of release, oldest first, where a
  story's `StorySettings` gives its date, `released: 2019-03-07`
  ([StorySettings](twee.md#passages)); stories with no date come after.
  Where stories name a heading, `category: Garden tales`, the list is
  grouped under them, each in order of release, the headings by their
  oldest story, and stories with none under "Other", last, by title;
  with no category anywhere, there are no headings. Some commercial
  games that carry no date or heading have them built in
  ([series.go](../../series.go)); a story's own settings win.

## Maps, profiles and evidence

- **Maps:** a story whose app has a map screen gets the map in the
  chat, drawn as the app shows it. When the map opens, the line
  "[command unlocked: /story map]" comes, and the map with it; after
  that, the map is posted, a picture alone, each time the playthrough
  reaches a place it hasn't been shown at. A restart, a rewind or a
  past choice starts it afresh, as it does speakers' pictures: the
  map comes again at each place, and the line again only where the
  map opens, not after a rewind to where it was already open.
  `/story map` shows it at any time once it is open; before, it says
  "The map isn't available yet.", and in a story with none, "This story
  has no map." In a chat game whose story opens places on its map, each
  new place posts it again, with a letter on each place. Under it is a
  button for each, or, where the chat has no buttons, a list of them;
  the button, or `/story map A`, posts that place's pictures.
- **Profiles and evidence:** a story whose app keeps a profile for each contact,
  with what they sent you, has them in the chat too: `/story profile` and
  `/story evidence` list them, and post a picture, video or voice message again
  by its number. Each is announced once it has anything to list, for example
  "[command unlocked: /story evidence shows what you've been sent]". In other
  stories they say "This story has no contact profiles."
