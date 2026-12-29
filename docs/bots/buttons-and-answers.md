# Buttons and typed answers

How a reader answers a question: with a button, a letter, or their own words. All
the bot pages are in the [index](README.md).

## Buttons

On networks with buttons (Telegram, Discord, Slack), the choices are
buttons on the message that asks the question.

- **The keyboard:** in a DM on a network with a reply keyboard (Telegram), a
  choice of 5 or fewer is also the chat's keyboard, its buttons the choices'
  labels. The keyboard goes up only with the question itself, never during the
  preceding story lines. Its choices are lettered underneath it instead of
  inline buttons, as one message can't carry both. With the first post after the
  choice is made its buttons go blank, and tapping one does nothing. There are
  as many blank ones as there were choices, so the keyboard changes size only
  when the next question needs it to, or at a long wait, like someone going
  offline: then there is one blank button until the next question. A key sends
  its label as typed, which picks the choice at once without the model; a key of
  an older choice is read like any typed answer. So is a key left from another
  story: it never picks by its place on the keyboard. A keyboard saved before
  keys were tied to their question is taken as the current question's when the
  bot starts. Telegram changes a keyboard only with a message, so some posts are
  fillers, sent for the keyboard alone (*[Choices]* is one). A filler is deleted
  once a later post has taken the keyboard over (its keyboard would vanish too)
  and 20 more have come, so that it is off the screen and nothing on it jumps.
  This needs a signalbot that offers `deletes`, and Telegram refuses it after 48
  hours, so one that old stays.
- **The story list:** `/story` with no story on, or `/story list`, shows
  each story as a button with its title, which starts it, a row
  each, where they and the flags (**Languages**, below) fit in one message:
  100 buttons on Telegram, in as many rows, and on Slack, in 25 rows;
  25 on Discord, in 5 rows; a bot that doesn't say what its networks
  take (the context's `maxButtons` and `buttonRows`) is sent at most 25,
  in 5 rows off Telegram. More stories than rows share them. Past that,
  and on Signal, it is a list of the titles,
  then "To start, type:" and `/story name`; no languages are listed:
  a story in several, named without one where the chat has none of
  them, is answered with its languages and how to pick one, and from a
  group starts in English in the DM). Both are in order of release
  (`released:` in [`StorySettings`](twee.md#passages)), oldest first, a story in
  several languages dated by the earliest of theirs, with each extra
  story just after its story; stories with no date follow, by id. When
  a story's languages give different dates, the log says so, as
  `storyengine check` of its folder does.
- **Headings:** where some story has a `category:`
  ([StorySettings](twee.md#passages)), the list is grouped under one heading for
  each, as written: the text list has the heading in bold on a line of its own
  before its stories, and the list with buttons has, after "📚 Pick a story:", a
  line for each heading naming its stories' buttons, which follow in the same
  order, a row of them never holding two headings' stories where they fit in the
  message's rows so. Under a heading the stories are in order of release, as
  above, an extra story just after its story, whatever its own category; the
  headings are in order of their oldest story, and "Other", the stories with
  none or with `category: Other`, comes last, its stories by title, not by
  release. A story's languages are listed under the category most of them have,
  on a tie the English one's; when they differ, the log says so, as `storyengine
  check` of its folder does. With no category anywhere, or only `Other`, the
  list has no headings, as before.
- **Starting by name:** `/story <name>`, or `/story start <name>`
  (`/story start` alone is `/story`; a title that itself starts with
  "Start" is still taken whole), takes a story's id, else its
  title in any case and spacing, in quotes or not (`"`, `“ ”`, `„`,
  `« »`, `‘ ’`), else its list name "Title (id)". A language code after
  the title, outside any quotes, starts that variant and sets the chat's
  language; with none, the chat's language starts, else English, else
  the first. A code the story lacks gets "Alice and Bob is in: de, en,
  fr."; an unknown one is part of the name. A title two stories share
  alone gets their `/story <id>` commands. A name that matches nothing
  gets "There's no story called …" and the list. The story on is
  resumed, not restarted, and so is a title's variant on, without a code.
- **Languages:** stories with one title whose ids end in a language code, each a
  different one ([Languages](stories-folder.md#languages)), are one entry: a
  button with the title, which starts the one in the chat's language, else the
  English one, else the first by id, and beside it that one's flag. The list is
  then a post of its own. The flag turns its buttons, in place, into a menu of
  the languages, each "🇩🇪 Deutsch", the current one highlighted; a language
  picked sets the chat's language and turns them back into the list, with its
  flag. Only the latest list's flag and menu work; an older list's titles still
  start their stories. Another story with that title, with no language code or
  one already taken, is listed alone as "Title (id)"; `zh` is taken before its
  alias `cn`. On Signal, the list has one line for the entry, its title and
  codes, "Alice and Bob (de, en, fr)"; `/story "Alice and Bob" de` sets the
  chat's language, and the latest list's flag. A story already on keeps its
  language.

- **Labels:** each choice's text, or its number if a text is over 32
  characters or two are the same; the numbered choices are then listed
  in the message too. Larger choice sets use multiple buttons per row.
  Beyond 25 choices, answer by typing a listed letter or number.
- **After a choice:** by a press, `/pick` or a typed answer, a
  choice answered with a reader's line of its own ("You: …") posts it,
  unless that very line was typed. The
  buttons stay, the one chosen highlighted as "✓ Take the path". Pressing one
  is **changing a past choice**, below.
- **Compiled ink:** typing a choice's text, or words the model matches
  to a choice, posts no "You: …" line there if the reply is only that
  text; a reply that says anything else is posted, as is any reply
  picked by a letter, a number or `/pick`.
- **Stopping:** `/story stop`, `/story restart` or another story marks an
  open question "■ Stopped" or "■ Restarted"; a rewind, or going back to
  a past choice, "■ Rewound".
- **Changing a past choice:** as in the original app, where a tap
  on a past choice changes the answer. Once the chat has reached an ending
  of the story, a press of any choice of a question that has passed, of
  this playthrough or an earlier one, goes back to that question, as it
  was asked, with the variables, visit counts and checkpoints reached as they were
  there, and takes that choice: the ✓ one too, which plays its path
  again. It starts a new playthrough, as a rewind does, in place of the
  one on, whose open question shows "■ Rewound"; the question pressed
  moves its ✓ to the new choice. Then "⏪ _Back to here:_ ✓ <choice>"
  is posted as a reply to the question,
  since signalbot can't take the later messages away: the chat app shows
  it quoted, and a tap on the quote jumps back there. signalbot finds a
  question with buttons for as long as its buttons work; one it no longer
  remembers gets the line as an ordinary post. Before any ending, a press says that a
  past choice can be changed once an ending is reached ("Already chosen"
  for the ✓ one); so does the ✓ one of the playthrough on, at any time,
  so a double tap doesn't play its path twice. A question asked over 7
  days ago, or past the newest 300 or 2 MiB saved in all chats, or whose passage the
  story file no longer has, says "That choice is too old to go back to",
  as signalbot keeps the buttons of the addon's newest 300 posts, for 7
  days. A question asked without buttons isn't kept.
- **Answers to presses:** a press that can't be done answers with text
  that signalbot shows the presser for a moment, like "That choice has
  passed"; one that works answers nothing.
- **After a signalbot restart:** buttons keep working: signalbot saves
  which post has which buttons.

The engine decides by each chat's own context (`buttons`), never by network
name. On Signal there are no buttons: the question lists the choices, lettered,
each in italics ("a. _Take the path_"; plain if its text has `_` or `*`), and the
player answers by typing a letter or in their own words (see Typed answers).
`/pick a` works too (a number still works, counting the lines as listed), but
isn't shown.

## Typed answers

While a story is on, the engine keeps a reply watch on the chat, so typed
answers come to it rather than the bot's model.

- **What it takes:** in the DM, every message. Commands are never taken.
- **At a choice:**
  - a choice's exact text picks it at once, a number, a letter or an emoji
    too, unless two choices share it; else so does a choice's letter (or
    number), or its words (case and punctuation aside); so do words of 4
    letters or more that start only one
    choice or are found in only one. A message holding a choice's words
    and more goes to the model, as the rest might say no to it;
  - anything else goes to the bot's model (MCP sampling, charged to the
    chat) with the story's last 6 lines, the question and the numbered
    choices. The model is told to be generous with short forms and
    paraphrases but to read the whole message's meaning: a refusal or
    deferral ("nah", "not now", "tomorrow") of what a choice does means
    the choice that doesn't do it now, if exactly one doesn't. A bare "ok"
    or emoji picks nothing unless the choices are yes and no (or one is
    itself an acknowledgement), declining to engage ("can't talk") picks
    nothing unless a choice itself declines or waits, and tone alone never
    picks a choice. It answers `{"choice": N}`: the number it means, or 0
    where the message could mean more than one choice, or none. The engine
    reads the last such object in the reply (code fences aside; an object
    inside another only if no outer one has a choice), else the last
    standalone number from 0 to the number of choices, skipping a repeated
    list of the choices ("1. …" and "2. …" starting lines); a negative or
    out-of-range number is no answer, and so is a reply cut off at
    `max_tokens` with no whole JSON object. A number picks that choice. If
    the model means none (0), the message gets "↑ Pick one of the choices
    above, or type its letter" (on Signal, "↑ Type a choice's letter, or
    what you'd do"), not the question again. If the model can't say (an
    error, no answer within a minute, or none to read), it is asked once
    more, and then the message gets the same pointer. Words a message
    shares with a choice never pick it on their own, as the message might
    say no to it. A message typed while the model reads is let be. The
    engine's log says of each reply only its length, how many numbers it
    held, whether the JSON parsed, whether it was cut off, which try it
    was, and whether it picked, meant none or was unreadable (an error is
    unreadable too): never its text or the message. It asks for no
    reasoning, which signalbot grants where it can turn reasoning off (on
    OpenRouter); elsewhere the bot's own setting stays. The engine asks
    for up to 300 tokens, for models that think anyway; the addon block's
    `max_tokens` caps it, and too low a cap leaves such a model with no
    answer (signalbot's log says "finish length").
  - Where the question has buttons, the one picked shows "✓ Take the path".
    Elsewhere, in a DM, nothing is posted: the player's own message
    stands for what they said, so the story's voices stay the story's;
    `/pick` answers nothing either. A press in a DM of a choice whose
    reply (`[[Yes^Loud and clear|Next]]`) differs from its text posts the
    reply, as the player's: "You: Loud and clear". One model request per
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
  words, or part of them, pick; other words get the pointer to the
  question.
