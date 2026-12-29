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

`/ID/` offers what a reader can do: play it there (`/ID/play/`), save the
story as a `.zip` for the campfire engine app or a storyengine bot, and, if its
author made one, get it as an Android app. On Android it can also open the
campfire engine app, which opens such links by itself once Android has checked
`/.well-known/assetlinks.json`, here and on the site
([`mobile/README.md`](../mobile/README.md)).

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
typed). A press on an author's name lists all of theirs that are in the list:
the stories with the same key and the same name. The search bar above the list
looks through titles and tags in the database (`words` in `schema.sql`), whole
or part of a word, without regard to capitals or accents, and leaves unlisted
stories out. Adult stories are always unlisted, and their page asks for the
reader's age first, once in each browser.

On a computer or tablet a story is shown in a phone (`web/phone.html`), on a
phone it fills the screen.

It can also wake the player at `campfires.ink/play/` for notifications while it
is closed (`/api/push`). It keeps the push address the reader's browser made up
and the times to push at, until the last of them, and pushes nothing but the
wake-up: which story it is, and what comes, stay on the reader's device. This is switched off in the player for now
([`web/README.md`](../web/README.md#install-it)).

There are no accounts. The author's browser makes a key file, and every
request is signed with it: whoever holds the key that published a story can
change or delete it. The owner's page is the same with the owner's key.
Keys are RSA of 3072 bits, made by the browser's own generator; the first ones,
of 2048 bits, still work.

An author can open their key with a passkey instead of its file
(`site/passkey.js`). The browser locks the key with a secret that only the
passkey gives (WebAuthn's `prf`), and the library keeps the locked key
(`boxes`): it can't open it, and neither can anyone who copies the database. It
is found by a name made of the same secret, so no account or name is asked for.
A key can have 10 passkeys, and the key file works beside them. Without either,
the key is lost.

A device that doesn't share the author's passkeys gets the key by a link, or its
QR code, that works once, for ten minutes (`lent`). What unlocks the key is
behind the link's `#`, which a browser sends to nobody, so the library can't
open this one either. The new device then makes a passkey of its own. The author
can list their passkeys and remove any; the names of their devices are locked
with their key as well.

An author can put a new key in place of theirs, say after it was stolen. In one
step their stories go over to it, the old key is marked as replaced (`blocked` 2)
and can do nothing more, and its passkeys go, except the one that was used.

A copy of a key is enough to publish and to add a passkey, but not to take the
key from its author. Passkeys have a rank (`boxes.rank`): the first has 0, one
added by a passkey or by a link from it has the same rank as that, and one added
with nothing but the key comes behind all others, until its author says on the
page that it is theirs. A passkey can only remove those of its own rank or
behind it, and only one of the best rank can replace the key. The request names
the passkey by its id, which only the passkey itself gives (the list shows a
hash of it). An author who has lost all their passkeys gets a new one that is
behind the lost ones: to put it first, set its `rank` to 0 by hand once you are
sure who asks.

The owner's own key can't be replaced this way: it is the `ADMIN_KEY` secret.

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
- An author can add up to five links or wallets' addresses for donations, each with a
  label. The story's page shows them under *Support the author*: an `https` link with the name of the site it
  leads to, anything else as text to copy.
- One story is up to 25 MB, and the library stops taking stories at 9 GB,
  below the 10 GB that R2 keeps for nothing. An address can publish 10 times
  a day, and everyone but trusted authors together 100 times.
- Addresses are kept only as salted hashes: for the limits, one that changes
  every day, and for a report, one that fits only that story.
- Stories run in the story-only player under a Content-Security-Policy that
  lets it run only its own code and load nothing from elsewhere.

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
npx wrangler secret put ADMIN_KEY             # the mark that admin/ shows for the owner's key file
npm run deploy
```

`.github/workflows/nightly.yml` builds the site with
`LIBRARY=https://stories.campfires.ink`. Without `LIBRARY` the site has no trace of the library. After a change to the player, the Worker or the translations,
`npm run deploy` again. An older database needs the `ALTER TABLE` lines at the top
of `schema.sql` that it hasn't had yet, and then the whole file once more for new
tables (it leaves what is there alone). Deploy the Worker right after that: the
one before can't always write to a changed table. The
Worker comes before a site that sends it anything new: an older Worker ignores
what it doesn't know.
