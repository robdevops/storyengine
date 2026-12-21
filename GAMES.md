# Games

## Game-specific data in the code

storyengine works out almost everything from a game's own package. A few
facts a package doesn't hold are built into the code instead. Each one
is listed here, so that all of the game-specific data is in one place.
This file and `series.go` are the only files that may name a game
(`scripts/textguard.py`).

### Release dates and headings (`series.go`, `knownGames`)

The story list groups games under a heading and sorts them by release
date. Neither is in the packages.

| Game | Heading | Released |
|------|---------|----------|
| Lifeline | Taylor's storyline | 2015-04-20 |
| Lifeline: Silent Night | Taylor's storyline | 2015-12-05 |
| Lifeline: Halfway to Infinity | Taylor's storyline | 2016-12-07 |
| Lifeline: Beside You in Time | Taylor's storyline | 2022-06-13 |
| Lifeline 2: Bloodline | Green series | 2015-09-22 |
| Lifeline: Crisis Line | Green series | 2016-08-01 |
| Lifeline: Flatline | Green series | 2016-10-20 |
| Lifeline: Whiteout | Other | 2016-05-09 |

A game is matched by the id its package gives it or by its English title.

### Speaker marks for pictures (`story/marks.go`, `pictureMarks`)

In a chat, each speaker's lines start with a mark. When a speaker's
picture file has no initials in its name, a known picture gets an emoji
like the picture. The picture is matched by the SHA-256 of its file, as
the package holds it.

| Game | Picture | Mark |
|------|---------|------|
| Lifeline: Crisis Line | a bird | 🐦 |
| Lifeline: Crisis Line | a robot (the app's service) | 🤖 |
| Lifeline: Crisis Line | a green silhouette | 👤 |
| Lifeline: Crisis Line | a blue silhouette | ❓ |

A speaker whose picture isn't in the table is marked by their style id.
