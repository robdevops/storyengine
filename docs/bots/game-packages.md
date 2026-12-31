# Game packages

How to add a chat game from your own copy of it: an Android package, an iPhone
package, or a Unity build for a computer. All the bot pages are in the
[index](README.md). [GAMES.md](../../GAMES.md) lists the games tested, and
[Supported formats](formats/README.md) what kinds of game can be read.

## Add a game

For a game whose Android package keeps its story in `assets/`, as
`StoryData_XX.txt` for each language `XX`, as waypoints files, or as `.nge`
files in folders of `assets/` ([its format](formats/nge.md)), put the package
itself in the stories folder: a zip of split APKs, an `.apk`, `.xapk`, `.apks`
or `.apkm`, or a slim copy of one ([only an official one is
read](#official-packages)). Its id is made from the app's own package id, so the file's
name doesn't matter: `org.example.alice.google` is `/story alice_en`, `alice_de`
([the rule](#a-package-in-the-stories-folder-itself)); `storyengine check
stories/game.zip` and the log show it. Of two packages of one app, only the
first by file name is read: remove the old one when you add a new one.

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

The stories are those of the files in its `assets/` ([What a game folder
holds](#what-a-game-folder-holds)). Its title, busy and waiting lines, speakers,
checkpoints, endings and joined choices are derived from the package itself (its
title in title case, speakers' names from the story's text where the code has
none; for an app that shows a picture beside each line, the speakers' marks,
their pictures and calls: [Speakers' pictures](formats/waypoints.md)).
`storyengine check -vv stories/mygame` says what was derived, and how. A release
date never is. A `StoryData.txt` with no language, where a package has one, is a
story of its own, `/story mygame`, listed apart, unless it is an older copy of
one language's file, 90% or more of its passages the same: then it is not
listed, `storyengine check` says so, and its saves move to that language's
story. To leave a language out, or keep a package small, make a slim copy of it
([Slim packages](slim-packages.md)). `storyengine check stories/mygame` checks
each language.

**Moving a game's package out of its folder.** A game folder's stories
take the folder's name as their id; the same package in the stories
folder itself takes its app's. Saves are kept by id, so moving the
package leaves its saves under the old ids. Keep the package where it
is if its players' saves matter: there is no way to move them.

## Unity games

### A Unity game whose story is its code

A computer game made in Unity whose story is its own C# code, a chat told in
chapters, is read from its build: put the build, for Linux, Windows or macOS, or
the zip of it, or its Android package if it was made with Mono, in a folder of
its own, `/story mygame_en`, or drop the zip into the stories folder, where its
id is its product name's ([Unity
builds](formats/unity.md#stories-in-unity-builds)). It is played by running that
code ([how](formats/unity.md#chat-games-whose-story-is-their-code)), in a chat
that can edit the bot's posts and show struck-through text; it is not in the web
player. Where the game asks for the player's name and screen name, the name is
asked, as the game asks it, and typed; with the add-on's `names` permission
([The addon block](setup.md#the-addon-block)) the first word of the player's
display name on the chat network is offered as the answer, a button to tap, or,
in a chat without buttons, a one-choice menu whose letter `a` takes it. Only the
first word, as the story says the name often, and a full name could be more than
a player wants it to say. The screen name is their username there, with the
`handles` permission, or else that first word, and is asked only where neither
is known. Each is cut to what the game's name field takes. Without either
permission both are asked with nothing offered, and the log says once which
permission would have given what was missing. The game saves them with its other
values in `story.json`, as it saves typed ones.

### A Unity game of SceneCanvas graphs

An Android game made in Unity with IL2CPP whose story is SceneCanvas node
graphs, its lines I2 Localization terms, is read from its package, an `.apk` or
the zip of split APKs the Play Store gives (`base.apk` and its ABI's split), put
in a folder of its own or in the stories folder as any package. It is a story in
each of the game's languages, `/story mygame_en`, `mygame_de`…, English first
([the format](formats/unity-scenecanvas.md)). Its lines come with the game's own
waits and typing time, in real time; the busy line, the reminder of a question
unanswered and the day labels are the game's own words in the story's language,
where the game has them.

### A Unity game of chat node components

An Android game made in Unity with IL2CPP whose story is a graph of node
components, one scene an episode, is read from its package in the same way, a
story in each of its languages. Several of its chats can go on at once: a line
in a group starts with `[group chat]`, one the reader only looks in on with
`[private chat]`, and when more than one chat waits for an answer, each choice
says whose it is. It calls the player by the first name of their name in the
chat, and asks for one where there is none. Mini-games are skipped with a line;
a puzzle that takes a word, a number or a contact's name is typed. Videos and
video calls are posted as videos where the package has them. Those the game
downloads later are looked for in a folder named `media` in the game's folder,
beside the package: a copy of the app's own `media` folder from a phone, which
can be added at any time. The engine downloads those that aren't there from the
game's own servers, an episode at a time, and the story waits for them;
`STORY_MEDIA=off` stops that
([details](formats/unity-chat-nodes.md#downloaded-videos)). A video that isn't
there, is larger than the bot takes, or goes to a bot too old for videos is a
line that says so, with the picture and the subtitles the package has for it, as
every voice message is ([the format](formats/unity-chat-nodes.md)). `storyengine
check` counts the videos it finds.

## What a game folder holds

A game folder holds the game's Android package: a zip of split APKs (`base.apk`
and `config.*.apk`), an `.xapk`, `.apks` or `.apkm`, one `.apk`, the unzipped
`base.apk`, or a [slim copy](slim-packages.md) of any of them. Its story files
are read from the top of `assets/`: of the zip, else of its `base.apk` or
`splits/base-master.apk`, else of its only other `.apk` but a config's.

- **Ids, titles and saves:** each language is a story, its id the folder's name,
  `_` and the language its story file's name ends in, as for a folder of Twee
  files: `stories/mygame/game.zip` is `mygame_en` if its `assets/` has
  `StoryData_en.txt`, or `waypoints_en.json`. Its title and an older copy in no
  language are as for a [folder of Twee
  files](stories-folder.md#a-folder-for-each-story).
- A Twee story gets [passages derived from the package](derived-passages.md).
- Only story files are read: Twee files with a `::` line, and the waypoints,
  categories and strings files, JSON or Android XML, and a waypoints app's
  `engine.js` and `styles.json`; an `.nge` story's `.nge`, `Localization.xml`
  and `game.cfg` files, in folders of `assets/` ([`.nge`](formats/nge.md));
  compiled ink parts, found by their first bytes, and, in a package that has
  them, the JSON files beside them ([Compiled ink](formats/compiled-ink.md));
  and the APK's code, manifest, resource table and layouts. Others are left out,
  without a note.
- A game folder holds the game only: a Twee file beside
  the package is left out, with a note; put a story of your own in a
  folder of its own. Of two packages, the first with story files is
  read: `base.apk`, then the others by name, but a game's Android
  package before its iPhone one (the same game's as in the stories
  folder, below). Hidden files, like `._game.zip`, are not packages.
- A package file can also go in the stories folder itself, with no folder of its
  own ([below](#a-package-in-the-stories-folder-itself)).
- A `.zip` with a story file at its top, or in the one folder it holds,
  and nothing of a game's package, is an author's own story, read as its
  folder would be, `media` folder and all. It is unpacked into the
  engine's cache, up to 2 GB.
- A game for a computer made in Unity is a package too: its build, in the game
  folder or a folder of it, or a zip of the build ([Unity
  builds](formats/unity.md)).
- A nested APK can hold up to 256 MB, a story file 64 MB, and a
  package's story files 256 MB in all.
- `storyengine check stories/mygame`, or `stories/mygame/game.zip`,
  says why a package is not read, or can't be.

**How it is read.** A game's code is read only for a Twee story, once for all its
languages, when the stories are read. It is limited apart from the story files (code
past the limit is left out), and takes time and memory bounded by its size. A damaged
file is read as far as it can be, and nothing in it is run. The app's package id is
read from `AndroidManifest.xml` only for that attribute, its offsets checked against
its size. A Unity build is read in memory, a zip's stored files where they are.

## Official packages

Only official packages are read: Android ones signed with the certificate of
a supported game's maker, and unchanged since. Each APK in a zip is checked.
storyengine refuses the rest, and `check`, `slim`, `playthrough` and the log at
a start or a reload name each with the reason:

- `refused: not an official copy: …`: an Android package signed by anyone
  else, by no one, or changed after it was signed;
- `refused: an iPhone package …`: an `.ipa`, or a slim copy of one, as
  nothing in it shows whether it is official;
- `refused: a slim copy of a game with no known maker`. A slim copy has no
  signature; `slim` makes one only of an official package, and only its app
  id is looked at when it is read.

A refused package counts for nothing beside others: an official one of the
same game in the folder is read. Your own stories, a computer's Unity build and
files unpacked into a game folder have no signature, and are read as they are.

## iPhone packages

storyengine refuses iPhone packages ([above](#official-packages)). This is how
the web player, which opens a few on Android, reads them, and storyengine's
code too.


An `.ipa` is read as the Android package of the same game would be: the files at
the top of its app's folder, `Payload/NAME.app/`, are taken for those at the top
of `assets/`, so all that is said here of packages holds for it, with these
differences:

- **Names:** a file for `jp` is one for `ja`, and a waypoints app's
  `lle.js` is its `engine.js`. Of an app's Twee
  files only those named alike but for the language are read, the name
  most of them have (`StoryData_XX.txt`), not drafts by other names, nor
  waypoints and categories files left beside them with no `lle.js`. A
  watch app or extension inside the app is left out.
- **Strings files** are JSON, not Android XML; they and `styles.json`
  can have a comma after the last entry.
- **App id, version and build** are its `Info.plist`'s
  `CFBundleIdentifier`, `CFBundleShortVersionString` and
  `CFBundleVersion`. The app's own name is `CFBundleDisplayName`, from
  the `InfoPlist.strings` of the story's language where it has one.
- **Its code** is compiled for the phone's processor, and tells less than an
  Android app's: checkpoints, speakers' names, which busy or waiting line is
  shown, macros, picture rows, of an app written in Objective-C, speakers'
  pictures and the status header and, of one written in Swift, the map screen.
  What is derived, and how, is in [What is worked out from a
  package](derived-passages.md) and [Maps](pictures-and-maps.md#maps).
- **Pictures** in the app's folder itself are those its picture rows
  use, the sharpest of each (`NAME@3x.png`, then `@2x`). Xcode keeps
  them as a kind of PNG only Apple's programs read; storyengine makes
  plain ones of them as they are read. A picture with no file of its
  own is read out of the app's asset catalog, `Assets.car`, the
  sharpest made for a phone or any device. One kept raw, in runs, by
  LZVN or LZFSE, in a palette, in Apple's `deepmap` compression or as a
  JPEG, alone or packed with others, can be read; one in another way (a
  HEIF, say) can't, and counts as missing.
- **The web player** draws its look from the app's compiled layouts and
  asset catalog, and in the player's own plain look where they are
  missing or can't be read. (A node-graph story's screens are in its
  data files, and are drawn.)

**A 32-bit app is not read:** an `.ipa` whose executable has no 64-bit
code, as those for old iPhones had, is refused, and so is a slim copy
of one that has its executable. `storyengine check`, `slim` and
`playthrough`, and the log at a start or a reload, say `a 32-bit iPhone
app: storyengine needs a 64-bit one`, as the web player does in its own
name. One with both 32- and 64-bit code
is read. A refused package counts for nothing beside others: a 64-bit
or Android package of the same game in the folder is read.

The executable of an app from the App Store is encrypted; its story files are
not. From the code of an encrypted one nothing is found. If you have a game's
Android package too, use that one.

**A Unity game's** data folder is `Payload/NAME.app/Data`, and its code
`Frameworks/UnityFramework.framework/UnityFramework`, where Unity
2019.3 and later put it. It is read as an Android build is, in full, as
its code's metadata holds the same ([Unity builds](formats/unity.md)), so
nothing of the list above but its app id, version, build and name
applies. Its videos and other loose files are in `Data/Raw`. Encrypted
code can't be read, and check says so.

## A package in the stories folder itself

A package file put straight in the stories folder, `stories/game.zip`,
is read as a game folder's is, but its id is made from the app's
package id, in the `AndroidManifest.xml` beside its `assets/`, so it
stays the same when the file is renamed:

- **Id:** the package id's last part, in lower case: `org.example.alice`
  is `alice`, its stories `alice_en`, `alice_de`. Last parts that only
  name a store, `google`, `goog`, `android`, `amazon`, `aapl`, `play`,
  `gp` or `app`, are dropped first, and the last part loses a `google`,
  `goog`, `android`, `amazon` or `aapl` it ends in, if 3 letters are left:
  `org.example.alice.google` and `org.example.alicegoog` are `alice`
  too. A character other than a letter or digit is `-`, and an id is
  cut to 28 characters.
- If a folder or a story file in any language in the stories folder has
  that id (`alice`, `alice_fr.twee`), or another package's app wants it
  too, it takes the last two parts joined by `-`, `example-alice`, then
  three, and so on; both packages do, so an id depends on the apps
  there, not on the files' names. A package with no id left is left
  out. The log and `storyengine check` of the package say why. A folder
  or story file added later takes the id from a package that had it, and
  that package's saves stay under it: give the new one another name.
- A second package of the same app is left out: the first by file name, in any
  case, is read, so to replace a game's package, remove the old one; but a slim
  copy of the package is read in its place, whatever their names, unless it was
  made from another version of the app ([Slim packages](slim-packages.md)). So
  is a package of an app a game folder's package is.
- An iPhone package whose first id is also an Android package's there,
  or a game folder's package's, is the same game's: it is left out and
  the Android one read, as more is read from that. The log and
  `storyengine check` say so in a line, `game.ipa: left out: it is the
  iPhone app of the same game as game.apk`, and it is no error.
- A package with no manifest, or one that can't be read, takes its
  file's name: `Alice Game.zip` is `alice-game`.
- A zipped Unity build takes its product name, which its data folder or
  macOS app is named after: `Alice at the Gate_Data` is
  `alice-at-the-gate`, its story `alice-at-the-gate_en`. An Android
  build has no product name in its paths, so it takes its file's name.
- **Saves:** a game folder's stories moved here get new ids, so their
  saves stay under the old ones.
- `storyengine check stories/game.zip` reads it this way when its folder
  is `STORY_DIR`, or, with `STORY_DIR` not set, is named `stories`;
  else as its folder's game package. Checking it reads every package in
  the folder, and each game folder's, to give each its id.
