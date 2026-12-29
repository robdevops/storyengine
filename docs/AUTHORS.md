# Your first story in ten minutes

A chat story is a list of messages, written like a script: `Alice: Are you
home?`. You need a web browser, and nothing to install.

Every line and setting is in [The chat format](FORMAT.md#the-chat-format).
A longer, finished example is in the repo: [in Twee](../testdata/between-floors)
with its pictures, sounds, skin and German translation, and
[in ink](../testdata/between-floors-ink).

The quickest way is [the editor](https://campfires.ink/write/), with nothing
to download: a map of the story, a phone beside it that plays what you write
as you type, and buttons for every kind of line. It opens with the starter
story, ready to change. Skip to [Publish it](#publish-it-on-campfiresink) when
yours is done, or read on to write it with another program.

- Your stories are kept in your browser as you type, and nowhere else until
  you publish them. *Export the project (zip)* in the menu saves one as a
  file, with its pictures and sounds; *Import* opens it on another computer.
- *Open a published story* fetches one of yours from the library, with your
  key file, to go on with on another computer or after the browser's data
  is gone. Published again, it keeps its link.
- *Import* also takes a `.twee` file, from Twine or a text editor, and
  *Export Twee* gives one back. Twine shows the passages where you left them.
- *Export web page* gives one `.html` file with the player, the story and its
  pictures and sounds in it. It opens with a double click, without a connection,
  and works on any web host or game site. The menu shows its size. With a lot
  of video, publish the story instead: a page has to load as a whole before the
  story starts.
- *Translations* in the menu puts the story into other languages: the
  original above, a box below for each message, choice and name, and the
  preview in that language. Change the story later, and only the lines that
  changed ask for another look; one with no translation yet shows as the
  story has it. A translated `.twee` file, or [a fix file](FORMAT.md#translations),
  can be imported, and *Export Twee* gives one to send to a translator. All
  languages go into the zip, the published story and the app.
- *Test notes* in the menu shows what your test readers wrote. Publish the
  story, *Unlisted* if you like, and send them its link. In the player's
  settings they turn on *Test mode*, tap a message to write a note on it, and
  use *Export notes* to save a file, which they send you. Import that file
  here: each note is with its passage, the message and the variables as they
  were then. *Done* removes it. Notes are never part of the published story.
- On a phone or tablet: tap a passage to select it, then drag to move it;
  double tap opens it; press and hold selects more than one; two fingers zoom.
- *Theme* sets the colours, fonts and sounds, which [a theme file](FORMAT.md#a-theme-file)
  takes to another story.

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
[More about it](../web/README.md#a-story-format-for-twine).

Each box of the map, a passage, holds lines like these:

```
[chat Alice]
Alice: Hey, are you awake?
Alice: [picture base-camp.png: Count the tents.]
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
[If: lines shown only sometimes](FORMAT.md#if-lines-shown-only-sometimes).

## 4. Play it

In Twine, *Play* is enough while you write. To take the story out of it,
use *Build → Export As Twee*, and put the file in the `starter`
folder in place of `base-camp_en.twee`. A text editor only needs to save.

Drop the folder on [the player](https://campfires.ink/play/) again. If a line looks misspelt, it says so:
*Did you mean [picture …]?* Turn *Delays* off in its settings to test without
the waits.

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
Alice: Count the tents.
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
[skins](FORMAT.md#a-skin), and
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

For a story that shouldn't look like a messenger at all, there are
`layout: log` and a style sheet of your own: name it `skin.css` and put
it in `media` or beside the story, and it is used. It can dress the phone
around a hosted story as well. [This example](../testdata/field-notes) is a notebook. All of it
is in [A skin](FORMAT.md#a-skin).

## Check it, and play it elsewhere

- **Check it:** `storyengine check -v gate` lists misspelt lines, missing
  files and passages nobody can reach.
- **Without the waits:** turn *Delays* off in the player's settings.
  `skip delays: on` in the story's settings does so for everyone: take it
  out when you're done.
- **On campfires.ink, with no website or account:** see
  [Publish it on campfires.ink](#publish-it-on-campfiresink).
- **On a website of your own:** see [Put it online](#put-it-online).
- **On Signal, Telegram, Discord or Slack:** put the folder, or a
  zip of it, in the bot's stories folder ([README](../README.md)), run `storyengine reload`, and
  send the bot `/story`.

## Translate it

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

Readers get the story in their own language where it has it, and can change it
under *Language* in the settings without losing their place.

If your story is already out as a web page, give the new language's file the
same title as the first: a reader's place goes by it. The app builder sees to
this by itself.

## Publish it on campfires.ink

Open [campfires.ink/publish](https://campfires.ink/publish/) and drop your
story's folder on it. Make a key file, pick a genre and publish. A link to
send is ready at once, named after the story's title:
`campfires.ink/stories/the-gate`. If another story has that name, a few letters
are added. There is no account.

Whoever opens the link can play the story right there, or download it as a `.zip`
for the campfire engine app on Android or a storyengine bot. If you made
[an Android app](#make-it-an-android-app) of it and published that too, they can
get the app there as well.

The key file is how the page knows the story is yours, so keep it safe and
private: an update or a removal asks for it. An update keeps the link, even
under a new title. The story is also listed under
[Stories](https://campfires.ink/stories/), unless you tick *Unlisted*: then only
people with the link can find it.

To change the title, the tags, *Unlisted* or anything else about how the story is
shown, add your key file on the same page and press *Edit details* beside the
story. Its files and its link stay as they are.

Under *Accept donations* there is room for a link (your page on a donation site, say) or a
wallet's address, and a label that says what it is. The story's page then
shows it under *Support the author*. Check the address twice: money sent to a
wrong one can't be brought back.

## Put it online

Get the player, `index.html`, from *Share it* on
[campfires.ink](https://campfires.ink/#share). It plays stories of your own
and holds nothing for commercial games. Or make it from a copy of
this repo, with [Node](https://nodejs.org):

```sh
node scripts/storyonly.js web/player.html STORY_FOLDER > index.html
```

Zip your story's folder as `story.zip`, and put both files in one folder of
any web host. The page opens on your story, and offers no other. Without a
`story.zip` it asks for a story, as the whole player does.

From Twine with [our story format](../web/README.md#a-story-format-for-twine),
*Build → Publish to File* gives the one page. Put the story's `media` folder
beside it.

## Make it an Android app

Open the [app builder](https://campfires.ink/app/) and drop your story's
folder on it. Give the app a name and an icon, and download it. This happens
in your browser: the story isn't uploaded.

When the app is made, the builder asks whether to publish the story to the web as
well. That is optional. It gives you [a link](#publish-it-on-campfiresink) where
readers can play the story or get this app. Published stories of yours already?
Pick their key file there, and the app joins the story's own link. After that, make
each update in the app builder: one from the publish page has no app, and the
link stops offering it.

With a new app you get a key file. Keep it safe and private: the builder asks
for it to make an update, and there is no other copy. Keep the icon too, and
don't change the story's title or file name, or readers start again after an
update.

To build the app from the code instead, see
[campfire engine for Android](../mobile/README.md).
