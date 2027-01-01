# storyengine

Two things for people who like stories told as chats:

- **Campfires** is for writing one and giving it to readers: an editor, a
  web player, an Android app and a library to publish in.
- **storyengine** is a program for a chat bot. It plays stories, and chat games
  you own, in Signal, Telegram, Discord and Slack.

They read the same chat stories, and each works without the other. Pick one
below: from there on, its pages are about it alone.

## Campfires: write and play chat stories

Start at **[campfires.ink/write](https://campfires.ink/write/)**, the editor: a
map of the story, and a phone beside it that plays what you write. It runs in
the browser, with nothing to install and no account.

1. Write: follow [Your first story in ten minutes](docs/campfire/first-story.md).
2. Publish: get a link to send from
   [campfires.ink/publish](https://campfires.ink/publish/), or make [a web page
   or an Android app](docs/campfire/publishing.md) of your story.
3. Play: your readers need only the link. A story in a file opens in
   [the player](https://campfires.ink/play/).

Stories made in [Twine](docs/campfire/twine.md) and in
[ink](docs/campfire/first-story.md#in-ink) work too. The player and the Android
app also open some commercial [chat games](docs/campfire/games/README.md), from
your own copy of the game: [GAMES.md](GAMES.md) lists those tested.

**[All the Campfires pages](docs/campfire/README.md)**: the chat format, looks,
translations, the player, the Android app and the code behind the site.

## storyengine for chat bots

An add-on for [signalbot](https://github.com/robdevops/signalbot). A story
arrives in a DM with the bot a line at a time, with real pauses between lines,
some of them hours long. When it reaches a choice, the reader picks what happens
next, with a button, a letter or their own words.

It plays stories you write, and the story files of chat games from your own copy
of each.

1. Set it up: [the quick way is one command](docs/bots/setup.md).
2. Add stories: [your own](docs/bots/stories-folder.md), or [a game's
   package](docs/bots/game-packages.md). [GAMES.md](GAMES.md) lists the games
   tested, and [GAMES-CAVEATS.md](GAMES-CAVEATS.md) what is built in for single
   ones.
3. Play: send the bot `/story`. See [what else to send](docs/bots/playing.md).

**[All the bot pages](docs/bots/README.md)**: settings, how a story plays, game
packages and their formats, fix files, slim copies, checking, and the protocol.

## About the project

This is a preservation project too: it keeps interactive stories playable after
their apps, servers and phones are gone. It also aims to honour the original
writers, artists, musicians and developers, who deserve full credit for their
work.

storyengine is a clean-slate interpreter for chat games' story files: written
from scratch, not derived from proprietary or copyrighted code. The one
exception is the part for stories in [ink](https://www.inklestudios.com/ink/), a port of
inkle's own open source runtime, used under
[its MIT licence](internal/ink/LICENSE). None of the games' copyrighted material
is included, whether code, text, pictures or sound. The original game is needed,
and played from your own copy. If it is still on sale, please buy it and support
its makers.

Playing a game this way has benefits of its own:

- **Bug fixes:** mistakes the original was left with, like broken story paths
  and wrong text, can be corrected as it is played, without changing your copy.
- **Compatibility:** it keeps games playable on platforms their developers
  abandoned, in a chat app, in a web browser or on Android.

## The `storyengine` program

One program runs the bot's add-on and checks stories, so authors have a use for
it too. The nightly build of `main`, untested, is for Linux on amd64 and arm64:

```
curl -fsSLO https://github.com/robdevops/storyengine/releases/download/nightly/storyengine-addon-linux-amd64.tar.gz
curl -fsSLO https://github.com/robdevops/storyengine/releases/download/nightly/SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
tar -xzf storyengine-addon-linux-amd64.tar.gz
storyengine-addon-linux-amd64/storyengine check -v mystory_en.twee
```

To build it from the source, with Go 1.27 or newer:

```
git clone https://github.com/robdevops/storyengine.git
cd storyengine
CGO_ENABLED=0 go build -ldflags='-s -w' .
```

`storyengine help` lists its commands.

## Contributing

- [Issues](https://github.com/robdevops/storyengine/issues) are for bugs and
  ideas. Quote no text from a commercial game there.
- [CLAUDE.md](CLAUDE.md) has the rules for work on the code: no text from
  private stories, no files from a game, and what to check after a change.
- `go vet ./...` and `go test ./...` run the tests. Those of the web player and
  the editor need Node, and a Chromium for the parts drawn in a browser.
- The story code is `story/` and `internal/`, the bot's the Go files at the top.
  The web player is in `web/`, the site and its editor in `site/`, the Android
  app in `mobile/` and the stories library in `library/`.

## Licence

[LICENSE](LICENSE) covers the project. The ink runtime has
[its own](internal/ink/LICENSE), and so have [the web player's fonts](web/OFL.txt).
