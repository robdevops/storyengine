# Unity chat games

One of the kinds of [game the player opens](README.md).

A chat game made in Unity with IL2CPP whose story is a graph of chat node
components keeps its screens as scenes and prefabs, not in its code, so
the player lays those out and draws them itself. Only the parts of the
package it needs are read from it.

| Read from the package | Used for |
| --- | --- |
| the scenes and prefabs of the chats | the screens: places, layout groups, masks, colours, gradients, shadows, the theme, the scaling to the window |
| sprites, vector ones too, and textures (ETC1 and ETC2, crunched too, EAC, PVRTC, ASTC and plain) | pictures, avatars, icons and the panels' stretching parts |
| the fonts behind its TextMeshPro ones | text, sizes, spacing and line height as each label sets them |
| the texts of I2 Localization | the lines and the screens' labels, in any of its languages |
| the sound clips | the sounds the screens name, ringing, voice messages and calls |
| the videos in its `StreamingAssets` | those the story sends |

- **The story** plays by the rules storyengine has for a chat bot, written again
  in JavaScript: the same lines, answers and endings. Only the times differ in
  kind: storyengine posts one line after another, while here each chat runs at
  its own pace, several at once, with waits as long as the game's. A chat offers
  its answers once nothing more is coming in it. The game goes on while the page
  is closed; the menu can skip a wait longer than 20 seconds.
- **The screens:** the list of chats with what is unread; a chat or
  group, with its header, bubbles, typing, answers, pictures, videos,
  voice messages, texts and links; the note of a new message; a phone or
  video call coming in and going on; a picture, a video or a text in
  full; a person's profile. Their buttons do here what
  they do in the game, found by the names of what they call. The bar's
  button for the reader's own profile opens the player's menu.
- **A person's profile** has their picture and status, first the
  character's own, then the latest the story gave, and what they sent in
  a chat or put there. What the story puts there without a word gives no
  note, and is seen once the profile is open to all; one that isn't, with
  nothing to see, has the game's own notice that it is private. A save
  from before the profiles were filled gets what its chats hold and what
  the story had put there by then. The story of a game kept by such a
  page is read again once from the kept package.
- **Video files** the package lacks, those the app gets later, are downloaded
  an episode at a time, from where the app gets them:
  - Where an episode begins and its videos are missing, the story waits and
    the player asks, with the size the game gives. *Skip the videos* plays the
    episode without; the player's menu then offers them for as long as the
    episode lasts. A save in the middle of an episode is not asked: the menu
    has them.
  - The address is read from the package: its servers' answer first, then its
    own. Only `https` is used, and nothing about the reader is sent. For a game
    kept since before the player could do this, only its own is known till its
    package is opened again.
  - A download cut off goes on from where it was while the page is open.
    After the page was closed, one the story waits for starts again when the
    story is opened; one begun from the menu is offered there again.
  - A web page can read another site only where that site allows it. Where
    the game's doesn't, the player offers the `.zip` as a link for the browser
    to download, and a button to open it then. The Campfires app has no such
    limit.
  - The videos are kept in this browser with the game, until the game is
    deleted from the library.

  By hand: zip the game's `media` folder (laid out as on a phone:
  `media/en/Chapter_2/garden_en.mp4`, a folder for each language and
  `universal` for all) and drop the `.zip` once the game is open. Where a
  video is missing its line says so, and its subtitles are shown.
- **Its sounds** are Vorbis without the tables needed to decode it. The
  player has those the supported games use, made with the free Vorbis
  encoder; any other it finds in Unity's own library, in the package. It
  writes an Ogg file in memory. Where the browser can't play that, or a
  table is missing, subtitles are shown at their pace.
- **Its music** has a switch of its own, *Music*, in the player's menu
  beside that for sounds. It turns off:
  - the game's looping theme, which plays from the opening of the game
    until the first chat is opened, then fades out by the time the game
    gives for it. The game plays it on its start screen, which the player
    leaves out. It waits for the first tap where the browser asks for one;
  - the cue of an episode's end, and any other the game plays by its
    source for music;
  - a loop the game leaves on the line when a call's video has ended: the
    call stays open with it until the reader hangs up.

  All of it pauses while the page is hidden. The sound of a disturbance
  (a glitch) in a chat goes with the other sounds: it is heard once, when
  that chat is on the screen and no call is on. The picture's distortion
  that goes with it is not drawn, and the story doesn't wait for it.
- **Side scenes:** a forum, a found phone, a folder of recordings, a live
  stream with cameras, a sound from afar, a screen to choose things to
  send on, a shared desktop and a page of uploads that a chapter sends
  the reader to are played here too, on the game's own screens, by the
  scene's own graph of lines and answers and the events its things raise.
  - Such a scene opens when the story opens it. If a call is on, the page
    is hidden or more than a minute has passed, a note says so instead.
    The menu's *More of the story* opens each scene the story has shown.
  - The story waits where the game's does, until what is asked for has
    been done there: a login, a thread read to its end, a code, a chat or
    a picture found. *Skip this puzzle*, in the same menu, goes on without
    it. A scene that can't be read is passed as before, and so is
    everything in the player's plain look.
  - Where the reader is in each is kept with the game. A save from before
    these scenes were played goes on from where it was, and what the story
    had sent to them by then is made up for.
  - A phone's own messages are the story's: what is answered on the phone
    is answered in its chat, and the other way round.
  - Waits in a forum's thread run in real time, and go on while the
    scene is closed. A chat on the phone that was left partly read is
    taken up where it was, where the game starts it over. The phone's
    links to shops and websites do nothing, and its picture is not
    distorted.
  - Recordings are heard with their subtitles, and each heard to its end
    goes on with the story. A camera's picture stays till another is
    chosen. A sound from afar is heard over the chat it belongs to, while
    that chat is open.
  - On the screen where things are chosen to send, what was asked for goes
    on with the story and anything else gets the story's own reply, and
    can be tried again.
  - A shared desktop goes on as the reader taps what it asks for, and its
    lines are the chat's too. A page of uploads opens from its link in
    the chat; nothing waits for it.
- **Not played:** the other side scenes and levels, and the puzzles where
  something is drawn, dragged, searched for in a picture or timed. The chat says
  "Mini-game skipped." or "Puzzle skipped." A typed answer is asked for in the
  player's own form.
- **A language** picked in the menu changes the screens, names and what
  comes next; messages already in a chat stay as they came.
- **Notifications** ([how they come](README.md#notifications)) are off until
  turned on in the player's menu. One names who wrote and gives the message, or,
  for a picture and the like, the game's own words for it; an incoming call has
  the caller's name and the game's words for a call. When several come at once
  it is of the last one's chat and sender. Notes that a level was passed, what
  such a level leaves, and the news of a profile or a group give none. A click
  opens the chat; a call that came while the page was hidden waits there, to be
  tapped.
- **The map** is the game's own scene of it, with its camera's height and
  bounds, its places, their marks, and the card each opens. A place is
  there once the story has opened it, with the game's note that it is
  new; the note, the bar's button for the apps and the player's menu
  lead to it. Drag to move, pinch or turn the wheel for a closer look. A
  save from before the page had a map gets the places by what its chats
  hold. Where the story waits for the reader to look at the map, it goes
  on without.
- **The makers' merchandise** has a place of its own on that map, there
  with the first other one, as in the game. The button on its card opens
  their website in a new tab, and only when it is tapped. The address is
  the package's own for the language chosen, and only one of https is
  used; without it the place is left out. The in-app shop, for coins,
  purchases and adverts, stays out.
- **An updated game:** a play saved in another version of the game might
  not fit the new one, so the player asks whether to start again or keep
  playing. If the game can't go on from it, it offers a fresh start; the
  save stays until one is chosen.
- **The code for the next game**, where the package holds what it is made
  from, comes at the story's end in the last chat; a tap copies it. After
  that the player's menu shows it too, with *Copy*.
- **Themes** are picked in the player's menu, by the names the game has
  for them: those of the game's list that are not marked premium and are
  offered in its shop. One changes the colours, pictures and settings of
  the screens as the game's own data says, and is kept with the save.
  Another panel can offer them too: `uniThemes()` lists them,
  `uniSetTheme(id)` picks one, and `uniThemeRow(row)` adds the menu's row.
- A package that lacks one of these screens, or has it in another shape, is
  played in the player's own look for chat stories ([The player](../player.md)),
  with the game's own pictures, sounds and films, as far as they are there.
  Its settings panel also has the game's languages and *Start the story
  again*. Without the theme, the map, the note of a new message or the
  sounds, the game's own screens are used without them.

## Stories with a canvas for each day

A chat game made in Unity whose story is SceneCanvas graphs
is read
and drawn with the same code, with these differences.

- **The screens** are one scene, and it says itself what its parts do: a
  button's events, what is called when a part is turned on, and the
  animators with their clips are read from it and followed. What they
  call in the game's own code is matched by its name: skip a wait, answer,
  go back to the last safe point, see older or later messages, the
  settings (sound, music, language, colour), the credits, start over.
  Its opening picture is shown once each time the page is opened.
- **Time:** waits are as long as the game's and go on while the page is
  closed. The game's own button skips one, as does the player's menu.
- **The player's menu** (a long press, a right click or F2) has the
  language, sound, music, notifications, different files and a reset,
  and, once the story has been to an end, each day and each question so
  far to go back to.
- **Notifications** are off until turned on
  ([Notifications](README.md#notifications)). The player offers them once, at
  the first wait of a minute or more; the switch in its menu changes the answer.
  A choice left waiting for 25 minutes is reminded of in the game's words.
- **Music:** the scene's pieces, one after another, from the first tap.
- **A language** picked changes the whole talk, old messages too.
- **Left out:** adverts, purchases, links to shops and sites, the
  statistics, vibration and the glitch over the picture.
- **A build without these screens** is still played, in a plain look of
  the player's own.
- What the game's code does with some of the parts can't be read from
  the scene, and is a guess: that a colour picked tints the background,
  that the bar of a wait runs down, that the buttons after the credits
  come up when these end.
