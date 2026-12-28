# storyengine

Interactive stories for [signalbot](https://github.com/robdevops/signalbot).
A story arrives in a DM with the bot a line at a time, with real pauses
between lines, some of them minutes or hours long. When it reaches a choice, the
reader picks what happens next.

This is a preservation project: its aim is to keep interactive stories
playable after their apps, servers and phones are gone. It also aims to
honour the original writers, artists, musicians and developers, who deserve
full credit for their work.

storyengine is a clean-slate interpreter for these games' story files:
written from scratch, not derived from the original apps' code. The one
part that comes from an existing interpreter is for stories in
[ink](https://www.inklestudios.com/ink/), a port of inkle's own open source
runtime ([its licence](internal/ink/LICENSE)). None of the games'
copyrighted material is included, whether code, text, pictures or sound. The original
game is needed, and played from your own copy. If it is still on sale,
please buy it and support its makers.

Playing a game this way has benefits of its own:

- **Bug fixes:** mistakes the original was left with, like broken
  story paths and wrong text, can be corrected as it is played, without
  changing your copy.
- **Compatibility:** it keeps games playable on platforms their developers
  abandoned, in a chat app, in a web browser or on Android.

To play a game's own files (`engine.js` and its JSON) in a browser instead, open campfire engine, the web player: [`web/player.html`](web/player.html); see [`web/README.md`](web/README.md). To write a story of your own, start at [campfires.ink](https://campfires.ink). It is an [Android app](mobile/README.md) too, which can carry a chat story of your own.

**To write a story of your own, start here: [Your first story in ten minutes](docs/AUTHORS.md).**

```
/story               list the stories, or carry on with the one you're in
/resume, /continue   carry on with the story you're in
/story relay         start a story by its id (or carry on with it)
/story name [language]  start a story by its title (quotes optional), in a language it has
/story start name [language]  the same as /story name
/story rewind        go back to the last checkpoint, such as the start of a day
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
/story status        show a parser game's status line
/story stop          stop the story (also /story end, /story cancel, /story quit)
/pick b              choose option b
```

In a group, only `/story` (or `/story list`) and starting a story work:
the bot reacts 📩 (👌 on Telegram) and the list or the story comes to you
in a DM; other story commands get no answer there.

Unity games support starting over with `/story restart`. Checkpoint rewinds and revisiting past choices are unavailable for Unity games whose story is their code; a Unity game of SceneCanvas graphs or of chat node components has both after an ending, as a Twee story does.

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
  bot; on Telegram, if you've never started the bot, the group gets a
  link instead that opens it, and its Start button runs `/story`.
- **Languages:** a story is one button, however many languages it is
  in, with the flag of the language it starts in beside it, 🇬🇧 for English unless
  you've picked another. Tap the flag for a menu of the languages, each
  with its flag and name; tap one to pick it. On Telegram, each story gets its own row with the language flag beside the title when translations are available. Update Signalbot before StoryEngine for lists over five rows. On Signal, the list names
  each story by title:

  ```
  📚 Stories:
  Alice and Bob
  The Relay Station

  To start, type:
  /story name
  ```

  `/story "Alice and Bob" de` starts it in German, and starts stories
  in German from then on; without a language, in the one picked last.
  On Signal, a story in several languages named without one asks which,
  until you've picked one it has. Reply with just the code, such as `en`.
  With a story on, any other reply still answers that story.
  Send `/story continue` or `/story` to resume.
  Send `/story stop` or `/story end` to stop playing. From a group, `/story name` starts it
  in English in your DM. A story already on keeps its language.
- **Disappearing messages:** on Signal, with them off, the first story
  you start asks "Do you want to enable disappearing messages?". Answer
  `a` (yes, after 1 week) or `b` (no), the way you answer a story, and
  the story starts. It's asked until the chat says yes or no, and
  lapses after 5 minutes. Needs a Signalbot that can set the timer.
- **Choices:** on Telegram, Discord and Slack, the choices are buttons
  on the message that asks the question; after a tap, they stay, the
  choice made marked ✓. On Telegram, stories with outgoing dialogue
  use the reply keyboard when all choices resolve to spoken lines.
  Storyengine reads through silent branches. If any option is an action
  or starts with a visible story event, the whole menu uses inline buttons. A keyboard takes up to five keys of
  128 characters each with a compatible Signalbot build. If a combined
  reply is too long, its first line is offered and the remaining dialogue
  follows in order. The keys send the player's message directly. If a
  staged line's key can no longer be shown, the bot posts the line
  itself and the story goes on. Outgoing lines posted by the bot use the bold **You**:
  prefix. Without the reply keyboard, the other side's lines start
  with the speaker's name in bold too (**Alice:**), where the game
  names them. A story whose replies are edited in place has the names
  with the keyboard too. Set `STORY_KEYBOARD=on` to use reply keys on ordinary
  menus too, or `off` to disable reply keys.
  On Signal, the message lists the choices, lettered a, b, c and in italics.
  Reply with a
  letter, or in your own words. `/pick` and the
  letter works everywhere too.
- **Typed answers:** you can also just type your answer. "2" (the
  second line as listed) or a choice's words pick it at once; anything else, the bot's model reads
  and picks the choice you meant. Where the choice is answered with a
  line of your own that differs from what you typed (a letter, its
  listed words), the bot posts that line, as after a tap, so no line
  of the story is missed. If it isn't one of them, the
  bot points you to the question above.
- **Typing:** after each message, the next waits until you've had time
  to read it, at one pace for every story (2 seconds and a thirtieth of
  a second a character), and the bot shows "typing…" before it, as if
  someone were writing the reply: for as long as the next message takes
  to type, so after a long message and before a short one there is a
  quiet moment first.
- **Delays:** whenever the story waits 30 seconds or more, it posts the
  story's busy line, such as "[Bob is busy]", or "[user is away]"; a
  shorter wait is silent. Messages typed then get no answer: the other
  side is busy.
- **Styles:** a line wholly in square brackets, such as "[signal lost]",
  is shown in italics, and text the story marks with a tag pair, such as
  `<green>…</green>`, in bold.
- **Notifications:** on Telegram and Discord, the story's messages come
  silently, except the first one after a wait, so your phone buzzes when
  the other side is back, and reminders. Signal and Slack can't send silently.
- **Endings:** a story can end in several ways. At each ending the bot
  says how many of them this chat has found, and offers 🔄 to restart
  and ⏪ to rewind to each checkpoint this playthrough reached, such as
  the start of Day 2 and of Day 3: buttons, or `/story restart` and
  `/story rewind <label>` on Signal. Only the latest ending's buttons
  work. As in the apps, rewinding opens once you've reached an ending
  of the story, a death or the finish, and then stays open, in this
  chat, for every later playthrough. An ending of any of a game's
  stories counts for all of them, its other languages and its extra
  stories, as these locks do for past choices and fast mode; before, `/story rewind` says
  "Rewind opens once the story reaches an ending." and the story
  carries on. `/story restart` works at any time.
- **Order:** the list is in order of release, oldest first, where a
  story's `StorySettings` gives its date, `released: 2019-03-07`
  ([docs/FORMAT.md](docs/FORMAT.md)); stories with no date come after.
  Where stories name a heading, `category: Garden tales`, the list is
  grouped under them, each in order of release, the headings by their
  oldest story, and stories with none under "Other", last, by title;
  with no category anywhere, there are no headings. Some commercial
  games that carry no date or heading have them built in
  ([series.go](series.go)); a story's own settings win.
- **Extra stories:** a story can name other stories that start at one
  of its passages, like a bonus episode: each is listed as a story of
  its own, just after it, started afresh, with its own endings found.
  Each ending of the story offers them: a ▶️ button, or the command that
  starts one.
- **Reminders:** a question left unanswered gets a reminder an hour
  later, and another a day later, such as "[Bob is waiting for you.]",
  which notifies. A story may also remind you to play again after an
  ending, as its app did (`StoryAfterEnd`), never at night (22:00 to
  08:00, the bot's time). A reminder of either kind that would come
  after the bot may post (a day from your last use) is dropped, never
  moved. Playing again or `/story stop` ends them.
- **Fast mode:** once you've reached an ending of a story, `/story fast`
  or the ending's ⏩ button plays it fast: a line every 1.5 seconds, each
  delay 3 seconds. `/story normal` or ▶️ goes back.
- **Changing a past choice:** a question's buttons stay after you
  choose, the choice made marked ✓. Once you've reached an ending of the
  story, tap any past choice, for up to a week, to go back to that
  question and take it instead. The story first posts "⏪ Back to here: ✓
  <your choice>" as a reply to that question, so tapping the quote jumps
  back to it in the chat.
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
- **Profiles and evidence:** a story whose app keeps a profile for each
  contact, with what they sent you, has them in the chat too:
  `/story profile` and `/story evidence` list them, and post a picture,
  video or voice message again by its number. Each is announced once it
  has anything to list, for example
  "[command unlocked: /story evidence shows what you've been sent]". In other stories they
  say "This story has no contact profiles."
- **Buttons:** a press that can't be done, such as of a choice that has
  passed, says why for a moment, to whoever pressed it; one that works
  says nothing. Buttons keep working after signalbot restarts.
- **Long waits:** the bot can post in a chat only within a day of someone
  using the story there: a command, a press or a typed answer. When a
  wait runs past that, the story says so and pauses, and `/story` carries on from where it was.
- **Corrections and translations:** a fix file beside a game package
  corrects its text in one language, a line, a button or a string at a
  time, or adds a language it lacks or a better translation in place of
  its own, and `storyengine check -vv` counts what it applied
  ([details](docs/FORMAT.md#fix-files-corrections-and-translations-of-a-packages-text)).
  It holds your own text, and stays out of this repo, as packages do.
  With `STORY_TRANSLATIONS` set to an address to fetch translation and
  corrections files from, the engine downloads the ones listed there
  for the packages you have, keeps them beside each package and works
  offline from then on; a fix file of your own wins
  ([details](docs/FORMAT.md#downloaded-fix-files)).
- **Slim packages:** `storyengine slim PACKAGE` (or a folder, each
  package in it, or the Unity build in it; by default the current
  folder, or beside the package in the stories folder, where the copy
  is read and the full package left out) writes a copy of an Android
  or iPhone game package, or of a Unity build, zipped, in an Android package or
  in a folder, holding only what storyengine reads of it, a few MB in
  place of tens: its story files, code and the pictures its story
  shows, without its sounds and music, or a build's player and
  libraries. It is written only if every story plays the same from it,
  and storyengine reads it as any package. Each copy lists the files it left out, so that a newer
  storyengine that reads one of them notes that copy, and only that
  one, in the log and in `storyengine check`, to be made again from
  the full package. A copy made before copies held their list is noted
  instead whenever slim starts keeping more; remake it once to give it
  its list. It is for storyengine's own engine: the
  [web player](web/README.md) needs the full package for the app's
  look, music and sounds. For a package in the stories folder or a
  game's folder, the copy is written beside it, from wherever slim is
  run, and the server reads the copy in its place. Once a copy is
  written, slim gives the `rm` command that deletes the full package,
  which you no longer need but for the web player (none if `-o` put the
  copy where the server would not read it); `storyengine slim -delete`
  deletes it itself, once the copy reads back with the same stories,
  and keeps it, saying why, if anything failed
  ([details](docs/FORMAT.md#slim-packages)).

## Supported formats

[GAMES.md](GAMES.md) lists the games and versions tested.

| Format | Status | Details |
|---|---|---|
| [Twee](docs/FORMAT.md), the text format of Twine 1 and Tweego, with delays, choices and the rest added | Supported | [The story format](docs/FORMAT.md) |
| Your own chat stories, in Twee (from Twine) or ink (from Inky, exported to JSON), with pictures, voice messages, videos, groups, waits, typed answers and translations | Supported, also in the [web player](web/README.md#chat-stories) | [Write a chat story](docs/AUTHORS.md), [the chat format](docs/FORMAT.md#the-chat-format) |
| Android game packages (`.apk`, `.xapk`, `.apks`, `.apkm`, or a zip of split APKs) that keep their story in `assets/` in one of the formats below | Supported, read as they are | [Game packages](docs/FORMAT.md#game-packages) |
| iPhone (64-bit) game packages (`.ipa`) that keep their story in Twee, waypoints or `.nge` files, or are Unity chat games made with IL2CPP (below) | Supported, read as they are, a Unity one in full, the others with less of what the app's code tells than an Android one's; in the [web player](web/README.md#iphone-packages) with the look its layouts and pictures give | [iPhone packages](docs/FORMAT.md#iphone-packages) |
| Twee story files in a package, `StoryData_XX.txt` for each language | Supported | [Game packages](docs/FORMAT.md#game-packages) |
| Waypoints/categories JSON, with the app's `engine.js` | Supported, also in the [web player](web/README.md) | [Waypoints/categories JSON](docs/FORMAT.md#stories-in-the-waypointscategories-json-format) |
| The `.nge` node-graph XML format | Supported, also in the [web player](web/README.md) | [The `.nge` format](docs/FORMAT.md#stories-in-the-nge-node-graph-xml-format) |
| Unity chat games whose story is their own C# code (Mono builds) | Supported, played by running that code; needs a chat that can edit posts and show struck-through text; not in the web player | [Chat games whose story is their code](docs/FORMAT.md#chat-games-whose-story-is-their-code) |
| Unity chat games made with IL2CPP whose story is SceneCanvas node graphs, their lines I2 Localization terms, in an Android package, a zip of split APKs or an iPhone package | Supported, read from the build, a story in each of the game's languages; also in the [web player](web/README.md), with their own look | [Unity builds with SceneCanvas graphs](docs/FORMAT.md#stories-in-unity-builds-with-scenecanvas-graphs) |
| Unity chat games made with IL2CPP whose story is a graph of node components, a scene an episode, several chats at once, their lines I2 Localization terms, in the same packages | Supported, interpreted as it plays, a story in each of the game's languages; its videos posted from the package, a `media` folder beside it, or the game's servers; its voice messages posted as Ogg Vorbis; mini-games are skipped; also in the [web player](web/README.md), with their own look | [Unity builds with chat node components](docs/FORMAT.md#stories-in-unity-builds-with-chat-node-components) |
| [ink](https://www.inklestudios.com/ink/) chat games, compiled to JSON in an Android package, with XNB pictures and MP3 voice messages | Supported, interpreted as it plays; those made with MonoGame also in the [web player](web/README.md), with their own look | [Compiled ink packages](docs/FORMAT.md#compiled-ink-packages) |

Any of the Android and iPhone packages above, and a Unity build, zipped, in an
Android package or in a folder, can be made slim with `storyengine slim` ([Slim
packages](docs/FORMAT.md#slim-packages)).

Being looked at, not started: games built with XNA (`.xnb` content),
parser games, and other Unity games that keep their story in a node
graph of their own.

A story in any format plays the same way: as if written in Twee, so
endings, rewinds and checkpoints work alike. A short sample,
[`stories/relay.twee`](stories/relay.twee), comes with it.

### interactive fiction (IF)

Put your own Glulx (`.ulx`) or Z-code (`.z1` through `.z8`) file in the
stories directory. Blorb containers for either format work too.
The library lists both under **interactive fiction (IF)** and uses the
Blorb title when available. Start a game with `/story`, then type
commands in the DM. For a single-key prompt, type the key or reply `enter`.
Commands typed while the game is still answering wait their turn and
go to it in the order typed. Commands still waiting when the bot stops
are sent once it starts again.

Type `status`, or send `/story status`, to see the game's status line
as it was last shown. The game is not sent the command. With no parser
game on, `/story status` says there's no status line, unless a story is
called `status`, which it starts.

The chat keeps the game's place after every command, so the game's own
`save` and `restore` are not needed: they get a note saying so. Any
other file the game asks for, such as a transcript, is refused.

On the bot host, use interpreters built with
[RemGlk](https://github.com/erkyrath/remglk). For Glulx, install
[Glulxe](https://github.com/erkyrath/glulxe) as `glulxe-remglk` or set
`STORY_GLULXE` to its path. For Z-code, install
[Bocfel](https://www.bocfel.org/) as `bocfel-remglk` or set
`STORY_BOCFEL` to its path in the add-on environment. Both need their
autosave support, which recent builds with RemGlk have.
This integration supports text and keyboard input.

Each command runs the interpreter once. It picks the game up from its
autosave, kept in the `interactive` folder in `STORY_STATE_DIR`, one
folder for each game being played, and saves it again. The folder goes
when the game is stopped or replaced. A game begun before autosaves
replays its saved commands once, with the fixed random seed it was
played with, then goes on from an autosave. If the game's file changes
so its autosave can't be restored, each command fails and the play is
kept. Put the old file back to go on, or `/story restart` to start
again. Graphics, audio, and file prompts are outside the text-mode
integration.

If the interpreter fails, the player is told it isn't working, not that
the game's file has a mistake. What it wrote to stderr goes in the log,
with the game's and the save folder's paths left out.

## Quick start

You need signalbot with buttons on addon posts, renewable watches, typing and 48-hour watches (the `claude/addon-post-buttons` branch until it is merged) and Go 1.27 or newer.

A story that shows the reader's replies as drafts, posted and then edited in place with words struck through, also needs a signalbot that takes edit ops (`edits`, branch `claude/busy-maxwell-jo5ojy` from 2add672) in a chat that can edit posts and show struck-through text (Signal, Telegram, Discord and Slack can); anywhere else it isn't started, and the reader is told why. A draft its message can no longer take, past the network's edit limit or window (Signal: 10 edits, a day; elsewhere signalbot's own 100 edits, a day), is posted as a message of its own, as is a draft in flight when storyengine restarts, since signalbot forgets its posts then.

Emblems and other see-through pictures go out as [stickers](docs/DETAILS.md#stickers), or on dark grey, with a signalbot that takes them (`sticker` on addon images); an older one sends them as plain pictures.

**The quick way**, with signalbot `29bba8b` or newer, on Linux amd64 or arm64:

```
sudo signalbot addon install story
```

That downloads the nightly build of `main`, checks it against the release's
`SHA256SUMS`, puts it in `/opt/signalbot-addons`, and writes the server
in step 3, enabled, to `/etc/signalbot/mcp.d/story.json`, with
`"chats": ["all"]`. Then add stories (step 2), and, for DM passes from a
group, put the group's ID in place of `"all"` (step 3). Point
`MCP_CONFIG` at `/etc/signalbot/mcp.d` in signalbot's environment file
(`/etc/signalbot.env`), restart signalbot, and send `/story`.
`sudo signalbot addon disable story` turns it off, and `enable` on again; see
[Installing an addon](https://github.com/robdevops/signalbot/blob/main/docs/FILES_LINKS_TOOLS_MCP.md#installing-an-addon).

Or by hand:

1. **Build it:**

   ```
   git clone https://github.com/robdevops/storyengine.git
   cd storyengine
   CGO_ENABLED=0 go build -ldflags='-s -w' -o /tmp/storyengine . && sudo install -D -m 755 /tmp/storyengine /opt/signalbot-addons/storyengine
   ```

   Or skip building: download the nightly build of `main` (untested; each
   one replaces the last at
   [releases/tag/nightly](https://github.com/robdevops/storyengine/releases/tag/nightly),
   Linux amd64 and arm64):

   ```
   curl -fsSLO https://github.com/robdevops/storyengine/releases/download/nightly/storyengine-addon-linux-amd64.tar.gz
   curl -fsSLO https://github.com/robdevops/storyengine/releases/download/nightly/SHA256SUMS
   sha256sum -c --ignore-missing SHA256SUMS
   tar -xzf storyengine-addon-linux-amd64.tar.gz && sudo install -D -m 755 storyengine-addon-linux-amd64/storyengine /opt/signalbot-addons/storyengine
   ```

   **Startup cache.** The first load converts and reads each story package,
   including `.slim.zip` archives, and logs `NAME: reading…`
   as each one starts, so a slow first start shows what it is on. It
   doesn't check them; run `storyengine check` for their problems. Later
   starts log `(cached)` for unchanged packages. Keep the original files
   in place. The engine still scans the archives and reconnects
   resources such as pictures and maps. Changes to
   an archive or its translation fixes invalidate that package.
   Routine StoryEngine updates keep the cache. Reader revisions invalidate
   only packages that use the affected reader, and the Android revision
   covers the shared Android package layer. Changes to the shared
   `cacheVersion` invalidate all packages. Loose story files and the
   `check` command always read the sources.

   The private `story-cache/` directory under `STORY_STATE_DIR` contains
   story text. You can delete it while the service is stopped to reclaim
   space, including entries for removed packages. Keep `story.json`, which
   contains player saves. A missing or damaged cache rebuilds automatically.

2. **Add stories.** Put `.twee`, `.tw` or `.txt` files, or ink stories
   in [the chat format](docs/FORMAT.md#the-chat-format) exported to
   `.json`, in the stories
   folder, `addons/story/stories` in signalbot's state directory
   (`/var/lib/private/signalbot` under systemd), or set `STORY_DIR`, with
   or a folder for each story or game (below). The folders must belong to the
   bot's user, or the engine can't start ("server exited" in signalbot's
   log). To try the sample, under systemd:

   ```
   sudo install -D -m 644 -t /var/lib/private/signalbot/addons/story/stories stories/relay.twee
   sudo chown -R --reference=/var/lib/private/signalbot /var/lib/private/signalbot/addons
   ```

   Under Docker, the state directory is the host's
   `/var/lib/private/signalbot` too, owned by user 65532: use
   `sudo chown -R 65532 /var/lib/private/signalbot/addons` instead.

3. **Add it to the MCP servers file** (`MCP_CONFIG`). It must be called
   `story`, which gives it the `STORY_` settings:

   ```json
   "story": {
     "command": "/opt/signalbot-addons/storyengine",
     "chat_commands": {
       "story": {"tool": "story", "direct": true},
       "resume": {"tool": "story", "direct": true},
       "continue": {"tool": "story", "direct": true},
       "pick": {"tool": "pick", "direct": true}
     },
     "addon": {"chats": ["<group ID>"], "dms": true, "post": true, "react": true,
               "watch": true, "watch_max": "48h", "dm_from_groups": true, "names": true, "handles": false,
               "model": {"per_hour": 60, "max_tokens": 300},
               "rate": {"per_minute": 40, "burst": 10}}
   }
   ```

   With `MCP_CONFIG` a directory, such as `/etc/signalbot/mcp.d`, put it
   in a file of its own there, `story.json`, as `{"mcpServers": {…}}`.

   Stories are played in a DM with the bot: `dms` lets it play there.
   Groups and channels listed by ID in `chats` can start stories, which
   always play in the sender's DM: a Signal or Telegram group's ID as the
   app shows it, a Discord channel's as `discord:<channel ID>`, a Slack
   channel's as `slack:<channel ID>`; a thread counts as its channel (a
   Slack thread always, a Discord thread once Discord has told the bot
   whose thread it is, as it does for threads open at startup and new
   ones). `dm_from_groups` gives the engine that DM, as a DM pass for this
   add-on alone to people `<NETWORK>_DM_USERS` doesn't let DM the bot, so
   that setting needn't change; `react` lets it put 📩 on the command. A
   pass ends when the person leaves the group or channel (on Telegram,
   only where the bot is an admin of the group; on Slack, the channel; on
   Discord, the server, and only with Server Members Intent on; an
   archived Discord thread from before startup keeps its passes), else
   24 hours after their last use of the story. `"all"` gives no passes,
   so there only people allowed to DM the bot get the DM; the
   others are told to ask the bot's admin. Elsewhere `/story` gets "isn't
   available in this chat". This needs a signalbot build that offers
   `dmFromGroups` (branch `claude/addon-dm-from-group`; Discord and Slack
   channels in `chats` from its d302aa5, pinned here at 5b6edf2); with
   an older one, a group's `/story` is told to send `/story` in a DM. `watch` lets typed answers reach the
   story: while a story is on, the DM's messages go to it instead of the
   model. `model` lets the bot's model read answers that aren't a
   choice's letter or words; without it, those get a pointer to the
   question. `names` and `handles` are for a chat game that asks the
   player's name and screen name (above). `names` gives the engine each
   sender's display name on the chat network: the name is still asked,
   with the display name's first word offered as the answer; without
   it, nothing is offered. `handles` gives their username, which is
   then the screen name, not asked; without it (or with no username
   there) the screen name is the display name's first word, and is
   asked only where neither is known. Each works without the other;
   the log says, once for each, when it would have helped. The example leaves
   `handles` off: turn it on where usernames are public anyway, as on
   Telegram, Discord and Slack. On Signal, a username isn't shown on a
   profile or in a group, so keep it off there unless it is fine for a
   game to post it (signalbot's PRIVACY.md). `handles` needs a signalbot
   that has it, and older ones refuse the key, so leave it out for those.
   The names are kept in memory only, beyond what a game saves of them.
   `rate` is how many posts a minute signalbot lets it make in
   a chat, and how many at once: a post over it is dropped, so the engine
   keeps its own count and waits for room instead of posting into the
   limit. Its count is `STORY_RATE` and `STORY_BURST`, 40 and 10 by
   default, as signalbot's are; keep them no higher than `rate` here. The
   line is kept for older signalbot builds, whose default of 20 a minute
   is under the engine's: with one of those, either keep the line or set
   `STORY_RATE=20`.

4. **Restart signalbot** and send `/story`.

After adding stories, run `storyengine scan` or `storyengine reload` as
the service user or root from the stories directory or its parent.
The command looks for the engine's private Unix socket, `reload.sock`,
in the current directory and then its parent. Set `STORY_STATE_DIR` to
select a specific engine or run from elsewhere. When set, only that
directory is checked. The command reports how
many new story IDs were added. Active games continue. It also checks the
address in `STORY_TRANSLATIONS`: a new language is added, and a changed
translation goes into the stories already loaded, so a game in progress
carries on in the new text from its next passage. The command says how
many were updated, and if the address couldn't be reached. A running
engine checks the address by itself once a day, and reloads if anything
there has changed. `sudo systemctl
reload signalbot` does the same, with the answer in signalbot's log: a
signalbot that can reload passes it on to the engine. Restart to
replace a story whose own file or package changed, or to remove one. If a
package shows zero stories, check the log and run `storyengine check
PACKAGE` as the service user to verify access.

For a story in several languages, name each file after its language,
`mystory_en.twee`, `mystory_de.twee` or `mystory.de.twee`, each with the
same `StoryTitle`: the list shows them as one story. A story of your
own can have [translation files](docs/FORMAT.md#translations) instead.

### A folder for each story

An author's story files can keep their own names in a folder named
after the story, so two stories whose files have the same names don't
clash. In `stories/mystory/`, `Story_en.txt` and `Story_de.txt` are the
stories `/story mystory_en` and `/story mystory_de`, listed as one,
titled with their `StoryTitle` (the one most of them have), or the
folder's name if they have none. A `.txt` file with no `::` passage line in it,
like notes or a licence, is ignored, but any other `.txt` there is read
as a story. The folder's name is the stories' id, so use letters,
digits, `-` and `_`.

The folder can also be one zip file, like the one a story's page on
[campfires.ink](https://campfires.ink/stories/) offers: put `the-gate.zip` in the
stories folder as it is, and its stories are named as those of a folder
`stories/the-gate/` would be. The zip holds the story files, and a `media` folder
with its pictures and sounds. A new version under the same name keeps the
saves.

**Moving story files into a folder.** If a story's files, say
`Story_en.txt`, are in the stories folder itself, move them into a folder of their own, like `stories/mystory/`. Their ids
change, from `story_en` to `mystory_en`, and saved progress moves with
them: when the engine starts, each chat's playthrough, endings found and
rewinds kept under `story_en` move to `mystory_en`. Move the files,
don't copy them: while a `Story_en.txt` is still in the stories folder
itself, its saves stay with it. When another folder also has a
`Story_en.txt`, they go to the one whose story has every passage they
name. Only if both do, or neither, are they left under the old id: such
a playthrough is stopped, and its endings found are counted again only
once the file is back where it was. A list of stories posted before the
move still names the old ids: send `/story` for a new one.

### A game's package

For a game whose Android package keeps its story in `assets/`, as
`StoryData_XX.txt` for each language `XX`, as waypoints files, or as
`.nge` files in folders of `assets/` (docs/FORMAT.md, Stories in
the `.nge` node-graph XML format), put
the package itself in the stories folder: a zip of split APKs, an
`.apk`, `.xapk`, `.apks` or `.apkm`, its iPhone package, an `.ipa`
(64-bit: a 32-bit one is refused), or a slim copy of one. Its id is
made from the app's own
package id, so the file's name doesn't matter: `org.example.alice.google`
is `/story alice_en`, `alice_de` (docs/FORMAT.md, A package in the
stories folder itself, has the rule); `storyengine check
stories/game.zip` and the log show it. Of two packages of one app, only
the first by file name is read: remove the old one when you add a new
one. Of a game's Android and iPhone packages, the Android one is read,
as more of the game can be read from it (docs/FORMAT.md, iPhone
packages).

Or put the package in a folder of its own: the folder's name is then
its id, `/story mygame_en`. A game's folder holds the game only: story
files beside the package are ignored, and `storyengine check` says so;
put a story of your own in a folder of its own. Under systemd, with the
package in `game.zip`:

```
D=/var/lib/private/signalbot/addons/story/stories/mygame
sudo install -D -m 644 -t $D game.zip
sudo chown -R --reference=/var/lib/private/signalbot /var/lib/private/signalbot/addons
```

The stories are those of the files in its `assets/` (docs/FORMAT.md,
Game packages). Its title, busy and waiting lines, speakers,
checkpoints, endings and joined choices are derived from the package
itself (its title in title case, speakers' names from the story's text
where the code has none; for an app that shows a picture beside each
line, the speakers' marks, their pictures and calls, docs/FORMAT.md,
Speakers' pictures). `storyengine check -vv stories/mygame` says what
was derived, and how. A release date never is. A `StoryData.txt` with no
language, where a package has one, is a story of its own, `/story
mygame`, listed apart, unless it is an older copy of one language's
file, 90% or more of its passages the same: then it is not listed,
`storyengine check` says so, and its saves move to
that language's story. To leave a language out, or keep a package
small, make a slim copy of it (Slim packages, above). `storyengine
check stories/mygame` checks each language.

**A Unity chat game.** A computer game made in Unity whose story is
its own C# code, a chat told in chapters, is read from its
build: put the build, for Linux, Windows or macOS, or the zip of it, or
its Android package if it was made with Mono, in a folder of its own,
`/story mygame_en`, or drop the zip into the stories folder, where its
id is its product name's (docs/FORMAT.md, Stories in Unity builds). It
is played by running that code (docs/FORMAT.md, Chat games whose story
is their code), in a chat that
can edit the bot's posts and show struck-through text; it is not in the
web player. Where the game asks for the player's name and screen name,
the name is asked, as the game asks it, and typed; with the add-on's
`names` permission (step 3) the first word of the player's display name
on the chat network is offered as the answer, a button to tap, or,
in a chat without buttons, a one-choice menu whose letter `a` takes
it. Only the first word, as the story says the name often, and a full
name could be more than a player wants it to say. The screen name is
their username there, with the `handles` permission, or else that first
word, and is asked only where neither is known. Each is cut to what the
game's name field takes. Without either permission both are asked with
nothing offered, and the log says once which permission would have
given what was missing. The game saves them
with its other values in `story.json`, as it saves typed ones.

**A Unity game of SceneCanvas graphs.** An Android game made in Unity
with IL2CPP whose story is SceneCanvas node graphs, its lines I2
Localization terms, is read from its package, an `.apk` or the zip of
split APKs the Play Store gives (`base.apk` and its ABI's split), put
in a folder of its own or in the stories folder as any package. It is a
story in each of the game's languages, `/story mygame_en`,
`mygame_de`…, English first (docs/FORMAT.md, Stories in Unity builds
with SceneCanvas graphs). Its lines come with the game's own waits and
typing time, in real time; the busy line, the reminder of a question
unanswered and the day labels are the game's own words in the story's
language, where the game has them.

**A Unity game of chat node components.** An Android game made in Unity
with IL2CPP whose story is a graph of node components, one scene an
episode, is read from its package in the same way, a story in each of
its languages. Several of its chats can go on at once: a line in a
group starts with `[group chat]`, one the reader only looks in on with
`[private chat]`, and when more than one chat waits for an answer, each
choice says whose it is. It calls the player by the first name of their
name in the chat, and asks for one where there is none. Mini-games are
skipped with a line; a puzzle that takes a word, a number or a contact's
name is typed. Videos and video calls are posted as videos where the package has them.
Those the game downloads later are looked for in a folder named `media`
in the game's folder, beside the package: a copy of the app's own `media`
folder from a phone, which can be added at any time. The engine downloads
those that aren't there from the game's own servers, an episode at a
time, and the story waits for them; `STORY_MEDIA=off` stops that
([details](docs/FORMAT.md#downloaded-videos)). A video that isn't
there, is larger than the bot takes, or goes to a bot too old for videos
is a line that says so, with the picture and the subtitles the package
has for it, as every voice message is (docs/FORMAT.md, Stories in Unity
builds with chat node components). `storyengine check` counts the videos
it finds.

**Moving a game's package out of its folder.** A game folder's stories
take the folder's name as their id; the same package in the stories
folder itself takes its app's. Saves are kept by id, so moving the
package leaves its saves under the old ids. Keep the package where it
is if its players' saves matter: there is no way to move them.

To check a story you wrote: `storyengine check mystory.twee`, or a
folder story's folder; with none, the current folder. On its own it lists each story with how many
languages it has and how many notes, after any line on what can't be
played; it exits 1 only if a story can't be played. `-v` (`--verbose`) shows every note:
what a folder leaves out, and unreachable passages grouped by the
passages linked among themselves; `-vv` gives a line for each of those,
and what was made from a package. `storyengine help` lists the
commands.

On a terminal, `check`, `playthrough`, `reload` (`scan`), `slim` and
`fixstamp` show how far they are on stderr: one line, redrawn in place,
like `slim game.apk  [██████░░░░░░░░░░░░░░]   31%  playing`, with the
command, what it is working on, the share done and the stage; `slim`
draws one for each package. The line is erased before anything else is
printed, and at the end. `-q`, or stderr that is not a terminal (a pipe,
a file, cron, a service, `TERM=dumb`), shows none: the output is then
exactly what it would be without the bar. `reload` asks the running
engine for its progress over `reload.sock`; an engine too old to send it
answers as before, with no bar.
A story's own `StoryExtras` passage can name a part nothing leads to, like a bonus episode,
as a story of its own (docs/FORMAT.md); `storyengine check` then
doesn't report that part.

Settings, the format in full, and how it works:
[docs/FORMAT.md](docs/FORMAT.md) and [docs/DETAILS.md](docs/DETAILS.md).

## Random playthroughs

```sh
storyengine playthrough stories/relay.twee -runs 100 -seed 1
storyengine playthrough stories -hash -o baseline.json
storyengine playthrough stories -compare baseline.json
storyengine playthrough stories -json > results.json
```

Usage: `storyengine playthrough STORY|FOLDER [-runs 100] [-seed 1]
[-steps 10000] [-hash] [-json] [-o FILE] [-compare FILE] [-q]`.
Flags also work with two dashes, like `--hash`.

Give a story file, a package or a folder. A folder includes subfolders,
languages and extra stories. Each run starts from the beginning, skips
waits, answers text prompts with Alice and picks uniformly among the
offered buttons. As in a chat, the variables a story keeps across
playthroughs (`kept:`) carry from each run into the next, so endings that
need an earlier playthrough can be reached.
The seed controls these picks and the story's random expressions and
links. Defaults are `-seed 1 -runs 100 -steps 10000` per story.

The output is Markdown. Each package or story file gets a heading with
its file name, without its folder, and a table with a row per story.
A row shows the story's language code, its title and the counts. An
extra story shows its number, as `en, extra 1`. Columns line up in a
terminal, also with Chinese, Japanese or Korean titles. `-hash` adds a
Checksum column: the first 12 digits of the package's SHA-256, as in
the results file. For an unpacked Unity build the digest covers its
data folder. No story text or individual decisions appear. You can save
the table with `storyengine playthrough stories > results.md`.

`-json` prints the results file's JSON instead of the table, and
nothing else, for scripts. It holds checksums and counts only: no
titles, names or paths. Messages and the comparison then go to stderr.

- Endings count distinct ones reached out of the engine's list, as in
  `check`. A conditional ending outside that list can still finish a run.
- Errors count failed runs, including broken links. A story that cannot
  load has zero runs and one error. Stuck runs reached the step limit.
  Either condition gives exit status 1 after reporting. So does a 32-bit
  iPhone package: a message names it and it has no row.
- Never offered counts potential buttons in reachable passages that no
  run showed. A button shown counts even if never picked. A button in a
  passage that others show with `<<display>>` counts once, where it is
  written. Conditional links make this a coverage estimate, not proof of
  a broken path.

Folder runs save `playthrough-results.json` in that folder. Use `-o FILE`
to choose another destination or save a single story's results. An
existing report is compared before replacement. Use `-compare FILE` to
select a different baseline.

A comparison matches each story with the same story of the same package
checksum in the saved results. It prints a line for each story whose
counts changed, named as in the table, then how many stories changed,
were added and were removed. It needs the same seed, runs and step
limit, else it says it was skipped. The report keeps a hash of each
story's language, and an extra story's start, to match them. So a story
added before another doesn't shift it, and a renamed archive still
matches. A report saved before that is matched by story number.
Replacing an archive changes its checksum, so it appears as a removal
and an addition.
