# What is built in for the chat bots

storyengine works out almost everything from a game's own package. These are
the facts in its code that only the chat bots use, with the files that hold
them. The games aren't named here: only [GAMES.md](../../GAMES.md),
[GAMES-CAVEATS.md](../../GAMES-CAVEATS.md) and `series.go` do that, and
GAMES-CAVEATS.md has what the web player and the app use too. All the bot
pages are in the [index](README.md).

## Speaker marks for pictures (`story/marks.go`, `pictureMarks`)

In a chat, each speaker's lines start with a mark. When a speaker's picture
file has no initials in its name, a known picture gets an emoji like the
picture. The picture is matched by the SHA-256 of its file, as the package
holds it, or, in an iPhone package, whose asset catalog holds no file of it, of
its pixels. The iPhone app's code doesn't say which speaker is the app's
service, so there the one marked 🤖 is taken for it (`serviceMark`).

One [waypoints game](formats/waypoints.md) has pictures in the table:

| Picture | Mark |
|---------|------|
| a bird | 🐦 |
| a robot (the app's service) | 🤖 |
| a silhouette in green | 👤 |
| a blue silhouette | ❓ |

A speaker whose picture isn't in the table is marked by their style id.

## Signal sticker pack (`stickerpacks.json`)

On Signal, the five seals of one game are sent as stickers from a pack found
there. The code holds the pack's id and key and a hash of each seal, not the
pictures ([Stickers](pictures-and-maps.md#stickers)).

Pack: <https://signal.art/addstickers/#pack_id=c172f13021886fd9f45a2ddb27fcc00a&pack_key=53943cf73d983c8a317647f0463d2bf63dcb2d41c7e09d593653b2d2ed31734b>

## Unity chat games (`internal/nodechat`)

The episodes, chats, characters, lines, waits, choices, puzzles, pictures and
ten languages of a [Unity chat game](formats/unity-chat-nodes.md) are read from
its package, by the classes of its story kit and its localization terms. A few
small facts are in the code:

- `say.go`: `oddSprites`, the emoji of the few emoji pictures whose names
  aren't their emoji's code; `womanFlag`, the flag by which a line picks its
  form for a woman; and `skipped`, the classes of the puzzles passed rather
  than played.
- `spotwords.go`: storyengine's own names, in the ten languages, for 27 things
  to look at in pictures, each by the one word its graph has for it. They are
  drawn on the pictures too, where its scenes have the things; Korean and
  Japanese ones with the package's own fonts.
- `sounds.go`: storyengine's own descriptions, in the ten languages, of six
  sounds without words that one of its scenes plays, each found by a hash of
  its clip's name.

Most of its videos are not in the package: the game downloads them later. The
bot downloads each chapter's as a play reaches it, from the address the package
holds, unless `STORY_MEDIA` is off, or posts them from a copy of the app's
`media` folder put beside the package, by the names the package gives them. Its
voice messages are posted as Ogg Vorbis, with their subtitles.

## Computer games of notes and drafts: nothing

No game-specific data is in the code for the [Unity game](formats/unity.md) whose
partner types and strikes out drafts. Its chapters, their titles, the partner's
lines and waits, the player's typed replies, the choices, the notes, the icons
and their pictures, where its names and icon are saved, and the most a typed
name keeps (the character limit its scenes' NGUI input fields hold) are all
read from its package, by the shape of its code and scenes. The 4 s pause after
each draft and each strike is storyengine's own pacing, not the game's.
