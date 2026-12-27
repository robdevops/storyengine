# Write a chat story

A short guide for a first story. You need one free program:
[Twine](https://twinery.org) or [Inky](https://www.inklestudios.com/ink/).
Every line and setting is in [The chat format](FORMAT.md#the-chat-format).

A finished example is in the repo: [the Twee story](../testdata/night-garden)
with its pictures, sounds, skin and German translation, and
[the same story in ink](../testdata/night-garden-ink).

## 1. Write

Each line is a message, `Alice: text`, or a line in square brackets.

**In Twine**, make a story (any story format will do) with these
passages:

- `StorySettings`, with one line in it: `format: chat`
- `Start`:

```
[chat Alice]
Alice: Are you home?
Alice: [picture gate.png]
[[I am, why?|home]]
[[I'm still out|out]]
```

- `home`:

```
Alice: The gate is open again.
[delay 25m]
Alice: Now it's shut. I didn't touch it.
[ending The gate]
```

- `out`, which can be as short as `[ending Another day]`.

`[[I am, why?|home]]` is a choice: the words on the button, then
the passage it leads to.

**In Inky**, the same story is:

```
# title: The gate
# format: chat
[chat Alice]
Alice: Are you home?
Alice: [picture gate.png]
* [I am, why?] -> home
* [I'm still out] -> out

== home
Alice: The gate is open again.
[delay 25m]
Alice: Now it's shut. I didn't touch it.
[ending The gate]
-> END

== out
[ending Another day]
-> END
```

Lines you'll want soon:

| Line | For |
|---|---|
| `[group Neighbours: Alice, Bob]` | A group chat |
| `[chat Alice]` | Back to a private one |
| `[delay 25m]` | A wait: `10s`, `25m`, `3h` |
| `[Alice is asleep 8h]` | A wait with a status in your own words |
| `[Bob is offline]` | A status with no wait |
| `[voice hum.mp3]`, `[video cat.mp4]`, `[location The gate]` | Other messages |
| `[ask name What's your name?]` | A typed answer, shown later with `$name` in Twine, `{name}` in ink (there, declare it first: `VAR name = ""`) |
| `[[picture gate.png: This gate\|home]]`, in ink `* [picture gate.png: This gate] -> home` | A choice that is a picture |
| `[day Day 2]` | A new day |
| `[profile Alice alice.png: Keeps the garden.]` | Alice's picture and what her profile says, from then on (in the browser). A group can have one too |
| `[checkpoint The gate]` | A place to go back to from an ending |

- **Busy.** In a private chat, a `[delay …]` of 30 seconds or more shows
  `[Alice is busy]` by itself. Write `[Alice is busy]` only for a status
  with no wait, or, with a length (`[Alice is busy 25m]`), in a group.
- **Days are checkpoints.** After an ending, the reader can go back to
  each day but the first. Add a `[checkpoint …]` for another place, say
  just before the last decision.
- **Reminders.** A question left open is followed by `[Alice is waiting
  for you]` after 1 hour and after 24. `reminders: 25m, 6h` in the
  settings gives other times, and `reminders: off` none.

Settings go in `StorySettings`, a line each; in ink, each is a tag at the
top, like `# reminders: off`.

## 2. Export

- **Twine:** *Build → Export As Twee*.
- **Inky:** *File → Export to JSON*.

End the file's name with the story's language: `gate_en.twee` or
`gate_en.json`.

## 3. Add pictures and sounds

A story is one Twee or ink file and its media. Give it a folder, with the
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
- Use only what you made, or are allowed to use.

## 4. Choose a look (optional)

In the browser, the story can start in one of the player's skins, and
have its own colours, shapes, fonts and sounds. These are settings too:

```
skin: whazzup
skin name: Dusk
light background: f3e9f0
dark background: 1a1118
dark mine: 8d4a7e
```

For a story that shouldn't look like a messenger at all, there are
`layout: log` and a style sheet of your own: name it `skin.css` and put
it in `media` or beside the story, and it is used. [This example](../testdata/field-notes) is a notebook. All of it
is in [A skin](FORMAT.md#a-skin).

## 5. Try it

- **Check it:** `storyengine check -v gate` lists misspelt lines, missing
  files and passages nobody can reach.
- **In a browser:** open [`web/player.html`](../web/player.html) from
  disk and drop the folder, or a `.zip` of it, on it. Turn *Delays* off
  in its settings to test without the waits. `skip delays: on` in the
  story's settings does so for everyone: take it out when you're done.
- **On a website of your own:** see [Put it online](#7-put-it-online).
- **On Signal, Telegram, Discord or Slack:** put the folder in the bot's
  stories folder ([README](../README.md)), run `storyengine reload`, and
  send the bot `/story`.

## 6. Translate it (optional)

Either write the whole story again as `gate_de.twee`, in the same folder,
or add a file of translated lines, `gate_en.twee.fix.de.json`:

```json
{"lang": "de", "kind": "translation", "fixes": [
  {"id": "T:Start#1", "en": "", "text": "Alice: Bist du zu Hause?"}
]}
```

`T:Start#1` is the second line of the passage `Start`, as counting starts
at 0. Then run `storyengine fixstamp gate_en.twee
gate_en.twee.fix.de.json`, which fills in `en`, so that a line you change
later isn't shown with its old translation. A picture with words in it
can have its own copy, `gate_de.png`. More is in
[Translations](FORMAT.md#translations).

## 7. Put it online

The player can be cut down to one that plays your own story and holds
nothing for commercial games: about a third of the size. With
[Node](https://nodejs.org), in a copy of this repo:

```sh
node scripts/storyonly.js web/player.html > index.html
```

Zip your story's folder as `story.zip`, and put both files in one folder of
any web host. The page opens on your story, and offers no other. Without a
`story.zip` it asks for a story, as the whole player does.

To make it an Android app instead, see
[campfire engine for Android](../mobile/README.md), which cuts the player
down by itself.
