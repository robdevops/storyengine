# Story engine: details

Back to the [README](../README.md).

## Settings

signalbot passes an addon server called `story` every `STORY_` variable
from its environment file.

| Variable | Default | What it does |
|---|---|---|
| `STORY_STATE_DIR` | set by signalbot (`addons/story` in its state directory) | where `story.json` and the log are kept |
| `STORY_DIR` | `stories` in `STORY_STATE_DIR` | the story files: `.twee`, `.tw` or `.txt`, one story each, game packages, and folder stories: a folder for each story, of an author's Twee files, or of a game's package or Unity build |
| `STORY_SPEED` | `1` | every pause and wait is multiplied by it: `0.05` to test a story quickly |
| `STORY_MEMLIMIT` | from the cgroup: half its limit, leaving at least 128MiB, at most `512MiB` and at least `32MiB` (or the cgroup's limit, if lower); `512MiB` with no limit | the engine's memory limit (Go's soft limit). Unset, it comes from the lowest `MemoryHigh` or `MemoryMax` of the engine's systemd unit and the slices above it, or a container's `mem_limit`: `150MiB` under `MemoryHigh=300M`, `200MiB` under `400M`. The log says at start which limit is used and where it came from, and warns, once, if the stories read and the engines built take more than 0.8 of it, checking when the stories are read and as each story's engine is built when it is first played, naming the setting to raise. After the stories are read, and after each engine is built, it hands the memory freed back to the system. Set it to override the cgroup |
| `STORY_RATE` | `40` | the posts a minute signalbot lets the engine make in a chat: no higher than the addon block's `rate` `per_minute` |
| `STORY_BURST` | `10` | how many of them at once: no higher than its `burst` |
| `STORY_TRANSLATIONS` | none | an `https` address to fetch translation and corrections files from, for the game packages read ([details](FORMAT.md#downloaded-fix-files)); empty, nothing is fetched |
| `STORY_MEDIA` | `on` | whether the videos a game's app downloads later are downloaded from the game's own servers when they aren't there ([details](FORMAT.md#downloaded-videos)); `off`, never |

A story's id is its file name without the extension, in lower case:
`relay.twee` is `/story relay`. A folder of an author's Twee files is a
story for each file in it, its id the folder's name, `_` and the
language its file's name ends in: `mystory/Story_de.txt` is `/story
mystory_de`, and a file with no language, `mystory/Story.txt`, is
`/story mystory`. A folder with a game package in it (docs/FORMAT.md)
is a story for each of the package's story files likewise, its id the
folder's name, `_` and the language: `mygame/game.zip` with
`assets/StoryData_de.txt` or `assets/waypoints_de.json` in it is
`/story mygame_de`; story files beside the package are left out; a Unity
build, in a folder or zipped, is the folder's name and `_en`, or,
dropped into the stories folder, its product name's, and is read in
memory, the zip's stored files where they are; and a
package in the stories folder itself those its app's package id gives,
from its `AndroidManifest.xml` (read only for that attribute, its
offsets checked against its size), and its
Twee stories the passages derived from it: its code, read only for a
Twee story and limited apart from its story files (code past the limit
is left out), is read once for all its languages when the stories are
read, in time and memory bounded by its size, a damaged file as far as
it can be, and nothing in it is run. A
story file in the stories folder itself keeps its id when a folder's
story would have it too: the folder's story is left out, and
`storyengine check` of the folder says so. A story's extra stories
(`StoryExtras`, docs/FORMAT.md) are stories too, their ids the story's
with `.extra` and its link's place in `StoryExtras` before its language
code: `mygame.extra1_en`. They are added after every story is read, so a
story file or folder with one of those ids keeps it, and that extra
story is left out, as the log says. Each extra story is one more entry
in the story list, so near the list's limit of buttons (below) extras
can cost it its buttons.
Stories are read when the
engine starts, so restart signalbot after adding one.

Saves are kept by story id. When a story's file is moved from the
stories folder into a folder of its own, a saved id no story has any
more, but that a folder's Twee file, or a story file in a folder's
package, would have had in the stories folder itself (`story_en` for
`mystory/Story_en.txt`, `storydata_en` for `StoryData_en.txt` in
`mygame/game.zip`), is changed to the
file's new id when the engine starts, unless a file with that id is
still in the stories folder itself, even one that can't be read. So is
the id of a game's file in no language that is left out as an older
copy of a language's (`mygame` to `mygame_en`, and its id before it
was in a folder), and each id a story's `formerly:` setting names, each
with its extra stories' ids (`mygame.extra1` to `mygame.extra1_en`). If several stories could take a saved id,
the saves go to the one whose story has every passage they are at;
if that isn't one alone, to the one of those whose `formerly:` names
the id; else to the one that also has every passage they visited or
offer as a choice; and they stay as they are if that isn't one alone
either.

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

## Fix files

A game package's text can be corrected, a language at a time, with a
fix file beside it, `game.apk.fix.cn.json` (docs/FORMAT.md). It holds
the owner's own text, and stays out of this repo, as packages do. It is
read when the stories are read, at start, and its fixes applied to the
language's text before its story is made from it, so restart
signalbot after changing one. A fix made against English that has
changed since is skipped. `storyengine check -v` gives a line for each
language with a fix file: how many fixes were applied, and how many
skipped, by why; without `-v`, the line comes only when some were
skipped. A fix file that isn't valid JSON is a warning, and the story is
read without it. A line's fix is skipped where the language's waypoint
has another number of lines than the English's, counted as other.
`storyengine fixstamp PACKAGE FIXFILE` fills in each
fix's fingerprint of the English; `storyengine fixstamp -check` only
reports. Neither prints any of the text.

## How a story plays

- **Who plays:** stories are played only in a DM with the bot; a group
  can start one there (**From a group**, below). Each DM has its own
  playthrough: one story at a time, with its own place and variables.
- **Lines:** sent one at a time. The wait before a line is the time to
  read the line before it, the one on screen, whatever the new line's
  own length, as the apps time it: a reply is typed while the last
  message is read, and people type at all speeds. Every story plays at
  one pace, whatever its app's own: 2 seconds plus a thirtieth of a
  second (33.3 milliseconds) a character, with no most, a Chinese or
  Japanese character taking 100 milliseconds and a Korean syllable two
  characters' time. Of it and 1.5 seconds plus 40 milliseconds a
  character, it is the longer at an average message's length (about 53
  characters, measured over stories of each kind the engine plays; the
  two meet at 75). The old 8-second most belonged to the other and is
  gone: the apps that time a line by its length have none. A story's
  author can give it another (`pace:` in `StorySettings`), which overrides it. The web player plays each game at its
  own app's pace instead (web/README.md). The first line of a passage
  after a choice or with no line before it waits the pace's first wait
  (2 seconds, the pace's fixed part); one reached by
  a link goes on as one passage, waiting for the line before it to be
  read. A delay starts once its passage's last line is read, and the
  next passage's first line comes as it ends, with no gap, as the apps
  post it; "typing…" shows in the delay's last 15 seconds (none in fast
  mode, or in a story with voices, whose next line may start a call).
  `storyengine check -v` says the pace in use. Before any other line
  the bot shows "typing…" for the wait's last part only, as long as
  that line takes to type, timed as reading it would be (the same
  pace): after a long line and before a short one, the wait is idle at
  first and "typing…" starts near its end; before a line as long or
  longer, it shows for the whole wait. The wait itself is unchanged.
  Typing longer than 9 seconds shows "typing…" again 9 seconds in, as
  the bot shows it for 10 at most. A line after a `<<typing>>`
  (FORMAT.md, Text) takes its own wait instead, measured from the line
  before it, idle and then "typing…", whatever either line's length,
  even as a passage's first line after a delay. A line due past the
  posting window shows none: it waits for `/story`. Nor does a system
  line, wholly in square brackets ("[Bob is away]"), which nobody
  types: it comes 2 seconds after the line before. A line of the story's player speaker (`player speaker:` in
  `StorySettings`) is the reader's own: posted as a chosen reply is,
  "You: Hello, Bob.", with no "typing…", after the same wait as any
  other line there (the time to read the line before), and the line after it waits the pace's first wait, as after
  a choice. One just before a choice is posted on its own, and the
  choice is asked as one with no line before it.
- **At a delay:** the story's `StoryBusy` passage is posted as a wait of
  30 seconds or more starts ("[Bob is busy]"), or "[user is away]"
  without one, as in the original app; a shorter wait is silent. The 30
  seconds are the story's own, before `STORY_SPEED`. A story whose
  `StorySettings` has `busy: every delay`, as a waypoints story has, posts
  it at every delay; one with a `StoryBusyLong` posts that at a delay of
  an hour or more. `StoryBusy` and `StoryWaiting` are rendered with
  `_speaker`, the speaker of the last line posted, by its tag or `<<d>>`
  ID in lower case, so they can name who is busy or waiting.
- **Styles:** a line wholly in square brackets, such as "[signal
  lost]", busy lines included, is posted in italics (`_[signal lost]_`);
  a tag pair such as `<green>…</green>` becomes bold (`**…**`). The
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
  choices is asked with "What do you do?"). The story waits for a pick,
  however long that takes. `/story` asks an open choice again.
- **At a typed question** (`<<textinput>>`, docs/FORMAT.md): its asking
  text is posted with "…" and "(Type your answer.)". The chat's next
  message is the answer, kept without markup and cut to 40 characters,
  and said back as the reader's reply ("You: My name is Alice."); a message
  with nothing left in it, a press or `/pick` is pointed back to the
  question. Reminders come as for a choice, and `/story` asks it again.
- **Reminders:** as in the original app's "[… is waiting for you.]", a
  question left unanswered gets a reminder an hour after it was posted,
  and another 23 hours after it: the story's `StoryWaiting` passage,
  rendered with the play's variables, or "[Waiting for your answer.]",
  in italics, notifying. Neither is posted outside the posting window
  (see Long waits): one that would fall past its end is dropped, never
  moved; if the first would, neither comes. A typed
  answer that picks nothing renews the window, which may let one come.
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
  refuses leaves the DM as it was, and the group gets "That couldn't be
  sent. Try again later."; one held for the DM's rate and dropped before
  it went (held over an hour, or its story stopped first) is as a lost
  report. A group's playthrough from an older version is stopped at
  start: its question shows "■ Stopped", its watch ends, its posts not
  yet sent are dropped, and nothing is posted there.
- **Endings:** at an ending, the chat is told how many of the story's
  endings it has found: only those a player can reach count, and any
  other passage the chat has ended at, like one whose links are all
  in branches, while it still can end the story (docs/FORMAT.md).
- **Rewinding:** each ending offers 📚 Library, which posts the story
  list again, and a ⏪ for each checkpoint the playthrough reached, in
  the story's order, so reaching Day 3 offers Library, Day 2 and Day 3:
  as buttons, at most 5 to a row and 5 rows (Library, the fast mode
  button, and the latest 23 checkpoints), or `/story
  restart` and `/story rewind <label>` where there are none. A 🔄
  Restart button on an older ending still restarts. A rewind
  starts again at that checkpoint with the variables and visit counts
  as they were there, and keeps the checkpoints reached before it. `/story rewind` alone goes
  to the last checkpoint reached; with a label, to the reached one it
  names, case aside, or the one it is the start of; a label that names
  none lists those reached. A story with no checkpoint past the start
  restarts. During a story, both work once the chat has reached an
  ending of it, like past choices and fast mode. This follows the
  original apps, whose rewind list opens with their first ending. Before,
  `/story rewind`, with a label or without, says "Rewind opens once the
  story reaches an ending." (naming no checkpoint), and so does a
  `rewind` or `back` button press, and the story carries on as it was.
  The endings found are saved with the chat, so the rewind stays open
  for the story there, in later playthroughs and after a restart of the
  engine; there is no setting to change this. An ending counts for the
  whole game: one reached in any of its languages (the stories listed as
  one entry) or extra stories, or the story an extra story belongs to,
  opens rewinds, past choices and fast mode in all of them, as an app
  keeps one flag for its story whatever the language or episode.
  `/story restart` works at any time.
  Variables a story keeps across playthroughs (`kept:` in
  `StorySettings`) are not rewound: a restart, a rewind or a past
  choice starts with them as the chat's latest playthrough of the story
  last set them, as a game remembers its endings whatever save is
  loaded. Nothing resets them.
  Only the latest playthrough's ending buttons work: an older one's say
  "That button is out of date".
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

### Stickers

A line's own picture, if a still PNG and see-through in a tenth or more
of its pixels, as an emblem is, is posted as a sticker, its text a
message after it. A photo, a map, a speaker's picture and a call's are
pictures as before, and so is a WebP, which the engine can't read. The
engine only marks the picture; signalbot sends it as the chat's network
can: as a sticker on Telegram, and on Discord and Slack, or wherever the
sticker is refused, as a picture on dark grey (`#333333`), so that light
art shows. That needs a signalbot whose addon images take `sticker`; an
older one sends the picture as it is in the package.

**On Signal** a sticker comes only from a published pack. The engine
looks for the picture in `stickerpacks.json`, built into it, and names
the pack that has it; any other picture is on dark grey there:

- `packs` lists the packs: each one's `packId` and `packKey`, and in
  `stickers` each picture's hash and its sticker's number.
- `same` lists the hashes of one picture that apps hold in different
  sizes, so that one pack serves the Android and the iPhone copy.

A hash is of a picture's pixels (`pictureHash` in `sticker.go`), not of
its file, so a release with other art is never given the wrong sticker.
Neither the engine nor signalbot publishes a pack: that is done by hand,
once, and can't be undone.

## Galleries

Pictures a chat game sends at once are one post, a gallery: from one
sender, under a second apart, with no text but the name. When the app
announces them itself, its notice is the caption. Pictures sent
further apart keep their pause and stay separate.

Each network has its own limit of pictures per post (10 on Telegram,
Discord and Slack, 32 on Signal); signalbot says so, and one too old to
takes two. More go as the fewest posts that hold them, as even as can
be: 12 where 10 fit are 6 and 6. The caption is on the first, or on the
last if that has buttons. `/story evidence NUMBER` shows a set the same
way: its first gallery is the answer, any others are posts.

## Maps

A story read from a package whose app has a map screen gets its map in
the chat. Like the passages derived from a package, the screen is found
by the shape of the app's code and layouts, never by a game's names:

- **Which screen:** a method of the app taking a `View` that makes an
  `Intent` of a class it names (`const-class`) and starts it; a view of
  a layout naming that method as its `android:onClick`, neither it nor
  its parent `gone`; the class an activity of the manifest, whose
  `onCreate` sets a layout (`setContentView` of a constant), and whose
  `onCreate` or `onResume` reads a story variable (a call given the
  string `"$name"` alone, returning a value). The first such screen in
  the code is the map; `storyengine check -v` counts any others left.
- **When it opens:** if the code hides the button (`setVisibility(8)`
  on the view, or a field it was kept in) with a constant string loaded
  at most 12 instructions before, the map opens once a passage of that
  name has been played in the playthrough, and the code must show it
  again somewhere (`setVisibility(0)`), else the story has no map. A
  constant that is no passage of the story keeps it shut. With no such
  code, it is open from the start. An extra story has its story's map.
- **A map at all:** the story's `<<set>>`s of the screen's variables
  must give a value that shows a marker on it.
- **The screen's run:** its `onCreate`, then its `onResume`, run on the
  story's variables with a small model of what they call: strings,
  `StringBuilder`, `HashMap`, `hashCode` and `equals` (a null's ends the
  way, as its exception would), `findViewById`, `getIdentifier` by the
  app's resources' names, the pictures set on views
  (`setImageResource`, `setImageBitmap`, `setImageDrawable`),
  `setText`, `setTypeface` of an asset's font, `setVisibility`, and
  the app's strings file. A test it can't decide is followed both ways,
  and a way that finishes the screen or starts another is dropped; the
  first way through is the screen as it opens. At most 64 ways and
  20,000 instructions; past those, the map isn't available. Nor is it
  while the way through sets no picture.
- **Places:** a playthrough's places are its variables that a marker
  the screen shows depends on, with their values. A value whose marker
  is no picture is no place.
- **Posts:** the line "[command unlocked: /story map]" is posted, 2
  seconds after the line before it, with no "typing…", when the map
  opens; and the map, a picture alone, after a passage that leaves a
  place not yet posted in the playthrough. Both go just before the
  passage's question, if its last line asks it, else after its lines,
  the line first. Every new playthrough starts over, as speakers'
  pictures do: `/story restart`, starting a story afresh,
  another story, and a rewind too (`/story rewind`, with a label or
  without, to the start or to a checkpoint that is gone, ⏪, or a past
  choice changed). So after one, the map is posted again on coming to
  each place, the first passage played included. The line comes again
  only on reaching the point where the map opens again (for a map open
  from the start, the start), not after a rewind to where it was
  already open. A line still to come when one replaces the
  play is posted by the new one. A rewind to before the map opened
  shuts `/story map` again.
- **`/story map`:** the map of the story on as it is now, a picture
  alone, once it is open; "The map isn't available yet." before, "This
  story has no map." in a story without one, and "No story is on.
  /story lists them." after an ending. It changes nothing in the play.
- **A map of places the story opens** (docs/FORMAT.md, node components):
  the map is posted after the line that opens a place, though not
  between the pictures of one gallery nor right after a line of the
  reader's. Each open place has a letter on the map, A for the first
  opened, so a place keeps its letter as more open. The letters are
  storyengine's own, not the app's. `/story map` shows the same.
  - Where the chat shows buttons, there is one under the map for each
    open place, "📍 A. Name", a name too long for a button cut short with
    "…". It leaves the question asked as it is, and goes on working, under
    an older map too, while the place is open and its story on; else a
    press does nothing but say so.
  - Where the chat can also change a post's picture (Telegram, Slack and
    Discord, with a bot new enough), a place's button changes the map's
    own post. A place with pictures shows them one at a time, under
    "**Location:** Name" and what the map says of it, with buttons for the
    map (🌍) and the picture before (⬅️) and after (➡️), each only where
    there is one. A place with none is told of the same way under the map
    itself, its button highlighted; pressed again, it leaves the map
    alone. "Location" is storyengine's own word, in the story's language,
    or English if storyengine lacks it. The map always shows the places
    open now. Text over 1000 characters is cut, to fit a caption; `/story
    map A` shows it all. Each chat's latest 50 maps change so; the
    buttons of an older one post anew.
  - Where it can't, a button posts what the map says of the place and its
    pictures, as one gallery.
  - Elsewhere the places are listed under the map, each after its letter.
  - `/story map A`, in either case, shows a place anywhere, and so does
    `/story map PLACE`: the name can be a part of one, as a contact's
    can, though a place's letter comes before any name. Only a place that
    is open is found. A story whose title is that text starts instead.

  A rewind shuts the places opened since. A play saved before the places
  were kept has those it must have passed, and any its chapter offered
  on a way it didn't take. A map that can't be drawn is left out, and
  the story goes on.
- **`/story profile` and `/story evidence`:** what a story that keeps it
  (docs/FORMAT.md, node components) records about each contact. A name can
  be a part of one, from the start of a word; one that fits several
  contacts asks which. The numbers count what was given in the order it
  came, so one stays the same as more comes. What is in lines still to
  be posted isn't shown. A story whose title starts with either word
  still starts by its title. They change nothing in the play. The line
  that says a command is unlocked comes once in a playthrough, after the
  line that gave it something to show and before a menu; a rewind to
  where it had something already doesn't say it again.
- **Contacts in one post:** where the chat can change a post's picture
  (Telegram, Slack and Discord, with a bot new enough), `/story profile`
  posts all the contacts' pictures in one, with a button for each contact.
  A press puts that contact's picture and profile in the same post, their
  button highlighted, and "Contacts" goes back. `/story profile NAME`
  posts it at that contact. A profile over 1000 characters, too long for
  a caption, goes in pages, with ⬅️ and ➡️ between them. A post always
  has a picture, so a contact without one is shown under the picture of
  all. A button stays its contact's as more are met, and works while
  their story is on. The typed list comes instead where the chat can't
  change a picture, where no contact has one, and where there are more
  contacts than the chat's buttons have room for. A press changes
  nothing in the play.
- **Drawing:** the screen's layout as a phone in portrait shows it, 411
  by 820 dp, 1080 pixels across: `FrameLayout`s stacked in one cell,
  `LinearLayout`s in a row or a column by weight, margins, padding,
  gravity, `ImageView` scale types, backgrounds (a colour, a picture,
  a tiled bitmap, a `layer-list`, a 9-patch), and text in the app's
  font where the code sets one, else Android's system font, Roboto
  (embedded, Apache-2.0). Each resource is the one a phone takes: its
  value in the story's language, else in none, at the density nearest
  xxhdpi, from the app's split APKs too. Not drawn: WebP pictures,
  `RelativeLayout`'s rules, other views' own drawing, and characters
  no font has (Chinese, Japanese or Korean text in a font without
  them). A PNG, which keeps its text and lines sharp, or a JPEG
  if that is over 2 MB, drawn smaller till it fits. At most one is
  drawn at a time, and the last 6 are kept; a map not drawn within
  15 seconds of its turn is left out, and the log says so.

An iPhone package's map is found the same way, if its app is written in
Swift, for 64-bit phones, and not encrypted:

- **Which screen:** a storyboard's button sends its screen a message
  whose code opens another of the storyboard's screens by its name
  (`instantiateViewController`), and that one's own code
  (`viewDidLoad`) looks up a story variable. It opens from the start if
  none of its code hides or shows the button (then a button hidden in the
  storyboard has no map), else once a passage named in the code that
  does has been played.
- **The screen's run:** its `init(coder:)`, then its `viewDidLoad`, run
  by the interpreter that runs macros, on the story's variables, the
  app's strings file and the story's language. What they set is kept:
  a view's picture (none, where the app has no picture by that name),
  its text, and whether it is hidden. Code that calls what the
  interpreter doesn't know has no map.
- **Places:** the variables without which a picture would be another.
- **Drawing:** the storyboard's views (`.nib` files) where it lays them
  out, each `UIImageView`, `UILabel` and `UIButton` with its background,
  colour, picture and font: the app's own font if it has it, else
  Roboto. The size is the storyboard's own; the rules that move views
  for other sizes of phone aren't followed, and what is empty on every
  side of them is left out.

## Buttons

On networks with buttons (Telegram, Discord, Slack), the choices are
buttons on the message that asks the question.

- **The keyboard:** in a DM on a network with a reply keyboard
  (Telegram), a choice of 5 or fewer is also the chat's keyboard, its
  buttons the choices' labels. The keyboard goes up only with the
  question itself, never during the preceding story lines. Its choices
  are lettered underneath it instead of inline buttons, as one message
  can't carry both. With the first post after the choice is made its
  buttons go blank, and tapping one does nothing. There are as many blank
  ones as there were choices, so the keyboard changes size only when the
  next question needs it to, or at a long wait, like someone going
  offline: then there is one blank button until the next question. A key sends its label as typed, which picks the choice at once
  without the model; a key of an older choice is read like any typed
  answer. So is a key left from another story: it never picks by its
  place on the keyboard. A keyboard saved before keys were tied to their
  question is taken as the current question's when the bot starts.
  Telegram changes a keyboard only with a message, so some posts are
  fillers, sent for the keyboard alone (*[Choices]* is one). A filler is
  deleted once a later post has taken the keyboard over (its keyboard
  would vanish too) and 20 more have come, so that it is off the screen
  and nothing on it jumps. This needs a signalbot that offers `deletes`, and
  Telegram refuses it after 48 hours, so one that old stays.
- **The story list:** `/story` with no story on, or `/story list`, shows
  each story as a button with its title, which starts it, a row
  each, where they and the flags (Languages, below) fit in one message:
  100 buttons on Telegram, in as many rows, and on Slack, in 25 rows;
  25 on Discord, in 5 rows; a bot that doesn't say what its networks
  take (the context's `maxButtons` and `buttonRows`) is sent at most 25,
  in 5 rows off Telegram. More stories than rows share them. Past that,
  and on Signal, it is a list of the titles,
  then "To start, type:" and `/story name`; no languages are listed:
  a story in several, named without one where the chat has none of
  them, is answered with its languages and how to pick one, and from a
  group starts in English in the DM). Both are in order of release
  (`released:` in `StorySettings`, FORMAT.md), oldest first, a story in
  several languages dated by the earliest of theirs, with each extra
  story just after its story; stories with no date follow, by id. When
  a story's languages give different dates, the log says so, as
  `storyengine check` of its folder does.
- **Headings:** where some story has a `category:` (FORMAT.md), the
  list is grouped under one heading for each, as written: the text list
  has the heading in bold on a line of its own before its stories, and
  the list with buttons has, after "📚 Pick a story:", a line for each
  heading naming its stories' buttons, which follow in the same order,
  a row of them never holding two headings' stories where they fit in
  the message's rows so. Under a heading the stories are in order of release, as
  above, an extra story just after its story, whatever its own
  category; the headings are in order of their oldest story, and
  "Other", the stories with none or with `category: Other`, comes last,
  its stories by title, not by release.
  A story's languages are listed under the category most of them have,
  on a tie the English one's; when they differ, the log says so, as
  `storyengine check` of its folder does. With no category anywhere, or
  only `Other`, the list has no headings, as before.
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
  resumed, not restarted, and so is a title's variant on, with no code.
- **Languages:** stories with one title whose ids end in a language
  code, each a different one (FORMAT.md), are one entry: a button with
  the title, which starts the one in the chat's language, else the
  English one, else the first by id, and beside it that one's flag. The
  list is then a post of its own. The flag turns its buttons, in place,
  into a menu of the languages, each "🇩🇪 Deutsch", the current one
  highlighted; a language picked sets the chat's language and turns
  them back into the list, with its flag. Only the latest list's flag
  and menu work; an older list's titles still start their stories.
  Another story with that title, with no language code or one already
  taken, is listed alone as "Title (id)"; `zh` is taken before its
  alias `cn`. On Signal, the list has one line for the entry, its title
  and codes, "Alice and Bob (de, en, fr)"; `/story "Alice and Bob" de`
  sets the chat's language, and the latest list's flag. A story already
  on keeps its language.

- **Labels:** each choice's text, or its number if a text is over 32
  characters or two are the same; the numbered choices are then listed
  in the message too. Larger choice sets use multiple buttons per row.
  Beyond 25 choices, answer by typing a listed letter or number.
- **After a choice:** by a press, `/pick` or a typed answer, a
  choice answered with a reader's line of its own ("You: …") posts it,
  unless what was typed is that line already. The
  buttons stay, the one chosen highlighted as "✓ Go left". Pressing one
  is changing a past choice (below).
- **Compiled ink:** typing a choice's text, or words the model matches
  to a choice, posts no "You: …" line there if the reply is only that
  text; a reply that says anything else is posted, as is any reply
  picked by a letter, a number or `/pick`.
- **Stopping:** `/story stop`, `/story restart` or another story marks an
  open question "■ Stopped" or "■ Restarted"; a rewind, or going back to
  a past choice, "■ Rewound".
- **Changing a past choice:** as in the original app's "tap any past
  choice to change your response". Once the chat has reached an ending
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
  remembers gets the line as an ordinary post. Before any ending, a press says "You can
  change a past choice once you've reached an ending" ("Already chosen"
  for the ✓ one); so does the ✓ one of the playthrough on, at any time,
  so a double tap doesn't play its path twice. A question asked over 7
  days ago, or past the newest 300 or 2 MiB saved in all chats, or whose passage the
  story file no longer has, says "That choice is too old to go back to",
  as signalbot keeps the buttons of the addon's newest 300 posts, for 7
  days. A question asked without buttons isn't kept.
- **Answers to presses:** a press that can't be done answers with text
  that signalbot shows the presser for a moment, such as "That choice has
  passed"; one that works answers nothing.
- **After a signalbot restart:** buttons keep working: signalbot saves
  which post has which buttons.

The engine decides by each chat's own context (`buttons`), never by
network name. On Signal there are no buttons: the question lists the
choices, lettered, each in italics ("a. _Go
left_"; plain if its text has `_` or `*`), and the player answers by typing a letter or in their
own words (see Typed answers). `/pick a` works too (a number still works, counting the lines as
listed), but isn't shown.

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
    and more goes to the model, as the rest may say no to it;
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
    shares with a choice never pick it on their own, as the message may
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
  - Where the question has buttons, the one picked shows "✓ Go left".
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
- **Keeping to signalbot's rate:** signalbot takes a token from a
  chat's bucket for each post it reads from the outbox, `per_minute`
  of them a minute and at most `burst` saved, and drops a post that
  finds none without telling the engine. Typing, button changes and the
  answers to commands and presses take none. The engine keeps the same
  count for each chat, by `STORY_RATE` and `STORY_BURST`, and never
  queues a post without a token for it, with a second's refill to
  spare in case the bot reads one post late; with a `burst` smaller
  than that, the bucket must also have been full for the rest of that
  second. When there is none, the story's next line, question, busy
  line or ending waits until there is, its line typed meanwhile; at
  the posting window's end it pauses
  as any wait does. A post made at once, the reply said after a press,
  a reminder or a question asked again, is held, and the held posts go
  out in order, one a token, before the story's next. A pointer to the
  question goes only with room left for one more post, and is left out
  otherwise: it points at what is there already, and a pile of them,
  held, would hold the story back. When the story stops, restarts or
  goes back, what its play still held is dropped, so nothing of it comes
  after. Nothing else is dropped and nothing changes order; at the
  normal pace in a DM there is always room, so nothing waits. It shows
  in fast mode with picks made at once, with `STORY_SPEED`
  under 1, or with signalbot set to a lower rate. A post held over an
  hour, as the outbox would drop it unread, is dropped. The engine
  counts a post when it queues it, not when the bot reads it: if the bot
  stops reading for a while and then reads many posts of one chat at
  once, it can still drop some.

## Restarts

A playthrough, with its place, its variables, the lines still to send
and when the next is due, is saved in `story.json`. After a restart,
each one carries on at its time. A step that came due while the engine
was down plays at start, one line at a time with the usual pauses. The
count of posts for signalbot's rate and the posts held for it are
saved too, as signalbot's count outlives the engine: after a restart the
engine waits as signalbot would have it, and the held posts go out in
order. Variables a story keeps across playthroughs (`kept:`) are
saved with the chat, so they outlast a restart too.

## Interpreted stories

A compiled-ink story (docs/FORMAT.md, Compiled ink packages) is not
made into passages: it is played by an engine, `story.Engine`, that
interprets it as it goes. The chat plays it as it plays a Twee story,
its posts, delays, questions, checkpoints and endings the same; only
where the play is in the story is the engine's.

- **The interface** (`story/engine.go`): `Step(state, target, vars)`
  plays on from a state, a play's place as bytes the engine gave, along
  a target, and gives a `Turn`: the lines to post, as a passage's
  render gives them, the new state, the kept variables, a `Place` and
  perhaps a `Mark`. A target is `EngineStart` for a new play,
  `EngineGo` to go on after a delay, a choice's target, or a mark's id,
  to go on from that checkpoint. `Place` is what the play keeps as its
  passage: an ending's id at an ending, else `EngineGo`, so past
  choices, moved saves and the endings found treat it as a passage.
  `Has` accepts every id the engine gives out; `Endings` and `Sites`
  are its endings and its choice points, for playthroughs; `Assets`
  its pictures and clips, for slim and check; `Check` its problems
  only, counts going into notes; `Run` one random play, for
  `storyengine playthrough` and the check's sample; and `Carry`, below.
  The engine keeps nothing of a play: one engine serves every chat.
- **States are paths:** a play's state is a version byte, which also
  says whether the play stopped at a question or the end; the build of
  the story it was made on, the first 8 bytes of a hash of its parts
  and of the engine's rules; the values its kept variables started
  with, if any, as JSON; how many lines on from the last choice it
  is, or 0 when it stopped; then the choices taken from the start,
  each as its place among those shown and a 2-byte hash of its text
  and of the knot or stitch it is in. The story plays the same each
  time, so replaying the path gives the play back. Leaving the kept
  values aside, it takes about 3 bytes a choice: some hundreds of
  bytes for a whole story. A chat keeps each state once, in `story.json`, by
  the first 12 bytes of its SHA-256, however many checkpoints and
  questions have it, and drops it once none does.
- **The cache:** the engine keeps the plays it made last, 256 of them,
  by a hash of their state, so a tick goes on with no replay; a state
  not kept is replayed from the start. A state
  kept is never changed: each Step plays on from a copy of it.
- **Carrying over:** when the package is updated, or the engine's
  rules change, a state of the old build is replayed onto the new one:
  each choice is matched by its place where its hash agrees, else by
  the one choice shown with its hash, so a line put in elsewhere
  changes nothing. `Carry` is exact when every choice still matches;
  else it gives the last checkpoint passed before the first that
  doesn't. After a restart each play on is carried: when the package
  was read afresh, as the stories are read; when it came from the
  cache, at the play's first step, once its engine is built (Loading,
  below). An exact one goes on as it was, else it starts again from
  that checkpoint, or the newest one reached that fits, or the start,
  posting "_[The story was updated, so it goes on from Day 3.]_" (or
  "…from the start.") first; the log says `carried over: exact`, `from
  a checkpoint` or `from the start`, with no text. A rewind to a
  checkpoint that no longer carries exactly says "That checkpoint is
  gone; restarted from the start.", and a past choice that no longer
  fits "That choice is too old to go back to.". A rewind asked before
  the story's engine is built waits up to 2 seconds for it; if it is
  still not built, the rewind goes ahead, and if the checkpoint then
  turns out gone, the play starts from the start, posting "_[That
  checkpoint is gone; restarted from the start.]_".
- **Loading:** the first read of a package learns its story, which
  takes a while: the story is played 90 times to find its clock's k.
  The cache keeps what was learned. A story's engine is built only when
  the story is first played since a start, after a first read too (a
  story with a play on when the package was read afresh keeps the
  engine it was read with), in the background, never holding up other
  chats; a story not played holds none. A play that comes due before
  its engine is built waits 300 ms, posting nothing, as the build is
  often done by then; then it posts "_[The story is loading.]_" once,
  and waits the rest of 2 seconds, then 2 seconds at a time.
- **Package files:** a package's pictures, clips and map tiles are read
  from its APK, kept open while the engine runs. An APK stored in the
  package is read where it is; one compressed in it is unpacked once,
  to a file only the engine can read in `story-cache/apk/` under
  `STORY_STATE_DIR`, replaced when the package changes.
- **The conformance suite** (`story/enginetest`):
  `enginetest.Conformance(t, engine, enginetest.Options{Kept: …,
  Reset: …})` checks, on seeded random walks, what every engine must
  keep to: the same seed gives the same turns and states; a state
  stepped again, its cache cleared, gives the same turn; every id a
  turn gives is one `Has` accepts, and an ending's is one of `Endings`;
  each turn ends in exactly one of choices, a delay, going on, or an
  end; entering a mark gives the same mark and goes on as before;
  `Check` is empty on a story with no problems; `Carry` of a state on
  its own build is exact and the same; `Run` is a loop over `Step`;
  turns' variables are only the engine's own and the kept ones; and
  each line's pictures, clips and beats belong to a line. It runs
  against a scripted fake engine (`enginetest.Fake`) and the ink engine
  (`internal/inkchat`), with its cache on and off.

## What it keeps

`STORY_STATE_DIR/story.json`, rewritten whole on each change:

- for each chat, by signalbot's pseudonym:
  - the playthrough: the story's id, the passage, its variables, how
    many times it has entered each passage (for `visited()`), the
    lines still to send, the last 6 lines sent (for the model), the open
    question's text and choices and the post that asked them, each
    checkpoint reached with its label, variables and visit counts, the watch's ID, and
    timings;
  - a playthrough set aside, its story missing at a start (a package
    being replaced, say): a later start or reload that finds the story
    puts it back, unless another story is on;
  - a question asked before a story starts (its language, disappearing
    messages) and when it lapses, until it is answered, a message comes
    after it lapsed, or a story starts;
  - when the open question was posted and how many reminders of it
    have been posted;
  - after an ending, the story's posts still to come after it
    (`StoryAfterEnd`), each with its text and when it is due, the
    chat's last use, when the story ended and when the last was posted;
  - the endings found, by story, the count of its plays, the latest
    ending's post and buttons and the checkpoints its playthrough
    reached, whether fast mode is on, the chat's language, and the
    latest list with a flag: its post and its number;
  - by story, the variables it keeps across playthroughs (`kept:` in
    `StorySettings`), as the latest playthrough last set them; a
    story's new id (`formerly:`) takes them with its other saves;
  - for a story with a map, what its playthrough has posted of it:
    whether the line that it is open has gone, and the places posted,
    each a variable and its value, since the playthrough began or was
    last rewound;
  - for an interpreted story (Interpreted stories, above), each
    play's, checkpoint's and question's state, kept once by its key in
    the chat's table of states, and the lists of checkpoints its
    questions had reached, kept once each;
  - for a parser game, the name of its autosave folder, in the
    `interactive` folder in `STORY_STATE_DIR`, the commands typed
    while the game was answering, and its status line as last shown;
  - its tokens for signalbot's rate, as of when they were counted and
    when they last filled up, and the posts held for them, each with
    when it was held and the playthrough on then;
  - each question asked with buttons, the newest 300 in all chats
    and at most 2 MiB of them, for 7 days, for going back to a past choice: its playthrough and step, when it was asked, the
    passage, the variables and visit counts, the checkpoints reached and the last of
    them, the last 6 lines sent, the question's text and choices, the
    post that asked it and the choice its buttons show made;
- outbox posts and ops the bot hasn't read yet, held for at most an hour.

A group's playthrough saved by an older version is dropped at start
(**From a group**). A group's `/story` waiting for its DM post's report
is kept in memory only. So are the maps drawn, the latest 6.

`storyengine.log` (rotated past 4 MiB at startup) records stories loaded, with
how many problems each story file has ("story mystory: 2 problems; run
storyengine check"; folders and packages aren't checked at start, as
that costs more than reading them, and the log says to run `storyengine
check` for theirs), starts, stops, pauses, reminders, fast mode turned on or off,
a chat's language set, endings found, a group's `/story` gone on
to a DM or its post failed, a map that can't be drawn, and what a
parser game's interpreter wrote to stderr, without the game's paths. It never holds a
story's text, a passage's name or anything a chat said: `storyengine
check` shows the problems. Permission failures name the affected file or directory
as warnings in Signalbot’s log.

## The protocol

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
