# The protocol

What storyengine and signalbot say to each other. All the bot pages are in the
[index](README.md).

The engine is an MCP server on stdio that speaks signalbot's addon
extension. Its tools, all for the bot alone:

| Tool | What it is |
|---|---|
| `story` | `/story`, a direct command (`{args}`) |
| `pick` | `/pick`, a direct command (`{args}`) |
| `press` | the buttons' `onPress` (`{press}`): its text, if any, is shown to the presser |
| `reply` | the reply watch's tool (`{text}`): a typed answer |
| `dm_sent` | a post's report (`{op, chat, sent, reason}`): whether a group's `/story` went on in the DM |

- **From a group:** the engine reads the bot's `dmFromGroups` and
  `reports` capabilities and a group context's `dm` and `dmLink`. The
  DM's post carries `report: "dm_sent"`, queued during the command's
  call. When the report says it was sent, a `react` op names the
  command's `ref`, and the report's result carries the story's reply
  watch, which the bot makes in the DM; when a DM post `failed`, the
  how-to is posted in the group and the result says `linkOffered`, which
  gives the person their DM pass. A `refused` post gets the how-to
  without it. Passes come from groups and channels the add-on's `chats`
  lists by ID, on all four networks (Discord and Slack channels as
  `discord:<channel ID>` and `slack:<channel ID>`, a thread counting as
  its channel: a Slack thread always, a Discord thread once Discord has
  told the bot whose thread it is), and end when the person leaves the
  group or channel (Telegram: only where the bot is a group admin;
  Slack: the channel; Discord: the server, with Server Members Intent;
  an archived Discord thread from before startup keeps its passes),
  else 24 hours after their last use; signalbot keeps them.

- **Disappearing messages:** before a story starts in a DM whose context
  has `setTimer`, unless its `timer` says they are on, the engine asks
  whether to turn them on (`question.go`), for 5 minutes. A yes queues a
  `timer` op; Signal's own notice says it's on, and the bot logs a failure.
  An unclear answer starts the story and leaves the question for the next
  one.

- **Posts:** lines, questions and endings are outbox posts. A question's
  post carries its choices as `buttons`, data `c.<run>.<step>.<n>`, with
  `onPress: "press"`: the run, the chat's count of plays, and the step,
  the play's count of questions, name the question whatever play is on.
  `p<step>.<n>`, from older versions, still picks at the open question.
- **Marking a choice:** a `buttons` op naming the question's post
  (`post`) sends its buttons again, the chosen one's label "✓ …",
  highlighted. A question stopped or rewound, or one past 25 choices, gets
  one button, data `done`, as older versions marked a choice; `done`
  still says "Already chosen".
- **The watch:** `/story`, `/pick`, presses and typed answers carry a
  reply watch, `story.<n>`, one per playthrough, in their result, which
  renews it; `unwatch` ends it with the story.
- **Typing:** a `typing` op as each line's typing starts (the wait's
  last part, as long as the line takes to type), and another every 9
  seconds of it. The time it starts is saved, so a restart
  sends it again.
- **Endings:** the ending's post carries `restart.<run>` and
  `back.<run>.<i>` buttons, the run being the chat's count of plays, so
  an older ending's are refused, and `i` the checkpoint's place among
  those reached. `rewind.<run>` (the last checkpoint), and `rewind` and
  `restart` without a run, from older versions, still work. Its pace
  button is `fast.<run>` or `normal.<run>`; a press sends the ending's
  buttons again with the other. An extra story's button is
  `x.<run>.<id>`.
- **The story list:** a story's button is `s:<id>`. With a story in
  several languages, the list is a post, its title's button
  `g:<first id>` and its flag `lf.<list>.<first id>`, the list being the
  chat's count of such lists, so an older one's are refused. The flag's
  press sends a `buttons` op naming the list's post with the menu, each
  language `ll.<list>.<code>`; a language's press sends the list again.
  Both carry the post's text, which a restart loses.
- **Reminders:** a post without `silent`, so it notifies.
- **The model:** a typed answer that isn't plain is read with
  `sampling/createMessage`, at most 300 tokens, temperature 0, no
  reasoning asked for.
