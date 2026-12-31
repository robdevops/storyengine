# storyengine for chat bots

Interactive stories in Signal, Telegram, Discord and Slack, played by
[signalbot](https://github.com/robdevops/signalbot) with storyengine as an
add-on. Back to the [main README](../../README.md).

Start with [Setup](setup.md), then send the bot `/story`.

**Run it**

- [Setup](setup.md): install it, add it to signalbot, load new stories, and what
  to do when it doesn't start
- [Settings](settings.md): every `STORY_` variable
- [The stories folder](stories-folder.md): your own stories, their languages, ids
  and saves
- [Game packages](game-packages.md): add a game from your own copy, for Android,
  iPhone or a computer
- [Slim packages](slim-packages.md): a copy of a game's package a few MB in size
- [Fix files](fix-files.md): correct a game's text, translate it, or download
  others' corrections
- [Checking and random playthroughs](checking.md): `storyengine check` and
  `storyengine playthrough`

**Play**

- [Playing](playing.md): the commands, and what a reader sees
- [How a story plays](how-a-story-plays.md): the pace, busy lines, reminders,
  endings, rewinds and fast mode, in full
- [Buttons and typed answers](buttons-and-answers.md)
- [Pictures, galleries and maps](pictures-and-maps.md)
- [Waits and restarts](waits-and-restarts.md)

**What it reads**

- [Supported formats](formats/README.md), with a page for each game format
- [The Twee format](twee.md): every passage, macro and setting
- [Chat stories](chat-stories.md): stories with `[chat Alice]` lines, and how a
  bot posts them
- [What is worked out from a package](derived-passages.md): titles, busy lines,
  speakers, checkpoints and endings a game's files give

**Inside**

- [What is built in for the chat bots](built-in.md)
- [Interpreted stories, and what is saved](internals.md)
- [The protocol](protocol.md): what storyengine and signalbot say to each other

[GAMES.md](../../GAMES.md) lists the games and versions tested, and
[GAMES-CAVEATS.md](../../GAMES-CAVEATS.md) what is built in for single games.
