# The stories folder

Where your own stories go, and how they get their ids, their languages and their
saves. For a commercial game, see [Game packages](game-packages.md). All the bot
pages are in the [index](README.md).

The folder is `stories` in `STORY_STATE_DIR`, or the one `STORY_DIR` names.
Stories are read when the engine starts, or when it is [told to look
again](setup.md#loading-new-stories).

## A file for each story

A `.twee`, `.tw` or `.txt` file in the stories folder is a story, and so is an ink
story exported to `.json`. Its id is the file's name without the extension, in
lower case: `relay.twee` is `/story relay`.

A chat story with pictures or sounds needs a `media` folder. Give it a folder of
its own, as all the files in the stories folder itself share one `media`.

## Languages

A story in several languages is a file for each, named after its language:
`mystory_en.twee`, `mystory_de.twee`, or `mystory.de.twee`, the code after the
last `_` or `.`, each with the same `StoryTitle`. The codes are `en`, `de`, `fr`,
`es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`, `ru`, `uk`, `ja`, `ko` and `zh` (or
`cn`). The list shows them as one story with a flag for its language, and
`/story mystory_de` still starts one.

A story of your own can have [translation files](chat-stories.md#translations)
instead.

## A folder for each story

An author's story files can keep their own names in a folder named after the
story, so two stories whose files have the same names don't clash:

```
stories/mystory/
  Story_en.txt
  Story_de.txt
```

- **Ids:** each file is a story, its id the folder's name, `_` and the language
  its name ends in, in lower case: `mystory_en`, `mystory_de`. So use letters,
  digits, `-` and `_` in the folder's name.
- **No language:** a file whose name ends in no language is the story `mystory`,
  listed apart, unless it is an older copy of one language's file. It is one if
  90% or more of its passages, of that language's alone, are each a passage of the
  same name and text there (line endings, trailing spaces and a byte order mark
  aside, in any order). Then it is not listed, `storyengine check` says so ("an
  older copy of the _en story (19 of 20 passages the same); not listed"), and its
  saves, and its extra stories', move to that language's.
- **Two files with one id**, like `a_en.txt` and `b.en.twee`, are one too many: the
  second by name is left out. A file in the stories folder itself keeps its id
  over a folder's, and `storyengine check` of the folder says so.
- **Title:** the `StoryTitle` most of the files have, or, on a tie, the English
  one's, so they are listed as one story even if a translation has its own. With
  none, it is the folder's name.
- **Notes:** a `.txt` file with no `::` passage line in it, like notes or a
  licence, is ignored, but any other `.txt` there is read as a story.
- **A game's folder:** one with a package or a Unity build in it is
  [that game's](game-packages.md), and its Twee files are ignored.
- `storyengine check stories/mystory` checks each file, and says what it left out.

**As a zip.** The folder can also be one zip file, like the one a story's page on
[campfires.ink](https://campfires.ink/stories/) offers: put `the-gate.zip` in the
stories folder as it is, and its stories are named as those of a folder
`stories/the-gate/` would be. The zip holds the story files, and a `media` folder
with its pictures and sounds. A new version under the same name keeps the saves.

A `.zip` is read so if it has a story file at its top, or in the one folder it
holds, and nothing of a game's package. It is unpacked into the engine's cache, up
to 2 GB.

## Extra stories

A story's own `StoryExtras` passage can name a part nothing leads to, like a bonus
episode, as [a story of its own](twee.md#passages); `storyengine check` then
doesn't report that part.

- Its id is the story's with `.extra` and its link's place in `StoryExtras` before
  its language code: `mygame.extra1_en`.
- Extra stories are added after every story is read, so a story file or folder with
  one of those ids keeps it, and that extra story is left out, as the log says.
- Each is one more entry in the story list, so near
  [the list's limit of buttons](buttons-and-answers.md#buttons) extras can cost it
  its buttons.

## Saves

Saves are kept by story id, so a changed id needs its saves moved. The engine does
that when it starts, for:

- **A story file moved into a folder of its own**, below.
- **An older copy** of a language's file, in no language, that is left out: `mygame`
  to `mygame_en`, and its id before it was in a folder.
- **Each id a story's `formerly:` setting names** ([StorySettings](twee.md#passages)).

Each moves with its extra stories' saves (`mygame.extra1` to `mygame.extra1_en`).
A saved id is changed only if no story has it any more: a file with that id still
in the stories folder itself, even one that can't be read, keeps its saves.

**Moving story files into a folder.** Say `Story_en.txt` is in the stories folder
itself. Move it into a folder like `stories/mystory/`, and its id changes from
`story_en` to `mystory_en`. When the engine starts, each chat's playthrough, endings
found and rewinds kept under `story_en` move to `mystory_en`. The same goes for a
story file in a folder's package: `StoryData_en.txt` in `mygame/game.zip` takes the
saves of `storydata_en`. Move the files, don't copy them.

**Several stories that fit.** When another folder also has a `Story_en.txt`, the
saves go to the one whose story has every passage they are at. If that isn't one
alone, they go to the one of those whose `formerly:` names the id; else to the one
that also has every passage they visited or offer as a choice. If that isn't one
alone either, they are left under the old id: such a playthrough is stopped, and
its endings found are counted again only once the file is back where it was.

A list of stories posted before the move still names the old ids: send `/story` for
a new one.
