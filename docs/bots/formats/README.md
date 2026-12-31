# Supported formats

What the bots can play. All the bot pages are in the [index](../README.md).
[GAMES.md](../../../GAMES.md) lists the games and versions tested, and
[GAMES-CAVEATS.md](../../../GAMES-CAVEATS.md) what is built in for single games.

A story in any format plays the same way: as if written in Twee, so endings, rewinds
and checkpoints work alike.

## Stories you write

| Format | Its page |
|---|---|
| Twee, the text format of Twine 1 and Tweego, with delays, choices and the rest added. A short sample comes with it, [`stories/relay.twee`](../../../stories/relay.twee) | [The Twee format](../twee.md) |
| Chat stories, in Twee (from Twine) or ink (from Inky, exported to JSON), with pictures, voice messages, videos, groups, waits, typed answers and translations | [Chat stories](../chat-stories.md) |

## Games

Each is read from the package as it is: an [official
Android one](../game-packages.md#official-packages) (`.apk`, `.xapk`, `.apks`, `.apkm`,
or a zip of split APKs). iPhone packages are refused; the last column says whether
the code reads a 64-bit one (`.ipa`). "In a browser" says whether the web player opens such a game too, with
the look of its own app.

| Format | In a browser | iPhone |
|---|---|---|
| Twee story files in a package's `assets/`, `StoryData_XX.txt` for each language ([Game packages](../game-packages.md), [What is worked out](../derived-passages.md)) | yes | yes |
| [Waypoints/categories JSON](waypoints.md), with the app's `engine.js` | yes | yes |
| [The `.nge` node-graph XML format](nge.md) | yes | yes |
| [Unity chat games whose story is their own C# code](unity.md#chat-games-whose-story-is-their-code) (Mono builds), played by running that code. Needs a chat that can edit posts and show struck-through text | no | no |
| [Unity chat games of SceneCanvas node graphs](unity-scenecanvas.md), made with IL2CPP, their lines I2 Localization terms: a story in each of the game's languages | yes | yes |
| [Unity chat games of chat node components](unity-chat-nodes.md), made with IL2CPP, a scene an episode, several chats at once, their lines I2 Localization terms: a story in each of the game's languages, interpreted as it plays. Its videos are posted from the package, a `media` folder beside it, or the game's servers, and its voice messages as Ogg Vorbis. Mini-games are skipped | yes | yes |
| [Compiled ink](compiled-ink.md) chat games, JSON in the package, with XNB pictures and MP3 voice messages, interpreted as they play | those made with MonoGame | no |

- **iPhone packages** are refused. The code reads those of a Unity game in full. The others give less of
  what the app's code tells than an Android one does ([iPhone
  packages](../game-packages.md#iphone-packages)).
- **Slim:** any of these packages, and a Unity build, zipped, in an Android package or
  in a folder, can be made small with [`storyengine slim`](../slim-packages.md).
- **Being looked at, not started:** games built with XNA (`.xnb` content), and other
  Unity games that keep their story in a node graph of their own.
