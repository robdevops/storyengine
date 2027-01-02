# Looks

**English** · [中文](zh/looks.md) · [Français](fr/looks.md) · [Deutsch](de/looks.md) · [Español](es/looks.md) · [日本語](ja/looks.md) · [한국어](ko/looks.md) · [Русский](ru/looks.md)

How a story can look in the [player](player.md), on the web and in the Android app:
[a skin](#a-skin) to start from, colours and sounds of its own, and for more than that
[a style sheet](#a-style-sheet). All the pages are in the [index](README.md).

## A skin

These settings, in `StorySettings` or as tags that open an ink file, give
the story a look of its own in the
[player](player.md). Every one is optional:

```
skin: default
skin name: Greenhouse
light background: e6ecd9
light mine: 3c6b2f
dark background: 12190f
dark mine: 477d38
bubbles: soft
text font: hand.woff2
message sound: tap.mp3
```

| Setting | What it is |
|---|---|
| `skin` | The skin the story starts with: `default`, `bubblegum`, `paper`, `wildflower`, `nightgarden`, `neon`, `terminal`, `riot`, `brick`, `orbit`, `walnut`, `umessage`, `whazzup`, `bookface`, `instasham`, `wegossip`, `crapchat`, `telegrim` or `xitter`. Any other name is the default one |
| `lock skin` | `off`: the reader can choose another skin, and an app or page made of the story holds them all; otherwise neither ([Lock the skin](#lock-the-skin)) |
| `mode` | How the story looks while the reader's *Night mode* is on *Auto*, as it is at first. `light` or `dark`: always so. Without this setting it follows the reader's device |
| `skin name` | Makes it the story's own, listed by this name beside those. The settings below do so too, by the story's title if it has no such name. It is `skin` with their changes |
| `light NAME`, `dark NAME` | One of the colours below, for light or dark mode: `rgb` or `rrggbb`, with no `#`, which begins a tag in ink |
| `bubbles`, `pictures` | The corners of the messages and of profile pictures: `round`, `soft` or `square` |
| `text font`, `title font` | WOFF2, WOFF, TTF or OTF, up to 2 MB |
| `message sound`, `sent sound`, `choice sound` | For a message that comes, one that is sent, and choices that appear: MP3, up to 2 MB. With a `message sound`, the reader's *Message sounds* setting starts on: messages and notifications are heard. Without one there is no such setting, and they are silent |
| `layout` | `log`: one column of text in place of a list of chats, with no header, and the choices under it. The messages of all chats are in it, in order, so it suits a story with one chat |

The colours: `background`, `panel`, `text`, `muted` (small text), `line`,
`button`, `bubble` and `bubble text` (others' messages), `mine` and
`mine text` (the reader's), `accent` and `accent text` (buttons, marks to
notice), `active` (links, who is online), `wait` and `wait text` (a
wait's card).

Fonts and sounds are read from `media` only. A setting that can't be is
left out, with a note on opening the story, and `storyengine check` says
so. The reader sees the story in this skin, unless it lets them [choose
another](#lock-the-skin). People's
pictures are in [`[profile …]` lines](chat-format.md#messages-and-bracket-lines).

## Lock the skin

A story keeps the skin it starts with: the player's settings have no
*Theme*, and a skin the reader picked before isn't used. That goes for the
story's own colours and `skin.css` too, as those go on top of `skin`, and
for the `mode` if there is one: the settings then have no *Night mode*
either. `lock skin: off` lets the reader choose. In the editor, that is
*Readers can choose the theme (larger files)*, under *Theme*.

```
skin: neon
lock skin: off
```

A link that ends in `?look=neon` still opens a hosted story in that
skin; `lock skin: on` stops that too.

An Android app of a story, made on the site or with
[`mobile/build.sh`](../../mobile/README.md), a web page exported from
the editor, and a page made with
`node scripts/storyonly.js web/player.html STORY_FOLDER` hold only the
story's own skin, which takes about a quarter off the player's page, or all
of them with `lock skin: off`. With several languages, each file must have
the same `skin`, or all stay. A page Twine publishes and one in the stories
library always hold them all, but show only the story's own.

## A style sheet

A file named `skin.css`, up to 256 KB, in `media` or beside the story, gives the
story a skin of its own with that style sheet, so that it can look nothing like
a messenger. No setting names it: it is used if it is there, the one in `media`
if both are, by every story in the folder. [An
example](../../testdata/field-notes) is a page of a notebook. It goes on top of
`skin`; a skin the reader picks instead is shown without it. The pictures and
fonts it uses are in `media`. Without a `skin.css`, a Twee passage tagged
`stylesheet`, where Twine keeps its own, is used. Its rules in `@media
(prefers-color-scheme: dark)` go by the reader's *Night mode* and the story's
`mode`.

These classes are the parts it can style, and will stay. Tags and
attributes work too, but only the ones here are sure to stay:

| Class | What it is |
|---|---|
| `.story` | The whole screen |
| `.chats`, `.chat-row` | The list of chats, and one of them |
| `.title`, `.search`, `.buttons` | Over the list: the story's title, the field to search in, and the buttons for the chats, the search and the settings |
| `.filters` | The buttons for all chats, the unread ones and the groups, with four chats or more |
| `.people` | A row of faces, each opening its chat, with five chats or more |
| `.chat`, `.header` | The open chat, and its top line with the name |
| `.scroll`, `.messages` | What scrolls in the chat, and the column of messages in it |
| `.turn`, `.turn-body` | Messages in a row by one person, with the picture; and without it |
| `.message` | A message, or a line of the story's: `data-from` is `me`, `other` or `notice`, `data-name` who sent it, and `data-kind` one of `say`, `picture`, `video`, `voice`, `location`, `typing`, `status`, `gap` |
| `.name`, `.photo` | The sender's name, and a picture or video, in a message. The name is there in every chat, also over the reader's own messages, but is shown only for the others in a group |
| `.sent` | A word under the reader's last message |
| `.intro` | A card that opens a chat: the face, the name and the bio |
| `.face` | A profile picture, anywhere |
| `.typing` | The dots of someone typing |
| `.choices`, `.question` | What is under the messages, and the heading at the ending |
| `.choice` | A choice |
| `.answer` | The field for a typed answer. Where a story has `[ask …]`, keep it in sight |
| `.wait` | The card of a wait |
| `.ending` | The buttons after an ending |
| `.profile`, `.profile-photo`, `.bio` | A profile's page, its picture and its words |

Not every skin shows `.search`, `.filters`, `.people`, `.name`, `.sent`
and `.intro`: `display: block` or `flex` brings one out, `none`
puts it away. The skins themselves are style sheets of this kind, one
block each in [the player](../../web/player.html), and examples to start
from; they use the page's own names for the parts.

On a computer or a tablet, a story hosted on campfires.ink, as in its
stories library, is shown in a phone. These classes are parts of it, for
rules of their own, and nothing else in the player uses them:

| Class | What it is |
|---|---|
| `.phone` | The phone. `--pt`, `--pr`, `--pb` and `--pl` are how far its case reaches past the screen at the top, right, bottom and left, `--case` and `--glass` the corners of the case and of the screen, and `--wide` and `--tall` the screen's size at most (320 to 440 pixels wide) |
| `.phone-case` | What is drawn of the case, under the screen. `::before` and `::after` can add to it |
| `.phone-screen` | The edge of the screen |
| `.phone-room` | What is behind the phone |

They can't hide or cover the screen. On a phone there is only the
screen. The phone starts as that of the `skin` it goes on top of. These
skins have one of their own:

| Skin | Its phone |
|---|---|
| `bubblegum` | A pink flip phone with jelly keys and a charm |
| `paper` | One leaf of white ceramic: the plainest |
| `wildflower` | Porcelain painted with poppies, cornflowers and daisies |
| `nightgarden` | Black lacquer with gold peonies, under a big moon |
| `neon` | An eighties player with grips and a strap; palms and a grid by night |
| `terminal` | A beige computer terminal: amber by day, green by night |
| `riot` | Punk: chipped paint, tape, studs and torn posters |
| `brick` | A nineties phone with an antenna, keys and a one-colour screen |
| `orbit` | A sheet of glass on a titanium spine, above a planet |
| `walnut` | A seventies hi-fi in walnut, with a dial and two meters |

The other nine have a slim phone in their colours, in front of a scene
out of focus. With one of these, a story with colours or a style sheet
of its own has a plain dark phone instead:

| Skin | Behind its phone |
|---|---|
| `default` | A campsite by a lake; at night the fire burns |
| `umessage` | A tidy desk by a window, with an iced coffee and a big plant |
| `whazzup` | A family kitchen with tea, fruit and drawings on the fridge |
| `bookface` | A living room with a cat asleep in the armchair |
| `instasham` | A corner staged for photos, and the mess beside it |
| `wegossip` | A tea table above a Chinese city, with watermelon |
| `crapchat` | A teenager's room, with the skin's logo as a plush toy |
| `telegrim` | An attic desk above snowy roofs, with paper planes |
| `xitter` | A newsroom desk, with the skin's bird as a plush toy |

The colours are there as `var(--background)`, `var(--bubble-text)` and so
on, with a `-` for each space. Over a skin other than `default`, some
rules need `!important`. A rule can be for the classes above, in `@media` or
`@supports` or in neither, and `@keyframes` and `@font-face` work; a rule
inside another rule doesn't. A file is named as in
`url(stars.png)`: a picture, or a font for `@font-face`.

Everything else is left out, with a note on opening the story: `@import`,
web addresses, `data:`, `image-set()`, and classes and ids that aren't
above. Anyone can write a story file, so its style sheet can't contact
another computer, which would learn of the reader, nor change or cover
what isn't the story's: the settings always stay in reach, in the top
right corner.

## A theme file

*Export theme* in [the editor](https://campfires.ink/write/) makes a zip that
gives another story the same look, and *Import theme* reads one:

- `theme.txt`: the settings of [a skin](#a-skin) that the story has, a line
  each, `name: value`.
- `skin.css`: its style sheet, if it has one.
- The fonts, sounds and pictures these name.

Only the editor reads it. For a story made without the editor, copy the lines of
`theme.txt` into `StorySettings` and the other files into `media`.
