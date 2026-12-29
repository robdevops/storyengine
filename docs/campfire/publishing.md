# Publish, put it online, or make an app

**English** · [中文](zh/publishing.md) · [Français](fr/publishing.md) · [Deutsch](de/publishing.md) · [Español](es/publishing.md) · [日本語](ja/publishing.md) · [한국어](ko/publishing.md) · [Русский](ru/publishing.md)

Three ways to give a finished story to readers. All the pages are in the
[index](README.md).

- [On campfires.ink](#publish-it-on-campfiresink): a link to send, with no website or
  account
- [On a website of your own](#put-it-online)
- [As an Android app](#make-it-an-android-app)

[The editor](editor.md) can also save a story as one `.html` file that opens with a
double click.

## Publish it on campfires.ink

Press *Publish* in [the editor](editor.md), and your story goes along. Or open
[campfires.ink/publish](https://campfires.ink/publish/). First it asks who you are: type
your name or an alias, which everyone sees, and make a passkey. From then on, *Use my
passkey* is enough, and your name is filled in. This needs a recent system and browser.

Then drop your story's folder on the page, or a `.zip`, `.twee` file, exported web page or
our [Android app](#make-it-an-android-app) of it; from the editor it is there already.
What the story says of itself is filled in. Pick a genre and publish. A link to
send is ready at once, named after the story's title:
`campfires.ink/stories/the-gate`. If another story has that name, a few letters
are added. There is no account.

Whoever opens the link can play the story right there, or download it as a `.zip`
for the campfire engine app on Android or a chat bot. If you made
[an Android app](#make-it-an-android-app) of it and published that too, they can
get the app there as well.

Your key is how the page knows the story is yours: an update or a removal asks for it. With
a passkey you open it by fingerprint, face or screen lock, on every device that shares your
passkeys (through iCloud or your Google account, say). The library keeps the key locked, and
can't open it. A key file is the same key as a file: keep it safe and private. Have you a
key file already? Choose it, and press *Make a passkey*: that opens it from then on. When
your key is made, the page asks for a way back as well, in case you lose that passkey: save
its file, or add a second device. Either is enough, and both is safer.

Your other device doesn't share your passkeys, as with an iPad and an Android phone?
Open your key on the first and press *Add another device*: a QR code and a link appear,
which work once, for 10 minutes. Open either on the other device, and it makes a
passkey of its own. A computer has no need to scan: press *Use my passkey* on it, and its
browser shows a code for your phone to scan, with Bluetooth on for both. Then press *Make a
passkey*. Or copy the link and send it to yourself. Whoever opens it gets your key, so keep it to devices of yours.
*Your passkeys* lists them all, with a button to remove each, say of a device that
you lost. That doesn't shut out a device that has a key file on it, or whose editor
you published from or opened a published story in: its browser keeps the key.

Could anyone else have your key? Under *Replace my key* you get a new one, which takes over
your stories with their links. The old key, its files and all passkeys but the one you use
for it stop working, so save the new file and add your other devices again. A copy of the
key isn't enough to replace it or to remove your passkeys, so no thief can lock you out:
your older passkeys always rank above one that was added with nothing but the key file,
however late you notice. The page tells you about such a passkey. If it was you, press *That
was me*. If not, remove it, then replace your key. If you lose all your passkeys, open your
key with its file and make a new passkey: publishing works again at once, but replacing the
key or removing the lost passkeys doesn't. The keys of your Android apps stay the same.

An update keeps the link, even
under a new title. The story is also listed under
[Stories](https://campfires.ink/stories/), unless you tick *Unlisted*: then only
people with the link can find it. A story whose main genre is *Adult* is always
unlisted.

To change the title, the tags, *Unlisted* or anything else about how the story is
shown, open your key on the same page and press
*Edit details* beside the story. Its files and its link stay as they are.

*Older versions* beside a story goes back to how it was, say after a mistake or
when somebody changed it with your stolen key. The library keeps one version a
day for 7 days, one a week for four weeks, one a month for a year, and one a
year for three years: always the one readers had the longest. At least three
stay, however old they are. Only when the library is full do older versions make
way for new stories, so keep a copy of your own too. A story you deleted can be
brought back for 90 days. To bring one back, or to delete the older versions for
good, you need your passkey.

Under *Accept donations* there is room for a link (your page on a donation site,
say) or a wallet's address, and a label that says what it is. The story's page
then shows it under *Support the author*. Check the address twice: money sent to
a wrong one can't be brought back. *Add another* makes room for
more, up to five in all.

## Put it online

Get the player, `index.html`, from *Share it* on
[campfires.ink](https://campfires.ink/#share). It plays stories of your own
and holds nothing for commercial games. Or make it from a copy of
this repo, with [Node](https://nodejs.org):

```sh
node scripts/storyonly.js web/player.html STORY_FOLDER > index.html
```

Zip your story's folder as `story.zip`, and put both files in one folder of
any web host. The page opens on your story, and offers no other. Without a
`story.zip` it asks for a story, as the whole player does.

From Twine with [our story format](twine.md),
*Build → Publish to File* gives the one page. Put the story's `media` folder
beside it.

## Make it an Android app

Open the [app builder](https://campfires.ink/app/) and drop your story's
folder on it. Give the app a name and an icon, and download it. This happens
in your browser: the story isn't uploaded.

When the app is made, the builder asks whether to publish the story to the web as
well. That is optional. It gives you [a link](#publish-it-on-campfiresink) where
readers can play the story or get this app. Published stories of yours already?
Use their passkey or key file there, and the app joins the story's own link. After that, make
each update in the app builder: one from the publish page has no app, and the
link stops offering it.

With a new app you get a key file. Keep it safe and private: the builder asks
for it to make an update, and there is no other copy. Or press *Keep it with my
passkey*: the passkey that opens your publishing key then opens the keys of your
apps too, up to 100 of them. Save the file as well, in case you ever lose the
passkey. Keep the icon too, and
don't change the story's title or file name, or readers start again after an
update.

To build the app from the code instead, see
[campfire engine for Android](../../mobile/README.md).
