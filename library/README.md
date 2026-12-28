# The stories library

Where `campfires.ink/publish/` puts stories, and what plays them at
`stories.campfires.ink/ID/`: a Cloudflare Worker (`worker.js`), a D1 database
(`schema.sql`) for what is said about each story, and an R2 bucket for their
files. The pages are in [`site/`](../site): `publish.html`, `stories.html`
(the list), `admin.html` (the owner's) and `library.js`, which talks to it.

The link to send is `campfires.ink/stories/ID`: six random letters and digits,
case and all, never used twice; longer ones once six run short. The site's `404.html` sends it on.

A story has one main genre, from the list in `site/library.js`, and up to ten
tags of its author's own; the list of stories is filtered by the one and
searched by both. Adult stories show up only when that genre is chosen, and
their page asks for the reader's age first, once in each browser.

On a computer or tablet a story is shown in a phone (`web/phone.html`), on a
phone it fills the screen.

It also wakes the player at `campfires.ink/play/` for notifications while it
is closed (`/api/push`). It keeps the push address the reader's browser made up
and the times to push at, until the last of them, and pushes nothing but the
wake-up: which story it is, and what comes, stay on the reader's device.

There are no accounts. The author's browser makes a key file, and every
request is signed with it: whoever holds the key that published a story can
change or delete it. The owner's page is the same with the owner's key.
Keys are RSA of 3072 bits, made by the browser's own generator; the first ones,
of 2048 bits, still work.

- A new story can be played by anyone who has its link. It joins the list
  once the owner has approved it. An update leaves the list until the owner
  has seen it, unless they trust its author.
- Three reports hide a story the owner hasn't approved, until they look.
- One story is up to 25 MB, and the library stops taking stories at 9 GB,
  below the 10 GB that R2 keeps for nothing. An address can publish 10 times
  a day, and everyone but trusted authors together 100 times.
- Addresses are kept only as salted hashes: for the limits, one that changes
  every day, and for a report, one that fits only that story.
- Stories run in the story-only player under a Content-Security-Policy that
  lets it run only its own code and load nothing from elsewhere.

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
npx wrangler secret put ADMIN_KEY             # the mark that stories/admin/ shows for the owner's key file
npm run deploy
```

`.github/workflows/nightly.yml` builds the site with
`LIBRARY=https://stories.campfires.ink`. Without `LIBRARY` the site has no trace of the library. After a change to the player or the Worker,
`npm run deploy` again.
