# The player

**English** · [中文](zh/player.md) · [Français](fr/player.md) · [Deutsch](de/player.md) · [Español](es/player.md) · [日本語](ja/player.md) · [한국어](ko/player.md) · [Русский](ru/player.md)

[campfires.ink/play](https://campfires.ink/play/) plays a chat story in the browser, and
nothing you drop on it is uploaded. The Android app is the same player. This page is
what a reader can do in it. All the pages are in the [index](README.md).

It also opens [some commercial chat games](games/README.md), from your own copy.

## Playing a chat story

- **Files:** a story is one Twee or ink file and its `media` folder
  (pictures, voice messages, music, videos, fonts). Drop the folder, a
  `.zip` of it, or the files themselves. Of a folder,
  media is read from its `media` folder and the folders in it, whatever the case
  of the names, and `skin.css` from either. With several stories the player
  asks which one, and with several languages, which language, once; a page or
  app made with its own story takes the reader's own instead, where it has it.
  *Language* in the settings changes it at any time, the story and the
  player's own words together, and the reader's place is kept.
  Translation files and media can also be dropped later, on
  the story that is open.
- **Slips.** As a story is dropped, a note lists lines that are perhaps
  misspelt, with a suggestion for each, an `[if …]` with no `[end if]`, and a
  story with no line that opens a chat. A web page from Twine or an `.ink`
  file isn't read, and the note says what to export instead. A page or app
  made with its own story shows none of this to its readers.
- **Time is real.** Waits go on while the page is closed, and a reload
  goes on from the same place. There is no button to skip a wait. With
  *Delays* off in the settings, none is over 5 seconds.
  `show countdown: on` in the story shows how long a wait has left, and
  `show time away: on` how long the reader was gone.
- **Answers:** a choice can be tapped or typed in the reader's own words.
  On a keyboard, the key A picks the first, B the second and so on,
  though no letters are shown. Words that fit no single choice are not posted:
  a line only the reader sees asks again.
- **Profiles:** a tap on a picture, in a chat's header or beside a
  message, opens that person's: the picture, the name and the bio the
  story has given them so far (`[profile Alice alice.png: …]`); a group's has its
  members. A tap on the name in the header still lists the chat's people
  and pictures. A picture, a profile's or one sent, opens full screen and
  can be looked at closer: two fingers, a double tap, the wheel, or `+`,
  `-` and the arrow keys. The button at the top left, Escape and the
  device's back button go back a step at a time.
- **Going back** to a checkpoint passed is offered at an ending only. *Start the
  story again*, under the list of chats, goes back to the start at any time.
- **Errors** in a story, for instance a link whose passage is missing,
  are told and are no ending. After an answer, the question can be
  answered again; after a wait, the play stops there, offers the ways
  back an ending has, and tries again on a reload.
- **Reminders** of an open question come at the story's times, 1 and 24
  hours if it gives none, as a line in the chat, and as a notification if
  those are on.
- **Music** fades from one piece to the next, pauses while the page is
  hidden, and starts at the first tap where the browser wants one. After a
  reload, a piece that plays once starts again if it hadn't ended.
- **Sound effects** (`[sound door.mp3]`) play once over the music, up to
  three at a time, as the story gets to them: none is played late, after a
  reload or time away. One that is playing pauses while the page is hidden.
  *Sound* in the settings turns them off. A browser plays none before the
  first tap on the page.
- **Settings** open with the gear over the list of chats, or under it in
  some skins: *Sound* and *Music* (each only in a story that has some),
  *Notifications*, *Message sounds* (only with a `message sound`),
  *Full screen* (only in the mobile app), *Delays*, *Night mode*,
  *Language* (only in a story with several)
  and *Theme* (only in a story that lets readers choose it).
- **Night mode** is *Auto* at first: dark or light as the story's own `mode`
  has it, or else as the device has it. *On* and *Off* keep every story dark or
  light. A story that sets a `mode` and doesn't let readers choose the skin doesn't offer it.
- **A message makes a sound** when it comes, as does its notification, only
  in a story with a `message sound` of its own, until the reader turns
  *Message sounds* off. It is off while *Sound* is; turning it on turns
  *Sound* on as well.
- **Skins:** *Default*, ten themes of our own (*Bubblegum*, *Paper*,
  *Wildflower*, *Night garden*, *Neon*, *Terminal*, *Riot*, *Brick*,
  *Orbit* and *Walnut*), eight inspired by chat apps people know
  (*uMessage*, *Whazzup*, *Bookface*, *InstaSham*, *WeGossip*,
  *Crapchat*, *Telegrim* and *Xitter*), each with a layout and a doodle
  of its own, and the story's own, if its
  settings or a `skin.css` in its folder or `media` make one
  ([A skin](looks.md#a-skin)); a story starts
  with its own. A story can let the reader [choose
  another](looks.md#lock-the-skin): *Theme* is in the settings then, and what they pick is kept. The
  [style sheet](looks.md#a-style-sheet) reaches the chats
  only and loads nothing from elsewhere; with one, the gear is then outside them, at
  the top right.
- **If the story file changes** while it is being played, the play goes on
  from the last place the new file still has.
- **Not played:** `StoryExtras` and `StoryAfterEnd`, and of ink [what isn't
  supported](chat-format.md#files).

**The player's own words** follow the story's language: English, German, French,
Spanish (one for both), Italian, Portuguese, Dutch, Polish, Swedish, Turkish,
Russian, Ukrainian, Japanese, Korean and Chinese; any other gets English. The
start screen, errors in loading a story and notes to its author stay in English.
So do typed answers' little words ("not", "the"): the player knows only the
English ones.

## Notifications

While the page is open but hidden (another tab, or the window minimised), a line
the story delivers after a wait is shown by the browser's notifications, and so
is the reminder of a question left open. Not shown: the reader's own lines, an
ending's row, and, but for the cases below, anything while the page is in view
or closed.

- **In the mobile app** ([mobile/README.md](../../mobile/README.md)) they
  come with the app closed, too, from every kind of story and game, and
  are on until turned off.
- **One at a time.** Once a notification has been shown
  no other is, whatever comes in, until the page has been in view again.
  Reminders are the exception: of a question left open, or after an
  ending, each is shown when due, in place of the one before it.
- **With the page in view** a chat story notifies of a message to another
  chat than the open one, if its balloon goes away without a click. It
  stays until that chat is opened.
- **A tap** brings the page up, and in a chat story opens the message's
  chat.
- The title is who speaks (for a group its name, with the speaker's
  before the text), else the story's title, and the text is the line
  without its marks. It is silent in a chat story without a `message
  sound`, and wherever *Message sounds* is off in the settings, as it is at
  first in a story that isn't a chat.
- **On from the start**, and kept per story. At your first tap in a story the
  browser asks for its permission. Refused, or with no notifications in the
  browser, the settings say so and the story goes on. Turn them off with
  *Notifications* in the settings.
- Once allowed, turning them on shows one at once, to try them. If the
  browser refuses to show one, a toast gives its reason.
- A phone pauses a page soon after another app is opened (Android 14 and
  later can do so after 10 seconds), and a paused page notifies of nothing. In a
  chat story a toast says so when the reader is back. The mobile app
  isn't affected: it hands its notifications to the phone ahead of time.
- **With the page closed** they still come at campfires.ink, in Chrome on Android and in
  most browsers on a computer: the site wakes the browser at the right time, and isn't
  told the story or the words. A page kept elsewhere shows none: waits keep counting,
  and the lines are there when it is opened again. A hidden tab's timers are slowed by
  the browser, so one can come late. There are no buttons to answer from one.
- **Chrome on Android** shows a page's notifications only through a service worker: on a
  site of your own, put [`sw.js`](../../web/README.md#notifications-and-no-connection)
  beside the player.

## As a web app

A web app has an icon of its own, opens without the browser's bars, and works without a
connection once a story is there. Get one with *Install web app* on a story's page (not
in Firefox on a computer).

- **On Android and computers** it is Campfires, one app for all stories. On Android,
  links to stories on campfires.ink then open in it.
- Both the web app and the Campfires Android app can open links. In the Android app,
  *Open campfires.ink links* in a story's settings turns that off or on (from Android
  12).
- **On an iPhone or iPad**, and in Safari on a Mac, each story is a web app of its own,
  with its picture as the icon. Safari lets no page install it: tap *Share*, then *Add
  to Home Screen* (on a Mac *File*, then *Add to Dock*). On an iPhone or iPad
  notifications come only there, from iOS 16.4 on; a page in Safari has none. Links
  always open in the browser.
- **Your place doesn't move along.** What you played in the browser stays there, and the
  web app starts the story from the beginning.

## My library

The start screen has four tabs:

- *You* has every story you have opened, the last one first.
- *Top* has the stories on campfires.ink whose endings are reached most. Endings that
  come early don't count. For this the player tells the library which story it was and
  how many choices were made, and nothing else.
- *New* has the latest ones. With no connection, both say so and offer *Retry*; pulling
  the list down loads it again.
- *Import* opens your own files, or a story from its link.

*My library*, under the list of chats and in a game's menu, lists every story
you have opened, the last one first. Tap one to go on where you left it. *Open…* under *Import*
picks the files of another; dropping them on the screen works too.

- Each story's files stay in this browser, or in the app, until you delete it
  with the bin beside it. Your place in it is kept even then.
- An orange dot marks a story with messages that came while another was open.
  In the app, only the story you looked at last sends notifications. The others
  send none, and show what is new when you open them.
- A story played from its link on campfires.ink is listed too, in the browser as
  in the app. In the browser it opens at its link and has no orange dot, and the
  bin takes only the entry away.
- A page or app made for one story has no library.

## Limits

- Progress lives in this browser only. On `file://`, some browsers share storage between
  all local files, and Safari might refuse to keep the dropped files: drop them again on
  each visit then.
- Audio starts after the first tap or key press if the browser blocks autoplay.
- With a story open in two tabs, the one opened last keeps the progress.
