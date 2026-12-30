# Fix files: corrections and translations

A fix file corrects a game package's text in one language, a line, a button or a
string at a time. It can also add a language the game lacks, or a better
translation in place of its own. All the bot pages are in the [index](README.md).

- Put it beside the package: `game.apk.fix.cn.json`.
- It is read when the stories are read, at start, so restart signalbot after changing
  one.
- `storyengine check -v` gives a line for each language with a fix file: how many
  fixes were applied, and how many skipped, by why. Without `-v`, the line comes only
  when some were skipped.
- A fix file that isn't valid JSON is a warning, and the story is read without it.
- It holds your own text, and stays out of this repo, as packages do.
- `storyengine fixstamp PACKAGE FIXFILE` fills in each fix's fingerprint of the
  English; `storyengine fixstamp -check` only reports. Neither prints any of the text.
  A fix made against English that has changed since is skipped.
- A line's fix is skipped where the language's waypoint has another number of lines
  than the English's, counted as other.
- To use files others share, see [Downloaded fix files](#downloaded-fix-files).
- For a chat story of your own, see [its translations](chat-stories.md#translations).

## The file

A fix file holds corrections to a package's text in one language, made
by the package's owner, a better translation of a line, say, or a whole
translation into a [language the package lacks](#a-whole-translation). It holds
the owner's own text, and, like the package, stays out of this repo.
It goes where the package is found, beside it, named after the
package's file and the language's code as the package's story files
have it: `stories/mygame/game.apk.fix.cn.json` for the language of
`waypoints_cn.json`, or `stories/game.apk.fix.cn.json` beside a package
in the stories folder itself. Each language can have one.

```json
{"lang": "cn", "fixes": [
  {"id": "W:Start#0", "en": "…", "text": "Hello again, Bob."},
  {"id": "C:next#1.title", "en": "…", "text": "Leave"},
  {"id": "S:ui_ok", "en": "…", "text": "Fine"},
  {"id": "W:Gate#2", "en": "…", "js": "\"Hi \" + gameData.story.name + \", Alice here.\";", "note": "why"}
]}
```

The packages of waypoints, Twee and compiled-ink stories have these
ids, and so do Unity builds in a zip or an Android package whose game
keeps its text as I2 Localization terms. Each id is
made of names the game's own files give. A game that gives its lines
none, as a chat game whose story is its code, can have no fix file, and
`storyengine check` says so; beside any other package, a node-graph
story's say, a fix file is noted as not supported, and left out. A build
in a folder, not a zip, has none.

- **`id`** names a piece of text, the same in every language:
  - `W:WAYPOINT#N`, the Nth `text` entry of that waypoint, from 0,
    counting only its `text` entries. N counts in the English, and the
    fix goes to the language's Nth; where the language's waypoint has
    another number of `text` entries than the English's, only
    entries with code are counted (a bare `;` has none). Where those
    counts differ too, the lines might not line up, and the fix is skipped;
  - `C:CATEGORY#I.FIELD`, the field, `title`, `short` or `full`, of the
    action at index I, from 0, of that category's `actions` in the
    *English* categories file. The language's action is the one with
    the same `identifier` in its category of that `identifier`, as a
    language's file can order its categories and actions otherwise;
  - `T:PASSAGE#N`, a Twee story's: the Nth line of that passage, from
    0, counting neither empty lines nor `//` comments. N counts in the
    English; where the language's passage has another number of lines,
    the fix is skipped, and an `O` id names its lines. Of a passage
    defined twice, the later one's;
  - `O:PASSAGE#N`, a correction of a Twee story's: the Nth line of that
    passage in the file's *own* language, counted as for `T`, where the
    passage has another number of lines there than in the English. Its
    `en` is the fingerprint of that language's line, and the code of
    the text must be that line's. For a passage with as many lines in
    both, or in a whole translation, it is skipped: `T` names those;
  - `T:KNOT#N`, a compiled-ink story's: the Nth piece of text, from 0,
    of the knot (or function) the author named KNOT, in any of its
    parts: the `"^…"` strings of the compiled knot in the order of the
    file, those of its choices and gathers too, but not blank ones. Text
    before a part's first knot has no name, so no fix can name it, nor
    can that of a name two parts have. N counts in the English; where
    the language's knot has another number of pieces, the fix is
    skipped, but in a translation with a `base` that translates the
    [whole knot](#a-whole-translation);
  - `O:KNOT#N`, a correction of a compiled-ink story's: the Nth piece of
    text of that knot in the file's *own* language, counted as for `T`,
    where the knot has another number of pieces there than in the
    English. Its `en` is the fingerprint of that language's text. For a
    knot with as many pieces in both, or in a whole translation, it is
    skipped: `T` names those;
  - `S:KEY`, the strings file's `KEY`. A `text` fix of a key the
    English has and the language's strings file lacks adds it. In a
    Unity build of a game with I2 Localization, `S:CATEGORY/KEY`, the
    game's own term. A key that two texts have is neither's.
- **`en`** is the fingerprint of the English text the fix was made
  against: the first 16 hex digits of the SHA-256 of its UTF-8 (of
  `Hello`, `185f8db32271fe25`). For a
  `W` id that is the text entry's `js`, with a trailing `;` and spaces
  taken off, decoded if it is then a single JSON string literal, and
  else the `js` itself, trimmed; for `T`, the English line, the spaces
  at its ends taken off, and so for a piece of ink; for `C` and `S`,
  the English value. A fix whose English has changed since is skipped.
  `storyengine fixstamp PACKAGE FIXFILE` fills in or refreshes each
  fix's `en` from the package's English, rewriting the file in its own
  order, its letters left unescaped, and prints counts only;
  `storyengine fixstamp -check PACKAGE FIXFILE` only reports.
- **`text`** is the corrected text, a plain string. For a `W` id its `js` must
  be a single string literal, which it replaces (keeping the `;`). For a line
  whose `js` is an expression, give **`js`** in its place: the new expression,
  taken only if its code outside its string literals is the same, token for
  token, as the language's, so that only what the literals say changes. The
  language's `js` must be a string. The check is of tokens only: a literal the
  code tests or looks up by (`x == "yes"`, `a["key"]`) can be changed too, so
  change only literals that are text. A double- or single-quoted literal can't
  span two lines; use `\n`. For a `T` id, `text` is the whole line, with its
  code: the same macros, links' targets, delays, speaker tags and `|`s in the
  same order, else it is skipped, as is a line of the story's settings
  (`StorySpeakers` and the like), but for its title, and an end marker, though
  not one in a chat story, where it ends nothing. What a link says (and its `^`
  reply, or what a delay says while it waits), a `<<print>>`'s string literals
  and a `<<textinput>>`'s texts can change, and so can the string a `<<set $v =
  "tea">>` sets, if the story does nothing with `$v` but show it (`$v`, `<<$v>>`
  or `<<print $v>>`), never testing it; a variable or a `<<print>>` can move
  among the words between other code, or a variable the line only shows be left
  out, and `<i>`, `<b>`, `<em>`, `<strong>` and `<u>` anywhere. `[[Garden]]` can
  become `[[Garten|Garden]]`. For a compiled-ink story's `T` id, `text` is the
  whole piece, one line: its speaker, `Alice =`, as it is, else it is skipped,
  as is a fix of a direction to the app (`PAUSE 10m`) or of a string the story
  compares or keeps in a variable. The spaces at the piece's ends are kept. For
  an `S` id of a compiled-ink story or a term, the places values go (`{0}`,
  `%d`) and the tags (`<b>`) must be the same, in any order, and in ink's the
  number of lines too.
- **`note`** is for the owner, and not read.

The fixes are applied as the package's story files are read, before the
language's story is made from them, by replacing those strings and nothing else,
so its lines, choices, buttons and strings are the fixed ones. A fix is skipped,
and counted, if its English has changed, its id is not in the package, its
`text` is empty or only spaces, it changes an expression's code or gives `text`
for one, its waypoint's lines don't line up with the English's, or another of
the same id, or of the same text (two English actions of one identifier), was
applied before it. The format names nothing of the engine's, so another player
of the same packages, a web player say, could use them too.

## A whole translation

With `"kind": "translation"` beside
its `lang`, a fix file for a language the package has no story in makes
one: the English story with the file's fixes in it, listed and played
as the package's other languages are. A text the file has no fix for,
or whose fix is skipped, stays in English, and `storyengine check` says
how many do. Its strings are those of the package's strings file in
that language, if it has one, else the English ones; a compiled-ink
story's are the English ones, and its pictures and clips those of the
story it is made from. A speaker's name left in English isn't counted.
Without that `kind` such a file is ignored, so corrections to a language never make
an almost wholly English story of a package without it.

```json
{"lang": "es", "kind": "translation", "fixes": [
  {"id": "T:Start#0", "en": "…", "text": "Hola, Bob."},
  {"id": "T:Start#1", "en": "…", "text": "[[Quédate|Stay]] | [[Vete|Go]]"}
]}
```

**Made from another of the package's languages.** With a `base` too, a
translation is made from the package's story in that language, not from
the English: what the file leaves out is the base's, so Latin American
Spanish (`es-419`) can be made from a package's Spanish by the lines
that differ alone. The ids and `en` are the English ones, as ever, and
a line's code has to match the base's. Both are then listed, each with
its own button. A corrections file, in contrast, changes the language it
is for.

Compiled ink: where a knot's pieces are more, or fewer, in the base
than in the English, ids can't tell which piece of the base is meant.
The file's fixes of such a knot are used only all together: if there is
one that can be applied for every piece of the English knot a
translation needs (each with a letter in it, its speaker's name included, that is
neither a direction to the app nor a string the story compares or
keeps), the story has the English knot, with those fixes in it, in
place of the base's. Their code has then to match the English. A piece
with no letters, an emoji say, needs no fix and is the English one.
If any piece lacks its fix, the knot stays the base's and all its fixes
are skipped, counted as other. So they are if the English knot would
not fit in the base's story, that is, where:

- the base has no such knot, or none with text in it, or its knots of
  one part are those of two English parts;
- the English knot leads to, or counts the visits of, a knot, stitch or
  label the base lacks, or other knots of the base lead to, or count, a
  stitch or label of that knot which the English one lacks, unless both
  knots are taken from the English;
- a variable the English knot uses is not one of the base's, or is of
  another kind, or the base's knot sets one that the English doesn't;
- the two compare or keep different strings;
- the two parts are of different ink versions, or either can't be
  played.

**In place of a language the package has.** A `"kind": "translation"`
file for a language the package has a story in, but English, replaces
it: the story is made from the English (or the `base`) and the file, as
above, with nothing of the package's own text in that language but its
strings file's, under the same id, so saves carry on. A `corrections`
file changes the package's own text instead.

```json
{"lang": "es-419", "kind": "translation", "base": "es", "fixes": [
  {"id": "T:Start#0", "en": "…", "text": "Prende la computadora, Bob."}
]}
```

## Downloaded fix files

`STORY_TRANSLATIONS` is an address to fetch translation and
corrections files from: an `https` URL, as in
`STORY_TRANSLATIONS=https://example.org/fixes`. Empty, as it is by
default, nothing is fetched and nothing downloaded before is used; an
address that isn't `https` is refused, with a line in the log (or
from `storyengine check`), and nothing is fetched. The web player and the
Android app have a field for the same address, under *Import*.

At `ADDRESS/index.json` is an index of the files there:

```json
{"format": 1, "files": [
  {"path": "alice-and-bob/corrections.cn.json", "game": "…", "kind": "corrections",
   "lang": "cn", "sha256": "…", "fixes": 12,
   "packages": [
     {"platform": "android", "id": "org.example.alicebob", "version": "1.2",
      "build": "7", "applied": 12, "made_against": true},
     {"platform": "android", "id": "org.example.alicebob", "version": "1.0", "applied": 10}]}
]}
```

- **`path`** is the file's, under the address: plain names of letters,
  digits, `-`, `_` and `.` between `/`, none starting with `.`, ending
  `.json`; any other entry is left out.
- **`kind`** is `corrections`, a [fix file](#the-file) for a language the
  game has, its English too, or `translation`, a whole language, one the game lacks or
  one to read in place of its own, whose file says so too (its own
  `kind`).
- **`lang`** is the language's code as the game's story files have it.
- **`sha256`** is the SHA-256 of the file's bytes, in hex: a download
  that doesn't match it isn't used or kept.
- **`packages`** are the packages the file is meant for: the platform,
  `android`, `ios`, `macos`, `windows` or `linux` (or `story`, for
  [an author's own story](chat-stories.md#translations)), the app id and
  version (`versionName`, and `versionCode` as `build`) from the
  package's manifest, or the `Info.plist` of an iPhone package, or of
  the macOS app a zipped Unity build is in, or, for a zipped Unity build
  for Windows or Linux, its settings (below); how many of its fixes apply to that
  package, and whether the file was made against it. `game` and
  `fixes` are for people.

A Unity build for Windows or Linux has no manifest, so its id is the
one Unity gives a game by default, `com.COMPANY.PRODUCT`, as the game's
macOS app has unless its maker set another: from the company and product
in its player settings, with every character but letters and digits left
out up to Unity 2020.3, and spaces made hyphens from 2021.3 on. Its
version is the settings' own; there is no `build`. The platform is
told by the files beside the data folder: a `.exe` or `UnityPlayer.dll`
for `windows`; a `.x86_64` or `.x86` file or `UnityPlayer.so` for
`linux`. A version that isn't certain is left out, so a file made for
some version is picked; and with an id or platform that isn't, nothing
is looked for. The id is used only here: it changes no story's id, nor
which packages are taken as the same game's.

The index is read strictly: a field it doesn't know, a key written
in another letter case or twice in one object, another format, or an
index over 1 MiB, and it isn't read at all.

For each game package read, in the stories folder or in a game's folder, its
platform, app id and version are read from it. For each language its story has,
if it is of a kind fix files are for, with no fix file of the owner's beside the
package, a translation is picked if one lists that very package, its app id,
version and, where both are known, build: whoever keeps the index says by that
to read it in place of the game's own text; English takes corrections only. With
none, the corrections file is picked of those listing that platform and app id,
and for each other language those files have a translation into, the
translation: the one listed for its version (its build too, if it can be), else
the one made against another version, else the one most of whose fixes apply to
another. A file made for another version does no harm: each fix checks its
English, and those that differ are skipped. The file is downloaded, checked
against its hash, and kept beside the package as `PACKAGE.fix.XX.fetched.json`
(`game.apk.fix.cn.fetched.json`), then used as a fix file is, with all of a fix
file's checks. A fix file put beside the package by hand,
`game.apk.fix.cn.json`, always wins: nothing is fetched for its language. The
index is kept beside the package too, in `.storyengine-fixes-index.json`, as a
copy to use offline. It is fetched each time the engine starts or reloads its
stories, or `storyengine check` runs, once for all the packages, so a file added
or changed there is had at the next start or `storyengine reload`. A running
engine also looks once a day, counted from its start: it fetches the index, and
reloads its stories if the index has changed or something couldn't be fetched
last time, with a line in signalbot's log for what was updated. Like any reload,
that also adds stories put in the folder since. A file is fetched again only
when the index gives it another hash. A reload puts a changed file's text, or
that of one put beside the package by hand, into the story already loaded, so
long as the package itself is the same; a playthrough on it goes on from where
it is, in the new text from its next passage. A language whose file is gone
stays until a restart.

Downloads happen while the packages are read, when the engine starts, reloads
its stories or `storyengine check` runs, so a story is never read with fixes
missing that were there before: each request waits at most 10 seconds, all of a
run's at most 30, and a file can hold at most 16 MiB. Each reload is a run of
its own, so it tries again what an earlier one couldn't fetch. Usually only the
index is fetched, the files being kept. When the address can't be reached, or
answers with something that isn't valid, what was kept from before is used, else
nothing, and the engine's log says why; nothing fetched is ever run.
`storyengine check -vv` gives a `downloads:` line for what was fetched, used
from before or skipped, and why.
