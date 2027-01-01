# Supported games

The games storyengine has been tested with, and the versions tested.
Another version of the same game will most likely play too:
`storyengine check` says whether it can be read.

| Game | Android | iPhone | Languages |
|------|---------|--------|-----------|
| Lifeline | v2.3.4 | v2.2 | de, en, es, fr, ja, ko, ru, zh |
| Lifeline: Silent Night | v1.8.4 | v2.1 | de, en, fr, ja, ko, ru, zh |
| Lifeline: Halfway to Infinity | v1.3.2 | v1.0 | de, en, es, fr, it, ja, ru, zh |
| Lifeline: Beside You in Time | v1.2.3 | v1.1.2 | en |
| Lifeline 2: Bloodline | v1.3 | v1.4, v2.0 | de, en, fr, ja, ru, zh (iPhone only) |
| Lifeline: Crisis Line | v1.2, v1.3 | v1.0.0 | de, en, fr, ja, ru, zh |
| Lifeline: Flatline | v1.4 | v1.0.2 | de, en, fr, ja, ru, zh |
| Lifeline: Whiteout | v1.1.0 | v1.0.4 | de, en, es, fr, it, ja, ru, zh |
| Bury Me, My Love | v1.0.27, v2.0.312 | v2.0.320 | de, en, es, fr, it, ja (not v1.0.27) |
| Dead City | v1.7.14, v1.8.4 | v1.7.8, v1.7.12 | de, en, pt, ru |
| Duskwood | v1.10.25 | v1.10.17, v1.10.23 | de, en, es, fr, it, ja, ko, pl, pt, ru |

- **The web player** opens only some of these, and only on some devices:
  see [below](#what-the-web-player-and-app-open).
- **iPhone packages** must be 64-bit. A 32-bit one is refused, such
  as Lifeline v1.10, Lifeline: Silent Night v1.2 and some copies of
  Lifeline 2: Bloodline v1.4.
- **iPhone packages from the App Store** have encrypted code: see
  [below](#support-for-your-own-ios-purchases).
- **Languages** are those in the game itself.

### Support for your own iOS purchases

A package of a game you bought in the App Store has encrypted code.
storyengine decrypts nothing: it reads the rest of the package. Where a game
needs a rule that is only in its code, storyengine contains some helper
metadata. These are documented in full in [GAMES-CAVEATS.md](GAMES-CAVEATS.md).
These versions play as they do from any other copy:

| Game | Version |
|------|---------|
| Lifeline | v2.2 |
| Lifeline: Silent Night | v2.1 |
| Lifeline: Halfway to Infinity | v1.0 |
| Lifeline: Beside You in Time | v1.1.2 |
| Lifeline: Crisis Line | v1.0.0 |
| Lifeline 2: Bloodline | v2.0 |
| Lifeline: Flatline | v1.0.2 |
| Lifeline: Whiteout | v1.0.4 |
| Bury Me, My Love | v2.0.320 (bots only) |
| Dead City | v1.7.8 |
| Duskwood | v1.10.23 |

App Store copies of the other games haven't been tested. Illegitimate/decrypted
copies are refused, unless the game is abandonware on the platform it is
being run on.

### What the web player and app open

We want to do right by the original developers. Any copy of a game is only
opened where it has become difficult to buy or to play, because newer
devices can't run it, its servers have been shut down, or the like. Of a
game still on sale, at most the maker's own package is.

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
| Duskwood | official | no | no |

- **any**: every copy of the game, Android or iPhone package.
- **official**: only its Android package, signed by the game's maker and
  unchanged since.
- **no**: not opened. A copy kept from before doesn't start either.

The Lifeline games are no longer available for purchase on modern
Android; they are for iPhone. The device is the one the player runs on,
not the one the package was made for. A game that isn't listed is opened
nowhere.

### What is left out

| Game | Not in the web player |
|------|------------|
| Duskwood | the levels between chats, a few of the scenes beside them, and the puzzles that are drawn, dragged, timed or searched for in a picture: each is skipped, and the story goes on. The in-app shop, and the music of puzzles and of the scenes beside the chats |
| Dead City | its statistics, adverts and purchases |

What is built in for single games, and how each package's playthroughs
came out, is in [GAMES-CAVEATS.md](GAMES-CAVEATS.md).
