# Twine

**English** · [中文](zh/twine.md) · [Français](fr/twine.md) · [Deutsch](de/twine.md) · [Español](es/twine.md) · [日本語](ja/twine.md) · [한국어](ko/twine.md) · [Русский](ru/twine.md)

[Twine](https://twinery.org) shows a story as a map of boxes. Our story format makes it
play a chat story and colour its lines. How to write one is in
[Your first story in ten minutes](first-story.md). All the pages are in the
[index](README.md).

## Add our format

**Our format for Twine** colours a story's lines, has buttons that write them,
and makes Twine's own *Play* button play them. Add it once: *Twine → Story
Formats → Add*, with this address, then choose *Use As Default Story Format*:

```
https://campfires.ink/campfire.js
```

For a story you imported or had already begun, pick it under *Story →
Details* too. Until then, the buttons above a passage are another format's.
*Play* then opens the story in a new tab. Twine doesn't have its pictures and
sounds: drop the story's `media` folder on that tab, once.

Until then, any other format shows the bracket lines as text.

## What it does

- **Editing**: bracket lines, speakers and links are coloured, and the
  buttons and menus above the passage write every kind of line there is:
  messages, choices, pictures, sounds, waits, ifs, chats, endings, bold
  words and more. A line is from whoever spoke last, and the part to write
  over is selected.
- **Mistakes** turn red as you type: a line that looks misspelt, an
  `[if …]` with no `[end if]`, and `Me:` written for `You:`. Any other
  words in brackets are a system message.
- ***Play* and *Test*** start the story afresh each time, and first list
  the lines that are perhaps misspelt. *Test* also turns *Delays* off, and
  *Test From Here* starts at the passage open. Twine has no pictures or
  sounds of the story: drop its `media` folder on the page, or use *Add
  pictures and sounds*. The browser keeps them for the next time.
- **The bar under the story**, in *Play* and *Test*, names the passage
  being played, so that you know which one to mend. Its buttons restart
  that passage, start the story over, skip the waits, and show the
  variables, to be read or changed.
- ***Publish to File*** makes one web page that plays the story, with the
  reader's place kept. Its pictures and sounds are looked for in a folder
  named `media` beside the page.
- **Style**: Twine's own *Stylesheet* is the story's `skin.css`, when it has
  no file of that name. Its *JavaScript* isn't run.

## Take a story out of Twine

- *Build → Export As Twee* (Twine 2.6 or later) gives the `.twee` file that the player,
  the editor, the publish page and the app builder take, beside the story's `media`
  folder.
- The file starts at the passage Twine marks as the start, or at `Start` when none is
  marked.
- The story format chosen in Twine doesn't matter for that file: the player
  plays the story itself.
- *Build → Publish to File* gives [the one web page](publishing.md#put-it-online).
