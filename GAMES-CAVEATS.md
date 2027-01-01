# Notes on the supported games

[GAMES.md](GAMES.md) lists the games and versions tested, and what is left
out of each. This page has the rest: what is built into the code for single
games, and the results of the test playthroughs.

## Game-specific rules

storyengine works out almost everything from a game's own package. The few
facts a package doesn't hold are built into the code. This section lists
those of single games; the ones only the chat bots use are in
[What is built in for the chat bots](docs/bots/built-in.md). Only this file, `GAMES.md` and `series.go` name games
(`scripts/textguard.py`).

| Game | Built in, beside its heading and release date |
|------|-----------------------------------------------|
| Lifeline, Lifeline: Silent Night, Lifeline: Beside You in Time, Lifeline 2: Bloodline | for their App Store copies, the rules their encrypted code holds |
| Lifeline: Crisis Line | its full title; for its App Store copy, a rule its encrypted code holds |
| Lifeline: Flatline | its full title; for its App Store copy, a rule its encrypted code holds |
| Lifeline: Whiteout | its full title |
| Bury Me, My Love | how far long waits move its clock |
| The others | nothing, but for the bots' facts |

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

### Sound tables (`internal/fsb/setup`, and `SND.known` in `web/player.html`)

Unity packs a sound as Vorbis without its setup header, the tables a
decoder needs, and names the one it was packed with by a CRC-32. Unity's
own library holds them all, but in an iPhone app from the App Store that
part is encrypted. So the eleven that the supported games' sounds ask for
are built in.

They hold nothing of a game. Each is what the free Vorbis encoder,
libvorbis 1.3.7, writes for the channels, sample rate and quality below,
and was made with it, not copied from a package. The licence is beside
them (BSD-3-Clause).

| CRC-32 | Channels | Rate | Quality | Used by |
|--------|---------:|-----:|--------:|---------|
| 84199294 | 1 | 44.1 kHz | 0.10 | Dead City, Duskwood |
| 08474b3b | 1 | 44.1 kHz | 0.12 | Duskwood |
| d8220d13 | 1 | 44.1 kHz | 0.22 | Duskwood |
| 41e240a0 | 1 | 44.1 kHz | 0.35 | Duskwood |
| 61f44196 | 1 | 44.1 kHz | 0.40 | Duskwood |
| dddcadec | 1 | 44.1 kHz | 0.46 | Duskwood |
| d6e0bbd4 | 1 | 44.1 kHz | 0.51 | Duskwood |
| 2ba1a444 | 1 | 48 kHz | 0.40 | Duskwood |
| f42a8ff1 | 2 | 44.1 kHz | 0.37 | Dead City |
| a4f666fc | 2 | 44.1 kHz | 0.70 | Duskwood |
| 6d39bf3e | 2 | 44.1 kHz | 0.90 | Dead City, Duskwood |

The quality is the lowest step of 0.01 that gives that table; those next
to it can give the same. The bots use them for voice messages, the web
player for every sound. A sound that asks for another table is left out
by the bots; the web player looks for the table in Unity's library.

### Support for your own iOS purchases (`lostrules.go`, `lostRules`)

The code of an iPhone app from the App Store is encrypted, so the few
rules that are only in it are hidden. They are built in, for the
versions below. Nothing is decrypted, and none of a game's text is kept:
each name is the first 16 hex digits of its SHA-256, matched with the
names in the package, and every text, picture and sound comes from the
package. The rules are used when none can be read from the app's code and
every name of them is in its story and strings files.

| Part | What it says |
|------|--------------|
| `packages` | the version tested; the rules are found by the app's id |
| `choices` | `joined`: only links joined by `\|` are a choice |
| `checkpoints` | the passage to go back to (`start`: the story's first) and the string with its label |
| `speakers` | who speaks: the tag in the story and the string with the name; the first speaks the lines with no tag |
| `busy` | the line shown during a wait: the string `equal` if the story's `variable` has the `value`, else `other`; or the `word` in the one line there is that a speaker's name takes the place of, and the string with that `name` |
| `waiting` | the same for the reminder that a choice is waiting |
| `map` | what the map screen shows: the story's variables that say where somebody is, the views of the screen that change, and the picture for each place |
| `macro` | the macro that moves a story `variable` by the number after it: by all of it with the variable in the `middle`, by less the farther it is from there |
| `picture` | the `line` of the story shown as a picture: the first of `of` whose `variable` `is` the number, or is that `orMore`, taking `unset` for one the story hasn't set |
| `parts` | the day and time each part of the story starts at (bots only) |
| `music` | the passages a track starts at, each with the track's file name without its ending; the first track plays from the start (web player and app only) |

Of a map of one person, `title`, `base` and `here` are the views of the
title, of the map's texts and of the place, with what goes in the first
two, and `places` has each value of `var` with its picture, empty for
none. Of a map of two people, each of `people` has their variable, the
string with their name, the views of their picture (`pic`) and of their
line (`text`), and how their pictures' names start (`pre`); `both` is how
the names of the pictures start that show them in one place, and one of
the passages in `until` opens the map. The places' names are read from
the package.

#### Lifeline

```json
{
  "kind": "app",
  "packages": [{ "version": "v2.2", "build": "33" }],
  "choices": "joined",
  "checkpoints": [
    { "passage": "start", "label": "d51b14bf2b306c59" },
    { "passage": "d443849c2eae5811", "label": "63f8c197ac3ceb59" },
    { "passage": "3f07717a8cb7effe", "label": "f773c687c735b8a3" },
    { "passage": "17223c3366de3cf8", "label": "b7067b07bf8d4125" }
  ],
  "busy": { "variable": "210741c1f91cadf4", "value": "b5bea41b6c623f7c", "equal": "95b8cd6ff090526b", "other": "4f5db6245819c325" },
  "waiting": { "variable": "210741c1f91cadf4", "value": "b5bea41b6c623f7c", "equal": "b2f3ca04e1f02098", "other": "ec02a52a72db518f" }
}
```

#### Lifeline: Silent Night

```json
{
  "kind": "app",
  "packages": [{ "version": "v2.1", "build": "37" }],
  "choices": "joined",
  "checkpoints": [
    { "passage": "start", "label": "1edd50b60e4372cc" },
    { "passage": "270035985fcd7894", "label": "2587275785fb3463" },
    { "passage": "dbbd379bb430713f", "label": "5561cd07fcb0f9b1" },
    { "passage": "27a6a5ac3c184df9", "label": "0bbcbd95f670d1b6" },
    { "passage": "fc16edadfc0793bb", "label": "c2d8cc0ba0170eeb" }
  ],
  "busy": { "word": "30c927237f792abe", "name": "3d4f6b7a58cc8d89" },
  "waiting": { "word": "30c927237f792abe", "name": "3d4f6b7a58cc8d89" },
  "map": {
    "var": "74fbb2da76064b53",
    "title": ["42fb2add44fb8a7b", "bd3777bd87e4d2d3"],
    "base": ["943ce5240cd15326", "2a2f18f0210cfa7e"],
    "here": ["2da5fae3146bf995", "c62106e0d648a65d"],
    "places": [
      ["de7a01436fab2d1a", "c0f90b83ce2b6922"],
      ["1f4f4954cb64b172", "58e80364d51ae291"],
      ["66c440a57ab28f76", "805cbb05d24e609d"],
      ["b76419d9ad059fdf", "f03df23c0fa98ef4"],
      ["dd3458ae5fe653c9", "41346b2141721737"],
      ["c7e11cd6357f4179", "c39fb8db36a46ea3"],
      ["049c287ed3e2d554", "25dafe3204912959"],
      ["b24d6d33736ecd56", "ac6a845f4ab53ef9"],
      ["3cbaeb57c64020ee", ""]
    ]
  }
}
```

#### Lifeline: Halfway to Infinity

Nothing is built in: v1.0 needs no rule that is only in its code.

#### Lifeline: Beside You in Time

```json
{
  "kind": "app",
  "packages": [{ "version": "v1.1.2", "build": "60" }],
  "choices": "joined",
  "checkpoints": [
    { "passage": "start", "label": "ff36c4157c5b561c" },
    { "passage": "918fd5a4885cd17b", "label": "a2e83c87ec08c2c2" },
    { "passage": "cd08ee8ecc6bcbaf", "label": "f5f540fef28004a4" },
    { "passage": "6fe7cb6076b78dca", "label": "f052c276ef87aa0e" },
    { "passage": "a114e34884d647f4", "label": "a65c46212a78f9c3" },
    { "passage": "760855d4d724a416", "label": "a1cea7a972f6dfb4" }
  ],
  "speakers": [
    { "tag": "6e533337bd970a97", "name": "5e77f1314cca3787" },
    { "tag": "b1c619553bbff3a2", "name": "3d4f6b7a58cc8d89" },
    { "tag": "c44474038d459e40", "name": "640295f0a32e9d83" }
  ],
  "busy": { "word": "30c927237f792abe", "name": "3d4f6b7a58cc8d89" },
  "waiting": { "word": "30c927237f792abe", "name": "3d4f6b7a58cc8d89" },
  "map": {
    "people": [
      { "var": "4bf3ce1e57a7d1b6", "name": "3d4f6b7a58cc8d89", "pic": "12b5f56edb270752", "text": "e480182d6d4df0af", "pre": "b1c619553bbff3a2" },
      { "var": "791ac17e182323dc", "name": "640295f0a32e9d83", "pic": "0fb33e5e728a9469", "text": "dcf8da202b3bfa1d", "pre": "c44474038d459e40" }
    ],
    "both": "ff7772053abf7d81",
    "until": ["683cfeaea8771f3c"],
    "places": [
      ["664ed4d600d52fad", "e2920ebee0ff1fc6"],
      ["08d33503ee27d4c1", "08d33503ee27d4c1"],
      ["f23eece213e88448", "fc006dcee34f0fc3"],
      ["49a25f9feefaffec", "02336f00d1712d11"],
      ["6e8e490651b5aa17", "6e8e490651b5aa17"],
      ["e0998e4f80554aca", "a417a05ea77cf9fc"],
      ["dd3458ae5fe653c9", "c0715bad5d488b28"],
      ["9c7cefd14a308941", "9c7cefd14a308941"],
      ["9135dc85a8022b56", "9135dc85a8022b56"],
      ["ba4788b226aa8dc2", "d3698db2beb86b50"],
      ["af6d3fa2b25d4414", "61a9a2818181d30e"],
      ["b24d6d33736ecd56", "baf7fa7ac48e97d1"],
      ["6452979e009ccf78", "e0253e1deb08c4b0"],
      ["eb58b32323bdf309", "eb58b32323bdf309"],
      ["fbc79718210e2cd2", "fbc79718210e2cd2"],
      ["24027c256493e52a", "24027c256493e52a"],
      ["e2920ebee0ff1fc6", "e2920ebee0ff1fc6"],
      ["f593bc9d53045f49", "61a9a2818181d30e"],
      ["74234e98afe7498f", ""]
    ]
  }
}
```

#### Lifeline: Crisis Line

That the picture beside a line is the one its style names, which only the
bots need telling:

```json
{
  "kind": "app",
  "packages": [{ "version": "v1.0.0", "build": "3" }],
  "speakerPictures": { "style": "avatar", "usual": "default" }
}
```

#### Lifeline 2: Bloodline

```json
{
  "kind": "app",
  "packages": [{ "version": "v2.0", "build": "32" }],
  "choices": "joined",
  "checkpoints": [
    { "passage": "start", "label": "d51b14bf2b306c59" },
    { "passage": "c5220b3c4266890f", "label": "63f8c197ac3ceb59" },
    { "passage": "affc35bd6c6352aa", "label": "f773c687c735b8a3" },
    { "passage": "2c70e12b7a0646f9", "label": "f632747b26d46c1f" },
    { "passage": "306c80736195d3e9", "label": "5ff3f4b095be61ec" }
  ],
  "busy": { "word": "30c927237f792abe", "name": "7f2ba249f9ebac5a" },
  "waiting": { "word": "30c927237f792abe", "name": "7f2ba249f9ebac5a" },
  "macro": { "name": "3fb0e9041747f73b", "variable": "14272bd361c99906", "middle": 50 },
  "picture": {
    "line": "9163730e8dd5df52",
    "of": [
      { "variable": "ec2cb9846b35aa2a", "is": 1, "picture": "168e6c6903894f1d" },
      { "variable": "5ddf61f4d52f2559", "is": 1, "picture": "5bd2fb5d47e1f810" },
      { "variable": "14272bd361c99906", "orMore": 67, "unset": 50, "picture": "f4f6ae918e13e9ae" },
      { "variable": "14272bd361c99906", "orMore": 34, "unset": 50, "picture": "5c7de36dbf399d1a" },
      { "picture": "e2810acf2e87944f" }
    ]
  },
  "music": [
    ["37a8eec1ce19687d", "c432b372e0e30267"],
    ["2c70e12b7a0646f9", "0209442e115ad7bc"],
    ["affc35bd6c6352aa", "0209442e115ad7bc"],
    ["c5220b3c4266890f", "0209442e115ad7bc"],
    ["9073267ea7c6fa25", "d4b11c2a2d5c71fb"],
    ["da6780405e099f1a", "dabb053d8433729a"],
    ["2010c948f791a885", "d8bc613b3015b4d7"],
    ["e169ef63918c54be", "2977e64ff7ae9a77"],
    ["f166606da2c166f3", "2977e64ff7ae9a77"],
    ["3037c80f346a83e4", "2977e64ff7ae9a77"],
    ["306c80736195d3e9", "56469d6119aa0054"],
    ["884635ac834022dd", "5e10ecb1de979aea"],
    ["82e35a63ceba37e9", "82e35a63ceba37e9"],
    ["482043a4c50f8def", "82e35a63ceba37e9"],
    ["9b75be5de9e65ce8", "82e35a63ceba37e9"]
  ]
}
```

#### Lifeline: Flatline

The header above the story, which only the bots show:

```json
{
  "kind": "app",
  "packages": [{ "version": "v1.0.2", "build": "1" }],
  "header": {
    "number": { "title": "1e25949c66dda228", "variable": "79631cb1b7b63b6e", "from": 0, "to": 10, "times": 14, "plus": 60, "zeroIf": "52c8e02987ccb1b0" },
    "flag": { "title": "bc1f11c63805bc83", "on": "3eb405a0f5fceeb7", "off": "8e7f488ba95d69ff", "set": ["c26da328532fcb88"], "clear": ["51298d9a13698889"] }
  }
}
```

#### Lifeline: Whiteout

Nothing is built in: v1.0.4 needs no rule that is only in its code.

#### Bury Me, My Love

The day and time each of the three parts starts at, as the code of the
Android app gives them. Only the bots play this copy: the web player runs
the game's own program, which an iPhone app holds only encrypted.

```json
{
  "kind": "app",
  "packages": [{ "version": "v2.0.320", "build": "320" }],
  "parts": ["2015-09-30 10:32:01", "2015-10-01 11:27:01", "2016-03-04 09:25:00"]
}
```

The web player has the same rules (`LOST` in `web/player.html`), and
tests compare the two, and this page, with them.

### Long-wait factor (`internal/inkchat/clock.go`, `longWaitFactor`)

Bury Me, My Love's long waits, those over five minutes (`longWait`),
move its story clock 3 times as far: k = 3.0. It was measured from its
own clock lines, clearly the best in all 6 languages, by a calibration
that replayed its stories when the package was first read (the story
cache kept the result); that calibration is gone and the number is fixed
in the code, an exception to keeping a game's numbers out of it. Every
compiled-ink story with clock lines uses it.

No other game-specific data is in the code for Bury Me, My Love, but for
the dates of its parts in an [iPhone copy](#bury-me-my-love).
Everything else its stories need is worked out from its package, by
the shape of its contents.

### Dead City: nothing

No game-specific data is in the code for Dead City. Its days, lines,
waits, choices, deaths and retry points, items and the four languages
are read from its package, by the shape of its IL2CPP code and its
SceneCanvas graphs. storyengine's few words of its own (the away
notice, the waiting reminder and the day word) are taken from the
game's localization terms by their keys, which are code names, not
text. The web player (`web/player.html`, `DAY_ACTS`) finds the screens by
the names of the code's classes, fields and methods too. Its App Store
copy for iPhone needs nothing either: its classes are described outside
the encrypted part of its code.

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
| fc5221eb5bdf | de | Bury Me, My Love (iPhone, App Store) | 18 of 32 | 0 | 0 | 245 |
| fc5221eb5bdf | en | Bury Me, My Love (iPhone, App Store) | 18 of 32 | 0 | 0 | 245 |
| fc5221eb5bdf | es | Bury Me, My Love (iPhone, App Store) | 18 of 32 | 0 | 0 | 245 |
| fc5221eb5bdf | fr | Bury Me, My Love (iPhone, App Store) | 18 of 32 | 0 | 0 | 238 |
| fc5221eb5bdf | it | Bury Me, My Love (iPhone, App Store) | 18 of 32 | 0 | 0 | 245 |
| fc5221eb5bdf | ja | Bury Me, My Love (iPhone, App Store) | 18 of 32 | 0 | 0 | 245 |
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
| 41fd39e9d445 | en | Duskwood | 1 of 1 | 0 | 0 | 150 |
| 41fd39e9d445 | de | Duskwood | 1 of 1 | 0 | 0 | 164 |
| 41fd39e9d445 | pt | Duskwood | 1 of 1 | 0 | 0 | 164 |
| 41fd39e9d445 | ru | Duskwood | 1 of 1 | 0 | 0 | 164 |
| 41fd39e9d445 | es | Duskwood | 1 of 1 | 0 | 0 | 167 |
| 41fd39e9d445 | it | Duskwood | 1 of 1 | 0 | 0 | 147 |
| 41fd39e9d445 | fr | Duskwood | 1 of 1 | 0 | 0 | 148 |
| 41fd39e9d445 | ko | Duskwood | 1 of 1 | 0 | 0 | 148 |
| 41fd39e9d445 | pl | Duskwood | 1 of 1 | 0 | 0 | 164 |
| 41fd39e9d445 | ja | Duskwood | 1 of 1 | 0 | 0 | 164 |
| e1309a289689 | en | Dead City (iPhone, App Store) | 2 of 2 | 0 | 0 | 0 |
| e1309a289689 | de | Dead City (iPhone, App Store) | 2 of 2 | 0 | 0 | 0 |
| e1309a289689 | ru | Dead City (iPhone, App Store) | 2 of 2 | 0 | 0 | 0 |
| e1309a289689 | pt | Dead City (iPhone, App Store) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | en | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | de | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | ru | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 7462eb56522e | pt | Dead City (iPhone) | 2 of 2 | 0 | 0 | 0 |
| 2b15a19b2854 | en | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 150 |
| 2b15a19b2854 | de | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 164 |
| 2b15a19b2854 | pt | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 164 |
| 2b15a19b2854 | ru | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 164 |
| 2b15a19b2854 | es | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 167 |
| 2b15a19b2854 | it | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 147 |
| 2b15a19b2854 | fr | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 148 |
| 2b15a19b2854 | ko | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 148 |
| 2b15a19b2854 | pl | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 164 |
| 2b15a19b2854 | ja | Duskwood (iPhone, App Store) | 1 of 1 | 0 | 0 | 164 |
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
