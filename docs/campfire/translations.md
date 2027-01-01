# Translations

**English** · [中文](zh/translations.md) · [Français](fr/translations.md) · [Deutsch](de/translations.md) · [Español](es/translations.md) · [日本語](ja/translations.md) · [한국어](ko/translations.md) · [Русский](ru/translations.md)

A story can be in several languages. Readers get it in their own where it has it, and
can change it under *Language* in the settings without losing their place. All the
pages are in the [index](README.md).

There are two ways, in Twee and in ink alike:

- **A story file for each language:** write the whole story again as `gate_de.twee`, in
  the same folder.
- **A translation file** beside the story's file, with only the translated lines.

A picture with words in it can have a copy for a language, `gate_de.png`, shown in place
of `gate.png`. So can a voice message, a video or music: `steps_de.mp3`.

If your story is already out as a web page, give the new language's file the same title
as the first: a reader's place goes by it. The app builder sees to this by itself.

## A story file for each language

Name each file after its language: `night-walk_en.twee` and `night-walk_de.twee`, or
`night-walk.de.twee`, the code after the last `_` or `.`. Give each the same title. The
codes are `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `pl`, `sv`, `tr`, `ru`, `uk`, `ja`,
`ko`, `zh` (or `cn`) and `es-419` for Latin American Spanish. The story is listed once.

## A translation file

It is named after the whole of the story file's name:
`night-walk_en.twee.fix.fr.json`.

```json
{"lang": "fr", "kind": "translation", "fixes": [
  {"id": "T:Start#2", "en": "…", "text": "Alice: Tu dors ?"},
  {"id": "T:Start#4", "en": "…", "text": "[[Un hérisson, sûrement|Some hedgehog, surely]]"}
]}
```

- **`lang`** is the language it is in, and **`kind`** is always `translation`: to
  correct a line, change the story itself.
- **`id`** says which line. `T:Start#2` is the third line of the passage `Start`: lines
  count from 0, empty ones and `//` comments left out. In ink it is the third piece of
  text of that knot, its choices' and tags' counted too, and `T:#N` is one of the text
  before the first knot.
- **`en`** is the fingerprint of the line in the story's file, whatever language
  that is in, so that a line you change later isn't shown with its old
  translation. It can stay empty at first (`""`), and [the `storyengine`
  program](../../README.md#the-storyengine-program) fills them all in:

  ```
  storyengine fixstamp night-walk_en.twee night-walk_en.twee.fix.fr.json
  ```

- **`text`** is the translated line. A choice keeps its passage:
  `[[Un hérisson, sûrement|Some hedgehog, surely]]`.
- **`base`**, beside `lang`, is for a variant of a language the story already has: with
  `"lang": "es-419", "base": "es"`, what the file leaves out is taken from the Spanish
  story, not from the first one. The ids and `en` are still the first one's.

What to know:

- A line with no translation, or changed since, stays as it is in the story's file, and
  `storyengine check` says how many do.
- A bracket line keeps its first word, its file, its variable and its length, and an
  `[if …]` or `[set …]` line all of it. The rest can change: a caption, a title, a name
  of a chat or group, a question, a place, a checkpoint, a status or a profile's words.
- The story's file must name its language (`_en`).
- A story file in a language is used over a translation into it.
