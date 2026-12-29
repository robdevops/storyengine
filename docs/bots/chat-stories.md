# Chat stories in a chat bot

A chat story is written as a list of messages, `Alice: Are you awake?`, with a line
in square brackets for the rest: a picture, a wait, a group, an ending. It can be a
Twee file, or an ink story exported to JSON. The
[main README](../../README.md) says where to learn to write one. This page is how
the bots play it. All the bot pages are in the [index](README.md).

A story is one if a line of it opens a chat: `[chat Alice]`, or
`[group Neighbours: Alice, Bob]`. `"format": "campfire"` in its `StoryData` says so as
well.

## Add one

Put the story's folder, or the zip of it, in [the stories
folder](stories-folder.md#a-folder-for-each-story), run `storyengine reload`,
and send the bot `/story`:

```
stories/night-walk/
  night-walk_en.twee      or night-walk_en.json, exported from Inky
  night-walk_de.twee
  media/
    gate.png
    gate_de.png           shown in the German story in place of gate.png
    steps.mp3
```

A `.json` file that isn't an exported ink story is ignored, and an `.ink` file can't
be read. Of a Twee and an ink file with one name, the Twee one is read.

`storyengine check -v stories/night-walk` lists misspelt lines, missing files and
passages nobody can reach.

## What readers see

In a chat, on Signal, Telegram, Discord or Slack:

| In the story | Posted |
|---|---|
| A message in a private chat | `**Alice:** Are you awake?` |
| A message in a group | `[Garden keepers] **Bob:** Who left the gate open?`, with no group name if the story has only that chat |
| A picture, a video | The picture or video, with its caption |
| A voice message | A voice message; on Slack, an audio file |
| A place | `**Alice:** 📍 North gate` |
| A status, who joined or left, a day | A line of its own in italics, `[Alice is asleep]`, with no length |
| Choices | Buttons; on Signal, letters |
| `[ask …]` | The question; the reader's next message is the answer |

While a play goes on, choices already made stay closed. An ending offers the
checkpoints the play has passed, and to start again.

- **A voice message's words** (`[voice steps.mp3: I can hear steps]`) are posted with
  it, as its caption or as a message right after, whichever the network has.
- **A choice that is a picture:** the bot posts the pictures, then a button for each:
  `📷 Our gate`, or `📷 1`, `📷 2` with no captions.
- **A wait** from 30 seconds in a private chat shows `[Alice is busy]`, or what
  `busy:` in [StorySettings](twee.md#passages) gives. The delay itself is as in
  [How a story plays](how-a-story-plays.md).
- **A new profile** (`[profile Alice alice.png: …]`) posts *[Alice has updated their
  profile]*, once Alice has written in the story. The profile itself isn't shown.
- **Bold, italics and strike** are Markdown's, or `<b>`, `<i>` and `<s>`, each
  closed.
- **Reminders** follow an unanswered question at 1 hour and at 24, or at the times
  `reminders:` gives, in a group too. The bots can post only within a day of the
  reader's last message, so the one at a day comes at 23 hours, and a later one not
  at all.
- **`skip delays: on`** makes no wait longer than 5 seconds.

**Left out:** profiles, music, sound effects, skins, the story's clock (`[time 21:14]`,
`[skip 3h]`), and `show countdown` and `show time away`. A sound effect posts nothing,
so a story should mention it in a message too.

**For the bots only:** `StoryExtras` and `StoryAfterEnd` ([Passages](twee.md#passages)),
and the settings `released`, `category` and `formerly`.

**Ignored in a chat story**, as bracket lines do this instead: `StorySpeakers`,
`default speaker`, `StoryBusy`, `StoryBusyLong`, `StoryWaiting`, `StoryStatus`,
`<<beat>>`, `<<typing>>`, `<<slow>>` and `<<fast>>`. `<<img>>` and `<<audio>>` aren't
for one either: it has `[picture gate.png]` and `[voice steps.mp3]`.

## Pictures, sounds and videos

Only files in `media` are read. Pictures are PNG or JPEG files up to 2 MB, voice
messages MP3 files up to 2 MB, and videos MP4 files, up to what the chat service
takes. A file missing, too large or of another kind is left out: its caption is posted
alone, or `[picture]` if it has none, and the log says why.

## Translations

Each language is [a story file of its own](stories-folder.md#languages), or a
translation file beside the story's file, named after the whole of its name:
`night-walk_en.twee.fix.fr.json`. The story is listed once, with a button for each
language.

A translation file has the shape of a package's [fix file](fix-files.md), with the
same ids, `en` and `base`. What differs:

- `T:Start#2` is the third line of the passage `Start`: lines count from 0, empty
  ones left out. In ink it is the third piece of text of that knot, its choices' and
  tags' counted too, and `T:#N` is one of the text before the first knot.
- `en` is the fingerprint of the line in the story's file, whatever language that is
  in. `storyengine fixstamp STORY_FILE FIX_FILE` fills them in. A line with no
  translation, or changed since, stays as it is in the story's file, and
  `storyengine check` says how many do.
- Only the words of a bracket line can change: a caption, a title, a name of a group,
  a status or a profile's words.
- The story's file must name its language (`_en`), and a story file in a language is
  used over a translation into it. Only `"kind": "translation"` works.

**Downloaded ones.** With `STORY_TRANSLATIONS` set, the engine also
[downloads](fix-files.md#downloaded-fix-files) those its index lists for the story
file, by the whole of its name, as `story`:

```json
{"path": "night-walk/translation.fr.json", "kind": "translation",
 "lang": "fr", "sha256": "…", "packages": [
   {"platform": "story", "id": "night-walk_en.twee"}]}
```

It is kept as `night-walk_en.twee.fix.fr.fetched.json`. A story file in that language,
or a translation file put there by hand, is used over it, and one with no line that
fits the story is left out. The story's own file is never sent, nor its name.
