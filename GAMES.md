# Supported games

The games storyengine has been tested with, and the versions tested.
Another version of the same game will most likely play too:
`storyengine check` says whether it can be read.

| Game | Android | iPhone | Computer | Languages | Web player |
|------|---------|--------|----------|-----------|:----------:|
| Lifeline | v2.3.4 | v2.2 | | de, en, es, fr, ja, ko, ru, zh | yes |
| Lifeline: Silent Night | v1.8.4 | v2.1 | | de, en, fr, ja, ko, ru, zh | yes |
| Lifeline: Halfway to Infinity | v1.3.2 | v1.0 | | de, en, es, fr, it, ja, ru, zh | yes |
| Lifeline: Beside You in Time | v1.2.3 | v1.1.2 | | en | yes |
| Lifeline 2: Bloodline | v1.3 | v1.4, v2.0 | | de, en, fr, ja, ru, zh (iPhone only) | yes |
| Lifeline: Crisis Line | v1.2, v1.3 | v1.0.0 | | de, en, fr, ja, ru, zh | yes |
| Lifeline: Flatline | v1.4 | v1.0.2 | | de, en, fr, ja, ru, zh | yes |
| Lifeline: Whiteout | v1.1.0 | v1.0.4 | | de, en, es, fr, it, ja, ru, zh | yes |
| Bury Me, My Love | v1.0.27, v2.0.312 | | | de, en, es, fr, it, ja (v2.0.312 only) | yes |
| Dead City | v1.7.14, v1.8.4 | v1.7.12 | | de, en, pt, ru | yes |
| Duskwood | v1.10.25 | v1.10.17 | | de, en, es, fr, it, ja, ko, pl, pt, ru | yes |
| Emily is Away | | | macOS | en | no |

- **The web player and the Android app** open only some of these, and
  only on some devices: see [below](#what-the-web-player-and-app-open).
  The bots open any package.
- **iPhone packages** must be 64-bit. A 32-bit one is refused, such
  as Lifeline v1.10, Lifeline: Silent Night v1.2 and some copies of
  Lifeline 2: Bloodline v1.4.
- **iPhone packages from the App Store** have encrypted code: see
  [below](#support-for-your-own-ios-purchases).
- **Languages** are those in the game itself.

### Support for your own iOS purchases

A package of a game you bought in the App Store has encrypted code.
storyengine decrypts nothing: it reads the rest of the package. Where a game
needs a rule that is only in its code, storyengine has it built in. These
versions play as they do from any other copy:

| Game | Version |
|------|---------|
| Lifeline | v2.2 |
| Lifeline: Silent Night | v2.1 |
| Lifeline: Halfway to Infinity | v1.0 |

App Store copies of the other games haven't been tested.

### What the web player and app open

| Game | Android | iPhone and iPad | Computer |
|------|---------|-----------------|----------|
| Lifeline | any | no | no |
| Lifeline: Silent Night | any | no | no |
| Lifeline: Halfway to Infinity | any | no | no |
| Lifeline: Beside You in Time | any | no | no |
| Lifeline 2: Bloodline | any | no | no |
| Lifeline: Crisis Line | any | no | no |
| Lifeline: Flatline | any | no | no |
| Lifeline: Whiteout | any | no | no |
| Bury Me, My Love | no | no | no |
| Dead City | no | no | no |
| Duskwood | no | no | no |

- **any**: every copy of the game, Android or iPhone package.
- **official**: only its Android package, signed by the game's maker and
  unchanged since.
- **no**: not opened. A copy kept from before doesn't start either.

The Lifeline games are no longer sold for Android; they are for iPhone.
The device is the one the player runs on, not the one the package was
made for. A game that isn't listed is opened nowhere. The player has the
same list, `ALLOWED` in `web/player.html`: change both together.

### What is left out

| Game | Not played |
|------|------------|
| Duskwood | the levels between chats, and the puzzles that are drawn, dragged, timed or searched for in a picture: each is skipped, and the story goes on. Those answered by typing or by a choice are played. The web player plays most of the scenes beside the chats too |
| Dead City | its statistics and contact panels |
| Emily is Away | the side buddies, the clock, achievements, profiles and hints; it plays only in a chat that can edit posts and strike words out |
| All, in a chat | music; the web player plays it |

What is built in for single games, and how each package's playthroughs
came out, is in [GAMES-CAVEATS.md](GAMES-CAVEATS.md).
