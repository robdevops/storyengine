# Unity builds, and chat games whose story is their code

Two of the [supported formats](README.md). To add such a game, see
[Game packages](../game-packages.md).

## Stories in Unity builds

Three kinds of game made in Unity are read: a chat game whose story is its own
C# code, and chat games whose story is SceneCanvas graphs or a graph of chat
node components, each with a page of its own
([SceneCanvas](unity-scenecanvas.md), [chat node
components](unity-chat-nodes.md)). This part is how any of them is found and its
pictures read. Any other Unity game has no story storyengine can read, and check
says so.

A Unity build made with Mono whose story is its own C# code, chapters that type
the player's replies into a chat and wait for the player's answer, is recognised
by the shape of that code in `Managed/Assembly-CSharp.dll`: a base class with an
`int` field for the answer and an iterator that sets it to 0 and waits until it
is set, and classes deriving from it whose iterators call a method taking a
string and a bool that returns an `IEnumerator`. The build is found as below,
and played as its code plays ([below](#chat-games-whose-story-is-their-code)).

- **The build:** its data folder, in a game folder or a zip of the
  build, in a game folder or dropped into the stories folder itself.
  The data folder is found by what it holds, `data.unity3d`, or
  `globalgamemanagers` and `Managed/`, up to five folders down, the
  shallowest first. So any platform's layout is read:
  `Alice at the Gate_Data/` for Linux and Windows,
  `Alice at the Gate.app/Contents/Resources/Data/` for macOS, and
  `assets/bin/Data/` in an Android package made with Mono. Its scenes, in
  `data.unity3d` or loose, and its code, `Managed/*.dll`, are read in
  memory; a zip's stored files where they are, others within the
  package limits ([Game packages](../game-packages.md)); macOS's `__MACOSX` copies are
  no build's. Sound is never read. Each script's saved fields are
  worked out from its class, as the build's version of Unity saves
  them: a generic class other than `List` from Unity 2020.1 on, a
  curve's weights from 2018.1 on. A script whose data doesn't fit is
  left out, and check counts it. At most 64 assemblies of its code
  are read: the game's own first, then Unity's core and UI, then
  Unity's other modules, then .NET's. A damaged assembly is left out,
  and check counts it.
- **A build made with IL2CPP:** one with no `.dll` in `Managed/` but IL2CPP
  metadata, `Managed/Metadata/global-metadata.dat` in an Android package's data
  folder, `il2cpp_data/Metadata/global-metadata.dat` in a computer's, has its
  classes laid out from that metadata and its native library:
  `lib/arm64-v8a/libil2cpp.so`, else `lib/x86_64/`, of the APK that holds
  `assets/bin/Data`, or of its ABI's split beside `base.apk`
  (`config.arm64_v8a.apk`, `split_config.arm64_v8a.apk`), for Linux
  `GameAssembly.so` beside the data folder, and for an iPhone the app's
  `UnityFramework` (iPhone packages). A 32-bit Android build, and a Windows or
  macOS one, can't be read, and check says so. Such a build is read only for
  SceneCanvas graphs and chat node components (Stories in [SceneCanvas
  graphs](unity-scenecanvas.md) and [chat node
  components](unity-chat-nodes.md)): a chat game whose story is its code needs
  .NET code.
- **Id and title:** in a game folder, the folder's name in English, `garden_en`;
  dropped into the stories folder, its product name's ([A package in the stories
  folder itself](../game-packages.md#a-package-in-the-stories-folder-itself)).
  Its title is, in an Android package, the app's name, as its manifest gives it,
  in the story's language where it has one, as for an app's Twee or ink story;
  else the product name, the data folder's or macOS app's name, in title case;
  else the name of the folder or package it was found by.
- **Languages:** a build made with IL2CPP whose SceneCanvas or chat node
  lines are I2 Localization terms is a story in each of the I2 sources'
  languages storyengine has, `garden_en`, `garden_de`…, English first,
  then in the sources' order, each titled in its language as above, but
  listed, as an app's stories are, under the title most of them have. A
  language's I2 code is cut at its first `-` or `_`, so `pt-BR` is
  `garden_pt`; a second of the same language, one storyengine has none
  for, and a disabled or unloaded one are left out, and check notes
  each. With no I2 source it is one story, `garden_en`, each line its
  term. Any other build, one made with Mono included, is one story, in
  English. A build's graphs and terms are read once for all its stories,
  and the codes of its languages are kept in the story cache
  (`story-cache/unity-langs/`, a line per build, with the unity reader's
  revision and the zip's size, last change and sha256), so a restart
  needn't read it to know its stories.
- **Pictures:** a picture is the sprite's part of its texture: Unity's crunched
  DXT1, DXT5, ETC1 and ETC2 textures, plain DXT1 and DXT5, ETC1 and ETC2 with
  and without alpha, PVRTC and ASTC, and 8-, 16-, 24- and 32-bit pixels are
  read, in the texture or streamed from a `.resS` file. Textures and sprites are
  read as their build's version of Unity lays them out, from Unity 5.5 for
  textures and 5.6 for sprites; the layouts were checked on Unity 2017.4 and
  2019.1 builds, and later versions' are read from what is known of them. A
  picture is drawn at most 1920 pixels on its longer side; a smaller one keeps
  its size. It is sent as a JPEG, at quality 85, to be quick to send and small
  on the players' phones. A sprite cut from its texture is often see-through on
  its outer edge. If those pixels are its only ones that aren't opaque, that
  edge is cut off, one pixel on each side, and the rest sent as a JPEG. A
  picture with any other pixel that isn't opaque is sent as a PNG instead. So is
  one under three pixels on a side that isn't opaque. A picture over the bot's 2
  MB limit is drawn smaller, its shape kept, till it fits. A picture that can't
  be read is logged, and its line posted without it; check counts the UI images
  whose sprites can't be read.
- **Reading pictures:** the first picture reads the build's index: which
  file holds each sprite's texture, and where its pixels are. The index
  is a few KB. It is kept until the build is replaced, or 30 minutes
  after its last use. For a build in a folder, replacing any file of its
  data folder counts. Each picture is then read from the one file that
  holds its pixels, and the build is not kept open. `slim` reads each
  picture from the build itself, so that it keeps only the files the
  pictures use. Pictures are read one at a time, a few lines ahead of
  their lines, while other chats go on. A line waits for its picture up
  to 15 seconds, then is posted without it.

## Chat games whose story is their code

A Unity chat game whose story is its own C# code (recognised as in [Stories in
Unity builds](#stories-in-unity-builds)) is played by running that code: the
chapters' own coroutines, as compiled, on a virtual clock, with nothing of the
story turned into Twee. Only the chapters, their base class, the class of saved
values and the pauses they build run as compiled; any other method of the game's
is a stub, and the calls into Unity and .NET the chapters make are a fixed
table. A call outside it fails the run, and check says so. Everything is found
by the shape of the code, never by the names the game gives its classes, fields
or methods.

- **Chapters:** the chapters the game's loader plays, one after
  another, each a checkpoint titled as the game's code titles it (a
  year each, read at play time). A play's state is its chapter, the
  saved values as the chapter started and the answers given in it:
  each step plays the chapter again from its start with them, which
  takes a few milliseconds.
- **Saved values:** the game's PlayerPrefs are global, as in the game:
  kept across plays (`kept:`), so a chapter played again sees what
  later chapters set.
- **Before a chapter:** the player is asked, as the game asks on its
  own screens, for what its code saves: before the first, their name
  and the name the chat shows their lines by, each cut to as many
  characters as the game's input fields take (the character limit its
  scenes' NGUI input fields hold, read when it is played; no limit,
  with a note from check, where none is found or they differ); before
  each chapter that has icons, the icon their lines show, picked from
  that chapter's pictures, cut from the game's NGUI atlas, or kept as
  it is. Icons the game hides are left out. Signalbot's `names` and
  `handles` add-on permissions let the chat network's names help, each
  without the other. With `names`, the name is still asked, the first
  word of the player's display name there offered as its answer (a
  button, or, with no buttons, a one-choice text menu whose letter `a`
  takes it; anything else typed is the answer), as the story's lines
  say the name and a full name could say more than the player wants.
  With `handles`, the screen name is their username there; without
  one, it is that first word; it is asked only where neither is known.
  Each is cleaned and cut as a typed answer is, a username keeping its
  underscores but at its ends, where a pair would read as Markdown's
  italics around the bold name a line is posted by. Without a display
  name (no `names`, or none known) the name is asked with nothing
  offered. The log says once, in one line, which permission would have
  given what was missing: `names` for the name, `handles` for the
  screen name. A play saved at
  either name question asks it again when resumed, offering the answer
  the chat's names then give.
- **Lines:** the partner's lines, each after the wait the code gives
  it, with "typing…" where the code shows it; the game's notes
  (sign-ins, aways, a decision's caption, a reminder that a choice is
  remembered) as the app's own lines, in italics, their text read from
  the game's scenes. An empty partner line is skipped.
- **Names:** the partner's lines start with their name in bold, with a
  Telegram reply keyboard too, as the bot posts both sides' lines. A
  sign-in or away note starts with the name of who it is about. The
  partner's name is the text constant that both the code that sets up a
  line on the screen and the chapters load; if there isn't exactly one,
  the lines have no name and check says so.
- **The player's replies:** typed as the code types them, `<` a
  backspace and `~` send. Each run of backspaces ends a draft, posted
  with a bold `Draft:` and then edited in place: words erased are
  struck through, with the words typed in their place right after them;
  a draft erased whole, or cut into its first word, is struck through
  and left behind, and the next starts a message of its own; a one-word
  draft cut back but not emptied stays one message. The sent line is
  the last edit, with the player's bold name. Each state is shown for
  4 s, "typing…" on throughout, then the usual pace. A chat that can't edit the bot's
  posts or show struck-through text can't play such a story, and the
  reader is told why ([What you need](../setup.md#what-you-need)).
- **Choices:** labelled as the code labels them, at play time.
- **Endings:** the last chapter's end, and where the last chapter has
  the player go away.

Left out: the side buddies, the clock, achievements, the game's own
profiles and hints; a note whose text can't be read as text, and the
icon picker where the pictures can't be read, each counted by check.

`storyengine check -v` counts the chapters, of the chapter classes in
the code, and, over its sample of 30 random plays, the endings reached,
the chapters, choices, drafts, drafts left behind, icons picked and
inputs given. Neither shows any of the story's text.
