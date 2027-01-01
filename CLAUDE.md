# Rules for working on this repo

## No private story text, ever

The engine is tested against stories the owner may play but not
publish, such as a commercial game's data. None of their text may reach
this repo: not a line, a choice, a character's, ship's or game's name, a
passage name, a checkpoint label, or words copied from a screenshot or
chat log of one, in code, tests, docs, samples or commit messages.

- Tests, docs and samples use invented text only, with Alice and Bob as
  the people. When a real story shows a bug, write a made-up story that
  shows the same shape of bug.
- The pre-commit and commit-msg hooks check every commit:
  `git config core.hooksPath .githooks` turns them on, once per clone.
  They compare what is added against hashes of the private stories, kept
  outside the repo (`scripts/textguard.py`, which says how). Build the
  guard from each private story you are given, before the first commit:
  `scripts/textguard.py build STORY_FILE --word NAME…`, with the names
  of its characters, ships and game as `--word`.
- Never commit past the hooks (`--no-verify`), and never weaken
  `scripts/textguard.py` to let a commit through: replace the text.
- If private text is ever pushed, say so, and remove it from the history
  only with the owner's agreement.
- Read a private story in memory only: print counts and names, never its
  text, and keep no copy of it.
- One exception: a game's title is allowed in `GAMES.md`, the list of
  supported games, `GAMES-CAVEATS.md`, the notes on them, and `series.go`,
  and in no other file or commit message. Only the title: never a
  character's, ship's or place's name, nor any other text from the game.
  Let each title through with
  `scripts/textguard.py title TITLE…`; the hooks still refuse it in
  every other file.

## A game's look: its own files only, never hand-drawn copies

A game's look, in the web player or anywhere else, is drawn only from
the game's own files in the owner's copy, read when it is played: its
layouts, pictures, fonts, colours, sounds and code.

- Never hand-draw, hand-code or trace a copy of a game's art, screens
  or styling, and never write colours, sizes or positions measured
  from a screenshot into the code.
- Where a copy lacks the files a look needs (a package without its
  density split, say), use the player's own plain look instead.
- Screenshots may be used only to check that what is read from the
  game's files is drawn right.

## Never commit a game's own files

None of a game's own files, or any part of them, may be committed:
no package, story file, picture, sound, music, video, font, layout,
string table or code from a game, whether whole, cut down, converted
or re-encoded.

- Tests use fixtures made by hand or generated in the test, with
  invented content only.
- The owner supplies the game's files at run time; they stay outside
  the repo, with any fix files made for them.

## Invalidate the story cache when cached results change

In the same commit as a reader-specific change that affects cached
results, bump only that reader's revision in `readerCacheRevisions`
in `cache.go`. Bump the Android revision for changes confined to the
shared Android package layer. Bump `cacheVersion` for snapshot changes
or parsing and validation changes shared by all readers. If a change
affects multiple readers, bump each affected revision.

An archive's cache depends on every reader it uses. Changing an archive
or its fixes also invalidates that archive's cache.

## Check the owner's games play the same after a change

After any change to a story reader, the chat play or playthrough
itself, check the owner's packages (a folder of them outside the
repo) with a saved baseline:

1. Before the change: `storyengine playthrough FOLDER -runs 30 -seed 1
   -o base.json`, and `storyengine check -vv FOLDER > check.txt`.
2. After it: the same playthrough with `-compare base.json`, and the
   same check into another file, then diff the two check files.

`-compare` matches each story by its package's checksum and language
and lists only the stories whose counts changed. Explain every change
it or the check diff shows; an unexplained one is a regression. Keep
both files outside the repo and never write them into FOLDER. Use
`-json` to read the counts in a script, and `-hash` only when updating
GAMES-CAVEATS.md's results table.

## Two players, one behaviour

storyengine plays stories twice: in Go for the chat bots, and in
JavaScript (`web/player.html`) for the web player and the mobile app.
When a bug is found or a rule changed in what both do (reading a story
or package, choices, conditions, waits, endings, what is posted), check
the other one in the same piece of work, and fix both or say why only
one needs it.

- A review says of each finding whether the other player has it too.
- Where practical, one test runs the same story through both.
- What only one has (bot networks and saves, web layout, the app's own
  code) needs no check.

## The editor's two passage toolbars

A passage has the same buttons over it on the map and in its window. The
shared ones are the same in both, in the same order: the list is `tools`
in `site/write.js`, and both toolbars are made from it. Dividers mark off
what is a toolbar's own: *+* (a new passage, linked), *Edit*, the
*Checkpoint* menu and *Copy title* before the shared ones on the map
(in the window that one stands in the title field); *Back* and *Show on
the tree map* before them, and *Undo* and *Redo* after a second divider,
in the window. Add, remove or move a shared button in `tools`, never in
one toolbar alone.

## Merging branches made side by side

Branches made in parallel from one base can each pass and still break
together: a merge with no conflict can leave a test calling a helper,
field or signature another branch changed, and a later behaviour on dev
(such as how a text menu letters its choices) can fail a test written
before it. After each merge run `go vet ./...`, which builds the tests
too, then the whole suite; and merge dev's newer commits in before
measuring, so the numbers are for what will ship.

## Measure stories with storyengine itself

To find out how a story plays (counts, endings, timing, what a rule
changes), use `storyengine playthrough`, `check -v` and `-json`, or a
Go test against the real package behind a local build tag, and read
only the counts they print. Write a model in another language only
when storyengine can't play the format yet, and then only as a
reference to compare against.

## Studying a new game's code

To learn how a game plays, its decompiled program and story runtime
can be read, but only outside the repo, in a scratch folder deleted
afterwards; none of it is copied in. .NET assemblies decompile with
the .NET SDK and `ilspycmd`.

When the game plays its story with a published runtime (such as ink's
C# runtime), use that runtime itself, run outside the repo, as the
reference to compare storyengine against, rather than porting it by
hand. The runtime gives the story's own output: lines, choices,
endings, variable values and visit counts. It does not give what the
game's program does around it: turning directive lines into waits,
pictures or audio, keeping a clock, setting variables from outside the
story, clamping values. Write a small driver that applies those rules
between steps, each checked against the decompiled code. Build the
runtime from the game's own decompiled copy, not the latest release,
since versions differ in small ways. The driver prints only hashes and
counts, never story text, and pins its number formatting to one
culture.

### Certificates of the official Android apps

`storyengine check` warns when a game's Android package isn't signed
with one of its maker's certificates, or was changed since. These are
their SHA-256 digests; `makers` in `series.go` holds the same list, so
change both together. For a new game, take the certificate from a copy
the owner installed from the store, never from a download site.

```
Lifeline series
a4dd76ae38372ec5f5c8e41db7d9bbd398d31135a0c93b8ef22ea5eaf17367d2
94d52eb8f9bd9537167a34f820bb79ca59a48a46122a267679c8d86133bc272f

Bury me
e9c1cab7c3dc4310c9ed920cbefce5301086c84aa99c70527b17914a6ec70be8

Everbyte
60fe9e2da91fe7058ff16f76bd8f3d9ea3368cdc7bb873e5b24470ae53b50c15
f1a04da42d194cec5cf801b2fde424e6f8e9dc5f0f69f04fbc258a55b548a9b0
3444a69f820d87e3bbafd9f56496cfec85ee6281170994cbf13c1497d2b3e086
```

## Stop only what the owner names

When the owner says "stop", "hold that" or the like, stop only the
piece of work they named; everything else keeps running.

- If it could mean more than one piece of work, ask which one before
  stopping anything.
- If a stop also ends other work, say so at once and name it. Resume
  it from its saved progress when the owner has said to carry on, and
  never report it as still running.
- Holding a push or a publish holds only that step, not the work
  leading up to it.
