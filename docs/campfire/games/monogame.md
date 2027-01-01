# MonoGame games

One of the kinds of [game the player opens](README.md).

A chat game made in C# with MonoGame for Android, its story in compiled ink, has
no layouts to read: its screens, chat, map, menus and timings are all in its
program. So the player runs the program itself, from the package, and it draws
as it does on a phone. Nothing of it is in the player.

| File | Used for |
| --- | --- |
| `lib/*/libassemblies.*.blob.so` | the game's program and the ink runtime it uses, as .NET code (IL) |
| `assets/Content/**.xnb` | pictures and fonts |
| `assets/Content/**.json` | the story and the interface's texts, `NAME-XX.json` per language |
| `assets/Content/**.mp3` | music, sounds and voice messages |

The program is in the package's split for a kind of processor
(`split_config.arm64_v8a.apk`, say; any kind will do), so the whole
`.xapk`, `.apks` or `.apkm` is needed; the player says so when it is
missing. An older package, its program in `assemblies/*.dll`, isn't played.

- **The program** is found by what it refers to: the assembly made with
  the MonoGame framework, its activity, and the ink runtime it names.
  Each method's code is turned into JavaScript the first time it is
  called. The parts of .NET, MonoGame and Android it uses are the
  player's own, and only the ones such a game needs: a call to
  any other ends what the game was doing at that moment, and is named in
  the browser's console.
- **The screen** is drawn with WebGL, as wide as the page on a phone; a
  wider page shows it 9:16, in the middle. Its size is set when the game
  starts, so a page turned or resized later scales it. Taps, drags and
  the wheel are touches, Page Up, Page Down and the arrow keys scroll,
  and Escape is Android's back button.
- **The player's own menu** (hold the screen for a second, or F2) has
  the translations, the sound, the notifications, *Message sounds*, the
  days to go back to, *Reset progress* and *My library*. Everything
  else, the language and the speed included, is in the game's own
  settings.
- **Saves** are the game's own files, kept in this browser. A story that
  runs in real time goes on by the clock while the page is closed, as in
  the app.
- **Going back to a day**: the player keeps a copy of those files at the
  start of each day of the story, for a game that gives each day a file
  of messages of its own. Once an ending was reached, the player's menu
  has *Go back to* with the days; everything after the chosen one is
  lost. Days played before the player kept them aren't in the list.
- **Notifications** ([how they come](README.md#notifications)) are the
  game's own, on until turned off in the player's menu: when the page is
  hidden the game sets its alarms as it does when a phone puts it away,
  each a timer of the page's here, which runs the game's own code for it
  when due, and what that makes is shown with the game's title and text.
  The game cancels them when the page is back. The first is of the
  story's next message; one after it, with the story at a stand till the
  reader is back, counts as a reminder. With the page closed there are
  none, but in the mobile app they still come.
- **Fan translations** join the languages in the game's own settings. They come
  in a `.json` file dropped on the page or [from a
  collection](README.md#fan-translations), and the texts it leaves out stay in the
  language it was made from. The first start is in a translation whose language
  is the browser's, if the game has none itself. Voice messages, and pictures
  with words in them, are those of the language it was made from; letters the
  game's font lacks are drawn in the system's font at the game font's size; the
  language's small picture in the list is its code on a plain disc.
