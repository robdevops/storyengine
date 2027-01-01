# Campfires as an app

The web player as an Android app, with one story in it, and [for iPhone and
iPad](#iphone-and-ipad) as an Xcode project. It opens on that
story; built without one, it opens on the player's file picker.

All the Campfires pages are in the [index](../docs/campfire/README.md).

The easy way to an app of your own is the [app builder](https://campfires.ink/app/):
it makes one from your story in the browser, with nothing to install. What
follows is for building it from the code.

## Build for Android

It needs Linux, Node 22, a JDK 21 and the Android SDK (platform 36), with
`ANDROID_HOME` set to the SDK's folder.

```sh
mobile/build.sh STORY_FOLDER
```

This makes `mobile/build/campfire-engine.apk`, a test build to copy to a phone
(Android 8 or later) and open there. `STORY_FOLDER` holds a chat story as in
[Your first story](../docs/campfire/first-story.md): its `.twee` or ink `.json`,
its translations and its `media` folder. The story starts in the phone's
language where it has it. Without a folder the app gets the example story, and
with `-` none. The app without a story also has a place for the address of
[fan translations](../docs/campfire/games/README.md#fan-translations) of games.

An app with a story in it leaves out what the player has for commercial games:
the readers of their packages, their looks and the words about them. The other
skins are left out too, unless the story [lets readers choose
one](../docs/campfire/looks.md#lock-the-skin). `ALL_GAMES=1 mobile/build.sh STORY_FOLDER` keeps it all. An
app built with `-` always has it all, as it opens any game.

**Icon:** an `icon.png` in the `media` folder, or beside the story, becomes
the app's icon and its opening screen, in place of the campfire. Make it
square, 512 by 512 pixels, and keep what matters off the corners: phones cut
it to a circle or a rounded square.

**Name and id:** for an app of your own, give it both:

```sh
APP_NAME="Between floors" APP_ID=com.example.betweenfloors mobile/build.sh STORY_FOLDER
```

The id is how a phone tells apps apart: with one of its own, your app can be
installed beside others made with this engine. Base it on a web address you
own, turned round, and never change it: a new id is a new app, without the
old one's saves.

**The rest** is changed in the files under `android/res/`:

- the small white notification icon: `drawable/flame.xml`
- the opening screen's background, and the notifications' colour:
  `night` and `ember` in `values/app.xml`

A new build installs over the old one and keeps the saves only if both are
signed with the same key. A test build is signed with the key of the
computer it was made on (`~/.android/debug.keystore`); to change to a build
with another key, uninstall the app first, which deletes its saves.

### Every night

The `nightly` workflow builds main's app each night and puts it on [its own
nightly
release](https://github.com/robdevops/storyengine/releases/tag/nightly-android):
`campfire-engine.apk` opens on the file picker, and
`campfire-engine-example.apk` on the example story. Both are the same app to the
phone, so each installs over the other. They are signed with one lasting key, so
every build installs over the last. It needs two secrets in the repo:

- `ANDROID_KEYSTORE`: a PKCS12 keystore holding one key, as base64
- `ANDROID_KEYSTORE_PASSWORD`: its password

### The app builder's base

`mobile/base.sh` builds `mobile/base.apk`, and `mobile/base.aab`, the same
as an app bundle for Google Play, which the app builder
([`site/app.html`](../site/app.html)) starts from. The browser puts the
author's story, name, icon and id into it, and signs it with a key made there
for that author ([`site/apk.js`](../site/apk.js)). The base is unsigned and
has neither our app's id nor our key. The `site` workflow puts it on the site, and
builds it again only when a file it is made from has changed.

## What the app adds

- **Saves** of chat stories are kept in the app's own storage as well as the
  page's, and are put back if the phone clears the page's. The large saves of
  Unity and MonoGame games and the like stay in the page's storage only.
- **Notifications** come with the app closed, too, from chat stories and
  [commercial games](../docs/campfire/games/README.md) alike. When you leave the
  app, the player works out what comes next and the phone keeps it: the next
  message, once, and then no more until the app has been opened again, but for
  the reminders the story or game has of its own (of a waiting question, or
  after an ending). There is never more than one: each takes the place of the
  one before. Only the story viewed last sends any. A tap opens
  the story and its chat. Beside the words is the story's picture, the one it
  has in the library: a published story's thumbnail, a game's own icon, or a
  face of a chat story's. An app made for one story shows only its own icon. They are on
  until turned off, in the settings panel or the player's menu, and make no
  sound until *Message sounds* is turned on there (a story with a `message
  sound` starts with it on).
- **Full screen**, a switch in the settings panel or the player's menu, hides
  the phone's status bar. It is off at first; with it on, a swipe down from
  the top shows the bar for a moment.
- **Update app** comes last in the settings panel or the player's menu when
  the nightly release has a newer build than the phone. It opens the
  phone's browser, which downloads the app to install over the old one; your
  saves stay. To know, the app asks GitHub for that release's build number when
  it opens, comes back to the screen or shows its settings, at most every ten
  minutes, and sends nothing else. An app with an id of its own never asks. Over
  a test build you made yourself, the download can't install: it has another key.
- **Links to published stories**, `campfires.ink/stories/ID` and
  `stories.campfires.ink/ID/`, open in the app: it downloads the story and
  starts it. The app with our id and key does this by itself, as the two sites
  vouch for it ([`site/assetlinks.json`](../site/assetlinks.json)). A build of
  your own with that id has another key: allow the links in the phone's settings
  for the app, under *Open by default*. An app with an id of its own leaves the
  links alone.
- **The back button** closes what is on top (a question, a picture, the menu,
  the start screen) or goes back a step, in a game too, and with nothing open
  leaves the app open behind the others.

`app.js` is the page's side of these, and `android/` the app's own files. The
rest of the Android project is made anew by each build, in `build/`.

Notifications come at the story's time or up to about an hour later, never before:
the phone picks the moment, to save its battery. Exact ones would need a
permission that stores allow only for clocks and calendars.

## iPhone and iPad

```sh
mobile/ios.sh STORY_FOLDER
```

This makes an Xcode project, `mobile/build/ios/App/App.xcodeproj`. It needs a
Mac with Xcode, Node 22 and a JDK. The folder, `APP_NAME`, `APP_ID`,
`ALL_GAMES` and `icon.png` are as above; an icon without see-through parts is
best, as iOS has none. For your own iPhone, open the project in Xcode,
choose your team under *Signing & Capabilities* and press *Run*. With a free
Apple account it opens for 7 days, and the App Store needs a paid one.

What is different from Android:

- **Notifications** come at the story's time to the second. Those that come
  while the app is closed stay in one group, as an iPhone lets no app replace
  one while it is closed. The icon at their left is always the app's, so the
  story's picture is at their right.
- There is no *Update app*, and links to published stories open in the browser.
- **Opening files:** in the Files app or anywhere else with a share button,
  *Share* and then *Campfires* opens a story's `.zip`, `.twee`, `.tw`, `.json`
  or `.html` file. An app with its own story (`STORY_FOLDER`) takes none.
- **Sounds** of a story keep to the silent switch and leave another app's music playing.
  A voice message or a video the reader starts is heard all the same, as in
  other chat apps, and the story's music is silent meanwhile. The web player
  does the same in Safari.
- **Privacy:** [PrivacyInfo.xcprivacy](ios/PrivacyInfo.xcprivacy) tells Apple
  what the app keeps and sends: saves stay in the app; an ending reached in a
  story published at campfires.ink sends the story and the number of choices,
  nothing of who read it. An app with its own story sends its id in place
  of the story, and only if that begins with `story.`, as the
  [app builder](https://campfires.ink/app/) makes them: with any other it sends nothing. The App
  Store asks the same questions once more in a form of its own.

The `ios` workflow builds the project on one of GitHub's Macs when these files
change on a branch, and plays [a story](ios/test/story/test.twee) in the
simulator: it answers the question about notifications, leaves the app, and
opens it again from a notification, with the app in the background and with it
closed. It then builds the app without a story and sends it two story files. No
Apple account is needed for that. The app is still to be tried on a real
iPhone: the silent switch and calls can't be tested in a simulator.
