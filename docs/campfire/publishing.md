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
passkey* is enough, and your stories carry your name. This needs a recent system and
browser.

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

Your passkey is how the page knows that a story is yours: an update or a removal asks
for it. You use it by fingerprint, face or screen lock, on every device that shares your
passkeys (through iCloud or your Google account, say). Before you publish, the page
wants two passkeys, or one that is shared like that, so that one lost device doesn't
shut you out. If you lose them all, your stories stay online, but you can't change or
remove them any more. So add each device you have.

Your other device doesn't share your passkeys, as with an iPad and an Android phone?
Press *Use my passkey* on the first, then *Add another device*: a QR code and a link
appear, which work once, for 10 minutes. Open either on the other device, and it makes a
passkey of its own. A computer has no need to scan: press *Use my passkey* on it, and
its browser shows a code for your phone to scan, with Bluetooth on for both. Then press
*Make a passkey*. Or copy the link and send it to yourself. Whoever opens it can change
your stories, so keep it to devices of yours. *Your passkeys* lists them all, with a
button to remove each, say of a device that you lost: from then on that one changes
nothing. Any passkey of yours can remove the others, so keep your devices locked.

Behind your passkeys is your publishing key. The library keeps it locked, and can't open
it. *Save my keys* gives it to you as a file, along with the keys of your Android apps
that you keep with your passkey, to use them with other tools. The publishing key alone
changes nothing in the library, which asks for a passkey too. An app's key is all it
takes to update that app, so keep the files private. If somebody else could have your
publishing key, *Replace my key* gives you a new one, which takes over your stories with
their links. All passkeys but the one you use for it stop working, so add your other
devices again. The keys of your Android apps stay the same.

An update keeps the link, even
under a new title. The story is also listed under
[Stories](https://campfires.ink/stories/), unless you tick *Unlisted*: then only
people with the link can find it. A story whose main genre is *Adult* is always
unlisted.

To change the title, the tags, *Unlisted* or anything else about how the story is shown,
press *Use my passkey* on the same page, then *Edit details* beside the story. Its files
and its link stay as they are. Your name is the same on all your stories: *Change my
name*, on that page too, changes it on every one of them. A second name needs a passkey
of its own.

*Older versions* beside a story goes back to how it was, say after a mistake or when
somebody changed it on a device of yours. The library keeps one version a day for 7
days, one a week for four weeks, one a month for a year, and one a year for three years:
always the one readers had the longest. At least three stay, however old they are. Only
when the library is full do older versions make way for new stories, so keep a copy of
your own too. A story you deleted can be brought back for 90 days. To bring one back, or
to delete the older versions for good, you need your passkey.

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

When the app is made, the builder asks whether to publish the story to the web as well.
That is optional. It gives you [a link](#publish-it-on-campfiresink) where readers can
play the story or get this app. Published stories of yours already? Use your passkey
there, and the app joins the story's own link. After that, make each update in the app
builder: one from the publish page has no app, and the link stops offering it.

With a new app you get a key file. Keep it safe and private: the builder asks
for it to make an update, and there is no other copy. Or press *Keep it with my
passkey*: the passkey that opens your publishing key then opens the keys of your
apps too, up to 100 of them. Save the file as well, in case you ever lose the
passkey. Keep the icon too, and
don't change the story's title or file name, or readers start again after an
update.

To build the app from the code instead, see
[campfire engine for Android](../../mobile/README.md).
