# Notes on the supported games

[GAMES.md](GAMES.md) lists the games and versions tested, and what is left
out of each. This page has the rest: what is built into the code for single
games, and the results of the test playthroughs.

## Game-specific rules

storyengine works out almost everything from a game's own package. The few
facts a package doesn't hold are built into the code, and this section
lists every one. Only this file, `GAMES.md` and `series.go` name games
(`scripts/textguard.py`).

| Game | Built in, beside its heading and release date |
|------|-----------------------------------------------|
| Lifeline, Lifeline: Silent Night | for their App Store copies, the rules their encrypted code holds |
| Lifeline: Crisis Line | its full title; marks for four pictures |
| Lifeline: Flatline, Lifeline: Whiteout | their full titles |
| Lifeline 2: Bloodline | its Signal sticker pack |
| Bury Me, My Love | how far long waits move its clock |
| Duskwood | a few small facts of its story kit; names for things in its pictures; words for six sounds |
| The others | nothing |

Duskwood and Dead City have no heading or release date built in.

### Release dates and headings (`series.go`, `knownGames`)

The story list groups games under a heading and sorts each group by
release date, but *Other* by title. Neither is in the packages. A game
not in this table, like Duskwood or Dead City, is listed under *Other*.

| Game | Heading | Released |
|------|---------|----------|
| Lifeline | Taylor's storyline | 2015-04-20 |
| Lifeline: Silent Night | Taylor's storyline | 2015-12-05 |
| Lifeline: Halfway to Infinity | Taylor's storyline | 2016-12-07 |
| Lifeline: Beside You in Time | Taylor's storyline | 2022-06-13 |
| Lifeline 2: Bloodline | Green series | 2015-09-22 |
| Lifeline: Crisis Line | Green series | 2016-08-01 |
| Lifeline: Flatline | Green series | 2016-10-20 |
| Emily is Away | Other | 2015-11-20 |
| Lifeline: Whiteout | Other | 2016-05-09 |
| Bury Me, My Love | Other | 2017-10-26 |

A game is matched by its English title, or by the id its package gives it
if the story was read from a package (in a game folder of any name, the
id its app would give it dropped in): an author's own Twee file named
after that id is not taken for the game.

### Full English titles (`series.go`, `knownGames`, `titled`)

The apps of Lifeline: Crisis Line, Lifeline: Flatline and Lifeline:
Whiteout name them without "Lifeline:", in English and in some other
languages. Their English story takes the game's full title, as the table
above has it, in place of the app's name, unless the story has a title
of its own, and all their languages share that title: the story list,
`/story` and every message show it. `/story` with the app's name finds
them too. Their other languages keep their apps' own names where each
language is shown on its own, in `check` and `playthrough`.

### Makers' certificates (`series.go`, `makers`)

`storyengine check` tells official Android packages of the supported
games by the certificates their makers sign them with. The table has, for
each maker, how its apps' package ids start, its games' titles, for an app
under another id, and the certificates' SHA-256 digests. CLAUDE.md lists
the same certificates; a test compares the two.

### Rules of encrypted iPhone apps (`lostrules.go`, `lostRules`)

The code of an iPhone app from the App Store is encrypted, so what
storyengine reads from other copies' code can't be read there. For
Lifeline (v2.2) it is built in: that choices are only of links joined by
`|`, the variable that picks between its two busy lines and its two
reminders, and its four checkpoints. For Lifeline: Silent Night (v2.1)
it is that same rule of its choices, the string its code puts in its busy
lines and reminder in the place of a word, its five checkpoints, and, for
the bots' map, which of the app's own pictures its map screen shows for
each value of one variable. The rules are used when no rules can be
read from the app's code and every name of them is in its story and strings
files. The names are kept as hashes; the texts come from the package. The
web player has the same list (`LOST` in `web/player.html`), and a test
compares the two.

### Long-wait factor (`internal/inkchat/clock.go`, `longWaitFactor`)

Bury Me, My Love's long waits, those over five minutes (`longWait`),
move its story clock 3 times as far: k = 3.0. It was measured from its
own clock lines, clearly the best in all 6 languages, by a calibration
that replayed its stories when the package was first read (the story
cache kept the result); that calibration is gone and the number is fixed
in the code, an exception to keeping a game's numbers out of it. Every
compiled-ink story with clock lines uses it.

No other game-specific data is in the code for Bury Me, My Love.
Everything else its stories need is worked out from its package, by
the shape of its contents.

### Speaker marks for pictures (`story/marks.go`, `pictureMarks`)

In a chat, each speaker's lines start with a mark. When a speaker's
picture file has no initials in its name, a known picture gets an emoji
like the picture. The picture is matched by the SHA-256 of its file, as
the package holds it, or, in the iPhone package, whose asset catalog
holds no file of it, of its pixels. The iPhone app's code doesn't say
which speaker is the app's service, so there the one marked 🤖 is taken
for it (`serviceMark`).

| Game | Picture | Mark |
|------|---------|------|
| Lifeline: Crisis Line | a bird | 🐦 |
| Lifeline: Crisis Line | a robot (the app's service) | 🤖 |
| Lifeline: Crisis Line | a silhouette in green | 👤 |
| Lifeline: Crisis Line | a blue silhouette | ❓ |

A speaker whose picture isn't in the table is marked by their style id.

### Signal sticker pack (`stickerpacks.json`)

On Signal, the seals of Lifeline 2: Bloodline are sent as stickers from
a pack found there. The code holds the pack's id and key and a hash
of each seal, not the pictures.

| Game | Stickers | Pack |
|------|---------:|------|
| Lifeline 2: Bloodline | 5 | <https://signal.art/addstickers/#pack_id=c172f13021886fd9f45a2ddb27fcc00a&pack_key=53943cf73d983c8a317647f0463d2bf63dcb2d41c7e09d593653b2d2ed31734b> |

### Duskwood (`internal/nodechat/say.go`)

Duskwood's episodes, chats, characters, lines, waits, choices, puzzles,
pictures and ten languages are read from its package, by the classes of
its story kit and its localization terms. Three small facts are in the
code: `oddSprites`, the emoji of the few emoji pictures whose names
aren't their emoji's code; `womanFlag`, the flag by which a line picks
its form for a woman; and `skipped`, the classes of the puzzles passed
rather than played. `internal/nodechat/spotwords.go` holds storyengine's
own names, in the ten languages, for 27 things to look at in pictures,
each by the one word its graph has for it. They are drawn on the pictures
too, where its scenes have the things; Korean and Japanese ones with the
package's own fonts. `internal/nodechat/sounds.go` holds storyengine's
own descriptions, in the ten languages, of six sounds without words that
one of its scenes plays, each found by a hash of its clip's name.

Most of its videos are not in the package: the game downloads them
later. The bot downloads each chapter's as a play reaches it, from the
address the package holds, unless `STORY_MEDIA` is off, or posts them
from a copy of the app's `media` folder put beside the package, by the
names the package gives them. Its voice messages are
posted as Ogg Vorbis, with their subtitles.

### Emily is Away and Dead City: nothing

No game-specific data is in the code for Emily is Away. Its chapters,
their titles, the partner's lines and waits, the player's typed replies,
the choices, the notes, the icons and their pictures, where its names
and icon are saved, and the most a typed name keeps (the character
limit its scenes' NGUI input fields hold) are all read from its
package, by the shape of its code and scenes. The 4 s pause after
each draft and each strike is storyengine's own pacing, not the game's.

No game-specific data is in the code for Dead City. Its days, lines,
waits, choices, deaths and retry points, items and the four languages
are read from its package, by the shape of its IL2CPP code and its
SceneCanvas graphs. storyengine's few words of its own (the away
notice, the waiting reminder and the day word) are taken from the
game's localization terms by their keys, which are code names, not
text. The web player (`web/player.html`, `DAY_ACTS`) finds the screens by
the names of the code's classes, fields and methods too.

## Playthrough results

Random playthroughs of the packages tested so far, with seed 1, 100
runs per story and at most 10000 steps per run (README, "Random
playthroughs"). A package is named by the first 12 digits of its
SHA-256, and has a row per story: each language, and each extra story
as "first extra". Endings are those reached out of those listed. An iPhone
package (`.ipa`, 64-bit) is marked so; the others are for Android or a
computer.

| Checksum | Language | Game | Endings | Errors | Stuck | Never offered |
|----------|------|----------|--------:|-------:|------:|--------------:|
| 6e2b999ad4d1 | de | Bury Me, My Love | 18 of 32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | en | Bury Me, My Love | 18 of 32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | es | Bury Me, My Love | 18 of 32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | fr | Bury Me, My Love | 18 of 32 | 0 | 0 | 238 |
| 6e2b999ad4d1 | it | Bury Me, My Love | 18 of 32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | ja | Bury Me, My Love | 18 of 32 | 0 | 0 | 245 |
| ad0ef9a396de | zh | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | de | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | en | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | es | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | fr | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | it | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | ja | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| ad0ef9a396de | ru | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 4c87bbf3e09d | en | Lifeline: Beside You in Time | 2 of 2 | 0 | 0 | 216 |
| b050e2a255fd | en | Emily is Away | 2 of 2 | 0 | 0 | 25 |
| d8658f9cca99 | zh | Lifeline: Silent Night | 4 of 5 | 0 | 0 | 52 |
| d8658f9cca99 | de | Lifeline: Silent Night | 8 of 8 | 0 | 0 | 46 |
| d8658f9cca99 | en | Lifeline: Silent Night | 8 of 8 | 0 | 0 | 46 |
| d8658f9cca99 | fr | Lifeline: Silent Night | 8 of 8 | 0 | 0 | 46 |
| d8658f9cca99 | ja | Lifeline: Silent Night | 8 of 8 | 0 | 0 | 46 |
| d8658f9cca99 | ko | Lifeline: Silent Night | 4 of 5 | 0 | 0 | 52 |
| d8658f9cca99 | ru | Lifeline: Silent Night | 8 of 8 | 0 | 0 | 46 |
| 6485b38a9a98 | zh | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | de | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | en | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | es | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | fr | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | it | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | ja | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 6485b38a9a98 | ru | Lifeline: Halfway to Infinity | 1 of 2 | 0 | 0 | 722 |
| 38aa50f80a1b | zh | Lifeline: Crisis Line | 1 of 3 | 0 | 0 | 776 |
| 38aa50f80a1b | de | Lifeline: Crisis Line | 1 of 3 | 0 | 0 | 776 |
| 38aa50f80a1b | en | Lifeline: Crisis Line | 1 of 3 | 0 | 0 | 776 |
| 38aa50f80a1b | fr | Lifeline: Crisis Line | 1 of 3 | 0 | 0 | 776 |
| 38aa50f80a1b | ja | Lifeline: Crisis Line | 1 of 3 | 0 | 0 | 776 |
| 38aa50f80a1b | ru | Lifeline: Crisis Line | 1 of 3 | 0 | 0 | 776 |
| e93890df2a43 | zh | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | zh | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | de | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | de | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | en | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | en | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | es | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | es | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | fr | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | fr | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | ja | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | ja | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | ko | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | ko | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| e93890df2a43 | ru | Lifeline | 3 of 3 | 0 | 0 | 48 |
| e93890df2a43 | ru | Lifeline, first extra | 1 of 1 | 0 | 0 | 0 |
| 92f5b2c5c5a5 | de | Lifeline 2: Bloodline | 3 of 3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | en | Lifeline 2: Bloodline | 3 of 3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | fr | Lifeline 2: Bloodline | 3 of 3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | ja | Lifeline 2: Bloodline | 3 of 3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | ru | Lifeline 2: Bloodline | 3 of 3 | 0 | 0 | 76 |
| 02adf07dfa01 | zh | Lifeline: Flatline | 2 of 4 | 0 | 0 | 938 |
| 02adf07dfa01 | de | Lifeline: Flatline | 2 of 4 | 0 | 0 | 934 |
| 02adf07dfa01 | en | Lifeline: Flatline | 2 of 4 | 0 | 0 | 934 |
| 02adf07dfa01 | fr | Lifeline: Flatline | 2 of 4 | 0 | 0 | 938 |
| 02adf07dfa01 | ja | Lifeline: Flatline | 2 of 4 | 0 | 0 | 934 |
| 02adf07dfa01 | ru | Lifeline: Flatline | 2 of 4 | 0 | 0 | 934 |
| 22f26bdf925b | de | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | en | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | es | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | fr | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | it | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | ja | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | ru | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 22f26bdf925b | zh | Lifeline: Whiteout | 10 of 27 | 0 | 0 | 138 |
| 91344b3e0351 | en | Dead City | 2 of 2 | 0 | 0 | 0 |
| 91344b3e0351 | de | Dead City | 2 of 2 | 0 | 0 | 0 |
| 91344b3e0351 | ru | Dead City | 2 of 2 | 0 | 0 | 0 |
| 91344b3e0351 | pt | Dead City | 2 of 2 | 0 | 0 | 0 |
| d92a7a00de92 | zh | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 83 |
| d92a7a00de92 | de | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| d92a7a00de92 | en | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| d92a7a00de92 | fr | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| d92a7a00de92 | ja | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| d92a7a00de92 | ru | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| 48a352ad48a5 | zh | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | de | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | en | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | es | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | fr | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | it | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | ja | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 48a352ad48a5 | ru | Lifeline: Halfway to Infinity (iPhone) | 1 of 3 | 0 | 0 | 726 |
| 43328ce25f66 | zh | Lifeline: Crisis Line (iPhone) | 1 of 3 | 0 | 0 | 776 |
| 43328ce25f66 | de | Lifeline: Crisis Line (iPhone) | 1 of 3 | 0 | 0 | 776 |
| 43328ce25f66 | en | Lifeline: Crisis Line (iPhone) | 1 of 3 | 0 | 0 | 776 |
| 43328ce25f66 | fr | Lifeline: Crisis Line (iPhone) | 1 of 3 | 0 | 0 | 776 |
| 43328ce25f66 | ja | Lifeline: Crisis Line (iPhone) | 1 of 3 | 0 | 0 | 776 |
| 43328ce25f66 | ru | Lifeline: Crisis Line (iPhone) | 1 of 3 | 0 | 0 | 776 |
| f4fe0a06e5b5 | zh | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | zh | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | de | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | de | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | en | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | en | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | es | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | es | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | fr | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | fr | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | ja | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | ja | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | ko | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | ko | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | ru | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | ru | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | zh | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | zh | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | de | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | de | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | en | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | en | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | es | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | es | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | fr | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | fr | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | ja | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | ja | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | ko | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | ko | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 29e2f23d0c7c | ru | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 29e2f23d0c7c | ru | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 50cd40351cae | en | Lifeline: Beside You in Time (iPhone) | 2 of 2 | 0 | 0 | 216 |
| fbb8afbbf5cf | zh | Lifeline: Flatline (iPhone) | 2 of 4 | 0 | 0 | 942 |
| fbb8afbbf5cf | de | Lifeline: Flatline (iPhone) | 2 of 4 | 0 | 0 | 938 |
| fbb8afbbf5cf | en | Lifeline: Flatline (iPhone) | 2 of 4 | 0 | 0 | 938 |
| fbb8afbbf5cf | fr | Lifeline: Flatline (iPhone) | 2 of 4 | 0 | 0 | 942 |
| fbb8afbbf5cf | ja | Lifeline: Flatline (iPhone) | 2 of 4 | 0 | 0 | 938 |
| fbb8afbbf5cf | ru | Lifeline: Flatline (iPhone) | 2 of 4 | 0 | 0 | 938 |
| 50c83d0242ea | de | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | en | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | es | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | fr | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | it | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | ja | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | ru | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 50c83d0242ea | zh | Lifeline: Whiteout (iPhone) | 10 of 27 | 0 | 0 | 138 |
| 09347a640a71 | zh | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 09347a640a71 | de | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 09347a640a71 | en | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 09347a640a71 | fr | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 09347a640a71 | ja | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 09347a640a71 | ko | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 09347a640a71 | ru | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 52577eaf8ef4 | zh | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | zh | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | de | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | de | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | en | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | en | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | es | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | es | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | fr | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | fr | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | ja | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | ja | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | ko | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | ko | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| 52577eaf8ef4 | ru | Lifeline (iPhone) | 3 of 3 | 0 | 0 | 48 |
| 52577eaf8ef4 | ru | Lifeline (iPhone), first extra | 1 of 1 | 0 | 0 | 0 |
| a0159ca4652c | de | Bury Me, My Love | 12 of 32 | 0 | 0 | 435 |
| a0159ca4652c | en | Bury Me, My Love | 12 of 32 | 0 | 0 | 435 |
| a0159ca4652c | es | Bury Me, My Love | 12 of 32 | 0 | 0 | 435 |
| a0159ca4652c | fr | Bury Me, My Love | 12 of 32 | 0 | 0 | 435 |
| a0159ca4652c | it | Bury Me, My Love | 12 of 32 | 0 | 0 | 435 |
| 3e5e78f5120a | en | Dead City | 2 of 2 | 0 | 0 | 0 |
| 3e5e78f5120a | de | Dead City | 2 of 2 | 0 | 0 | 0 |
| 3e5e78f5120a | ru | Dead City | 2 of 2 | 0 | 0 | 0 |
| 3e5e78f5120a | pt | Dead City | 2 of 2 | 0 | 0 | 0 |
| 6405991f7a3a | zh | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 83 |
| 6405991f7a3a | de | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| 6405991f7a3a | en | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| 6405991f7a3a | fr | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| 6405991f7a3a | ja | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| 6405991f7a3a | ru | Lifeline 2: Bloodline (iPhone) | 3 of 3 | 0 | 0 | 84 |
| a15e772af0b2 | zh | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| a15e772af0b2 | de | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| a15e772af0b2 | en | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| a15e772af0b2 | fr | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| a15e772af0b2 | ja | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| a15e772af0b2 | ko | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| a15e772af0b2 | ru | Lifeline: Silent Night (iPhone) | 4 of 5 | 0 | 0 | 52 |
| 41fd39e9d445 | en | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | de | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | pt | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | ru | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | es | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | it | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | fr | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | ko | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | pl | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | ja | Duskwood | 1 of 1 | 0 | 0 | 171 |
| 7462eb56522e | en | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | de | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | ru | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | pt | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| f2f41d1c4897 | en | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 150 |
| f2f41d1c4897 | de | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | pt | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | ru | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | es | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 167 |
| f2f41d1c4897 | it | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 147 |
| f2f41d1c4897 | fr | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 148 |
| f2f41d1c4897 | ko | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 148 |
| f2f41d1c4897 | pl | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | ja | Duskwood (iPhone) | 1 of 1 | 0 | 0 | 164 |

Older versions: a0159ca4652c, Bury Me, My Love 1.0.27, and
3e5e78f5120a, Dead City 1.7.14, a single APK.

The other Dead City package is a Play Store split zip (versionCode 26):
91344b3e0351 is the zip as one owner saved it, and its `base.apk`,
the same for every copy of that version, is c73f6f594043.

Made with this command, run on a folder of packages:

```sh
storyengine playthrough FOLDER -runs 100 -seed 1 -hash -o results.json
```

Keep the results file. To update the table, run the command again and
copy each row's counts from the table it prints. Add `-compare` with
the old results file to see what changed.
