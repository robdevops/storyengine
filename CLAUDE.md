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
- One exception: a game's title may appear in `GAMES.md` at the top of
  the repo, the list of supported games, and in no other file or commit
  message. Only the title: never a character's, ship's or place's name,
  nor any other text from the game. Let each title through with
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
  the repo, with any add-ons and fix files made for them.

## Invalidate the story cache when cached results change

In the same commit as a reader-specific change that affects cached
results, bump only that reader's revision in `readerCacheRevisions`
in `cache.go`. Bump the Android revision for changes confined to the
shared Android package layer. Bump `cacheVersion` for snapshot changes
or parsing and validation changes shared by all readers. If a change
affects multiple readers, bump each affected revision.

An archive's cache depends on every reader it uses. Changing an archive
or its add-ons or fixes also invalidates that archive's cache.

## Task list

This project's task list is `storyengine-tasks.md` in the private repository
robdevops/private. At the start of a session, attach that repository
with push access, read the file and build the session's task list from
it. Commit and push the file there after every change. Never keep the
task list only in a scratchpad, and never copy it into this repository.
