# Checking stories and packages

`storyengine check` reads a story as the bot would and says what is wrong with it.
`storyengine playthrough` plays it at random and counts what happens. All the bot
pages are in the [index](README.md).

## `storyengine check`

To check a story you wrote: `storyengine check mystory.twee`, or a folder
story's folder; with none, the current folder. On its own it lists each story
with how many languages it has and how many notes, after any line on what can't
be played; it exits 1 only if a story can't be played. `-v` (`--verbose`) shows
every note: what a folder leaves out, and unreachable passages grouped by the
passages linked among themselves; `-vv` gives a line for each of those, and what
was made from a package. `storyengine help` lists the commands.

On a terminal, `check`, `playthrough`, `reload` (`scan`), `slim` and
`fixstamp` show how far they are on stderr: one line, redrawn in place,
like `slim game.apk  [██████░░░░░░░░░░░░░░]   31%  playing`, with the
command, what it is working on, the share done and the stage; `slim`
draws one for each package. The line is erased before anything else is
printed, and at the end. `-q`, or stderr that is not a terminal (a pipe,
a file, cron, a service, `TERM=dumb`), shows none: the output is then
exactly what it would be without the bar. `reload` asks the running
engine for its progress over `reload.sock`; an engine too old to send it
answers as before, with no bar.

## Twee stories

```
storyengine check mystory.twee
```

It reports:

- links to passages that don't exist;
- a passage name defined twice;
- passages nothing leads to, a line for each block of them linked
  among themselves: the passage it starts at, how many others it holds,
  and its other starts, if any, or that it only loops; a block of one
  passage reads `"Name": no path from Start reaches it`, and
  `storyengine check -v` lists each passage on a line of its own;
- an `<<if>>` or `<<silently>>` with no end;
- a second `<<else>>`, or an `<<elseif>>` after `<<else>>`, in one
  `<<if>>`, which are never taken;
- a `<<` with no `>>` on its line: a macro must be on one line;
- a `[[` with no `]]` on its line: a link must be on one line;
- a link after an end marker, never taken;
- an infinite loop: passages that lead to each other round and round, with
  no choice, question, ending or `[if]` to lead out;
- a stray `>>` after a link;
- a link starting `delay` that isn't a delay, and bad conditions;
- variables read but never set, and a `visited("name")` of a passage
  that isn't there;
- typos it reads past: a `[[` in a header or a link's passage, `==` in
  a `<<set>>`, a variable without its `$`, and each word read as text;
- a link with no text, a `<<display>>` of a passage that isn't there or
  that has a pause, a malformed `<<textinput>>` or one in
  `<<silently>>`, a `<<countdown>>` that isn't a number of
  milliseconds up to an hour, a `<<beat>>` that isn't a delay of a
  second to an hour, and a `<<typing>>` that isn't one or two of 0
  seconds to an hour;
- with joined choices, what follows a passage's first line with a link;
- a story with no ending;
- for a folder story, what it skipped, and what it made from its strings file
  ([waypoints](formats/waypoints.md)), or [derived from its game
  package](derived-passages.md), with `-v` how;
- for a package with a [fix file](fix-files.md), with `-v` a line for each
  language, `fixes cn: 3 applied, 1 skipped (0 changed source, 1 unknown
  id, 0 code mismatch, 0 other)`, and without it the same line only if
  fixes were skipped; a fix file that can't be read is a warning, and
  the story is read without it. It prints no text of the fixes;
- for an Android package of a supported game, a warning if it is not an
  official copy: if it isn't signed with the certificate of the game's
  maker, or anything in it was changed since. The story is still played.
  A [slim copy](slim-packages.md) has no signature, so a note says that
  only the full package can be checked. `-vv` also says when a package is
  official, and when that isn't known, as storyengine has no certificate
  of its maker. An iPhone package isn't checked for this.

The bot also checks each story file when it starts, and writes how many
problems it has to `storyengine.log`. Folders and packages are only
read when it starts, not checked: checking every language of a game
costs more than reading it, so the log says to run `storyengine check`
for their problems.

## Random playthroughs

```sh
storyengine playthrough stories/relay.twee -runs 100 -seed 1
storyengine playthrough stories -hash -o baseline.json
storyengine playthrough stories -compare baseline.json
storyengine playthrough stories -json > results.json
```

Usage: `storyengine playthrough STORY|FOLDER [-runs 100] [-seed 1]
[-steps 10000] [-hash] [-json] [-o FILE] [-compare FILE] [-q]`.
Flags also work with two dashes, like `--hash`.

Give a story file, a package or a folder. A folder includes subfolders,
languages and extra stories. Each run starts from the beginning, skips
waits, answers text prompts with Alice and picks uniformly among the
offered buttons. As in a chat, the variables a story keeps across
playthroughs (`kept:`) carry from each run into the next, so endings that
need an earlier playthrough can be reached.
The seed controls these picks and the story's random expressions and
links. Defaults are `-seed 1 -runs 100 -steps 10000` per story.

The output is Markdown. Each package or story file gets a heading with
its file name, without its folder, and a table with a row per story.
A row shows the story's language code, its title and the counts. An
extra story shows its number, as `en, extra 1`. Columns line up in a
terminal, also with Chinese, Japanese or Korean titles. `-hash` adds a
Checksum column: the first 12 digits of the package's SHA-256, as in
the results file. For an unpacked Unity build the digest covers its
data folder. No story text or individual decisions appear. To save the
table: `storyengine playthrough stories > results.md`.

`-json` prints the results file's JSON instead of the table, and
nothing else, for scripts. It holds checksums and counts only: no
titles, names or paths. Messages and the comparison then go to stderr.

- Endings count distinct ones reached out of the engine's list, as in
  `check`. A conditional ending outside that list can still finish a run.
- Errors count failed runs, including broken links. A story that cannot
  load has zero runs and one error. Stuck runs reached the step limit.
  Either condition gives exit status 1 after reporting. So does a 32-bit
  iPhone package: a message names it and it has no row.
- Never offered counts potential buttons in reachable passages that no
  run showed. A button shown counts even if never picked. A button in a
  passage that others show with `<<display>>` counts once, where it is
  written. Conditional links make this a coverage estimate, not proof of
  a broken path.

Folder runs save `playthrough-results.json` in that folder. Use `-o FILE`
to choose another destination or save a single story's results. An
existing report is compared before replacement. Use `-compare FILE` to
select a different baseline.

A comparison matches each story with the same story of the same package
checksum in the saved results. It prints a line for each story whose
counts changed, named as in the table, then how many stories changed,
were added and were removed. It needs the same seed, runs and step
limit, else it says it was skipped. The report keeps a hash of each
story's language, and an extra story's start, to match them. So a story
added before another doesn't shift it, and a renamed archive still
matches. A report saved before that is matched by story number.
Replacing an archive changes its checksum, so it appears as a removal
and an addition.
