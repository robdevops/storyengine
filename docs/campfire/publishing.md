# Publish, put it online, or make an app

**English** · [中文](zh/publishing.md) · [Français](fr/publishing.md) · [Deutsch](de/publishing.md) · [Español](es/publishing.md) · [日本語](ja/publishing.md) · [한국어](ko/publishing.md) · [Русский](ru/publishing.md)

Three ways to give a finished story to readers. All the pages are in the
[index](README.md).

- [On campfires.ink](#publish-it-on-campfiresink): a link to send, with no website, email
  or password
- [On a website of your own](#put-it-online)
- [As an Android app](#make-it-an-android-app)

[The editor](editor.md) can also save a story as one `.html` file that opens with a
double click.

## Publish it on campfires.ink

Press *Publish to campfires.ink* in the menu of [the editor](editor.md), and your story
goes along. Or open [campfires.ink/publish](https://campfires.ink/publish/) and drop
your story's folder on it, or a `.zip`, `.twee` file, exported web page or our [Android
app](#make-it-an-android-app) of it. What the story says of itself is filled in. Pick a
genre, check the language and publish. A link to send is ready at once, named after the
story's title: `campfires.ink/stories/the-gate`. If another story has that name, a few
letters are added.

A story can be up to 25 MB, with its pictures and sounds. It isn't taken while it has
an infinite loop, or no ending that can be reached from the start: the page names the
passages to mend.

Whoever opens the link can install the story as a web app or play it right there. The
Campfires app opens it too: paste the link under *Import*. If you made [an Android
app](#make-it-an-android-app) of it and published that too, they can get the app there
as well.

### Your account

If you aren't logged in, a small window asks you to sign up first, and your story stays
where it is. Make a passkey, that is your fingerprint, face or screen lock, then type
your name or an alias, which everyone sees. There is no email and no password. This
needs a recent system and browser. You stay logged in until you press *Log out* in the
menu at the top right of every page, where *Log in* brings you back.

No two authors share a name. To change yours, open *Settings* in that menu: the new name
goes on all your stories, and links to your page under the old one still work.
*Settings* also has room for links, to your website say.

*Profile* in the menu opens your page, `campfires.ink/by/your-name`, a link to send to
anyone. Others see your name, your links and your stories. Only you see the stories that
are unlisted, and two buttons under each story: *Edit*, and one that copies its link.

An account can only be opened with its passkeys. A passkey works on every device that
shares it (through iCloud or your Google account, say). Before you publish for the first
time, the page wants two passkeys, or one that is shared like that, so that one lost
device doesn't shut you out. Going on without it is your choice, but the site asks again
each time you log in or publish. If you lose them all, your stories stay online, but you
can't change or remove them any more. So add each device you have.

Your other device doesn't share your passkeys, as with an iPad and an Android phone?
Press *Add another device* in the settings of the first: a QR code and a link appear,
which work once, for 10 minutes. Open either on the other device, and it makes a passkey
of its own. A computer has no need to scan: press *Log in* and *Use my passkey* on it,
and its browser shows a code for your phone to scan, with Bluetooth on for both. Or copy
the link and send it to yourself. Whoever opens it can change your stories, so keep it
to devices of yours. The settings list all your passkeys, with a button to remove each
but the one you are logged in with, say of a device that you lost: from then on that one
changes nothing. Any passkey of yours can remove the others, so keep your devices
locked.

Behind your passkeys is your publishing key. The library keeps it locked, and can't open
it. *Save my keys* in the settings gives it to you as a file, along with the keys of your
Android apps that are in your account, to use them with other tools. The publishing key
alone changes nothing in the library, which asks for a passkey too. An app's key is all
it takes to update that app, so keep the files private.

### Change a story

To publish a new version, open the story in the editor and press *Publish to
campfires.ink* in its menu, or press *Edit* under it on your page, then *Update files*.
An update keeps the link, even under a new title. The story is also listed under
[Stories](https://campfires.ink/stories/), unless you tick *Unlisted*: then only people
with the link can find it. A story whose main genre is *Adult* is always unlisted.

To change the title, the tags, *Unlisted* or anything else about how the story is shown,
press *Edit* under it on your page. Its files and its link stay as they are.

*Co-authors*, there and when you publish, takes the names of up to two others who made
the story with you, with a comma or space between them. They need a page of their own
here. Each finds the question there and can accept or decline. Once they accept, the
story is on their page too, and its own page names all of you. The story is still yours
alone to change and delete. A co-author can take their name off again.

*Older versions*, there too, goes back to how it was, say after a mistake or when
somebody changed it on a device of yours. The library keeps one version a day for 7
days, one a week for four weeks, one a month for a year, and one a year for three years:
always the one readers had the longest. At least three stay, however old they are. Only
when the library is full do older versions make way for new stories, so keep a copy of
your own too. *Delete*, there too, takes the story and its link offline. For 90 days you
can bring it back, under *Deleted stories* on your page. To delete a story, or its older
versions for good, you need your passkey.

On your page, *Set up donations* has room for a link (your page on a donation site, say)
or a wallet's address, and a label that says what it is. Check the address twice: money
sent to a wrong one can't be brought back. *Add another* makes room for more, up to five
in all. Your page shows them under *Support the story author*, and so does the page of
every story. A story that should do without them has a box for that on its *Edit* page
and when you publish: untick *Include my donation links*.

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
folder on it. Give the app a name, and an icon if the story has no thumbnail, and
download it. This happens in your browser: the story isn't uploaded.

When the app is made, the builder asks whether to publish the story to the web as well.
That is optional. It gives you [a link](#publish-it-on-campfiresink) where readers can
play the story or get this app. Published the story already? Choose it
there, and the app joins its link. After that, make each update in the app
builder: one from the publish page has no app, and the link stops offering it.

Once the story is published with the app, endings reached in the app count for it under *Top*.
For this the app sends the library its own id and the number of choices made, and nothing else.

With a new app you get a key file. Keep it safe and private: every update needs the key.
While you are logged in, the key also goes into your account, ready for the next update
on all your devices, with room for the keys of up to 100 apps. The builder then offers
the file only once, when the app is new, so keep that file in case you ever lose your passkeys.
Later, *Save my keys* in the settings gives it to you. Not logged in? Then the file is
the only copy, until you press *Keep it in my account*. Keep the icon too, and don't
change the story's title or file name, or readers start again after an update.

The key file is a keystore (`.p12`) that Android Studio and other tools can open too.
Its password and its alias are both `campfires`. Older key files, which end in `.txt`,
still work.

For Google Play, the builder also makes an `.aab` file. The store's app and your `.apk`
can update each other if Google signs with the app's own key. Give it to Google when you
set the app up there: open *Use this key at Google Play too*, which locks the key so
that only Google can open it. If the key is in your account, you find this in the
settings, under *Save my keys*.

To build the app from the code instead, see
[Campfires for Android](../../mobile/README.md).
