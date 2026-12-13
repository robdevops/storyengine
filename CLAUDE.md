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
