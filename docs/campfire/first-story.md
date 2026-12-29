# Your first story in ten minutes

**English** · [中文](zh/first-story.md) · [Français](fr/first-story.md) · [Deutsch](de/first-story.md) · [Español](es/first-story.md) · [日本語](ja/first-story.md) · [한국어](ko/first-story.md) · [Русский](ru/first-story.md)

A chat story is a list of messages, written like a script: `Alice: Are you
home?`. You need a web browser, and nothing to install. All the pages are in the
[index](README.md).

The quickest way is [the editor](https://campfires.ink/write/), with nothing
to download: a map of the story, a phone beside it that plays what you write
as you type, and buttons for every kind of line. It opens with the starter
story, ready to change. Skip to [Publish it](publishing.md) when yours is done, or read
on: the lines are the same everywhere. What else it does is in [The editor](editor.md).

Every line and setting is in [The chat format](chat-format.md).
A longer, finished example is in the repo: [in Twee](../../testdata/between-floors)
with its pictures, sounds, skin and German translation, and
[in ink](../../testdata/between-floors-ink).

## 1. Get the starter story

Download the [starter story](https://campfires.ink/starter/story.zip) and
unzip it. It is a folder, `starter`, with a small story: a picture, choices,
an IF, a wait and three endings.

Open [the player](https://campfires.ink/play/) and drop the `starter` folder
on it. The story plays. It stays on your computer: the player uploads
nothing. (Both are in this repo too: `starter` and `web/player.html`.)

## 2. Change it

Pick one:

- **Twine**, which shows a story as a map. Open
  [twinery.org](https://twinery.org) and choose *Use in your browser*, then
  *Library → Import* and `base-camp_en.twee`. Double-click a box to edit
  it. Add our story format too, as below.
- **A text editor**, Notepad for one: open `base-camp_en.twee`.
- **[Inky](https://www.inklestudios.com/ink/)**, if you know ink: open
  `base-camp.ink`. See [In ink](#in-ink).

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
[More about it](twine.md).

Each box of the map, a passage, holds lines like these:

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Uh... count the tents.]
[[There are four]]
[[I'll find my torch|Torch]]
```

- `Alice: …` is a message from Alice. The reader's own messages are the
  choices they tap.
- A line in **single** square brackets does something: opens a chat, shows
  a picture, waits, ends the story.
- A line in **double** square brackets is a choice. `[[There are four]]`
  leads to the passage of that name; `[[I'll find my torch|Torch]]` leads to
  `Torch`. In Twine, a new choice makes its passage by itself. A choice
  with words of its own is a button even when it is the only one; a lone
  `[[Torch]]` goes straight on to `Torch`.

The first line of a story is `[chat Alice]` or, for a group,
`[group Neighbours: Alice, Bob]`.

## 3. Make it remember: IF

The starter's walk to the fourth tent differs by what the reader did before:

```
:: Torch
[set has_torch]
Alice: In your left boot, as always.
```

```
:: Fourth tent
[wait 5m]
[if has_torch]
[[Nobody. But the sleeping bag is warm|Empty tent]]
[else]
[[What? It's pitch dark in here|Too dark]]
[end if]
```

`[set has_torch]` remembers; the name is yours to pick, with no spaces. Each
of these lines stands alone, and each `[if …]` ends with `[end if]`. Messages
can be in there too. To count instead, `[set trust + 1]` and
`[if trust > 2]`. The rest is in
[If: lines shown only sometimes](chat-format.md#if-lines-shown-only-sometimes).

## 4. Play it

In Twine, *Play* is enough while you write. To take the story out of it,
use *Build → Export As Twee*, and put the file in the `starter`
folder in place of `base-camp_en.twee`. A text editor only needs to save.

Drop the folder on [the player](https://campfires.ink/play/) again. If a line
looks misspelt, it says so: *Did you mean [picture …]?* Turn *Delays* off in its
settings to test without the waits.

That's all of it. The rest of this page is for when you want more.

## More lines

| Line | For |
|---|---|
| `[group Neighbours: Alice, Bob]` | A group chat |
| `[chat Alice]` | Back to a private one |
| `[wait 25m]` | A wait: `10s`, `25m`, `3h` |
| `[Alice is asleep 8h]` | A wait with a status in your own words |
| `[Bob is offline]` | A status with no wait |
| `[signal lost]` | A system message: any words of your own in brackets |
| `**bold**`, `*italics*` or `_italics_`, `~~strike~~` | Styled words, anywhere in a message (Markdown). An ink line can't start with `*` or `~`: put a name, `Alice:`, before it |
| `// Alice knows by now` | A note to yourself, never shown |
| `[voice hum.mp3]`, `[video cat.mp4]`, `[location The gate]` | Other messages |
| `[ask name What's your name?]` | A typed answer, shown later with `$name` in Twine, `{name}` in ink (there, declare it first: `VAR name = ""`) |
| `[[picture gate.png: This gate\|home]]`, in ink `* [picture gate.png: This gate] -> home` | A choice that is a picture |
| `[day Day 2]` | A new day |
| `[profile Alice alice.png: Keeps the garden.]` | Alice's picture and what her profile says, from then on (in the browser). Once Alice has written, the chat also says "Alice has updated their profile". A group can have a profile too |
| `[checkpoint The gate]` | A place to go back to from an ending |

- **Busy.** In a private chat, a `[wait …]` of 30 seconds or more shows
  `[Alice is busy]` by itself. Write `[Alice is busy]` only for a status
  with no wait, or, with a length (`[Alice is busy 25m]`), in a group.
- **Days are checkpoints.** After an ending, the reader can go back to
  each day but the first. Add a `[checkpoint …]` for another place, say
  just before the last decision.
- **Reminders.** A question left open is followed by `[Alice is waiting
  for you]` after 1 hour and after 24. `reminders: 25m, 6h` in the
  settings gives other times, and `reminders: off` none.

Settings go in a passage named `StorySettings`, a line each; in ink, each is
a tag at the top, like `# reminders: off`.

## In ink

The starter again, a little shorter, as you would write it in Inky.

```
# title: Base camp

VAR has_torch = false

[chat Alice]
Alice: Uh... count the tents.
* [There are four] -> fourth_tent
* [I'll find my torch] -> torch

== torch
~ has_torch = true
Alice: In your left boot, as always.
-> fourth_tent

== fourth_tent
Alice: We brought three. Go and look.
[wait 5m]
{ has_torch:
    * [Nobody. But the sleeping bag is warm] -> empty_tent
- else:
    * [What? It's pitch dark in here] -> too_dark
}

== empty_tent
[ending Still warm]
-> END

== too_dark
[ending In the dark]
-> END
```

The IF is ink's own. Use *File → Export to JSON*, and drop the `.json` file,
not the `.ink` one.

## Add pictures and sounds

A story is one Twee or ink file and its media. End the file's name with
the story's language: `gate_en.twee`, `gate_en.json`. Give it a folder, with the
pictures, sounds, music, videos, fonts and style sheet in one called `media`:

```
gate/
  gate_en.twee
  media/
    gate.png
    hum.mp3
```

- Pictures are PNG or JPEG and voice messages MP3, each up to 2 MB.
  Videos are MP4.
- **Music** plays in the browser only. `music: rain.mp3` in the settings
  goes round under the whole story. `[music chase.mp3]` changes it from
  that line on, `[music chase.mp3 once]` plays a piece once, and
  `[music off]` stops it. MP3, up to 20 MB each.
- **Sound effects**, in the browser only too: `[sound door.mp3]` plays once,
  over the music, and shows nothing. MP3, up to 2 MB each.
- Use only what you made, or are allowed to use.

## Choose a look

In the browser, the story can start in one of the player's
[skins](looks.md#a-skin), and
have its own colours, shapes, fonts and sounds. These are settings too:

```
skin: whazzup
skin name: Dusk
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

`mode: time` makes the story light by day and dark by night, by its own
clock (`[time 23:40]`); `mode: dark` keeps it dark. With `lock skin: on`
the reader can't change the skin, and an app made of the story holds no
other.

For a story that shouldn't look like a messenger at all, there are `layout: log`
and a style sheet of your own: name it `skin.css` and put it in `media` or
beside the story, and it is used. It can dress the phone around a hosted story
as well. [This example](../../testdata/field-notes) is a notebook. All of it is
in [Looks](looks.md).

## Check it

- **Check it:** the player says which lines look misspelt. `storyengine check -v
  gate` also lists missing files and passages nobody can reach; it is part of
  [the `storyengine` program](../../README.md#the-storyengine-program).
- **Without the waits:** turn *Delays* off in the player's settings.
  `skip delays: on` in the story's settings does so for everyone: take it
  out when you're done.

## Next

- [Translate it](translations.md)
- [Publish it](publishing.md): on campfires.ink with no website or account, on a
  website of your own, or as an Android app
- It plays in a chat bot too, on Signal, Telegram, Discord or Slack: the
  [main README](../../README.md) says how.
