# Unity builds with chat node components

One of the [supported formats](README.md). To add such a game, see
[Game packages](../game-packages.md).

Some chat games are made in Unity with a story kit whose nodes are components of
a scene's game objects: one scene an episode, one `ProgressNode` object a chat,
that chat's nodes below it, and links from node to node. Several chats go on at
once, each with a queue of its own, so the story is not turned into passages: it
is interpreted as it plays, as compiled ink is. The web player plays it by the
same rules, with the game's own screens. A build is known by a `ChapterManager`
in one of its scenes; its `chapters` name, in order, the `GameHolder` of each
episode, and that the episode's scene. The classes' field layouts come from the
package's own IL2CPP metadata, and each line is an I2 term. An episode's start
is a checkpoint, `Episode 1`, `Episode 2`…, and the last one's end is the
story's one ending.

| Node | What it does |
|---|---|
| `ChatNode` | a character's message |
| `ReplyNode`, `EmptyDecisionNode` | answers to choose from, in the order the game places them, one with a condition only if it is met |
| `TimeNode` | a wait: one of a minute or more is a delay |
| `ConditionNode` | remembers something, counts, or goes one of two ways |
| `EventNode` | media sent, someone joining or leaving, a group's name, a character's new name, a profile's news, each a line of its own; online and offline changes are left out |
| `ProgressNode` | starts a chat |
| `LoopNode` | answers offered again till each is used |
| `PearlChainNode` | chats opened together, of which taking one up closes the others |
| `TeleportNode` | on |
| `CallbackNode` | a call, or a puzzle (below) |
| `BlockadeNode` | a level to pass: skipped, with the line "Mini-game skipped." |
| `ChapterNode` | the episode's end |

**Chats.** A line is `**Name:** text`, in a group `[group chat]` before
it, and in a chat the reader only looks in on `[private chat]`. When
answers wait in more than one chat, each choice starts with its chat.
When all chats wait for nothing but a puzzle that can't be played here,
that puzzle is passed.

**Calls and media.** Pictures are posted from the package. A picture the
package lacks is a line that says so, but for videos, which are
[downloaded](#downloaded-videos).

**Profiles.** The play keeps whom the reader has met, by a message or an
event, and what each gave: media sent in a chat or put on their profile.
`/story profile` shows a contact's name, picture and status, first the
character's own (`defaultProfilePic`, `defaultStatus`), then the latest
the story gave, and their things; `/story evidence` lists everyone's.
What an event's call puts on a profile without a word
(`SetPackageViaContainer`) is there with no line in the chat, once the
profile is public (`publicProfile`, `SetCharacterProfilePublic`), and
goes with `RemovePackageViaContainer`. A rewind takes them back to what
they were there.

**Map.** A place is opened by an event's or a call's `AddMapSpot`,
`OnlyAddMapUpdate` or `AddAndShowMapUpdateOverlay`, which names it. The
main scene's `MapState` names the map's scene (`mapSceneToLoad`), whose
`MapManager` has the places (`mapSpots`), each with its `reference`,
`spotName`, `detailTextContent`, `spotPos` and `mapPictures`; one that
the story never opens is left out. The map is drawn from that scene
alone, seen from above by `mapCamera`: its canvases that stand in the
world, in their order, with their `Image`s (stretched, sliced or tiled)
and `SVGImageCustom`s (a sprite's own mesh and colours); then a copy of
the mark (`spotButtonPool`'s `prefab`) for each open place, as it is once
looked at. What a place's `additionalReferenceEvents` turn on or off, or
fade, is so once it is open. The picture takes in every place, open or
not, so that it never tells of more to come by growing. storyengine
then puts a letter of its own on the top of each mark, by the order the
places were opened in, on a disc small enough that no two places' touch.
A map whose
scene, camera or mark can't be read is left out, with a note in
`storyengine check -v`.

**Videos.** A video in a message, a call or a profile is posted as one,
from one of two places the build names for it: the package's
`StreamingAssets`, or a folder `media` in the game's folder, beside the
package, laid out as the app's own `media` folder is on a phone:

```
stories/mygame/
  mygame.zip
  media/
    en/Chapter_2/garden_en.mp4
    de/Chapter_2/garden_de.mp4
    universal/Chapter_2/sunset.mp4
```

Names are matched whatever their case, and no name or link leads out of
the folder. The folder can be added or filled at any time, with no need
to read the story again. A story in a language that has no video of its
own plays the one in the build's default language.

- The next line waits for the video's length, as its file gives it, for
  a minute at most (a few seconds in fast mode).
- A posted video has no still picture, and its subtitles are left out,
  unless they are in the reader's language and the video isn't: those
  are posted along with it.
- Where the video isn't there, isn't an MP4, or is larger than the bot
  takes, or the bot takes none, the line says there is a video, with its
  still picture, and its subtitles in the package are posted at their
  pace.
- A bot on several networks takes a video as large as the largest of
  them does. A chat on a network that takes less gets the line's text
  alone, without the subtitles.
- Videos are read one at a time, each shortly before it is posted and
  once the bot has fetched the one before, and none are kept. In place of
  one the bot has yet to fetch when storyengine restarts, its line is
  posted with its still picture and its subtitles, in one post. While a
  chat's network is down, so are its videos once about 12 MB wait for such
  chats; those of chats on other networks go on as videos.
- A `.zip` of such files put in the `media` folder is read too, as it is.

**Voice messages** and calls that are only sound are posted as the
app's own sound.

- Unity keeps each as Vorbis in a container of its own (FSB5). As one is
  posted, storyengine puts the same sound in an Ogg container: nothing is
  encoded again, and no file is written.
- signalbot must be new enough to take Ogg audio. It sends the clip as a
  voice message on Telegram, Signal and Discord, and as a file on Slack.
  Whether it plays there is up to each network's apps: some expect
  another sound format in Ogg.
- Its subtitles are posted after it at their pace, without waiting for it
  to end, so the story can be followed where it doesn't play. One shows a
  speaker's name only where the texts have it: the builds often keep a
  label for their makers there.
- With an older signalbot, or for a clip over 2 MB or one that can't be
  read, the line says there is a voice message, and its subtitles follow.
  The log says why. Clips are read for mono sound at 44.1 kHz of the
  qualities seen so far; `storyengine check` counts any others.
- A slim copy made before storyengine sent these has no sound in it: make
  it again from the full package.

**Puzzles.**

| Puzzle | Played as |
|---|---|
| the player's name | their first name in the chat, else typed |
| a number to call, a contact to add, a word to find | typed; case and spaces don't matter. After a wrong one it can be skipped: at once where the story has no answer of its own to it, else after three |
| several things to look at | a choice of each by its name ("Lamp"), or "Look at item 1" where it has none, and "Go on" once the game allows it |
| several cameras to look through | a choice of "View 1", 2…, each posting its video as often as it is picked, and "Go on"; the one the story waits for, or "Go on", ends it. On Telegram, one post whose video changes in place ([below](#cameras-in-one-post)) |
| anything drawn, dragged, searched for in a picture or timed | passed, with the line "Puzzle skipped." |

**A code for the next game.** A build can hold a table that turns what the
player did into a code, to type into the makers' next game. The code is
made from the play alone, with no server: each letter stands for a few
yes-or-no facts: was this answer given, say. The table, the
letters and the code's form are read from the build. The code is posted at
the story's end, as text to copy. Something storyengine can't know, like
whether anything was bought, counts as no. So does an answer given in a
play begun before storyengine kept that answer.

**Side scenes.** Some chapters have scenes with their own screens: a folder of
recordings, a live stream, sound from afar. Such a scene isn't played in a chat,
but what it shows when the story comes to it is posted there: its recordings,
the sounds it plays once, and its videos. Nobody in the chat sent these, so they
are posted as storyengine's own lines, in square brackets and italics, in the
game's ten languages. A recording with words is one post: its sound, with a
caption that says it is being played ("Playing tape 1 of 3") and has its words,
quoted. For a sound without words, which would look like someone's voice
message, a short description takes its place, like "A door opens"
(`internal/nodechat/sounds.go`); "A sound" where it has none. All of them are
found by following the events that the story raises through the scene's own
objects; sounds that go round and round are left out. "Go on" at the cameras
still posts what the story had to show at them. More is read from such scenes:

- *Things to send on.* Where a scene waits for the reader to choose from
  the things it lists, the chat offers them as a choice, each named by
  the scene's own text for it. A wrong one is answered as the story has
  it and the choice comes again; after three it can be skipped.
- *Pictures shown in turn.* Where the story switches a scene's pictures on
  one by one, each is posted as a picture message at its step, once. A
  line of theirs that follows a picture by itself is its caption;
  any other line keeps its own message, as does one too long for a
  caption. Of a picture and one laid over it past its edges, the one on
  top is posted. A text laid over a picture is left out.
- *Things to look at in a picture.* A thing the story calls by a
  character's name has the name the story gives them; the names of the
  others are storyengine's own, for the few words it knows
  (`internal/nodechat/spotwords.go`). A picture the scene shows turned is
  posted turned too.
- *Names on the picture.* Each thing to look at has a small circle on the
  posted picture where the scene has the thing, and beside it its name as
  its choice has it, or its number if it has none. The circles and labels
  are storyengine's own, plain and sized to the picture. A picture is
  posted without them if the scene doesn't say where one of its things is,
  if the names don't fit on it, or if no font has all their letters.
  storyengine's own font has Latin and Cyrillic letters; for others, such
  as Korean or Japanese, a font is read from the build as it is played.
- *Photos on pages.* Where a scene ends once the reader comes to the last
  of its pages, the photos on them are posted at once, each once, as the
  fewest galleries the chat takes. The words on the pages, in order, are
  the first one's text.
- *A page behind a link.* A page that only shows things is one line in the
  chat with the words on it, and no picture.

<a id="cameras-in-one-post"></a>**Cameras in one post.** Where a post's
video can be swapped (Telegram, with a signalbot that offers it), the
cameras are one post: the video of the one shown, the cameras' numbers
under it with that one highlighted, then "◀ Back", "Next ▶" and "Go on".
A press, a typed number, "next" or "back" changes the video in that post.
The camera the story waits for posts what the story shows there once, as
anywhere else, and the cameras then come again in a new post below it. A
video that isn't there, or is too large, is said to be so, and the buttons
still work. /story posts them again, at the camera last shown.

A question the game asks about its own shop or hearts is answered as for
a player who has bought nothing; an answer the game gives by itself when
none comes in time is not given, as the chat waits.

**Timing.** A message comes its reading and typing time after the one
before it, by the game's own speeds and its character's, at the middle
of a range the game picks at random from.

`storyengine check` counts each kind of node, chat and puzzle, what was
left out, the videos in the package, in the `media` folder and in
neither, and the voice messages, with how many of those can't be read.
It shows none of the game's text.

## Downloaded videos

The videos an app downloads for later chapters are downloaded by the
engine too, unless they are there already or `STORY_MEDIA` is `off`. The
servers, paths and sizes are read from the game's own files. Nothing
about the bot or its users is sent.

- **When:** a chapter's own zip, once a play reaches the chapter. The
  story waits: a line says so, with the size of the download. Once it is
  done the chat is told, and the story continues. The reader can skip the
  videos at any time.
- **If it fails**, or less than 500 MB is free on the disk of
  `STORY_STATE_DIR`, the story asks whether to retry or skip the
  videos, and the log says why. Skipping holds for the rest of that play;
  videos that are there later are posted all the same.
- **Where:** in `media` in `STORY_STATE_DIR`, a folder for each package.
  The zips are not unpacked. One is downloaded at a time, for all chats,
  and one cut off goes on from where it was, after a restart too.
- **How long:** a zip is removed once none of its videos was posted for 30
  days and no play is at its chapter, or at another with one of its
  videos. This is checked daily, and also for packages since removed,
  renamed or moved. It is downloaded again if it is needed. Files you
  put there yourself, or in the `media` folder beside the package, are
  never removed.
- Only with a bot that takes videos, for games made with IL2CPP, and
  never in fast mode, `check` or `playthrough`.
