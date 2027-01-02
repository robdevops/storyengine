# The stories library

Where `campfires.ink/publish/` puts stories, and what shows them at
`stories.campfires.ink/ID/`: a Cloudflare Worker (`worker.js`), a D1 database
(`schema.sql`) for what is said about each story, and an R2 bucket for their
files. The pages are in [`site/`](../site): `publish.html`, `stories.html`
(the list), `admin.html` (the owner's) and `library.js`, which talks to it.

The link to send is `campfires.ink/stories/ID`. The ID is the story's title
in small letters, with hyphens between the words, as in `the-gate`. Only when that is
taken do four random letters or digits follow, and more of them if those are
taken too. A title with no Latin letters gets six random ones. An update keeps
its address, and the address of a deleted story goes to nobody but the author
who had it. The site's `404.html` sends the link on.

`/ID/` offers what a reader can do: install it as a web app, play it there
(`/ID/play/`), copy its link for another player and, if its author made one, get
it as an Android app. On Android it can also open the
Campfires app, which opens such links by itself once Android has checked
`/.well-known/assetlinks.json`, here and on the site
([`mobile/README.md`](../mobile/README.md)).

*Install web app* there works in two ways. In Safari the story is a web app of
its own (`/ID/app.webmanifest`), and the button shows how to add it. Elsewhere
it opens the story in the site's player, which installs as one app for all
stories; Android then opens the site's `/stories/ID` links in it, so that is
what the copied link is.

An Android app is made only in the app builder, which asks afterwards whether to
publish it too. The app isn't stored: the author's browser sends the app's name,
version and signature, and the reader's browser (`open.js`) puts the ready-made app, the story and the
signature together again, to the same file byte for byte. The author's key for the
app never leaves their browser. Each ready-made app is kept as `base/SHA.apk` for
as long as a story needs it.

A story keeps its older versions, to which its author can return. The database puts
one aside by itself (`versions` and its trigger in `schema.sql`) whenever a story
changes or is deleted, and `sift` in `worker.js` says which stay: one a day for a
week, one a week for four, one a month for a year and one a year for three, each time the one that was
out the longest, so that what a thief publishes can't push the real one out. At
least three stay for good, those of a deleted story for 90 days, and none of one
the owner deleted. When the library is full, a new story takes the place of
older versions.

A story has one main genre, from the list in `site/library.js`, and up to ten
tags of its author's own (the page offers the genres and a few more while one is
typed). A press on an author's name opens their page, `campfires.ink/by/NAME`:
their name, their links and all of theirs that are in the list. The search bar
above the list looks through titles and tags in the database (`words` in
`schema.sql`), whole or part of a word, without regard to capitals or accents,
and leaves unlisted stories out. The genre and the language narrow it down; a
story is found under the language it is written in, which its author sets, and
those of its translations. Adult stories are always unlisted, and their page
asks for the reader's age first, once in each browser.

The author of a live story can make links for test readers, each with a name
(`testers` in `schema.sql`, up to 50 for a story, 200 open notes each). Such a link,
`/ID/play/?test=TOKEN`, turns on the player's Test mode. Its reader needs no
account: the token, 26 random characters, is what lets their notes in
(`/api/jot`), and it reads nothing back. The notes (`jots`) hold the message
they are on and the story's variables, and only the author can read them. They
go 30 days after the author was done with them, and with the story when it is
gone for good.

On a computer or tablet a story is shown in a phone (`web/phone.html`), on a
phone it fills the screen.

It can also wake the player at `campfires.ink/play/` for notifications while it
is closed (`/api/push`). It keeps the push address the reader's browser made up
and the times to push at, until the last of them, and pushes nothing but the
wake-up: which story it is, and what comes, stay on the reader's device
([`web/README.md`](../web/README.md#notifications-and-no-connection)).

An author's account is their publishing key: there is no email and no password. Their
browser makes the key at the sign up, with a passkey for it, and only then asks for their
name. Every request is signed with the key.
Keys are RSA of 3072 bits, made by the browser's own generator; the first ones,
of 2048 bits, still work. The browser keeps the open key until the author logs out
(`site/account.js`), in a form that a page can sign with. It asks for the passkey once
more before it deletes a story, saves the keys or changes the devices.

An author opens their key with a passkey (`site/passkey.js`). The browser locks
the key with a secret that only the passkey gives (WebAuthn's `prf`), and the
library keeps the locked key (`boxes`): it can't open it, and neither can anyone
who copies the database. It is found by a name made of the same secret, so no
account or name is asked for. A key can have 10 passkeys.

The key alone changes nothing. Every change, and the list of the author's own
stories, names the passkey it was made with by its id (`by`), which only the
passkey itself gives (the list shows a hash of it), and the library refuses one
that isn't a passkey of that key. So an author can save the key as a file for
other tools, and a copy of it does no harm here. To publish, a key needs two
passkeys, or one that its maker keeps in step between devices (`boxes.synced`,
which the browser says of it: there is no proof of that, but somebody who
fakes it harms only themselves), or its author's word that they go on without
(`keys.alone`). The last passkey can't be removed. Any passkey can remove
the others or replace the key. An author who has lost all of them can't be let
in again: their stories stay, and the owner can take them down.

A device that doesn't share the author's passkeys gets the key by a link, or its
QR code, that works once, for ten minutes (`lent`). What unlocks the key is
behind the link's `#`, which a browser sends to nobody, so the library can't
open this one either. The new device then makes a passkey of its own. The author
can list their passkeys; the names of their devices are locked with their key as
well.

A key has one name (`keys.name`), shown on all its stories, and no two keys have the same
one: `names` has each under its mark: the name in small letters, with hyphens for
what isn't a letter or a number. The mark is also the address of the author's page. A name
is whose it was first. An author can change theirs, on every story and on the older
versions; the old name stays theirs, and its address leads to the new one. A few names
that could pass for the site's own can't be had (`TAKEN` in `worker.js`), nor can a word
that mixes alphabets. The owner can still give one by hand, with a row in `names` and
the name in `keys`. Beside the name a key has the links of the author's page
(`keys.links`) and their donation links (`keys.support`), shown with every story but those
whose `support` is `[]`.

A story can have up to two co-authors (`coauthors`), by the names they have here, as
more would invite advertising. Each is asked on
their own page, and nobody else sees their name on the story before they accept (`yes`):
otherwise anyone could put a story on anyone's page. They can take their name off again.
Whoever said no isn't asked again for that story, so their row stays (`yes` -1).
Only the author who published the story can change it.

A library from before there were names needs a row in `keys` and in `names` for each
key that has stories: the Worker doesn't look at the author of a story for it.

The owner's own key is for the owner's page only, which opens with its file. The
library has just its mark (the `ADMIN_KEY` secret) and never the key, not even
locked: it refuses a passkey, a link or anything else of an author's for it, so
it can't publish either. Use a different key for your own stories.

The keys of the author's Android apps can be kept the same way, up to 100: each
is locked with the author's own key, so one passkey opens them all.

- A new story can be played by anyone who has its link. For now it joins the
  list at once, and an update stays there (`AUTO_APPROVE` in `wrangler.jsonc`).
  Without that, a story joins the list only once the owner has approved it, and
  an update leaves it until the owner has seen it, unless they trust its author.
  Either way the owner's page shows what they haven't looked at under *New*, and
  a story they took down or out of the list stays out, even if its author deletes
  it and publishes it again under that title. One they marked as adult stays
  adult in the same way.
- An author can change how a story is shown (title, genre, tags, *Unlisted* and so
  on) without sending it again. The owner sees new words or a new picture under
  *New*, as with an update; *Unlisted* alone changes nothing they approved.
- A story its author ticked *Unlisted* for is never in the list, approved or not.
- Three reports hide a story the owner hasn't approved, until they look.
- When a reader gets to an ending, the player says how many choices they had
  made (`POST /api/ending`), and nothing else. An app of that story alone says its
  own id, which the library knows once the story is published with it (`apps`);
  before that it answers 404 and keeps nothing. The library keeps counters of
  that (`ends`), one a day from an address for a story. `?order=top` lists the
  stories with the most endings, leaving out early ones: those that come after
  less than half the choices of the longer ways its readers go.
- An author can add up to five links or wallets' addresses for donations, each with a
  label. Their stories' pages show them under *Support the story author* as buttons with
  that name on them: one for an `https` link opens it, any other copies the address. A
  story published with `support` false goes without.
- A story's zip is looked through as it comes in, and refused unless it is as
  `site/apk.js` packs it and holds nothing but story texts, pictures, sounds,
  videos, fonts and a `skin.css`, each what its name says.
- One story is up to 25 MB, and the library stops taking stories at 9 GB,
  below the 10 GB that R2 keeps for nothing. An address can publish 10 times
  a day, and everyone but trusted authors together 100 times.
- The stories in an author's editor are kept here too while they are logged in
  (`POST /api/draft`, `site/drafts.js`), each file locked in the browser with a
  key made from the author's own, so the library sees only sizes and times. A
  file is named after what is in it once locked, and sent once. Each change of a
  story names the version it builds on, and is refused when another device was
  first. An author has 100 MB for them, all authors together 6 GB, so that
  publishing always has room. A deleted one can be brought back for 30 days.
- Addresses are kept only as salted hashes: for the limits, one that changes
  every day, and for a report, one that fits only that story.
- Stories run in the story-only player under a Content-Security-Policy that
  lets it run only its own code and load nothing from elsewhere. The page has the
  player of ink only for a story in ink, as the names in its zip tell.

The pages made here (a story's own page, the form to report it, the question for
adults, and what is said when something is missing or refused) are in the
language the reader's browser asks for. `build.js` takes their words from
`site/words/LANG.json`, and a language without that file is English.
`scripts/words.js` says how a text is marked and checked. Answers to the site
have an `error` in English; one with something filled in also has `text` and
`fill`, for the site to say in its own language.

## Testing

```bash
cd library
npm install --ignore-scripts
npm test
```

runs the Worker in Cloudflare's own runtime on this machine. To click through
it, `npm run dev -- --host 127.0.0.1:8787` with `--var` for `SITE`, `SALT` and
`ADMIN_KEY`, and a site built with `LIBRARY=http://127.0.0.1:8787 node scripts/site.js OUT`.

## Setting it up

`campfires.ink` must be a zone in the same Cloudflare account, with R2 turned
on, and its *Workers* page opened once in the dashboard, or the daily clean-up
can't be scheduled. Then, once:

```bash
npx wrangler r2 bucket create campfire-stories
npx wrangler d1 create campfire-stories       # its id goes into wrangler.jsonc
npx wrangler d1 execute campfire-stories --remote --file schema.sql
npx wrangler secret put SALT                  # 32 or more random characters
node -e 'crypto.subtle.generateKey({name:"ECDSA",namedCurve:"P-256"},true,["sign"]).then(async k=>console.log(JSON.stringify(await crypto.subtle.exportKey("jwk",k.privateKey))))' | npx wrangler secret put PUSH_KEY  # signs the pushes; a new one ends every reader's subscription
npx wrangler secret put ADMIN_KEY             # the mark that admin/ shows for the owner's key
npm run deploy
```

`.github/workflows/site.yml` builds the site with
`LIBRARY=https://stories.campfires.ink`. Without `LIBRARY` the site has no trace of the library. After a change to the player, the Worker or the translations,
`npm run deploy` again. An older database needs the `ALTER TABLE` lines at the top
of `schema.sql` that it hasn't had yet, and then the whole file once more for new
tables (it leaves what is there alone). Deploy the Worker right after that: the
one before can't always write to a changed table. The
Worker comes before a site that sends it anything new: an older Worker ignores
what it doesn't know.
