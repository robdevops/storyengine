# Supported games

The games storyengine has been tested with, and the versions tested.
Another version of the same game will most likely play too:
`storyengine check` says whether it can be read.

| Game | Android | iPhone | Computer | Languages | Web player |
|------|---------|--------|----------|-----------|:----------:|
| Lifeline | v2.3.4 | v2.2 | | de, en, es, fr, ja, ko, ru, zh | yes |
| Lifeline: Silent Night | v1.8.4 | v2.1 | | de, en, fr, ja, ko, ru, zh | yes |
| Lifeline: Halfway to Infinity | v1.3.2 | v1.0 | | de, en, es, fr, it, ja, ru, zh | yes |
| Lifeline: Beside You in Time | v1.2.3 | v1.1.2 | | en | yes |
| Lifeline 2: Bloodline | v1.3 | v1.4, v2.0 | | de, en, fr, ja, ru, zh (iPhone only) | yes |
| Lifeline: Crisis Line | v1.2, v1.3 | v1.0.0 | | de, en, fr, ja, ru, zh | yes |
| Lifeline: Flatline | v1.4 | v1.0.2 | | de, en, fr, ja, ru, zh | yes |
| Lifeline: Whiteout | v1.1.0 | v1.0.4 | | de, en, es, fr, it, ja, ru, zh | yes |
| Bury Me, My Love | v1.0.27, v2.0.312 | | | de, en, es, fr, it, ja (v2.0.312 only) | yes |
| Dead City | v1.7.14, v1.8.4 | v1.7.12 | | de, en, pt, ru | yes |
| Duskwood | v1.10.25 | v1.10.17 | | de, en, es, fr, it, ja, ko, pl, pt, ru | yes |
| Emily is Away | | | macOS | en | no |

- **iPhone packages** must be 64-bit. A 32-bit one is refused, such
  as Lifeline v1.10, Lifeline: Silent Night v1.2 and some copies of
  Lifeline 2: Bloodline v1.4.
- **Languages** are those in the game itself.

### What is left out

| Game | Not played |
|------|------------|
| Duskwood | the levels between chats, and the puzzles that are drawn, dragged, timed or searched for in a picture: each is skipped, and the story goes on. Those answered by typing or by a choice are played. The web player plays most of the scenes beside the chats too |
| Dead City | its statistics and contact panels |
| Emily is Away | the side buddies, the clock, achievements, profiles and hints; it plays only in a chat that can edit posts and strike words out |
| All, in a chat | music; the web player plays it |

## Game-specific rules

storyengine works out almost everything from a game's own package. The few
facts a package doesn't hold are built into the code, and this section
lists every one. Only this file and `series.go` name games
(`scripts/textguard.py`).

| Game | Built in, beside its heading and release date |
|------|-----------------------------------------------|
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
| Lifeline: Crisis Line | a green silhouette | 👤 |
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
as "extra 1". Endings are those reached out of those listed. An iPhone
package (`.ipa`, 64-bit) is marked so; the others are for Android or a
computer.

| Checksum | Game | Language | Endings | Errors | Stuck | Never offered |
|----------|------|----------|--------:|-------:|------:|--------------:|
| 6e2b999ad4d1 | Bury Me, My Love | de | 18/32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | Bury Me, My Love | en | 18/32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | Bury Me, My Love | es | 18/32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | Bury Me, My Love | fr | 18/32 | 0 | 0 | 238 |
| 6e2b999ad4d1 | Bury Me, My Love | it | 18/32 | 0 | 0 | 245 |
| 6e2b999ad4d1 | Bury Me, My Love | ja | 18/32 | 0 | 0 | 245 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | zh | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | de | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | en | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | es | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | fr | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | it | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | ja | 1/2 | 0 | 0 | 722 |
| ad0ef9a396de | Lifeline: Halfway to Infinity | ru | 1/2 | 0 | 0 | 722 |
| 4c87bbf3e09d | Lifeline: Beside You in Time | en | 2/2 | 0 | 0 | 216 |
| b050e2a255fd | Emily is Away | en | 2/2 | 0 | 0 | 25 |
| d8658f9cca99 | Lifeline: Silent Night | zh | 4/5 | 0 | 0 | 52 |
| d8658f9cca99 | Lifeline: Silent Night | de | 8/8 | 0 | 0 | 46 |
| d8658f9cca99 | Lifeline: Silent Night | en | 8/8 | 0 | 0 | 46 |
| d8658f9cca99 | Lifeline: Silent Night | fr | 8/8 | 0 | 0 | 46 |
| d8658f9cca99 | Lifeline: Silent Night | ja | 8/8 | 0 | 0 | 46 |
| d8658f9cca99 | Lifeline: Silent Night | ko | 4/5 | 0 | 0 | 52 |
| d8658f9cca99 | Lifeline: Silent Night | ru | 8/8 | 0 | 0 | 46 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | zh | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | de | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | en | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | es | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | fr | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | it | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | ja | 1/2 | 0 | 0 | 722 |
| 6485b38a9a98 | Lifeline: Halfway to Infinity | ru | 1/2 | 0 | 0 | 722 |
| 38aa50f80a1b | Lifeline: Crisis Line | zh | 1/3 | 0 | 0 | 776 |
| 38aa50f80a1b | Lifeline: Crisis Line | de | 1/3 | 0 | 0 | 776 |
| 38aa50f80a1b | Lifeline: Crisis Line | en | 1/3 | 0 | 0 | 776 |
| 38aa50f80a1b | Lifeline: Crisis Line | fr | 1/3 | 0 | 0 | 776 |
| 38aa50f80a1b | Lifeline: Crisis Line | ja | 1/3 | 0 | 0 | 776 |
| 38aa50f80a1b | Lifeline: Crisis Line | ru | 1/3 | 0 | 0 | 776 |
| e93890df2a43 | Lifeline | zh | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | zh | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | de | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | de | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | en | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | en | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | es | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | es | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | fr | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | fr | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | ja | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | ja | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | ko | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | ko | 1/1 | 0 | 0 | 0 |
| e93890df2a43 | Lifeline | ru | 3/3 | 0 | 0 | 48 |
| e93890df2a43 | Lifeline, extra 1 | ru | 1/1 | 0 | 0 | 0 |
| 92f5b2c5c5a5 | Lifeline 2: Bloodline | de | 3/3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | Lifeline 2: Bloodline | en | 3/3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | Lifeline 2: Bloodline | fr | 3/3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | Lifeline 2: Bloodline | ja | 3/3 | 0 | 0 | 76 |
| 92f5b2c5c5a5 | Lifeline 2: Bloodline | ru | 3/3 | 0 | 0 | 76 |
| 02adf07dfa01 | Lifeline: Flatline | zh | 2/4 | 0 | 0 | 938 |
| 02adf07dfa01 | Lifeline: Flatline | de | 2/4 | 0 | 0 | 934 |
| 02adf07dfa01 | Lifeline: Flatline | en | 2/4 | 0 | 0 | 934 |
| 02adf07dfa01 | Lifeline: Flatline | fr | 2/4 | 0 | 0 | 938 |
| 02adf07dfa01 | Lifeline: Flatline | ja | 2/4 | 0 | 0 | 934 |
| 02adf07dfa01 | Lifeline: Flatline | ru | 2/4 | 0 | 0 | 934 |
| 22f26bdf925b | Lifeline: Whiteout | de | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | en | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | es | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | fr | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | it | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | ja | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | ru | 10/27 | 0 | 0 | 138 |
| 22f26bdf925b | Lifeline: Whiteout | zh | 10/27 | 0 | 0 | 138 |
| 91344b3e0351 | Dead City | en | 2/2 | 0 | 0 | 0 |
| 91344b3e0351 | Dead City | de | 2/2 | 0 | 0 | 0 |
| 91344b3e0351 | Dead City | ru | 2/2 | 0 | 0 | 0 |
| 91344b3e0351 | Dead City | pt | 2/2 | 0 | 0 | 0 |
| d92a7a00de92 | Lifeline 2: Bloodline (iPhone) | zh | 3/3 | 0 | 0 | 83 |
| d92a7a00de92 | Lifeline 2: Bloodline (iPhone) | de | 3/3 | 0 | 0 | 84 |
| d92a7a00de92 | Lifeline 2: Bloodline (iPhone) | en | 3/3 | 0 | 0 | 84 |
| d92a7a00de92 | Lifeline 2: Bloodline (iPhone) | fr | 3/3 | 0 | 0 | 84 |
| d92a7a00de92 | Lifeline 2: Bloodline (iPhone) | ja | 3/3 | 0 | 0 | 84 |
| d92a7a00de92 | Lifeline 2: Bloodline (iPhone) | ru | 3/3 | 0 | 0 | 84 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | zh | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | de | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | en | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | es | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | fr | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | it | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | ja | 1/3 | 0 | 0 | 726 |
| 48a352ad48a5 | Lifeline: Halfway to Infinity (iPhone) | ru | 1/3 | 0 | 0 | 726 |
| 43328ce25f66 | Lifeline: Crisis Line (iPhone) | zh | 1/3 | 0 | 0 | 776 |
| 43328ce25f66 | Lifeline: Crisis Line (iPhone) | de | 1/3 | 0 | 0 | 776 |
| 43328ce25f66 | Lifeline: Crisis Line (iPhone) | en | 1/3 | 0 | 0 | 776 |
| 43328ce25f66 | Lifeline: Crisis Line (iPhone) | fr | 1/3 | 0 | 0 | 776 |
| 43328ce25f66 | Lifeline: Crisis Line (iPhone) | ja | 1/3 | 0 | 0 | 776 |
| 43328ce25f66 | Lifeline: Crisis Line (iPhone) | ru | 1/3 | 0 | 0 | 776 |
| f4fe0a06e5b5 | Lifeline (iPhone) | zh | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | zh | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | de | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | de | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | en | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | en | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | es | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | es | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | fr | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | fr | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | ja | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | ja | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | ko | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | ko | 1/1 | 0 | 0 | 0 |
| f4fe0a06e5b5 | Lifeline (iPhone) | ru | 3/3 | 0 | 0 | 48 |
| f4fe0a06e5b5 | Lifeline (iPhone), extra 1 | ru | 1/1 | 0 | 0 | 0 |
| 50cd40351cae | Lifeline: Beside You in Time (iPhone) | en | 2 of 2 | 0 | 0 | 216 |
| fbb8afbbf5cf | Lifeline: Flatline (iPhone) | zh | 2/4 | 0 | 0 | 942 |
| fbb8afbbf5cf | Lifeline: Flatline (iPhone) | de | 2/4 | 0 | 0 | 938 |
| fbb8afbbf5cf | Lifeline: Flatline (iPhone) | en | 2/4 | 0 | 0 | 938 |
| fbb8afbbf5cf | Lifeline: Flatline (iPhone) | fr | 2/4 | 0 | 0 | 942 |
| fbb8afbbf5cf | Lifeline: Flatline (iPhone) | ja | 2/4 | 0 | 0 | 938 |
| fbb8afbbf5cf | Lifeline: Flatline (iPhone) | ru | 2/4 | 0 | 0 | 938 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | de | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | en | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | es | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | fr | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | it | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | ja | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | ru | 10/27 | 0 | 0 | 138 |
| 50c83d0242ea | Lifeline: Whiteout (iPhone) | zh | 10/27 | 0 | 0 | 138 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | zh | 4/5 | 0 | 0 | 52 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | de | 4/5 | 0 | 0 | 52 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | en | 4/5 | 0 | 0 | 52 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | fr | 4/5 | 0 | 0 | 52 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | ja | 4/5 | 0 | 0 | 52 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | ko | 4/5 | 0 | 0 | 52 |
| 09347a640a71 | Lifeline: Silent Night (iPhone) | ru | 4/5 | 0 | 0 | 52 |
| 52577eaf8ef4 | Lifeline (iPhone) | zh | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | zh | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | de | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | de | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | en | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | en | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | es | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | es | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | fr | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | fr | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | ja | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | ja | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | ko | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | ko | 1/1 | 0 | 0 | 0 |
| 52577eaf8ef4 | Lifeline (iPhone) | ru | 3/3 | 0 | 0 | 48 |
| 52577eaf8ef4 | Lifeline (iPhone), extra 1 | ru | 1/1 | 0 | 0 | 0 |
| a0159ca4652c | Bury Me, My Love | de | 12/32 | 0 | 0 | 435 |
| a0159ca4652c | Bury Me, My Love | en | 12/32 | 0 | 0 | 435 |
| a0159ca4652c | Bury Me, My Love | es | 12/32 | 0 | 0 | 435 |
| a0159ca4652c | Bury Me, My Love | fr | 12/32 | 0 | 0 | 435 |
| a0159ca4652c | Bury Me, My Love | it | 12/32 | 0 | 0 | 435 |
| 3e5e78f5120a | Dead City | en | 2 of 2 | 0 | 0 | 0 |
| 3e5e78f5120a | Dead City | de | 2 of 2 | 0 | 0 | 0 |
| 3e5e78f5120a | Dead City | ru | 2 of 2 | 0 | 0 | 0 |
| 3e5e78f5120a | Dead City | pt | 2 of 2 | 0 | 0 | 0 |
| 6405991f7a3a | Lifeline 2: Bloodline (iPhone) | zh | 3/3 | 0 | 0 | 83 |
| 6405991f7a3a | Lifeline 2: Bloodline (iPhone) | de | 3/3 | 0 | 0 | 84 |
| 6405991f7a3a | Lifeline 2: Bloodline (iPhone) | en | 3/3 | 0 | 0 | 84 |
| 6405991f7a3a | Lifeline 2: Bloodline (iPhone) | fr | 3/3 | 0 | 0 | 84 |
| 6405991f7a3a | Lifeline 2: Bloodline (iPhone) | ja | 3/3 | 0 | 0 | 84 |
| 6405991f7a3a | Lifeline 2: Bloodline (iPhone) | ru | 3/3 | 0 | 0 | 84 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | zh | 4/5 | 0 | 0 | 52 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | de | 4/5 | 0 | 0 | 52 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | en | 4/5 | 0 | 0 | 52 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | fr | 4/5 | 0 | 0 | 52 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | ja | 4/5 | 0 | 0 | 52 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | ko | 4/5 | 0 | 0 | 52 |
| a15e772af0b2 | Lifeline: Silent Night (iPhone) | ru | 4/5 | 0 | 0 | 52 |
| 41fd39e9d445 | Duskwood | en | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | de | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | pt | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | ru | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | es | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | it | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | fr | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | ko | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | pl | 1 of 1 | 0 | 0 | 171 |
| 41fd39e9d445 | Duskwood | ja | 1 of 1 | 0 | 0 | 171 |
| 7462eb56522e | Dead City (iPhone) | en | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | Dead City (iPhone) | de | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | Dead City (iPhone) | ru | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | Dead City (iPhone) | pt | 2 of 2 | 0 | 0 | 0 |
| f2f41d1c4897 | Duskwood (iPhone) | en | 1 of 1 | 0 | 0 | 150 |
| f2f41d1c4897 | Duskwood (iPhone) | de | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | Duskwood (iPhone) | pt | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | Duskwood (iPhone) | ru | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | Duskwood (iPhone) | es | 1 of 1 | 0 | 0 | 167 |
| f2f41d1c4897 | Duskwood (iPhone) | it | 1 of 1 | 0 | 0 | 147 |
| f2f41d1c4897 | Duskwood (iPhone) | fr | 1 of 1 | 0 | 0 | 148 |
| f2f41d1c4897 | Duskwood (iPhone) | ko | 1 of 1 | 0 | 0 | 148 |
| f2f41d1c4897 | Duskwood (iPhone) | pl | 1 of 1 | 0 | 0 | 164 |
| f2f41d1c4897 | Duskwood (iPhone) | ja | 1 of 1 | 0 | 0 | 164 |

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
