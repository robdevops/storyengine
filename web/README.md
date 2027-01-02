# campfires for the browser

campfires is the web player. The Android app, [Campfires](../mobile/README.md), is the same player.
`player.html` is a single file: no server, no network, no libraries. Open it from disk
(`file://`) in a current Chrome, Firefox or Safari.

This page is for whoever runs, builds or changes it. For the rest:

- [What readers can do in it](../docs/campfire/player.md)
- [How to write a chat story](../docs/campfire/first-story.md)
- [The commercial games it opens](../docs/campfire/games/README.md)
- [All the Campfires pages](../docs/campfire/README.md)

## On a web server

On a web server, `robots.txt` belongs in the root folder of the site:
crawlers look for it only there (`https://example.com/robots.txt`), and
it asks them to stay off the whole site. The page itself also asks not
to be indexed, for a copy in a folder of a larger site.

`og.png` is the picture shown when a link to the player is shared: put it
beside `player.html`. Many sites want its full address, which the page
can't know, so have the web server fill it in. In nginx, in the
`location` that serves the player from the site's root:

```nginx
sub_filter 'content="og.png"' 'content="$scheme://$host/og.png"';
```

`robots.txt` lets the sites' preview fetchers in; they don't index.

### Notifications and no connection

On a web server with `https`, put `sw.js` beside the player. It works in the
background, and without it all else works the same.

With `player.webmanifest` and the three `icon-*.png` beside it too, and a
link to them in the page's head, a browser can install the player as a web
app. <https://campfires.ink/play/> is set up so (`scripts/site.js`), for all
of campfires.ink; for another address, change `id`, `start_url` and `scope`.

- **Notifications.** Chrome on Android shows a page's notifications only
  through it.
- **While the player is closed** they come only at <https://campfires.ink/play/>
  and for the stories published there, whose `sw.js` has a server to wake it.
  When the player is hidden or closed, what is to come is kept on the device,
  and the server is given only the browser's push address and the times. Its
  push is empty: the words come from the device. Back in the player, the rest
  is called off. An iPhone or iPad allows this only to a web app on the Home Screen.
  Elsewhere the player has to be
  open, if only in the background.
- **No connection.** With one the page always comes from the server. The copy
  kept in the browser opens when there is none, or when the server takes
  longer than four seconds.
- **Saves.** The player asks the browser not to clear stories and progress
  when it runs short of room, when a story is dropped. Chrome and Safari
  decide without a question; Firefox asks the reader, once. Clearing the
  site's data still deletes them.

### What a story file can't do

A story can come from anyone, so the player takes nothing in one on trust. A
published story is only ever read as a story. A game's package, whose program
runs in the page, is opened from your own files, and asks first. Zips that
unpack to more than they say, passages and values that grow without end and
other traps end in an error, and a story that stopped the player twice isn't
opened by itself again. The pages of campfires.ink and the Android app also run
no script but their own.

A page that opens on its own `story.zip` away from campfires.ink, one made in
Twine and the Android app don't use `sw.js`.

For a site of your own, change these at the top of `player.html`: the
browser tab's icon (`rel="icon"`), the page's name (`<title>`), and the
name, description and picture of a shared link (`og:title`,
`og:description`, `og.png`, 1200 by 630 pixels). The start screen's name
is its `<h1>`. Once a story is open, the tab shows the story's own title.

## The site, campfires.ink

`node scripts/site.js OUT` (Node 22) builds <https://campfires.ink> into the
folder `OUT`: the home page (`site/index.html`), the player for your own stories
(`play/`), the same on the starter story and on Between floors (`starter/` and
`example/`, each with its `story.zip`), and the format for Twine. The `site`
workflow publishes it whenever `main` changes. To look at it: `python3 -m http.server -d OUT`.
With `LIBRARY` set to where the [stories library](../library/README.md) runs, it
gets that library's pages too, as that workflow does.

`write/` is the story editor: `site/write.html`, `write.css` and `write.js`,
with `twee.js`, which reads and writes Twee 3, `translate.js`, which keeps a
translation's words apart from the story's lines, and `shelf.js`, which keeps the
stories in the browser (IndexedDB, `campfires-editor`). Its live preview,
`write/play.html`, is this player with a hook at its end (`preview` in
`site.js`), given the whole story at each change; it keeps the reader's
place, and stores nothing. The publish page and the app builder read a story
from the same shelf when their address ends in `#story=ID`, and write its web
address and keys back there.

`write/page.html` is the player that *Export web page* puts a story in
(`single` in `site.js`, `asPage` in `write.js`): a zip of the story as base64,
in the script element `ownStory`. On a wide screen the phone around the player
gives its frame the page's own text, as the browser keeps a page opened from a file
out of a frame that shows another file. The player itself is packed (deflate,
as base64), and `unpack` in `site.js` writes it into the page when it is
opened, which halves the file.

In the editor, a story of more than 150 passages has only those in and around
view on the page (`fill` in `write.js`), and plain blocks when they are far off.

*Test mode* is how the test readers of a published story tell its author what
they think. It is on for whoever opens the story by a tester link
(`csTester` in `player.html`): `csNote` keeps their notes in the browser and
`csNotesSend` sends them to the stories library, where the editor
(`jotsPanel` in `site/write.js`) makes the links and lists the notes.

## A player for your own stories only

`node scripts/storyonly.js web/player.html > index.html` writes a copy that
plays Twee, chat and ink stories and has no reader of a game's package. With a
`story.zip` beside it on a web server, it opens on that story and offers no
other ([Put it online](../docs/campfire/publishing.md#put-it-online)).
`mobile/build.sh` makes the same cut for an app with a story in it.

The parts cut are marked in `player.html`: from `[GAMES` to `GAMES]`, each
in a comment on a line of its own, and any line ending `// GAMES`. A comment
from `[STORY-ONLY` to `STORY-ONLY]` holds what the cut copy has in their
place. When you add code only a game's package needs, put it between such
marks. The script stops when what is left uses something that was cut.

Every built copy goes through `scripts/strip.js`, which takes out comments and
indentation and changes nothing else. So comment as much as the code needs.

## A story format for Twine

`node scripts/twineformat.js web/player.html > campfire.js` writes the same copy
as a story format, so that Twine itself plays a chat story and colours its
lines. The site has it at `https://campfires.ink/campfire.js`: give
Twine that address under *Twine → Story Formats → Add*. (For a copy of your own,
use a web server that compresses what it sends, as Twine waits two seconds for
it.)

What it does in Twine is in [Twine](../docs/campfire/twine.md).

The format is plain Twine 2, and tells Twine its version (`version` in the
script): raise that when it changes, as Twine lists each version by itself.

## Chat stories

What a reader sees is in [The player](../docs/campfire/player.md), and the lines in
[The chat format](../docs/campfire/chat-format.md). `testdata/between-floors` is a full
example: drop that folder on the page.

**Third party components**, the last line of the settings panel in every
game that opens it, lists what of others' work is in the page. A new one
is one line in `THIRD_PARTY`, with its licence in a block of the page.
Those whose block isn't there (the mobile app's) aren't listed, nor are
fonts that a page with one look was made without.

The looks' fonts are in the page, Latin letters only: Figtree, Bricolage
Grotesque and Inter. [OFL.txt](OFL.txt) has their authors and licence,
and the page carries the same text, so it can be passed on alone.
Other letters use the device's font.

Playing ink stories is a port of ink's own runtime, under the MIT
licence. [Its notice](../internal/ink/LICENSE) is in the page too. A page
made for one story has both only if the story is ink: `noInk` in
`site/oneskin.js` takes out what lies between the `INK-BEGIN` and `INK-END`
marks. `mobile/base.sh`'s ready-made app keeps them, and the app builder
takes them out of an app whose story isn't ink. A story's page in the library
has them only for an ink story (`isInk` in `library/worker.js`). The editor's
preview and the Twine format, which take only Twee, have none. The site's player
keeps them, as any story can be dropped on it.

**In the code**, these parts lie together near the end of the page's script:
`INKPLAY` (ink), `CHATWORDS` (the player's words, one table: a test checks each
language has them all), `CHATS` (the story, no page needed), `PANEL` (the
settings panel, which any game can open with rows of its own), `LOOKS` and
`chatSkinRead`, `skinSheet` (a story's style sheet, made safe), `CHATLOOK` (the
screens, drawn from a small model any game can give) and `CS` (files, time,
saving).

## Commercial games

What to drop, the kinds of game, and how the look of each is read from its own files are
in [Commercial chat games in the player](../docs/campfire/games/README.md).

## Checking the player

The code that runs MonoGame games has tests, in `webnet_test.go` at the top of
the repo: they run it in Node, where there is one, on programs and translations
made up in the test. `webuni_test.go` does the same for Unity chat games: a
made-up build is played by storyengine and by the player, and must give the same
lines and answers; its pictures, layouts and sounds are checked too.
`webdays_test.go` does so for a story with a canvas for each day, and reads an
animation made up in the test. The rest has no automated tests: a change is
checked by hand, in a headless Chromium (Playwright) at a phone's size: each
game is loaded through the file picker, played at the fastest speed with choices
picked at random (a typed answer gets `Alice`) to several choices and, where it
can be reached, to an ending, with no error in the console or the page;
screenshots of the games played before the change are compared with ones taken
after it. Reaching an ending with no error does not show that a branch went the
right way or that a rule read from code was used, so a rule is also checked on
its own: on a made-up story, with Alice and Bob and invented text, where it can
be built (a node graph's conditions, the Twee language), and otherwise by
running the code read from a package on chosen values and comparing what it
gives with what the app's rule gives (a code macro's numbers, a row's colour).
Such checks live outside this folder.
