/* The stories library: a Cloudflare Worker at stories.campfires.ink (library/README.md).

     GET  /ID/             the story's page: play it here, or get it as an Android app or a zip
     GET  /ID/play/        the story, played in the story-only player, and /ID/play/sw.js, its service worker
     GET  /ID/app.webmanifest  for the Home Screen of an iPhone or iPad, where each story is a web app of its own
     GET  /ID/story.zip    its files, for those pages, the site's editor and the Android app (mobile/app.js)
     GET  /ID/story.json   what it is, for the Android app
     GET  /ID/cover        its picture
     POST /api/ending      {story, picks}: a reader got to an ending, after so many choices
     GET  /ID/report       a form to report it, and POST to send that
     GET  /.well-known/assetlinks.json  tells Android which app opens the links
     GET  /open.js         the script of a story's page (library/open.js)
     GET  /app/SHA.apk     a ready-made app of the site's, which that script puts a story in
     GET  /api/stories     the index: the stories in the list, but for those kept out of it (unlisted, or for adults), and a search in it
     POST /api/publish     a new story or an update, signed: answers {id}, and then takes
     PUT  /api/upload/ID   its zip, whose SHA-256 was in what was signed
     POST /api/author      an author's own: "me" (what the library has on them), "mine" (that, and their stories), "edit" (how
                           one is shown), "delete", "join" (a co-author's answer), "profile" (their name, on all their stories, and their links), and
                           "lock" (their key, locked by a passkey: site/passkey.js), "passkeys" (a list of
                           them), "drop" (one of them), "lend" (their key, for another device of theirs)
     POST /api/draft       the stories in an author's editor, locked by their key: "drafts" (a list), "draft" (keeps one), "bit" (a
                           file of one), "bin", "unbin" and "burn"
     PUT  /api/draft/KEY/NAME  such a file, whose name was in what was signed
     POST /api/name        {name}: whether a new author can have it
     POST /api/passkey     {id}: the locked key that a passkey opens
     POST /api/device      {id}: the locked key that such a link opens, once
     POST /api/admin       the owner's page
     POST /api/push        when to wake the player's service worker (web/sw.js), and GET for the key it needs

   An author's account is their key, with the one name that no other key has. A signed request is {m, key, sign}: m is JSON as text, key the author's public key and sign
   its signature of m. Whoever has the key that published a story and one of its passkeys can change it, and nobody else but
   the owner, whose own key (ADMIN_KEY) is a file of theirs that is never kept here, not even locked. */
import { BEFORE, HASHES, GENRES, TAGS, FLAME, LINKS, WORDS, OPENS, speak } from "./out/page.js";
import REST from "./out/player.bin";
import NOINK from "./out/noink.bin";
import OPEN from "./out/open.bin";
import SW from "./out/sw.bin";

// The pages here are in the reader's language, as their browser asks for it. $t and $n are the site's (site/words.js), and
// scripts/words.js finds their texts here, and what refuse says: write each as one "literal"
const { $t: english, $n } = speak("en", {}), TALK = { en: english }; for (const l of Object.keys(WORDS)) TALK[l] = speak(l, WORDS[l]).$t;
function language(req) {
  const asked = (req.headers.get("accept-language") || "").slice(0, 500).split(",").map((x) => { const [l, ...how] = x.split(";"), q = how.map((y) => /^\s*q=([\d.]+)\s*$/i.exec(y)).find(Boolean); return { l: l.trim().toLowerCase().split("-")[0], q: q ? +q[1] || 0 : 1 }; });
  const best = asked.filter((x) => x.q > 0 && Object.hasOwn(TALK, x.l)).sort((a, b) => b.q - a.q)[0]; return best ? best.l : "en";
}

const MAX = 25e6, ALL = 9e9, COVER = 80e3, FRESH = 10 * 60e3, DAY = 864e5;
const LIMITS = { publish: 10, author: 100, look: 1000, report: 10, push: 500, search: 1000, passkey: 100, lend: 30, name: 1000, draft: 5000, jot: 2000, tests: 5000, ending: 200 }, EVERYONE = 100; // a day: from one address, and stories published in all
const WEEK = 7 * 864e5, YEAR = 365 * 864e5, YEARS = 3 * YEAR, LEAST = 3, GONE_FOR = 90 * 864e5; // which older versions of a story are kept (sift), and for how long those of a deleted one
const DRAFTS = 1e8, DRAFTS_ALL = 6e9, STORY = MAX + 2e5, MOST = 1000, BITS = 5000, SENT = 1e9; // what one author's drafts can take, all drafts together, one of them, how many an author has, how many files they have, and the bytes an address can send in a day
const TESTERS = 50, JOTS_LINK = 200, JOTS = 1000, JOTS_ALL = 5000, JOT_DONE = 30 * 864e5; // tester links of a story, notes on a story that its author isn't done with, all notes one author has, and for how long one that is done stays
const DB_ROOM = 4e8; // a database larger than this takes no more notes (one can be 500 MB)
const DRAFT_GONE = 30 * 864e5; // for how long a deleted draft can be brought back
const PICTURES = 3e8; // all covers, in the database
const PASSKEYS = 10, APPS = 100, NAMES = 10; // that one key can have (names: with those it had before)
const LENT = 10 * 60e3; // how long a link for another device works
const PAGE = 60; // stories that the list gives at a time
const HIDE = 3; // reports that hide a story the owner hasn't approved
const REASONS = { copied: $n("It copies someone else's work"), harm: $n("It is hateful, or harms someone"), adult: $n("It is sexual or very violent, and not marked as adult"), person: $n("It is about a real person"), other: $n("Something else") };
const enc = new TextEncoder();

// what is refused, in English; the site and the pages here say text and fill in the reader's language
class Refused extends Error { constructor(status, text, fill) { super(english(text, fill)); Object.assign(this, { status, text, fill }); } }
const refuse = (status, text, fill) => { throw new Refused(status, text, fill); };
const hex = (b) => [...new Uint8Array(b)].map((x) => x.toString(16).padStart(2, "0")).join("");
const sha = async (b) => hex(await crypto.subtle.digest("SHA-256", b));
const esc = (s) => s.replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);
const unbase = (s) => { try { return Uint8Array.from(atob(s), (c) => c.charCodeAt(0)); } catch (e) { return refuse(400, "This request is damaged."); } };
const line = (s, most) => (typeof s === "string" ? [...s.replace(/[\p{Cc}\p{Zl}\p{Zp}\u202a-\u202e\u2066-\u2069]+/gu, " ").replace(/ +/g, " ").trim()].slice(0, most).join("") : "");
// A story's address is its title in small letters, with hyphens between the words: "Who's there?" is whos-there. Only when
// another story has it do some letters come after it, more of them the more are taken. Without those that look alike (0 o, 1 l i).
const LETTERS = "abcdefghjkmnpqrstuvwxyz23456789", LIKE = { ß: "ss", æ: "ae", œ: "oe", ø: "o", ł: "l", đ: "d", ð: "d", þ: "th", ı: "i" }, OURS = ["admin", "api", "app"], TAKEN = ["admin", "campfire", "campfire-engine", "campfires", "campfires-ink", "moderator", "storyengine", "support"]; // (no address of a story, and no name of an author)
const newId = (long) => { let s = ""; while (s.length < long) s += LETTERS[crypto.getRandomValues(new Uint8Array(1))[0] & 31] || ""; return s; };
// words as they are searched for: small letters, with no accents or apostrophes
const plain = (s) => s.toLowerCase().normalize("NFKD").replace(/[\p{M}'’ʼ]/gu, "").replace(/[ßæœøłđðþı]/g, (c) => LIKE[c]), wordsOf = (title, tags) => plain(title + "\n" + tags);
function nameOf(title) {
  const s = plain(title).replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "");
  if (!/[a-z]/.test(s) && /[^\P{L}a-z]/u.test(title.toLowerCase())) return ""; // (in another script, and what is left says nothing)
  return s.length > 60 ? s.slice(0, 61).replace(/-[^-]*$/, "").slice(0, 60) : s;
}
// Two names are the same if this is: "Zoë  K." is zoe-k, also where the author's page is (site/author.html). Letters of any
// script stay; what nobody sees goes, so that no name looks the same as another one's
const markOf = (name) => name.replace(/\p{Default_Ignorable_Code_Point}/gu, "").normalize("NFKD").replace(/(\p{Script=Latin})\p{M}+/gu, "$1").toLowerCase().replace(/['’ʼ]/g, "").replace(/[ßæœøłđðþı]/g, (c) => LIKE[c]).normalize("NFC").replace(/[^\p{L}\p{M}\p{N}]+/gu, "-").replace(/^-+|-+$/g, "");
async function freeId(title, taken) {
  const name = nameOf(title);
  if (name && !OURS.includes(name) && !await taken(name)) return name;
  for (let n = 0; ; n++) { const id = (name && name + "-") + newId((name ? 4 : 6) + Math.floor(n / 3)); if (!await taken(id)) return id; }
}

const SAFE = { "x-content-type-options": "nosniff", "referrer-policy": "same-origin", "x-frame-options": "DENY", "cross-origin-opener-policy": "same-origin", "strict-transport-security": "max-age=31536000" };
const PLAIN = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'";
// the player can run its own code only, and reach nothing but this address
const player = (env) => `default-src 'none'; script-src ${HASHES}; style-src 'unsafe-inline' blob:; img-src 'self' data: blob: ${env.SITE}; media-src data: blob:; font-src data: blob:; connect-src 'self' blob: data:; worker-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'none'; frame-src 'self' ${env.SITE}; frame-ancestors 'self'`; // (the site's: site/keep.html)

function page(lang, status, title, body) {
  return new Response(`<!DOCTYPE html><html lang="${lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="robots" content="noindex"><title>${esc(title)}</title>
<style>:root{color-scheme:light dark}body{font:18px/1.5 system-ui,sans-serif;max-width:34rem;margin:12vh auto;padding:0 20px;background:light-dark(#fbfaf7,#121b35);color:light-dark(#1b2340,#eef1fb)}h1{font-size:28px;line-height:1.2}a{color:inherit}label{display:block;margin:12px 0}textarea{width:100%;box-sizing:border-box;font:inherit;height:6em}button{font:inherit;font-weight:700;min-height:48px;padding:0 22px;border:0;border-radius:24px;background:#ff8f3f;color:#26120a}</style></head><body><h1>${esc(title)}</h1>${body}</body></html>`,
  { status, headers: { ...SAFE, "content-type": "text/html; charset=utf-8", "content-security-policy": PLAIN, vary: "accept-language", "cache-control": "no-store" } });
}
// (links to the site are to its English pages: those go on to the language that was chosen there, or the browser's)
function gone(env, lang) { const $t = TALK[lang]; return page(lang, 404, $t("There is no story here"), `<p>${$t("It was taken down, or the link is wrong.")}</p><p><a href="${esc(env.SITE)}/stories/">${$t("See the other stories")}</a></p>`); }

async function body(req, most) {
  if (+req.headers.get("content-length") > most) refuse(413, "This request is too large.");
  const parts = []; let n = 0;
  if (req.body) for await (const p of req.body) { n += p.length; if (n > most) refuse(413, "This request is too large."); parts.push(p); }
  return new Blob(parts).text();
}

// A signed request: {m, key}, with m read and key the SHA-256 of the public key.
async function signed(req, env, most = 2e5) {
  let r, m;
  try { r = JSON.parse(await body(req, most)); m = JSON.parse(r.m); } catch (e) { if (e instanceof Refused) throw e; refuse(400, "This request is damaged."); }
  if (!m || typeof m !== "object" || typeof r.key !== "string" || typeof r.sign !== "string") refuse(400, "This request is damaged.");
  const key = await proven(r.key, r.sign, r.m); if (m.to !== new URL(req.url).host) refuse(403, "The signature doesn't fit.");
  if (!Number.isSafeInteger(m.at) || Math.abs(Date.now() - m.at) > FRESH) refuse(400, "This device's clock is wrong. Put it right, then send this once more.");
  return { m, key, more: r };
}
// the SHA-256 of a public key whose signature of a text this is
async function proven(key, sign, text) {
  if (typeof key !== "string" || typeof sign !== "string") refuse(400, "This request is damaged.");
  const spki = unbase(key), alg = { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" };
  if (spki.length !== 422 && spki.length !== 294) refuse(400, "This isn't a key made here."); // (RSA, 3072 bits; 2048 in the first keys)
  let good = false;
  try { good = await crypto.subtle.verify(alg, await crypto.subtle.importKey("spki", spki, alg, false, ["verify"]), unbase(sign), enc.encode(text)); } catch (e) { /* not a key */ }
  return good ? sha(spki) : refuse(403, "The signature doesn't fit.");
}

const secret = (env) => (env.SALT && env.SALT.length >= 32 ? env.SALT : refuse(500, "The library isn't set up.")); // (never without it: what is hashed could be guessed)
const mac = async (env, text) => hex(await crypto.subtle.sign("HMAC", await crypto.subtle.importKey("raw", enc.encode(secret(env)), { name: "HMAC", hash: "SHA-256" }, false, ["sign"]), enc.encode(text)));
// An address, hashed for the day; or, for a report, as long as its story is there. parts: how much of an IPv6 address
// counts, as one home has a whole /64 (4) or even a /48 (3).
async function who(req, env, parts, what = "day " + Math.floor(Date.now() / DAY)) {
  let ip = req.headers.get("cf-connecting-ip") || "";
  if (ip.includes(":")) { const [a, b] = ip.split("::"), l = a.split(":").filter(Boolean), r = (b || "").split(":").filter(Boolean); ip = (b === undefined ? l : [...l, ...Array(Math.max(0, 8 - l.length - r.length)).fill("0"), ...r]).slice(0, parts).join(":"); }
  return (await mac(env, what + " " + ip)).slice(0, 32);
}
const hit = (env, from, what, most, by = 1) => env.DB.prepare("INSERT INTO hits VALUES (?1, ?2, ?3, ?5) ON CONFLICT DO UPDATE SET n = n + ?5 WHERE n < ?4 RETURNING n").bind(Math.floor(Date.now() / DAY), from, what, most, by);
const count = async (env, from, ...a) => counted(await hit(env, from, ...a).first(), from);
function counted(r, from) {
  if (!r) refuse(429, from === "all" ? $n("The library has taken all it can today. It takes stories again tomorrow.") : $n("That is enough for one day. Go on tomorrow."));
}
async function countAddress(req, env, what, most, by = 1) {
  const near = await who(req, env, 3), at = await who(req, env, 4);
  await count(env, at, what, most, by); if (near !== at) await count(env, near, what + " near", 3 * most, by);
}
const keyAsk = (env, key) => env.DB.prepare("SELECT COALESCE(k.blocked, 0) AS blocked, COALESCE(k.trusted, 0) AS trusted, COALESCE(k.name, '') AS name, k.links, k.support FROM (SELECT ? AS key) a LEFT JOIN keys k ON k.key = a.key").bind(key), keyRow = (env, key) => keyAsk(env, key).first();
const CALLED = "(SELECT NULLIF(name, '') FROM keys WHERE key = stories.key)"; // its name at that very moment: the author can change it on another device meanwhile
// The others who made a story, as its author names them. Each is asked first, on their own page: until they accept, nobody else sees their name on it
const OTHERS_OF = "(SELECT json_group_array(json_object('name', name, 'yes', yes)) FROM (SELECT k.name, c.yes FROM coauthors c JOIN keys k ON k.key = c.key WHERE c.story = stories.id AND c.nth >= 0 AND k.blocked = 0 AND k.name <> '' ORDER BY c.nth)) AS others";
// the names of those who accepted, in one text, as the owner's approval is for the names they saw
const NAMED = "COALESCE((SELECT group_concat(name, char(10)) FROM (SELECT k.name FROM coauthors c JOIN keys k ON k.key = c.key WHERE c.story = stories.id AND c.yes = 1 AND c.nth >= 0 AND k.blocked = 0 ORDER BY c.nth)), '')";
const withOthers = ({ others, ...s }, all = false) => { const l = JSON.parse(others).filter((x) => all || x.yes === 1); return l.length ? { ...s, with: l.map(({ name, yes }) => ({ name, at: markOf(name), ...(!yes && { asked: true }), ...(yes < 0 && { declined: true }) })) } : s; };
const story = (env, id) => env.DB.prepare(`SELECT id, key, status, listed, title, author, about, langs, genre, tags, sha, file, size, changed, signed, app, unlisted, support, cover IS NOT NULL AS pic, ${OTHERS_OF} FROM stories WHERE id = ?`).bind(id).first();
const WITH = 2; // co-authors of a story, so three authors in all: more would be used to advertise
// The keys of these names, which have commas or spaces between them. A name can have spaces of its own: the longest one that somebody has is meant. m.with undefined: they stay
async function cowriters(env, m, key) {
  if (m.with === undefined) return null;
  const parts = line(m.with, 600).split(/[,;、，；]/).map((p) => p.trim().split(/\s+/).filter(Boolean)), marks = new Set(), of = (p, from, to) => markOf(p.slice(from, to).join(" ")), MOST = 8; // (words of a name, but for one between commas)
  for (const p of parts) { marks.add(of(p, 0)); for (let a = 0; a < p.length; a++) for (let b = a + 1; b <= Math.min(p.length, a + MOST); b++) marks.add(of(p, a, b)); }
  marks.delete(""); if (!marks.size) return [];
  const has = new Map((await env.DB.prepare("SELECT n.name, n.key FROM names n JOIN keys k ON k.key = n.key WHERE k.blocked = 0 AND k.name <> '' AND n.name IN (SELECT value FROM json_each(?))").bind(JSON.stringify([...marks])).all()).results.map((r) => [r.name, r.key])), found = new Set();
  for (const p of parts) for (let a = 0; a < p.length;) {
    let b = p.length; if (a || !has.has(of(p, 0))) { b = Math.min(b, a + MOST); while (b > a && !has.has(of(p, a, b))) b--; }
    if (b > a) { found.add(has.get(of(p, a, b))); a = b; } else if (!of(p, a, a + 1)) a++; // (a sign between two names)
    else refuse(400, "Nobody here has the name {name}. Co-authors need a page of their own here first.", { name: line(p.slice(a).join(" "), 40) });
  }
  found.delete(key); if (found.size > WITH) refuse(400, "A story can have up to three authors: you and two co-authors.");
  return [...found];
}
// Only while the story is as this very request left it (at, in the column by). Whoever said no isn't asked again: their row stays, with nth -1 once the author no longer names them
function setCowriters(env, id, keys, at, by) {
  if (!keys) return []; const run = (sql, ...more) => env.DB.prepare(sql).bind(id, JSON.stringify(keys), at, ...more), when = `EXISTS (SELECT 1 FROM stories WHERE id = ?1 AND ${by} = ?3)`, off = `story = ?1 AND key NOT IN (SELECT value FROM json_each(?2)) AND ${when}`;
  return [run(`DELETE FROM coauthors WHERE ${off} AND yes >= 0`), run(`UPDATE coauthors SET nth = -1 WHERE ${off}`), run(`INSERT INTO coauthors (story, key, nth, made) SELECT ?1, j.value, j.key, ?4 FROM json_each(?2) j WHERE ${when} ON CONFLICT DO UPDATE SET nth = excluded.nth`, Date.now())];
}
// (a name that is new on a story is for the owner to see, as an author's own new name is)
const SEEN_AGAIN = "listed = CASE WHEN listed <= 0 OR COALESCE((SELECT trusted FROM keys k WHERE k.key = stories.key), 0) = 1 THEN listed WHEN ?3 = 1 THEN 2 ELSE 0 END";
// a co-author's own answer, or a later change of mind
async function join(env, m, key) {
  const id = String(m.id), yes = m.yes === true, known = await keyRow(env, key); if (known.blocked) refuse(403, "This key can't publish here any more.");
  const all = await env.DB.batch([...(yes ? [env.DB.prepare(`UPDATE stories SET ${SEEN_AGAIN} WHERE id = ?1 AND id IN (SELECT story FROM coauthors WHERE story = ?1 AND key = ?2 AND yes < 1 AND nth >= 0)`).bind(id, key, env.AUTO_APPROVE === "yes" ? 1 : 0)] : []),
    env.DB.prepare("UPDATE coauthors SET yes = ?3 WHERE story = ?1 AND key = ?2 AND nth >= 0").bind(id, key, yes ? 0x01 : -1)]);
  if (yes && !all.at(-1).meta.changes) refuse(409, "This story doesn't name you as a co-author any more. Load the page again."); return {};
}

// The Android app an author made of the story on the site (site/apk.js). Only what a reader's browser needs to make the same
// one is kept: its name and number, which ready-made app it was made from, and its author's signature. No app is taken in.
function appOf(a) {
  const { id, name, version, skin, ink, base, block } = a; // (ink: whether the app plays ink stories; not in older ones, which do)
  if (typeof id !== "string" || id.length > 100 || !/^story(\.[a-z][a-z0-9]*){2}$/.test(id) || line(name, 50) !== name || !name || !Number.isSafeInteger(version) || version < 1 || version > 2e9
    || !/^\w{0,30}$/.test(skin) || !["undefined", "boolean"].includes(typeof ink) || !/^[0-9a-f]{64}$/.test(base) || typeof block !== "string" || block.length > 8e3 || !atobSafe(block).endsWith("APK Sig Block 42")) refuse(400, "The app can't be used. Make it once more.");
  return JSON.stringify({ id, name, version, skin, ink, base, block });
}
// Where an author takes donations, as JSON: a list, or the only one by itself.
const GIFTS = 10; // (the pages stop at 5, but join those typed before the key was opened with those the story has)
// (none at all, for a story that is to show none, not even those of all its author's)
function supportOf(x) {
  if (x === false) return "[]";
  const all = [].concat(x ?? []); if (all.length > GIFTS) refuse(400, "This request is damaged.");
  const good = all.map(giftOf).filter(Boolean); return good.length ? JSON.stringify(good.length > 1 ? good : good[0]) : null;
}
// one of them: an https link, or anything else (a wallet's address, say), only shown to be copied
function giftOf(x) {
  const { label, to } = x && typeof x === "object" ? x : {}, name = line(label, 40);
  let at = line(to, 400); if (!at && !name) return null;
  if (!at) refuse(400, "The donations have a label, but no link or wallet.");
  if (/^(www\.[\w-]+(\.[\w-]+)+|[\w-]+(\.[\w-]+)+\/)\S*$/.test(at)) at = "https://" + at;
  if (/^https?:/i.test(at)) { const u = URL.canParse(at) ? new URL(at) : null; if (!u || u.protocol !== "https:" || u.username || u.password) refuse(400, "The donation link must be a whole one that begins with https://"); at = u.href; }
  else if (!name) refuse(400, "Name the kind of wallet in the label, so that nobody sends the wrong money.");
  if (at.length > 300) refuse(400, "The donation link or wallet is too long."); // (never cut short: money would go astray)
  return { label: name, to: at };
}
// An author's own links, for their page, kept the same way
function linksOf(x) {
  const all = [].concat(x ?? []); if (all.length > GIFTS) refuse(400, "This request is damaged.");
  const good = all.map((l) => {
    const { label, to } = l && typeof l === "object" ? l : {}, name = line(label, 40); let at = line(to, 400); if (!at && !name) return null;
    if (/^[\w-]+(\.[\w-]+)+(\/\S*)?$/.test(at)) at = "https://" + at;
    const u = URL.canParse(at) ? new URL(at) : null; if (!u || u.protocol !== "https:" || u.username || u.password || u.href.length > 300) refuse(400, "A link must be a whole one that begins with https://");
    return { label: name, to: u.href };
  }).filter(Boolean); return good.length ? JSON.stringify(good) : null;
}
const atobSafe = (s) => { try { return atob(s); } catch (e) { return ""; } };
// The ready-made app it was made from, fetched from the site itself: every build of the site can have another (its sum in the address keeps an older one, cached on the way, out).
async function keepBase(env, sum) {
  const at = `base/${sum}.apk`; if (await env.FILES.head(at)) return;
  const r = await fetch(`${env.SITE}/app/base.apk?${sum}`), size = +r.headers.get("content-length"), old = $n("The site has a newer app builder. Load the page again, and make the app once more.");
  if (!r.ok || !r.body || size > 2e7) refuse(502, "The site's ready-made app can't be reached. Wait a little and repeat it.");
  try { await env.FILES.put(at, size && !r.headers.get("content-encoding") ? r.body : await r.arrayBuffer(), { sha256: sum }); } catch (e) { console.log("base: " + e.message); refuse(409, old); }
}

// How a story is shown, as its author says it. Their name is the key's own (profile).
async function shown(m, more, known) {
  const title = line(m.title, 80), author = known.name, about = line(m.about, 300);
  const tags = [...new Set((Array.isArray(m.tags) ? m.tags : []).map((t) => line(t, 30).replace(/[#,]/g, "").trim().toLowerCase()).filter(Boolean))].slice(0, 10).join(",");
  if (!title) refuse(400, "The story needs a title.");
  if (!author) refuse(409, "Choose your name first, in your settings.");
  if (!GENRES.includes(m.genre)) refuse(400, "The story needs a main genre.");
  let cover = null;
  if (m.cover) {
    cover = unbase(String(more.cover || ""));
    if (cover.length > COVER || await sha(cover) !== m.cover || !(cover[0] === 0xff && cover[1] === 0xd8 && cover[2] === 0xff) || !sides(cover).every((n) => n > 0 && n <= 1200)) refuse(400, "The thumbnail can't be used.");
  }
  return { title, author, about, genre: m.genre, tags, unlisted: m.unlisted === true || m.genre === "adult" ? 1 : 0, support: supportOf(m.support), cover };
}

// the languages of a story, the one it is written in first
const langsOf = (m) => (Array.isArray(m.langs) ? m.langs : []).filter((l) => /^[a-z]{2,3}(-[a-z0-9]{2,8})?$/i.test(l)).slice(0, 40).join(" ");
async function publish(req, env) {
  const { m, key, more } = await signed(req, env);
  if (m.do !== "publish") refuse(400, "This request is damaged.");
  const known = await keyRow(env, key);
  if (known.blocked) refuse(403, "This key can't publish here any more.");
  await holds(env, key, m); if (!(await ways(env, key)).safe) refuse(409, "Add a second device first, in your settings. Your only passkey is on one device, and without it you could never change your stories again.");
  const { title, author, about, genre, tags, unlisted, support, cover } = await shown(m, more, known);
  const langs = langsOf(m), others = await cowriters(env, m, key);
  if (!/^[0-9a-f]{64}$/.test(m.sha) || !Number.isSafeInteger(m.size) || m.size < 22) refuse(400, "This request is damaged.");
  if (m.size > MAX) refuse(413, "The story is {size} MB. The library takes up to {most} MB.", { size: (m.size / 1e6).toFixed(1), most: MAX / 1e6 });
  const app = m.app == null ? null : appOf(m.app);
  let old = m.id == null ? null : await story(env, String(m.id));
  if (m.id != null && (!old || old.key !== key || old.status === "deleted")) refuse(403, "This key has no such story.");
  // a new story can have the address of one that its author deleted, or never got to upload
  if (!old) { const was = nameOf(title) && await story(env, nameOf(title)); if (was && was.key === key && ["deleted", "wait"].includes(was.status)) old = was; }
  if (old && m.at <= old.signed) refuse(409, "A newer request was here already. Publish once more.");
  await countAddress(req, env, "publish", LIMITS.publish);
  if (!known.trusted) await count(env, "all", "publish", EVERYONE);
  if (!await room(env, key, old ? old.id : "", m.size)) refuse(507, "The library is full. Nothing was published.");
  if (app) await keepBase(env, JSON.parse(app).base);
  const id = old ? old.id : await freeId(title, (x) => story(env, x)), todo = [];
  if (old) todo.push(env.DB.prepare("UPDATE stories SET signed = ?2, status = CASE status WHEN 'deleted' THEN 'wait' ELSE status END WHERE id = ?1 AND signed < ?2 AND key = ?3").bind(id, m.at, key));
  else todo.push(env.DB.prepare("INSERT INTO stories (id, key, status, made, changed, signed) VALUES (?1, ?2, 'wait', ?3, ?3, ?3)").bind(id, key, m.at));
  todo.push(env.DB.prepare("INSERT OR REPLACE INTO uploads (id, sha, size, signed, title, author, about, langs, genre, tags, cover, app, unlisted, support, others) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)").bind(id, m.sha, m.size, m.at, title, author, about, langs, genre, tags, cover, app, unlisted, support, others && JSON.stringify(others)));
  try { await env.DB.batch(todo); } catch (e) { if (/UNIQUE/.test(e.message)) refuse(409, "This was sent already."); throw e; }
  return { id };
}

// What a story's zip can hold, and how each kind of file begins. Anyone can write a program that signs and sends, so the zip is
// taken only as pack in site/apk.js makes it: file after file, nothing packed (so no small zip that grows without end), nothing
// between them or after them, no name twice, no folder but media and those in it, and no web pages, scripts or programs.
const PIC = /^(?:\x89PNG|\xff\xd8\xff)/; // (a PNG called .jpg is common, and shown all the same)
const KINDS = { twee: "", tw: "", txt: "", json: "", css: "", png: PIC, jpg: PIC, jpeg: PIC, mp3: /^(?:ID3|\xff[\xe0-\xff])/, mp4: /^[^]{4}ftyp/, woff: /^wOFF/, woff2: /^wOF2/, ttf: /^(?:true|\0\x01\0\0)/, otf: /^(?:OTTO|\0\x01\0\0)/ };
const FILE = /^(?:media\/(?:(?!\.)(?:\u200d|[^\/\\:*?"<>|\p{Cc}\p{Cf}\p{Zl}\p{Zp}]){1,100}\/){0,5})?(?!\.)(?:\u200d|[^\/\\:*?"<>|\p{Cc}\p{Cf}\p{Zl}\p{Zp}]){1,200}\.([a-z0-9]{2,5})$/iu;
// Sends a body through while look sees it, in large parts: many small ones cost a Worker more computing time.
async function pour(body, to, look) {
  const from = body.getReader({ mode: "byob" }), out = to.getWriter(); let buf = new ArrayBuffer(1 << 18);
  try {
    for (;;) { const { value, done } = await from.readAtLeast(buf.byteLength, new Uint8Array(buf)); if (value && value.length) { look.see(value); await out.write(value); } if (done || !value) break; buf = value.buffer; }
    look.end(); await out.close();
  } catch (e) { await out.abort(e).catch(() => {}); throw e; }
}
// Looks at a zip of so many bytes as it goes by, all of which goes on whatever it is: its sum tells first whether it came whole. see: a part of it, in order; end: that was all; bad: the name of the first file that can't be, or "" for the zip itself
function looked(size) {
  const utf = new TextDecoder("utf-8", { fatal: true }), files = new Map(), look = {}; let at = 0, skip = 0, have = new Uint8Array(0), dir = -1;
  const no = (name = "") => { look.bad = name.replace(/[\p{Cc}\p{Cf}]/gu, "").slice(0, 100); throw new Error("not a story: " + look.bad); }, latin = (b) => String.fromCharCode(...b);
  // one file's beginning: how many of the bytes at hand it takes, 0 when there are too few yet
  const file = (b, v) => {
    if (b.length < 4) return 0; if (v.getUint32(0, true) !== 0x04034b50) { dir = at; return 0; } if (b.length < 30) return 0;
    const crc = v.getUint32(14, true), n = v.getUint32(22, true), name_ = v.getUint16(26, true), pad = v.getUint16(28, true), head = 30 + name_ + pad; if (name_ > 900 || pad > 3 || files.size >= 5000) no(); if (b.length < head + Math.min(n, 16)) return 0;
    let name; try { name = utf.decode(b.subarray(30, 30 + name_)); } catch (e) { no(); } const kind = (FILE.exec(name) || [])[1], low = name.toLowerCase(), first = latin(b.subarray(head, head + Math.min(n, 16)));
    if (!kind || !Object.hasOwn(KINDS, kind.toLowerCase()) || files.has(low)) no(name); const begin = KINDS[kind.toLowerCase()]; if (n && (begin ? !begin.test(first) : /\0|^MZ/.test(first))) no(name);
    if (v.getUint16(6, true) & ~0x800 || v.getUint16(8, true) || v.getUint32(18, true) !== n || b.subarray(30 + name_, head).some(Boolean) || at + head + n > size) no(name);
    files.set(low, { name, at, n, crc }); skip = n; return head;
  };
  // the list at the end says the same of the same files, and nothing comes after it
  const list = (b, v) => {
    let p = 0; for (const f of files.values()) {
      if (p + 46 > b.length || v.getUint32(p, true) !== 0x02014b50) no(); const l = v.getUint16(p + 28, true), name = latin(b.subarray(p + 46, p + 46 + l)); if (name !== latin(new TextEncoder().encode(f.name))) no(f.name);
      if (v.getUint16(p + 10, true) || v.getUint32(p + 16, true) !== f.crc || v.getUint32(p + 20, true) !== f.n || v.getUint32(p + 24, true) !== f.n || v.getUint16(p + 30, true) || v.getUint16(p + 32, true) || v.getUint32(p + 38, true) || v.getUint32(p + 42, true) !== f.at) no(f.name); p += 46 + l;
    }
    if (!files.size || p + 22 !== b.length || v.getUint32(p, true) !== 0x06054b50 || v.getUint32(p + 4, true) || v.getUint16(p + 8, true) !== files.size || v.getUint16(p + 10, true) !== files.size || v.getUint32(p + 12, true) !== p || v.getUint32(p + 16, true) !== dir || v.getUint16(p + 20, true)) no();
  };
  Object.assign(look, {
    see(chunk) {
      if (look.bad !== undefined) return;
      try { let b = chunk; while (b.length) {
        if (skip) { const n = Math.min(skip, b.length); skip -= n; at += n; b = b.subarray(n); continue; }
        if (have.length) { const all = new Uint8Array(have.length + b.length); all.set(have); all.set(b, have.length); b = all; have = new Uint8Array(0); }
        const n = dir < 0 ? file(b, new DataView(b.buffer, b.byteOffset, b.byteLength)) : 0; if (!n) { if (b.length > 2e6) no(); have = b.slice(); break; } at += n; b = b.subarray(n);
      } } catch (e) { if (look.bad === undefined) throw e; }
    },
    end() { if (look.bad === undefined) try { if (dir < 0) no(); list(have, new DataView(have.buffer, have.byteOffset, have.byteLength)); } catch (e) { if (look.bad === undefined) throw e; } },
  });
  return look;
}
// The sides of a JPEG, as its frame says: a small file can claim a picture that fills the memory of a phone.
function sides(b) {
  for (let p = 2; p + 9 < b.length && b[p] === 0xff;) { const k = b[p + 1]; if (k >= 0xc0 && k <= 0xc2) return [b[p + 5] << 8 | b[p + 6], b[p + 7] << 8 | b[p + 8]]; if (k === 0xda || k === 0xd9) break; p += 2 + (b[p + 2] << 8 | b[p + 3]); }
  return [0, 0];
}
async function upload(req, env, id) {
  // no signature here: only the file that a signed request named fits, and it has five tries
  if (+req.headers.get("content-length") > MAX) refuse(413, "The story is too large.");
  const up = await env.DB.prepare("UPDATE uploads SET tries = tries + 1 WHERE id = ? AND sha = ? AND tries < 5 RETURNING sha, size, signed, title, tags, others").bind(id, new URL(req.url).searchParams.get("sha") || "").first();
  if (!up) refuse(404, "Nothing waits for this upload. Publish again.");
  if (+req.headers.get("content-length") !== up.size || !req.body) refuse(400, "The upload was cut off. Publish once more.");
  const at = `${id}/${up.signed}`;
  // (looked through on its way in, so that nothing but a story's own files is ever handed out from here)
  const zip = looked(up.size), room_ = new FixedLengthStream(up.size), through = pour(req.body, room_.writable, zip).catch(() => {});
  try { await env.FILES.put(at, room_.readable, { sha256: up.sha, httpMetadata: { contentType: "application/zip" } }); await through; } catch (e) { console.log("upload: " + e.message); refuse(400, "The upload was damaged on its way. Publish once more."); }
  if (zip.bad !== undefined) { await env.DB.prepare("DELETE FROM uploads WHERE id = ? AND sha = ? AND signed = ?").bind(id, up.sha, up.signed).run(); await unused(env, [{ id, file: up.signed }]); refuse(400, "The library can't take this file: {file}. A story is its text, PNG or JPEG pictures, MP3 sounds, MP4 videos, fonts and a skin.css.", { file: zip.bad || "story.zip" }); }
  const old = await story(env, id), trusted = old ? (await keyRow(env, old.key)).trusted : 0;
  // an update leaves the index until the owner has seen it, unless they trust this author. With AUTO_APPROVE it stays, and
  // a new story joins at once, both as ones the owner hasn't seen (2); what was taken down (-1) stays out, deleted and sent again too
  const [r] = await env.DB.batch([
    env.DB.prepare(`UPDATE stories SET file = ?3, status = CASE status WHEN 'wait' THEN 'live' ELSE status END, listed = CASE WHEN ?5 = 1 AND listed > 0 THEN listed WHEN ?6 = 1 AND (listed > 0 OR status = 'wait' AND listed = 0) THEN 2 ELSE MIN(listed, 0) END, changed = ?4,
      genre = CASE WHEN adult = 1 THEN 'adult' ELSE (SELECT genre FROM uploads WHERE id = ?1) END, words = ?7,
      (sha, size, title, author, about, langs, tags, app, unlisted, support, cover) = (SELECT sha, size, title, COALESCE(${CALLED}, author), about, langs, tags, app, unlisted, support, COALESCE(cover, stories.cover) FROM uploads WHERE id = ?1)
      WHERE id = ?1 AND status <> 'deleted' AND EXISTS (SELECT 1 FROM uploads WHERE id = ?1 AND sha = ?2 AND signed = ?3)`).bind(id, up.sha, up.signed, Date.now(), trusted, env.AUTO_APPROVE === "yes" ? 1 : 0, wordsOf(up.title, up.tags)),
    // whose endings the app's are: that stays when a later update has no app, and the app moves only to another story of the same author
    env.DB.prepare("INSERT INTO apps SELECT app ->> 'id', id, key FROM stories WHERE id = ?1 AND file = ?2 AND app IS NOT NULL ON CONFLICT DO UPDATE SET story = excluded.story WHERE key = excluded.key").bind(id, up.signed),
    env.DB.prepare("DELETE FROM uploads WHERE id = ?1 AND sha = ?2 AND signed = ?3").bind(id, up.sha, up.signed),
    ...(old && old.status === "wait" ? setCowriters(env, id, [], up.signed, "file") : []), // (whoever accepted a story that was deleted since didn't accept this one)
    ...setCowriters(env, id, up.others && JSON.parse(up.others), up.signed, "file"),
  ]);
  const now = await story(env, id);
  if (!now || now.file !== up.signed) await unused(env, [{ id, file: up.signed }]); // (it can be an older version already)
  if (!r.meta.changes) refuse(409, "The story was changed meanwhile. Publish again.");
  await sift(env, id); // (the version before is kept)
  return placed(now);
}
// where readers find it now
const out = (s) => !!s.unlisted || s.genre === "adult"; // (one for adults never is in the list)
const placed = (s) => ({ id: s.id, listed: s.status === "live" && s.listed > 0 && !out(s), unlisted: out(s), ...(s.status !== "live" && { hidden: true }) });

// How a story is shown, changed with no upload: its files, its address and its app stay. New words or a new picture go back to
// the owner's New as an update does (see upload); ticking Unlisted alone changes nothing they looked at.
async function edit(env, m, more, key, s) {
  const known = await keyRow(env, key), x = await shown(m, more, known), others = await cowriters(env, m, key);
  if (known.blocked) refuse(403, "This key can't publish here any more.");
  if (!["live", "hidden"].includes(s.status)) refuse(409, "This story isn't out yet. Publish it first.");
  if (x.cover && !await room(env, key, "", 0)) refuse(507, "The library is full. Nothing was changed.");
  const [r] = await env.DB.batch([env.DB.prepare(`UPDATE stories SET (listed, changed) = (SELECT CASE WHEN same OR ?12 = 1 AND listed > 0 THEN listed WHEN ?13 = 1 AND listed > 0 THEN 2 ELSE MIN(listed, 0) END, CASE WHEN same THEN changed ELSE ?14 END
      FROM (SELECT title = ?4 AND author = COALESCE(${CALLED}, ?5) AND about = ?6 AND (genre = ?7 OR adult = 1) AND tags = ?8 AND support IS ?10 AND ?11 IS NULL AND COALESCE(?16, langs) = langs AS same)),
      title = ?4, author = COALESCE(${CALLED}, ?5), about = ?6, langs = COALESCE(?16, langs), genre = CASE WHEN adult = 1 THEN 'adult' ELSE ?7 END, tags = ?8, words = ?15, unlisted = ?9, support = ?10, cover = COALESCE(?11, cover), signed = ?3
      WHERE id = ?1 AND key = ?2 AND signed < ?3 AND status IN ('live', 'hidden')`)
    .bind(s.id, key, m.at, x.title, x.author, x.about, x.genre, x.tags, x.unlisted, x.support, x.cover, known.trusted, env.AUTO_APPROVE === "yes" ? 1 : 0, Date.now(), wordsOf(x.title, x.tags), langsOf(m) || null), ...setCowriters(env, s.id, others, m.at, "signed")]);
  if (!r.meta.changes) refuse(409, "The story was changed meanwhile. Save once more.");
  await sift(env, s.id);
  return placed(await story(env, s.id));
}

// A key has one name, shown on all its stories, and no other key can have it, nor one that this one had before: links to the page
// of that name lead to the new one. A change goes to the older versions and an update on its way too. It makes no new version,
// so "changed" stays; the owner looks at it as at an edit. (own: only for a key that has a passkey)
const own = (env, key, mark) => env.DB.prepare("INSERT INTO names (name, key, made) SELECT ?1, ?2, ?3 WHERE (SELECT COUNT(*) FROM names WHERE key = ?2) < ?4 AND EXISTS (SELECT 1 FROM boxes WHERE key = ?2 AND app = 0) ON CONFLICT DO NOTHING").bind(mark, key, Date.now(), NAMES);
const HAVE = "EXISTS (SELECT 1 FROM names n WHERE n.name = ?3 AND n.key = ?1)", OTHERS = $n("Someone else has this name already. Choose a different one.");
function named(x) {
  const name = line(x, 40), mark = markOf(name); if (!mark) refuse(400, "A name needs a letter or a number. It can be made up.");
  if (/[\p{Script=Latin}][\p{L}\p{M}]*[\p{Script=Cyrillic}\p{Script=Greek}]|[\p{Script=Cyrillic}\p{Script=Greek}][\p{L}\p{M}]*\p{Script=Latin}/u.test(name)) refuse(400, "A word of a name can't mix alphabets: some of their letters look the same.");
  return TAKEN.includes(mark) ? refuse(409, OTHERS) : { name, mark };
}
async function profile(env, m, key) {
  const known = await keyRow(env, key), { name, mark } = known.name && (m.name === undefined || m.name === known.name) ? { name: known.name, mark: markOf(known.name) } : named(m.name), links = m.links === undefined ? known.links ?? null : linksOf(m.links), support = m.support === undefined ? known.support ?? null : supportOf(m.support); if (known.blocked) refuse(403, "This key can't publish here any more.");
  const run = (sql, ...with_) => env.DB.prepare(sql).bind(key, name, mark, ...with_), all = `id IN (SELECT id FROM stories WHERE key = ?1) AND author <> ?2 AND ${HAVE}`;
  const r = await env.DB.batch([own(env, key, mark),
    run(`INSERT INTO keys (key, name, links, support) SELECT ?1, ?2, ?4, ?5 WHERE ${HAVE} ON CONFLICT (key) DO UPDATE SET (name, links, support) = (?2, ?4, ?5) WHERE blocked = 0`, links, support),
    run(`UPDATE stories SET author = ?2, listed = CASE WHEN listed <= 0 OR ?4 = 1 THEN listed WHEN ?5 = 1 THEN 2 ELSE 0 END WHERE key = ?1 AND status IN ('live', 'hidden') AND author <> ?2 AND ${HAVE}`, known.trusted, env.AUTO_APPROVE === "yes" ? 1 : 0),
    run(`UPDATE versions SET author = ?2 WHERE ${all}`), run(`UPDATE uploads SET author = ?2 WHERE ${all}`),
    ...(name === known.name ? [] : [env.DB.prepare(`UPDATE stories SET ${SEEN_AGAIN} WHERE status IN ('live', 'hidden') AND id IN (SELECT story FROM coauthors WHERE key = ?1 AND yes = 1) AND (SELECT name FROM keys WHERE key = ?1) = ?2`).bind(key, name, env.AUTO_APPROVE === "yes" ? 1 : 0)])]);
  if (!r[1].meta.changes) { if (await owned(env, mark, key)) refuse(409, OTHERS); refuse(409, "You have changed your name {n} times. Take one of those you had before.", { n: NAMES - 1 }); }
  return me(env, key);
}
const owned = async (env, mark, but = "") => !!await env.DB.prepare("SELECT 1 FROM names WHERE name = ? AND key <> ?").bind(mark, but).first();
async function free(req, env) {
  let x; try { x = JSON.parse(await body(req, 1000)); } catch (e) { if (e instanceof Refused) throw e; } if (!x) refuse(400, "This request is damaged.");
  await countAddress(req, env, "name", LIMITS.name); if (await owned(env, named(x.name).mark)) refuse(409, OTHERS); return {};
}
// what the library has on an author: how they are shown, and whether they have a way back when a device is lost (ways)
const meOf = ({ name, links, support }, w) => ({ ...waysOf(w), name, at: markOf(name), links, support }), me = async (env, key) => { const [a, w] = await env.DB.batch([keyAsk(env, key), waysAsk(env, key)]); return meOf(a.results[0], w.results[0]); };

// The older versions of a story. The database puts one aside whenever a story changes or is deleted (schema.sql).
const FILES_OF = "SELECT DISTINCT id, file, size FROM versions v WHERE NOT EXISTS (SELECT 1 FROM stories s WHERE s.id = v.id AND s.file = v.file)"; // (those no story has now)
const USED = `(SELECT COALESCE(SUM(size), 0) FROM stories) + (SELECT COALESCE(SUM(size), 0) FROM (${FILES_OF})) + (SELECT COALESCE(SUM(size), 0) FROM bits WHERE ready = 1)`;
// what readers see now is no older version, also when it was one
const OLDER = "NOT EXISTS (SELECT 1 FROM stories s WHERE s.id = v.id AND s.file = v.file AND (s.title, s.author, s.about, s.tags) = (v.title, v.author, v.about, v.tags) AND (s.genre = v.genre OR s.adult = 1) AND s.cover IS v.cover)";
// takes these away for good, with the files nothing else has. until: when each was replaced
// (however many they are, in a few requests, as Cloudflare counts those)
async function discard(env, list) {
  if (!list.length) return;
  const { results } = await env.DB.prepare("DELETE FROM versions WHERE (id, until) IN (SELECT value ->> 'id', value ->> 'until' FROM json_each(?)) RETURNING id, file").bind(JSON.stringify(list.map(({ id, until }) => ({ id, until })))).all();
  await unused(env, results);
}
// deletes those of these files that nothing names (json_each has an id of its own, so the values are named in full)
async function unused(env, files) {
  if (!files.length) return;
  const lost = (await env.DB.prepare("SELECT DISTINCT value ->> 'id' AS id, value ->> 'file' AS file FROM json_each(?) WHERE (value ->> 'id', value ->> 'file') NOT IN (SELECT id, file FROM stories UNION SELECT id, file FROM versions UNION SELECT id, signed FROM uploads)").bind(JSON.stringify(files.map(({ id, file }) => ({ id, file })))).all()).results.map((r) => `${r.id}/${r.file}`);
  for (let at = 0; at < lost.length; at += 1000) await env.FILES.delete(lost.slice(at, at + 1000)); // (as many as it takes at once)
}
const versionsOf = async (env, id) => (await env.DB.prepare("SELECT id, until, since FROM versions WHERE id = ?").bind(id).all()).results;
// Of those replaced on one day, for a week, in one week, for four, in one month, for a year, and in one year, for three, the one that readers saw the longest is kept, so that
// a thief's can't push out the author's. The last one stays too, in case the story was just deleted or put back by
// mistake. LEAST of them stay for good.
function spare(all, now) {
  const best = new Map(), long = (v) => v.until - v.since, order = [...all].sort((a, b) => long(b) - long(a) || b.until - a.until);
  for (const v of order) {
    const age = now - v.until, day = new Date(v.until).toISOString(), when = age < WEEK ? day.slice(0, 10) : age < 4 * WEEK ? "week " + Math.floor(v.until / WEEK) : age < YEAR ? day.slice(0, 7) : age < YEARS ? day.slice(0, 4) : "";
    if (when && !best.has(when)) best.set(when, v);
  }
  const keep = new Set(best.values()); if (all.length) keep.add(all.reduce((a, b) => (b.until > a.until ? b : a))); for (const v of order) if (keep.size < LEAST) keep.add(v);
  return all.filter((v) => !keep.has(v));
}
async function sift(env, id) {
  await discard(env, spare(await versionsOf(env, id), Date.now()));
}
// Whether there is room for this many bytes more. Older versions make way: first those of this author, then the oldest.
// (an update counts beside the version it will replace, as that is kept; what waits for this story, id, is replaced)
async function room(env, key, id, size) {
  const { n, pics } = await env.DB.prepare(`SELECT ${USED} + (SELECT COALESCE(SUM(size), 0) FROM uploads WHERE id <> ?1) AS n, (SELECT COALESCE(SUM(LENGTH(cover)), 0) FROM stories) + (SELECT COALESCE(SUM(LENGTH(cover)), 0) FROM versions) + (SELECT COALESCE(SUM(LENGTH(cover)), 0) FROM uploads WHERE id <> ?1) AS pics`).bind(id).first();
  let over = n + size - ALL, much = pics - PICTURES; if (over <= 0 && much <= 0) return true;
  const { results } = await env.DB.prepare(`SELECT v.id, v.file, MAX(LENGTH(v.cover)) AS one, SUM(LENGTH(v.cover)) AS pics, json_group_array(v.until) AS until, CASE WHEN EXISTS (SELECT 1 FROM stories s WHERE s.id = v.id AND s.file = v.file) THEN 0 ELSE v.size END AS size
    FROM versions v GROUP BY v.id, v.file ORDER BY (SELECT key FROM stories s WHERE s.id = v.id) = ? DESC, MAX(v.until)`).bind(key).all(), go = [];
  for (const v of results) { if (over <= 0 && much <= 0) break; if (over > 0 && v.size || much > 0 && v.pics) { go.push(v); over -= v.size; much -= v.pics || 0; } }
  if (over > 0 || much > 0) return false; // (nothing goes for a story that wouldn't fit even so)
  await discard(env, go.flatMap((v) => JSON.parse(v.until).map((until) => ({ id: v.id, until }))));
  return true;
}
// m.do: "versions" lists them, "restore" puts one back in the story's place, as an update would, and "clear" takes them all away.
async function versions(env, m, key, s) {
  const id = s.id;
  if (m.do === "versions") return { versions: (await env.DB.prepare(`SELECT until, since, title, size FROM versions v WHERE id = ? AND ${OLDER} ORDER BY until DESC`).bind(id).all()).results };
  const known = await keyRow(env, key); if (known.blocked) refuse(403, "This key can't publish here any more.");
  // (whether it is unlisted and shows donation links stays as it is, and a deleted story comes back as it was in that when it was deleted, whichever version is chosen)
  if (m.do === "clear") { await discard(env, await versionsOf(env, id)); return {}; }
  if (m.at <= s.signed) refuse(409, "A newer request was here already. Load the page again.");
  const it = await env.DB.prepare("SELECT file FROM versions WHERE id = ? AND until = ?").bind(id, Number(m.until)).first(), none = () => refuse(409, "This version isn't there any more. Load the page again.");
  if (!it || !await env.FILES.head(`${id}/${it.file}`)) none();
  const r = await env.DB.prepare(`UPDATE stories SET (file, sha, size, title, author, about, langs, genre, tags, words, cover, app) = (SELECT file, sha, size, title, COALESCE(${CALLED}, author), about, langs, CASE WHEN stories.adult = 1 THEN 'adult' ELSE genre END, tags, words, cover, app FROM versions WHERE id = ?1 AND until = ?2),
      unlisted = CASE status WHEN 'deleted' THEN (SELECT unlisted FROM versions WHERE id = ?1 ORDER BY until DESC LIMIT 1) ELSE unlisted END,
      support = CASE status WHEN 'deleted' THEN (SELECT support FROM versions WHERE id = ?1 ORDER BY until DESC LIMIT 1) ELSE support END,
      listed = CASE WHEN ?5 = 1 AND listed > 0 THEN listed WHEN ?6 = 1 AND (listed > 0 OR status = 'deleted' AND listed = 0) THEN 2 ELSE MIN(listed, 0) END, status = CASE status WHEN 'deleted' THEN (SELECT status FROM versions WHERE id = ?1 ORDER BY until DESC LIMIT 1) ELSE status END, changed = MAX(?7, changed + 1), signed = ?4
      WHERE id = ?1 AND key = ?3 AND signed < ?4 AND status IN ('live', 'hidden', 'deleted') AND EXISTS (SELECT 1 FROM versions WHERE id = ?1 AND until = ?2)`).bind(id, Number(m.until), key, m.at, known.trusted, env.AUTO_APPROVE === "yes" ? 1 : 0, Date.now()).run();
  if (!r.meta.changes) none();
  await sift(env, id);
  return placed(await story(env, id));
}

// down: by the owner, who wants all of it gone. Its author can bring it back for GONE_FOR
async function erase(env, s, down = false) {
  // the row stays, so that the address is never another author's
  const [sent] = await env.DB.batch([
    env.DB.prepare("SELECT signed AS file FROM uploads WHERE id = ?").bind(s.id),
    env.DB.prepare("UPDATE stories SET status = 'deleted', listed = CASE WHEN ?2 = 1 OR listed < 0 THEN -1 ELSE 0 END, title = '', author = '', about = '', langs = '', genre = '', tags = '', words = '', sha = '', file = 0, size = 0, cover = NULL, app = NULL, unlisted = 0, support = NULL, changed = MAX(?3, changed + 1) WHERE id = ?1").bind(s.id, down ? 1 : 0, Date.now()),
    // (an app that the author published with another story too goes back to that one)
    env.DB.prepare("UPDATE apps SET story = COALESCE((SELECT id FROM stories WHERE key = apps.key AND app ->> 'id' = apps.app AND status = 'live' ORDER BY changed DESC LIMIT 1), story) WHERE story = ?").bind(s.id),
    env.DB.prepare("DELETE FROM uploads WHERE id = ?").bind(s.id), env.DB.prepare("DELETE FROM reports WHERE id = ?1 AND ?2 = 1").bind(s.id, down ? 1 : 0)]); // (its author can bring it back, and what was said of it with it)
  if (sent.results.length) await env.FILES.delete(sent.results.map((x) => `${s.id}/${x.file}`)); // (the bucket refuses an empty list, though not on a developer's machine)
  if (down) await env.DB.batch([env.DB.prepare("DELETE FROM jots WHERE tester IN (SELECT id FROM testers WHERE story = ?)").bind(s.id), env.DB.prepare("DELETE FROM testers WHERE story = ?").bind(s.id), env.DB.prepare("DELETE FROM coauthors WHERE story = ? AND yes >= 0").bind(s.id)]);
  if (down) await discard(env, await versionsOf(env, s.id)); else await sift(env, s.id);
}

const MINE = `SELECT id, title, author, about, langs, genre, tags, cover IS NOT NULL AS cover, status, listed, unlisted, support, changed, sha, json_extract(app, '$.id') AS app, EXISTS (SELECT 1 FROM versions v WHERE v.id = stories.id AND ${OLDER}) AS older, ${OTHERS_OF} FROM stories WHERE key = ? AND status IN ('live', 'hidden') ORDER BY changed DESC LIMIT 200`;
const SHARED = `SELECT stories.id, title, author, about, langs, genre, tags, cover IS NOT NULL AS cover, listed, unlisted, changed, w.yes, ${OTHERS_OF} FROM coauthors w JOIN stories ON stories.id = w.story WHERE w.key = ? AND w.yes >= 0 AND status = 'live' ORDER BY w.yes, changed DESC LIMIT 200`; // (what others published with this author)
const GONE_OF = "SELECT s.id, s.changed, v.title FROM stories s JOIN versions v ON v.id = s.id AND v.until = (SELECT MAX(until) FROM versions WHERE id = s.id) WHERE s.key = ? AND s.status = 'deleted' ORDER BY s.changed DESC LIMIT 200";
async function author(req, env) {
  const { m, key, more } = await signed(req, env);
  const what = ["me", "mine", "passkeys", "apps", "versions"].includes(m.do) ? "look" : ["testers", "done"].includes(m.do) ? "tests" : "author", most = LIMITS[what]; // (what changes nothing is asked for at each visit of a page)
  if (m.do === "lock" && m.app !== true) { await countAddress(req, env, what, most); others(env, key); return lock(env, m, key, await vouched(env, key, m)); }
  // The database can be half the world away, so it is asked as few times as can be: first the count of this address with the passkey, then the wider count with what the page shows.
  const near = await who(req, env, 3), at = await who(req, env, 4), wide = near === at ? [] : [hit(env, near, what + " near", 3 * most)];
  const [n, box] = await env.DB.batch([hit(env, at, what, most), boxAsk(env, key, m.by)]), row = box.results[0], mine = m.do === "mine" && row && key !== env.ADMIN_KEY; counted(n.results[0], at);
  const asks = [...wide, ...mine ? [keyAsk(env, key), waysAsk(env, key), env.DB.prepare(MINE).bind(key), env.DB.prepare(GONE_OF).bind(key), env.DB.prepare(SHARED).bind(key)] : []], got = asks.length ? (await env.DB.batch(asks)).map((x) => x.results) : [];
  if (wide.length) counted(got.shift()[0], near);
  others(env, key); held(m, row);
  if (mine) return { ...meOf(got[0][0], got[1][0]), stories: got[2].map((s) => withOthers(s, true)), gone: got[3], shared: got[4].map((s) => ({ ...withOthers(s), by: markOf(s.author) })) };
  if (m.do === "me") return me(env, key);
  if (m.do === "lock") return lock(env, m, key, m.by);
  if (m.do === "apps") return { boxes: (await env.DB.prepare("SELECT box FROM boxes WHERE key = ? AND app = 1 ORDER BY made DESC").bind(key).all()).results.map((x) => x.box) };
  if (m.do === "passkeys") return { passkeys: await each((await env.DB.prepare("SELECT id, name, made, synced FROM boxes WHERE key = ? AND app = 0 ORDER BY made").bind(key).all()).results, async (p) => ({ ...p, id: await mark(p.id) })) };
  if (m.do === "drop") return drop(env, m, key);
  if (m.do === "profile") return profile(env, m, key);
  if (m.do === "join") return join(env, m, key);
  if (m.do === "alone") { await env.DB.prepare("INSERT INTO keys (key, alone) VALUES (?, 1) ON CONFLICT (key) DO UPDATE SET alone = 1").bind(key).run(); return {}; }
  if (m.do === "lend") return lend(req, env, m, key);
  const past = ["versions", "restore", "clear"].includes(m.do); if (!past && !["edit", "delete", "testers", "tester", "untest", "done"].includes(m.do)) refuse(400, "This request is damaged.");
  const s = await story(env, String(m.id));
  if (!s || s.key !== key || s.status === "deleted" && !past) refuse(403, "This key has no such story.");
  if (past) return versions(env, m, key, s);
  if (m.do === "edit") return edit(env, m, more, key, s);
  if (m.do !== "delete") return tests(env, m, key, s);
  await erase(env, s);
  return {};
}

// Test mode: an author gives links to their test readers, each with a name of its own. The player (web/player.html, csNote) sends what
// they write on a message as they write it, and the author's editor lists it (site/write.js, jotsPanel).
async function tests(env, m, key, s) {
  if (m.do === "tester") {
    const name = line(m.name, 60), id = newId(26); if (!name) refuse(400, "Give the link a name first, of the reader or group it is for.");
    const { meta } = await env.DB.prepare("INSERT INTO testers (key, id, story, made, name) SELECT ?3, ?1, ?2, ?5, ?4 WHERE (SELECT COUNT(*) FROM testers WHERE story = ?2 AND ended = 0) < ?6").bind(id, s.id, key, name, Date.now(), TESTERS).run();
    if (!meta.changes) refuse(409, $n("This story has {n} tester links already. Turn one off first."), { n: TESTERS });
    return { id };
  }
  if (m.do === "untest") { await env.DB.prepare("UPDATE testers SET ended = ? WHERE id = ? AND story = ? AND key = ? AND ended = 0").bind(Date.now(), String(m.tester), s.id, key).run(); return {}; }
  if (m.do === "done") { // (as the author saw it: one that its reader changed meanwhile stays)
    await env.DB.prepare("UPDATE jots SET done = ?1 WHERE tester = ?2 AND id = ?3 AND changed = ?4 AND tester IN (SELECT id FROM testers WHERE story = ?5 AND key = ?6)").bind(m.back === true ? 0 : Date.now(), String(m.tester), String(m.jot), +m.changed || 0, s.id, key).run(); return {};
  }
  const JOT = "SELECT j.tester, j.id, j.body, j.changed, t.name FROM jots j JOIN testers t ON t.id = j.tester WHERE t.story = ? AND t.key = ? AND ";
  const [links, notes, last] = await env.DB.batch([
    env.DB.prepare("SELECT id, name, made, (SELECT COUNT(*) FROM jots WHERE tester = testers.id) AS notes FROM testers WHERE story = ? AND key = ? AND ended = 0 ORDER BY made").bind(s.id, key),
    env.DB.prepare(JOT + "j.done = 0 ORDER BY j.made").bind(s.id, key), env.DB.prepare(JOT + "j.done > 0 ORDER BY j.done DESC LIMIT 1").bind(s.id, key)]);
  const jot = ({ body, ...x }) => ({ ...JSON.parse(body), ...x });
  return { links: links.results, notes: notes.results.map(jot), last: last.results.map(jot)[0] || null };
}
// From a test reader, who has no account: the link is what lets them. Without a note, it only says whether the link works.
async function jot(req, env) {
  if (req.headers.get("origin") !== new URL(req.url).origin) refuse(403, "Send it from the page itself.");
  let m; try { m = JSON.parse(await body(req, 1e5)); } catch (e) { if (e instanceof Refused) throw e; refuse(400, "This request is damaged."); }
  await countAddress(req, env, "jot", LIMITS.jot); if (!m || typeof m !== "object") refuse(400, "This request is damaged.");
  const { results: [t], meta: { size_after: size } } = await env.DB.prepare("SELECT t.id, t.story, t.key FROM testers t JOIN stories s ON s.id = t.story AND s.key = t.key AND s.status = 'live' WHERE t.id = ? AND t.story = ? AND t.ended = 0").bind(String(m.test), String(m.story)).all();
  if (!t) refuse(410, "There is nothing here.");
  const n = m.jot; if (!n) return {}; if (typeof n !== "object" || !/^[0-9a-f]{32}$/.test(n.id)) refuse(400, "This request is damaged.");
  if (n.gone) { await env.DB.prepare("DELETE FROM jots WHERE tester = ? AND id = ?").bind(t.id, n.id).run(); return {}; }
  const text = (v, most) => (typeof v === "string" ? v.replace(/[\p{Cs}\0-\x08\x0b-\x1f]/gu, "").slice(0, most) : ""), variables = []; let room = 4000;
  for (const [k, v] of Object.entries(n.variables && typeof n.variables === "object" ? n.variables : {}).slice(0, 200)) { const x = [text(k, 100), text(String(v), 200)]; if ((room -= x[0].length + x[1].length) < 0) break; variables.push(x); }
  const note = text(n.note, 2000).trim(); if (!note) refuse(400, "This request is damaged.");
  const kept = JSON.stringify({ passage: text(n.passage, 300), who: text(n.who, 200), kind: text(n.kind, 20), text: text(n.text, 2000), file: text(n.file, 300), lang: text(n.lang, 20), note, variables });
  // (sent once more, as its answer was lost: what the author did with it stays)
  const { meta } = await env.DB.prepare("INSERT INTO jots (tester, id, body, made, changed) SELECT ?1, ?2, ?3, ?4, ?4 WHERE EXISTS (SELECT 1 FROM jots WHERE tester = ?1 AND id = ?2) OR (?10 AND (SELECT COUNT(*) FROM jots WHERE done = 0 AND tester = ?1) < ?9 AND (SELECT COUNT(*) FROM jots WHERE done = 0 AND tester IN (SELECT id FROM testers WHERE story = ?5 AND ended = 0)) < ?6 AND (SELECT COUNT(*) FROM jots WHERE done = 0 AND tester IN (SELECT id FROM testers WHERE key = ?7)) < ?8) ON CONFLICT (tester, id) DO UPDATE SET done = CASE WHEN body = excluded.body THEN done ELSE 0 END, changed = CASE WHEN body = excluded.body THEN changed ELSE excluded.changed END, body = excluded.body")
    .bind(t.id, n.id, kept, Date.now(), t.story, JOTS, t.key, JOTS_ALL, JOTS_LINK, (size || 0) < DB_ROOM ? 1 : 0).run();
  if (!meta.changes) refuse(409, "This can't be done here.");
  return {};
}
const LISTS = { "new": "status = 'live' AND listed <> 1", reported: "status <> 'deleted' AND EXISTS (SELECT 1 FROM reports r WHERE r.id = s.id)", hidden: "status = 'hidden'", listed: "status = 'live' AND listed > 0" };
async function admin(req, env) {
  const { m, key } = await signed(req, env);
  if (!env.ADMIN_KEY || key !== env.ADMIN_KEY) refuse(403, "This isn't the owner's key."); // (it has no passkey: author refuses it)
  const run = (sql, ...with_) => env.DB.prepare(sql).bind(...with_).run();
  if (m.do === "list") {
    if (!Object.hasOwn(LISTS, m.what)) refuse(400, "No such list.");
    const { results } = await env.DB.prepare(`SELECT s.id, s.key, status, listed, unlisted, s.support, title, author, about, langs, genre, adult, tags, size, changed, COALESCE(k.trusted, 0) AS trusted, COALESCE(k.blocked, 0) AS blocked,
      (SELECT json_group_array(json_object('reason', reason, 'words', words, 'at', at)) FROM reports r WHERE r.id = s.id) AS reports,
      ${OTHERS_OF.replace("stories.id", "s.id")}
      FROM stories s LEFT JOIN keys k ON k.key = s.key WHERE ${LISTS[m.what]} AND changed < ? ORDER BY changed DESC LIMIT 100`).bind(Number.isSafeInteger(m.before) ? m.before : 9e15).all();
    const { n } = await env.DB.prepare(`SELECT ${USED} AS n`).first();
    return { stories: results.map((s) => ({ ...withOthers(s), unlisted: +out(s), reports: JSON.parse(s.reports) })), used: n, most: ALL };
  }
  const s = await story(env, String(m.id));
  if (!s || s.status === "deleted" && !(await versionsOf(env, s.id)).length) refuse(404, "No such story.");
  if (m.do === "peek") { const till = Date.now() + 36e5; return { path: `/${s.id}~${till}.${await mac(env, `peek ${s.id} ${till} ${s.changed}`)}/`, changed: s.changed, author: s.author, with: (await env.DB.prepare(`SELECT ${NAMED} AS l FROM stories WHERE id = ?`).bind(s.id).first()).l }; } // (opens this version only)
  const trust = (what, on) => run(`INSERT INTO keys (key, ${what}) SELECT key, ?2 FROM stories WHERE id = ?1 ON CONFLICT DO UPDATE SET ${what} = ?2`, s.id, on);
  if (m.do === "approve") {
    // only the version that was looked at, by the name it had then
    const r = await run(`UPDATE stories SET status = 'live', listed = 1 WHERE id = ?1 AND changed = ?2 AND author = COALESCE(?3, author) AND ${NAMED} = COALESCE(?4, ${NAMED}) AND status IN ('live', 'hidden')`, s.id, m.changed ?? 0, m.author ?? null, m.with ?? null);
    if (!r.meta.changes) refuse(409, "The author has just changed this story. Load the list again.");
    await run("DELETE FROM reports WHERE id = ?", s.id);
  }
  else if (m.do === "unlist") { await run("UPDATE stories SET status = 'live', listed = -1 WHERE id = ? AND status IN ('live', 'hidden')", s.id); await run("DELETE FROM reports WHERE id = ?", s.id); }
  else if (m.do === "hide") await run("UPDATE stories SET status = 'hidden', listed = -1 WHERE id = ? AND status IN ('live', 'hidden')", s.id);
  else if (m.do === "adult") await run("UPDATE stories SET genre = 'adult', adult = 1 WHERE id = ?", s.id); // (an update can't change it)
  else if (m.do === "delete") await erase(env, s, true);
  else if (m.do === "trust") await trust("trusted", 1);
  else if (m.do === "untrust") await trust("trusted", 0);
  else if (m.do === "unblock") await trust("blocked", 0);
  else if (m.do === "block") { await trust("blocked", 1); await run("DELETE FROM uploads WHERE id IN (SELECT id FROM stories WHERE key = (SELECT key FROM stories WHERE id = ?))", s.id); await run("UPDATE stories SET status = 'hidden', listed = -1 WHERE key = (SELECT key FROM stories WHERE id = ?) AND status = 'live'", s.id); }
  else refuse(400, "No such thing to do.");
  await caches.default.delete(new URL("/api/stories", req.url).href);
  return {};
}

const SHOWN = "listed > 0 AND unlisted = 0 AND genre <> 'adult' AND status = 'live'";
// The stories in the list, the newest first, PAGE at a time: ?q= words that are all in a title or the tags, ?genre=, ?lang=, and
// ?after= the last one of the page before. ?by= an author's name, or one they had before: only theirs, and how they are shown on
// their page. ?order=top: those with the most endings that aren't early ones first (ending). Those for adults are never in it.
async function index(req, env, ctx) {
  const url = new URL(req.url), ask = (k) => url.searchParams.get(k) || "", words = [...new Set(plain(line(ask("q"), 100)).split(/[\s,#]+/).filter(Boolean))].slice(0, 10), genre = GENRES.includes(ask("genre")) ? ask("genre") : "", lang = /^[a-z]{2,3}$/.test(ask("lang")) ? ask("lang") : "", by = markOf(line(ask("by"), 100));
  const top = ask("order") === "top", [, ends, changed, id] = (top ? /^(\d{1,15})~(\d{1,15})~([A-Za-z0-9-]{1,80})$/ : /^()(\d{1,15})~([A-Za-z0-9-]{1,80})$/).exec(ask("after")) || [], at = new URL("/api/stories", url);
  for (const [k, v] of [["q", words.join(" ")], ["genre", genre], ["lang", lang], ["by", by], ["order", top ? "top" : ""], ["after", id ? `${top ? ends + "~" : ""}${changed}~${id}` : ""]]) if (v) at.searchParams.set(k, v);
  const head = { ...SAFE, "content-type": "application/json", "access-control-allow-origin": "*", "cache-control": "public, max-age=60" };
  const kept = await caches.default.match(at.href); if (kept) return new Response(kept.body, { headers: head }); // (what Cloudflare kept says four hours to the browser)
  if (at.search && at.search !== "?order=top") await countAddress(req, env, "search", LIMITS.search);
  const first = !top && !words.length && !genre && !lang && !id && !by;
  const them = by && await env.DB.prepare("SELECT k.key, k.name, k.links, k.support FROM names n JOIN keys k ON k.key = n.key WHERE n.name = ? AND k.blocked = 0").bind(by).first();
  const { results } = await env.DB.prepare(`SELECT id, title, author, about, langs, genre, tags, changed, ends, cover IS NOT NULL AS cover, ${OTHERS_OF} FROM stories WHERE ${SHOWN} ${by ? "AND (key = ?1 OR id IN (SELECT story FROM coauthors WHERE key = ?1 AND yes = 1))" : ""} ${genre ? "AND genre = ?" : ""} ${lang ? "AND (char(32) || langs || char(32) LIKE ? OR char(32) || langs LIKE ?)" : ""}
    ${words.map(() => "AND instr(words, ?) > 0").join(" ")} ${id ? `AND (${top ? "ends, " : ""}changed, id) < (${top ? "?, " : ""}?, ?)` : ""} ORDER BY ${top ? "ends DESC, " : ""}changed DESC, id DESC LIMIT ${PAGE + 1}`).bind(...(by ? [them ? them.key : ""] : []), ...(genre ? [genre] : []), ...(lang ? [`% ${lang} %`, `% ${lang}-%`] : []), ...words, ...(id ? [...(top ? [+ends] : []), +changed, id] : [])).all();
  const out = { stories: results.slice(0, PAGE).map(({ ends: n, ...s }) => ({ ...withOthers(s), by: markOf(s.author) })) }, last = results[PAGE - 1]; if (results.length > PAGE) out.after = `${top ? last.ends + "~" : ""}${last.changed}~${last.id}`;
  if (by) out.author = them ? { name: them.name, at: markOf(them.name), links: them.links, support: them.support } : null;
  if (first) out.genres = (await env.DB.prepare(`SELECT DISTINCT genre FROM stories WHERE ${SHOWN}`).all()).results.map((x) => x.genre); // (to choose from)
  if (first) out.langs = [...new Set((await env.DB.prepare(`SELECT DISTINCT langs FROM stories WHERE ${SHOWN}`).all()).results.flatMap((x) => x.langs.toLowerCase().split(" ")).map((l) => l.split("-")[0]).filter(Boolean))]; // (es-419 is found under es)
  const r = new Response(JSON.stringify(out), { headers: head });
  ctx.waitUntil(caches.default.put(at.href, r.clone()));
  return r;
}

// A reader got to an ending of a story, after so many choices: the player says no more than that (web/player.html, csEndTell).
// An app that holds one story says its own id instead of the story's, as it is made before the story is published.
// An address counts once a day for a story, with the longest way it went. What a story is ranked by are the endings that
// aren't early ones: a quarter of its readers went some way or further, and an ending counts from half of that way on.
async function ending(req, env) {
  if (![env.SITE, ...INAPPS, new URL(req.url).origin].includes(req.headers.get("origin"))) refuse(403, "This is for the player at campfires.ink.");
  let r; try { r = JSON.parse(await body(req, 500)); } catch (e) { if (e instanceof Refused) throw e; refuse(400, "This request is damaged."); }
  if (!r || typeof (r.app || r.story) !== "string" || !Number.isSafeInteger(r.picks) || r.picks < 0x01) refuse(400, "This request is damaged.");
  const s = await story(env, r.app ? (await env.DB.prepare("SELECT story FROM apps WHERE app = ?").bind(r.app).first())?.story ?? "" : r.story);
  if (!s || s.status !== "live") refuse(404, "There is nothing here.");
  await countAddress(req, env, "ending", LIMITS.ending);
  const picks = Math.min(r.picks, 1000), day = Math.floor(Date.now() / DAY), from = await who(req, env, 4), what = "end " + s.id, run = (q, ...x) => env.DB.prepare(q).bind(...x);
  await env.DB.batch([ // (all of it or nothing, so that no two of an address count twice)
    run("UPDATE ends SET n = n - 1 WHERE story = ?1 AND picks = (SELECT n FROM hits WHERE day = ?2 AND who = ?3 AND what = ?4 AND n < ?5)", s.id, day, from, what, picks),
    run("INSERT INTO ends SELECT ?1, ?5, 1 WHERE NOT EXISTS (SELECT 1 FROM hits WHERE day = ?2 AND who = ?3 AND what = ?4 AND n >= ?5) ON CONFLICT DO UPDATE SET n = n + 1", s.id, day, from, what, picks),
    run("INSERT INTO hits VALUES (?1, ?2, ?3, ?4) ON CONFLICT DO UPDATE SET n = MAX(n, ?4)", day, from, what, picks),
    run(`UPDATE stories SET ends = (SELECT COALESCE(SUM(n), 0) FROM ends WHERE story = ?1 AND picks * 2 >=
      (SELECT MAX(picks) FROM (SELECT picks, SUM(n) OVER (ORDER BY picks DESC) AS past FROM ends WHERE story = ?1) WHERE past * 4 >= (SELECT SUM(n) FROM ends WHERE story = ?1))) WHERE id = ?1`, s.id)]);
  return {};
}

// Safari, where a web app is added by hand and opens no links, so that each story is one of its own
const isSafari = (req) => { const a = req.headers.get("user-agent") || ""; return /iPhone|iPad|iPod|Macintosh/.test(a) && !/(?:Chrome|Firefox|Edg)\//.test(a); };
const homeOf = (req, env, s, id) => (isSafari(req) ? `<link rel="manifest" href="/${id}/app.webmanifest">\n<link rel="apple-touch-icon" href="${s.pic ? `/${id}/cover?${s.changed}` : `${esc(env.SITE)}/play/icon-192.png`}">\n<meta name="apple-mobile-web-app-title" content="${esc(s.title)}">\n` : "");

// A story's own page, where its link leads: what it is, and the ways to play it.
const INAPPS = ["https://localhost", "capacitor://localhost"]; // (the Android app and the iPhone's)
const CHAIN = '<svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10 14a4.5 4.5 0 0 0 6.4 0l3.2-3.2a4.5 4.5 0 0 0-6.4-6.4L12 5.6M14 10a4.5 4.5 0 0 0-6.4 0l-3.2 3.2a4.5 4.5 0 0 0 6.4 6.4l1.2-1.2"/></svg>';
const COPY = CHAIN.replace(/<path.*?>/, '<rect x="3" y="3" width="13" height="13" rx="2"/><path d="M20.500 9.500V18q0 2.500-2.500 2.500H9.500"/>');
const SHARE = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 14.5V3m-3.5 3.5L12 3l3.5 3.5M8 9.5H6v11h12v-11h-2"/></svg>';
async function landing(req, env, url, s, id, lang) {
  const support = s.support === "[]" ? null : (await keyRow(env, s.key)).support || s.support; // (its author's, unless the story goes without, "[]". One from before that has its own keeps them until its author has some)
  const $t = TALK[lang], site = esc(env.SITE), at = esc(url.origin), t = esc(s.title), about = esc(s.about || $t("A chat story by {author}", { author: s.author })), agent = req.headers.get("user-agent") || "", apple = /iPhone|iPad|iPod/.test(agent), app = s.app && !apple ? JSON.parse(s.app) : null, gifts = support ? [].concat(JSON.parse(support)) : [], isLink = (g) => g.to.startsWith("https://");
  // on Android the Campfires app can open the story itself; without it, this page comes back with ?app=none
  const live = !url.pathname.includes("~"); // (not a look at one that is hidden)
  const add = live && (!/Firefox\//.test(agent) || /Android/.test(agent)); // (Firefox on a computer installs none)
  const engine = "https://github.com/robdevops/storyengine/releases/tag/nightly-android", none = url.searchParams.get("app") === "none";
  const ours = !/Android/.test(agent) ? "" : none ? `<li><div><h2>${$t("The Campfires app didn't open")}</h2><p>${$t("It isn't on this phone, or it is an old version. Install the newest one, then open this page again.")}</p></div><a class="btn" href="${engine}">${$t("Get Campfires")}</a></li>`
    : `<li><div><h2>${$t("Open it in the Campfires app")}</h2><p>${$t("If you have it on this phone, the story is kept there with your others.")}</p></div><a class="btn" href="${esc(`intent://story/${id}#Intent;scheme=campfire;package=org.robstevens.campfire;S.browser_fallback_url=${encodeURIComponent(`${url.origin}/${id}/?app=none`)};end`)}">${$t("Open the app")}</a></li>`;
  const tag = (k, v) => `<meta property="og:${k}" content="${v}">`, name = (g) => g && $t(g[0].toUpperCase() + g.slice(1)), said = (x) => (lang !== "en" && TAGS.includes(x) ? name(x) : x); // (as in site/library.js, which marks them)
  // a place for donations is a button with its name on it, which opens the link or copies the wallet's address; where it goes is its title
  const gift = (g) => {
    const to = isLink(g) && new URL(g.to), at = `title="${esc(to ? to.href : g.to)}"`;
    return to ? `<a class="btn" href="${esc(to.href)}" ${at} target="_blank" rel="noopener noreferrer nofollow ugc">${esc(g.label || to.host)}</a>` : `<button class="btn copy" type="button" ${at}>${COPY.replace('aria-hidden="true"', `role="img" aria-label="${$t("Copy")}"`)}<span role="status">${esc(g.label)}</span></button>`;
  };
  const body = `<!DOCTYPE html><html lang="${lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="robots" content="noindex"><title>${t}</title>${live ? homeOf(req, env, s, id) : ""}<meta name="description" content="${about}">
${tag("type", "website")}${tag("title", t)}${tag("description", about)}${tag("image", s.pic ? `${at}/${id}/cover` : `${site}/og.png`)}<meta name="twitter:card" content="summary">
<link rel="icon" href="data:image/svg+xml,${esc(encodeURIComponent(FLAME.replace("<svg ", '<svg xmlns="http://www.w3.org/2000/svg" ')))}">
<style>@font-face{font-family:Fig;src:url(${site}/figtree.woff2);font-weight:300 900;font-display:swap}
*{box-sizing:border-box;margin:0}:root{color-scheme:light dark;--ink:light-dark(#1b2340,#eef1fb);--soft:light-dark(#56607f,#aab4d2);--line:light-dark(#d9dcea,#34416a);--card:light-dark(#fff,#1a2544)}
body{font:500 17px/1.5 Fig,system-ui,sans-serif;color:var(--ink);background:light-dark(#f5f5fa,#121b35)}a{color:inherit}:focus-visible{outline:3px solid #ff8f3f;outline-offset:3px}
header{background:linear-gradient(#141e3c,#2b3d6e 62%,#6d6790);color:#f4f6fd;padding:18px 20px 44px}header>*{max-width:44rem;margin-inline:auto}
.site{display:flex;align-items:center;gap:8px;font-weight:800;margin-bottom:34px}.site a{display:flex;align-items:center;gap:8px;text-decoration:none}.site svg{width:30px;height:30px}
.story{display:grid;grid-template-columns:auto minmax(0,1fr);gap:22px;align-items:center}.story img{width:148px;height:148px;border-radius:26px;box-shadow:0 12px 34px #0007}.story.bare{grid-template-columns:minmax(0,1fr)}
h1{font-size:clamp(28px,6vw,42px);line-height:1.12;font-weight:800;overflow-wrap:anywhere;text-wrap:balance}.by{color:#d5def3;margin-top:6px}.about{margin-top:20px;font-size:19px;overflow-wrap:anywhere}.tags{color:#c3cdea;font-size:15px;margin-top:10px;overflow-wrap:anywhere}
main{max-width:46rem;margin:0 auto;padding:28px 20px 60px}h2{font-size:20px;line-height:1.25}
.btn{display:inline-flex;align-items:center;justify-content:center;min-height:46px;padding:0 20px;border:0;border-radius:23px;font:700 16px Fig,system-ui,sans-serif;text-decoration:none;cursor:pointer;background:var(--ink);color:light-dark(#fff,#121b35)}
.btn[disabled]{opacity:.6;cursor:default}.play{background:#ff8f3f;color:#26120a;font-size:19px;min-height:58px;padding:0 34px;border-radius:29px;margin-top:0}.do{display:flex;flex-wrap:wrap;gap:12px;margin-top:26px}.also{background:#ffffff24;color:#f4f6fd;min-height:58px;padding:0 24px;border-radius:29px}.allow{margin-top:14px;color:#d5def3;font-size:16px}#shared{margin-top:10px;overflow-wrap:anywhere}#shared:empty{display:none}
dialog{margin:auto;max-width:min(28rem,calc(100% - 32px));padding:26px;border:0;border-radius:26px;background:var(--card);color:var(--ink)}dialog::backdrop{background:#0009}dialog ol{margin:16px 0;padding-left:1.4em}dialog li{padding:5px 0}dialog li svg{width:22px;height:22px;vertical-align:-4px}dialog p+p{margin-top:18px}
.link{flex:none!important;width:58px;padding:0!important}.ways:empty{display:none}.ways{list-style:none;padding:0;border-top:1px solid var(--line)}.ways li{padding:22px 0;border-bottom:1px solid var(--line);display:grid;grid-template-columns:minmax(0,1fr) auto;gap:6px 24px;align-items:center}.ways p{color:var(--soft);font-size:16px;margin-top:4px}
code{font:15px/1.5 ui-monospace,monospace;overflow-wrap:anywhere;user-select:all;color:var(--ink)}.said{grid-area:auto/1/auto/-1}.said:empty{display:none}#support{display:block}.gifts{display:flex;flex-wrap:wrap;gap:10px;margin:14px 0!important}.gifts .btn{gap:9px;max-width:100%;padding:10px 20px;margin:0;overflow-wrap:anywhere}.gifts svg{flex:none;width:19px;height:19px}.gifts code{flex-basis:100%}.foot{margin-top:26px;color:var(--soft);font-size:15px;display:flex;flex-wrap:wrap;gap:8px 22px}[hidden]{display:none!important}
@media(max-width:560px){.story img{width:104px;height:104px;border-radius:20px}.story{gap:16px}.play{width:100%}.also{flex:1;padding:0 16px}.ways li{grid-template-columns:minmax(0,1fr);justify-items:start}.ways .btn{margin-top:8px}}</style></head>
<body><header><p class="site"><a href="${site}/">${FLAME}campfires</a></p>
<div class="story${s.pic ? "" : " bare"}">${s.pic ? '<img src="cover" alt="" width="148" height="148">' : ""}<div><h1>${t}</h1><p class="by">${$t("by {author}", { author: [{ name: s.author, at: markOf(s.author) }, ...withOthers(s).with || []].map((a) => `<a href="${site}/by/${esc(encodeURIComponent(a.at))}">${esc(a.name)}</a>`).join(", ") })}</p></div></div>
${s.about ? `<p class="about">${esc(s.about)}</p>` : ""}<p class="tags">${[name(s.genre), ...s.tags.split(",").filter(Boolean).map(said)].map(esc).join(" · ")}</p>
<p class="do">${add ? `<a class="btn play" id="install" ${isSafari(req) ? 'href="#how" role="button"' : `href="${site}/play/?story=${id}&amp;install"`}>${$t("Install web app")}</a>` : ""}<a class="btn ${add ? "also" : "play"}" href="play/">${$t("Play in browser")}</a>${live ? `<button class="btn also link" type="button" id="link" data-link="${site}/stories/${id}" title="${$t("Copy the link")}" aria-label="${$t("Copy the link")}">${CHAIN}</button>` : ""}</p><p class="allow">${$t("Once the story opens, please allow notifications. They are an important part of the experience.")}<span id="ios"${apple ? "" : " hidden"}> ${$t("On iPhone and iPad they only work in the web app.")}</span></p><p id="shared" role="status"></p></header>
${live && isSafari(req) ? `<dialog id="how" aria-labelledby="howTitle"><h2 id="howTitle">${$t("Put this story on your Home Screen")}</h2><ol class="ios"><li>${$t("Tap {icon} Share in Safari. On some iPhones it is in the ••• menu.", { icon: SHARE })}</li><li>${$t("Choose “Add to Home Screen”.")}</li><li>${$t("Tap “Add”.")}</li></ol><ol class="mac" hidden><li>${$t("Open Safari's File menu.")}</li><li>${$t("Choose “Add to Dock”.")}</li></ol><p>${$t("The story then has its own icon, and can tell you when a message comes. It starts from the beginning there.")}</p><p><button class="btn" type="button" id="howDone">${$t("Close")}</button></p></dialog>` : ""}
<main><ul class="ways">${app ? `<li id="app" data-app="${esc(JSON.stringify(app))}" data-file="${nameOf(app.name) || "app"}"><div><h2>${$t("Get it as an Android app")}</h2><p>${$t("For Android 8 or later. It plays without a connection, and tells you when a message comes.")}</p></div><button class="btn" id="get" type="button">${$t("Get the app")}</button><p class="said" id="said" role="status"></p></li>` : ""}${ours}${gifts.length ? `<li id="support"><h2>${$t("Support the story author")}</h2><p class="gifts">${gifts.map(gift).join("")}</p><p class="said">${$t("It goes to the story author. campfires has no part in it.")}</p></li>` : ""}</ul>
<p class="foot"><a href="${site}/stories/">${$t("More stories")}</a><a href="${site}/publish/">${$t("Publish your own")}</a><a href="report">${$t("Report this story")}</a></p></main>
${live || app || /Macintosh/.test(agent) || gifts.some((g) => !isLink(g)) ? `<script src="/open.js${lang === "en" ? "" : "?lang=" + lang}"></script>` : ""}</body></html>`;
  return new Response(body, { headers: { ...SAFE, "x-frame-options": "DENY", "content-type": "text/html; charset=utf-8", vary: "user-agent, accept-language", "cache-control": "private, no-cache",
    "content-security-policy": `default-src 'none'; script-src ${url.origin}/open.js; style-src 'unsafe-inline'; img-src 'self' data: ${env.SITE}; font-src ${env.SITE}; connect-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'` } });
}

async function report(req, env, s, lang) {
  const $t = TALK[lang];
  if (req.method === "POST") {
    if (req.headers.get("origin") !== new URL(req.url).origin) refuse(403, "Send it from the page itself.");
    const f = new URLSearchParams(await body(req, 5e3)), reason = f.get("reason"), from = await who(req, env, 3, "report " + s.id);
    if (!Object.hasOwn(REASONS, reason)) refuse(400, "Choose a reason.");
    await countAddress(req, env, "report", LIMITS.report);
    await env.DB.prepare("INSERT OR IGNORE INTO reports VALUES (?, ?, ?, ?, ?)").bind(s.id, from, reason, line(f.get("words"), 500), Date.now()).run();
    // hidden till the owner looks, unless they have approved this very version
    await env.DB.prepare("UPDATE stories SET status = 'hidden', listed = -1 WHERE id = ?1 AND status = 'live' AND listed <> 1 AND (SELECT COUNT(*) FROM reports WHERE id = ?1) >= ?2").bind(s.id, HIDE).run();
    return page(lang, 200, $t("Your report is sent"), `<p>${$t("The owner of this site will look at it.")}</p>`);
  }
  return page(lang, 200, $t("Report this story"), `<p>${$t("{title}, by {author}", { title: esc(s.title), author: esc(s.author) })}</p><form method="post">${Object.entries(REASONS).map(([k, t]) => `<label><input type="radio" name="reason" value="${k}" required> ${esc($t(t))}</label>`).join("")}<label>${$t("Anything else we should know?")}<textarea name="words" maxlength="500"></textarea></label><button>${$t("Send")}</button></form>`);
}

// Whether a story's zip holds ink, for which its page needs the player of ink: a .json file beside the text that is no translation.
// The names stand in the list at the zip's end (looked made sure of its form). What can't be told counts as ink, so that it plays.
const INKS = new Map(); // by the zip, which never changes
async function isInk(env, at) {
  if (INKS.has(at)) return INKS.get(at);
  try {
    const f = await env.FILES.get(at, { range: { suffix: 1 << 16 } }); if (!f) return true;
    const b = new Uint8Array(await f.arrayBuffer()), v = new DataView(b.buffer), end = b.length - 22, utf = new TextDecoder(); if (v.getUint32(end, true) !== 0x06054b50) return true;
    let p = end - v.getUint32(end + 12, true), ink = p < 0; // (a list longer than what was read)
    while (!ink && p < end) { const n = v.getUint16(p + 28, true), name = utf.decode(b.subarray(p + 46, p + 46 + n)); if (v.getUint32(p, true) !== 0x02014b50) return true; ink = /^[^/]+\.json$/i.test(name) && !/\.fix\.[a-z0-9-]+\.json$/i.test(name); p += 46 + n; }
    if (INKS.size >= 1000) INKS.clear(); INKS.set(at, ink); return ink;
  } catch (e) { console.log("ink: " + e.message); return true; }
}

async function read(req, env, ctx, url, lang) {
  const $t = TALK[lang], m = /^\/([A-Za-z0-9-]{1,80})(?:~(\d{13})\.([0-9a-f]{64}))?(?:\/(play|(?:play\/)?(?:story\.zip|report)|play\/|play\/sw\.js|story\.json|cover|app\.webmanifest)?)?$/.exec(url.pathname);
  // (the Campfires app's page is at this address on the phone)
  // (and the site's editor opens a published story again)
  const from = req.headers.get("origin"), known = INAPPS.includes(from) || from === env.SITE, cors = { vary: "origin, sec-fetch-site", ...(known && { "access-control-allow-origin": from }) };
  // (both read that a story is gone, too, and that it has no picture)
  const none = () => { const r = gone(env, lang); if (/\/(?:story\.(?:zip|json)|cover)$/.test(url.pathname)) for (const [k, v] of Object.entries(cors)) r.headers.append(k, v); return r; };
  if (!m) return none();
  const [, id, till, sign, part = ""] = m, what = part === "play/" ? part : part.replace("play/", ""), s = await story(env, id);
  const peek = !!s && !!till && +till > Date.now() && sign === await mac(env, `peek ${id} ${till} ${s.changed}`);
  if (!s || !(s.status === "live" || (s.status === "hidden" && peek)) || (till && !peek)) return none();
  if (s.genre === "adult" && (what === "play/" || (!what && url.pathname.endsWith("/"))) && !peek && !/(^|;\s*)adult=yes(;|$)/.test(req.headers.get("cookie") || "")) {
    // asked once in each browser
    if (req.method === "POST" && req.headers.get("origin") === url.origin) return new Response(null, { status: 303, headers: { ...SAFE, location: url.href, "set-cookie": "adult=yes; Path=/; Max-Age=31536000; Secure; HttpOnly; SameSite=Lax", "cache-control": "no-store" } });
    return page(lang, 200, $t("This story is for adults"), `<p>${$t("It can be sexual or very violent. Go on only if you are 18 or older.")}</p><form method="post"><button>${$t("I am 18 or older")}</button></form><p><a href="${esc(env.SITE)}/stories/">${$t("See other stories")}</a></p>`);
  }
  if (req.method === "POST" && what !== "report") refuse(405, "This can't be done here.");
  if (what === "report") return report(req, env, s, lang);
  if (what === "cover") {
    const c = await env.DB.prepare("SELECT cover FROM stories WHERE id = ?").bind(id).first();
    return c.cover ? new Response(new Uint8Array(c.cover), { headers: { ...SAFE, ...cors, "content-type": "image/jpeg", "content-security-policy": PLAIN, "cross-origin-resource-policy": "cross-origin", "cache-control": "public, max-age=300" } }) : none();
  }
  if (what === "story.json") return new Response(JSON.stringify({ id, title: s.title, author: s.author, adult: s.genre === "adult", changed: s.changed }), { headers: { ...SAFE, ...cors, "content-type": "application/json", "cache-control": "no-store" } });
  // on an iPhone or iPad (and in Safari on a Mac) the story is a web app of its own; elsewhere the site's player is one for all (web/player.webmanifest)
  if (what === "app.webmanifest") return new Response(JSON.stringify({ id: `/${id}/`, name: s.title, short_name: s.title, start_url: `/${id}/play/`, scope: `/${id}/`, display: "standalone", background_color: "#121B35", theme_color: "#121B35",
    icons: [s.pic ? { src: `/${id}/cover?${s.changed}`, sizes: "400x400", type: "image/jpeg" } : { src: `${env.SITE}/play/icon-512.png`, sizes: "512x512", type: "image/png" }] }), { headers: { ...SAFE, "content-type": "application/manifest+json", "cache-control": "no-cache" } });
  if (what === "sw.js") return new Response(SW, { headers: { ...SAFE, "content-type": "text/javascript; charset=utf-8", "cache-control": "no-cache" } });
  if (what === "story.zip") {
    // for this address's own pages, the site and the app, so that the library is no place to host files for others
    const site = req.headers.get("sec-fetch-site");
    if (site && site !== "same-origin" && !known) return Response.redirect(`${url.origin}/${id}/`, 302);
    const head = { ...SAFE, etag: `"${s.sha}"`, "content-type": "application/zip", ...cors, "content-disposition": `attachment; filename="${nameOf(s.title) || "story"}.zip"`, "cross-origin-resource-policy": known ? "cross-origin" : "same-origin", "cache-control": "private, no-cache" };
    if (req.headers.get("if-none-match") === head.etag) return new Response(null, { status: 304, headers: head });
    const f = await env.FILES.get(`${id}/${s.file}`);
    return f ? new Response(f.body, { headers: { ...head, "content-length": String(f.size) } }) : none();
  }
  if (!url.pathname.endsWith("/")) return Response.redirect(`${url.origin}${url.pathname}/${url.search}`, 301);
  if (!what) return landing(req, env, url, s, id, lang);
  const t = esc(s.title), about = esc(s.about || $t("A chat story by {author}", { author: s.author })), tag = (k, v) => `<meta property="og:${k}" content="${v}">\n`;
  const head = `${BEFORE}<title>${t}</title>\n${till ? "" : homeOf(req, env, s, id)}<meta name="description" content="${about}">\n<meta name="campfire-story" content="${id}">\n${till ? "" : `<meta name="campfire-site" content="${esc(env.SITE)}">\n`}${tag("type", "website")}${tag("title", t)}${tag("description", about)}${tag("image", s.pic ? `${esc(url.origin)}/${id}/cover` : `${esc(env.SITE)}/og.png`)}<meta name="twitter:card" content="summary">\n`;
  const { readable, writable } = new TransformStream();
  ctx.waitUntil((async () => { const w = writable.getWriter(); await w.write(enc.encode(head)); await w.write(new Uint8Array(await isInk(env, `${id}/${s.file}`) ? REST : NOINK)); await w.close(); })().catch(() => {})); // (a reader can leave before the end)
  return new Response(readable, { headers: { ...SAFE, "x-frame-options": "SAMEORIGIN", "content-type": "text/html; charset=utf-8", "content-security-policy": player(env), vary: "accept-language, user-agent", "cache-control": "private, max-age=60" } });
}

// Notifications while the player is closed. A phone's browser gives an address to push to; it is kept here with the times
// to push at, by an object of its own, and no longer than the last of them. The push is empty: what to show is on the phone.
const PUSHERS = /^(fcm\.googleapis\.com|updates\.push\.services\.mozilla\.com|web\.push\.apple\.com|[a-z0-9-]+\.notify\.windows\.com)$/, LONGEST = 40 * DAY;
const b64url = (b) => btoa(String.fromCharCode(...new Uint8Array(b))).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
function pushKey(env) {
  if (!env.PUSH_KEY) refuse(404, "There are no notifications here.");
  const jwk = JSON.parse(env.PUSH_KEY), raw = (s) => unbase(s.replace(/-/g, "+").replace(/_/g, "/"));
  return { jwk, key: b64url(new Uint8Array([4, ...raw(jwk.x), ...raw(jwk.y)])) };
}
async function push(req, env) {
  if (req.method === "GET") return { key: pushKey(env).key };
  if (![env.SITE, new URL(req.url).origin].includes(req.headers.get("origin"))) refuse(403, "This is for the player at campfires.ink.");
  let r; try { r = JSON.parse(await body(req, 5e3)); } catch (e) { if (e instanceof Refused) throw e; refuse(400, "This request is damaged."); }
  const to = r && typeof r.to === "string" && URL.canParse(r.to) ? new URL(r.to) : null, now = Date.now();
  if (!to || to.protocol !== "https:" || to.port || to.username || !PUSHERS.test(to.hostname)) refuse(400, "This isn't an address to push to.");
  if (!Array.isArray(r.wait) || r.wait.length > 20 || !r.wait.every((x) => Number.isFinite(x) && x >= 0 && x <= LONGEST)) refuse(400, "This request is damaged.");
  pushKey(env); if (r.wait.length) await countAddress(req, env, "push", LIMITS.push);
  await env.BELLS.get(env.BELLS.idFromName(to.href)).fetch("https://bell/", { method: "POST", body: JSON.stringify({ to: to.href, at: r.wait.map((x) => Math.round(now + x)).sort((a, b) => a - b) }) });
  return {};
}
// an empty push, signed as browsers' push services want it (RFC 8292)
async function ring(env, to) {
  const { jwk, key } = pushKey(env), part = (x) => b64url(enc.encode(JSON.stringify(x))), text = part({ typ: "JWT", alg: "ES256" }) + "." + part({ aud: new URL(to).origin, exp: Math.floor(Date.now() / 1000) + 36000, sub: env.SITE });
  const sign = await crypto.subtle.sign({ name: "ECDSA", hash: "SHA-256" }, await crypto.subtle.importKey("jwk", { kty: jwk.kty, crv: jwk.crv, x: jwk.x, y: jwk.y, d: jwk.d }, { name: "ECDSA", namedCurve: "P-256" }, false, ["sign"]), enc.encode(text));
  return (await fetch(to, { method: "POST", headers: { ttl: "86400", urgency: "high", topic: "campfire", authorization: `vapid t=${text}.${b64url(sign)}, k=${key}` } })).status;
}
export class Bell {
  constructor(state, env) { this.store = state.storage; this.env = env; }
  async fetch(req) {
    const b = await req.json();
    if (b.at.length) { await this.store.put("bell", b); await this.store.setAlarm(b.at[0]); } else await this.drop();
    return new Response(null, { status: 204 });
  }
  async drop() { await this.store.deleteAlarm(); await this.store.deleteAll(); }
  async alarm(how) {
    const b = await this.store.get("bell"); if (!b) return;
    const status = await ring(this.env, b.to), is = await this.store.get("bell"); if (!is || is.at[0] !== b.at[0]) return; // (changed meanwhile)
    if ((status === 429 || status >= 500) && !(how && how.retryCount >= 4)) throw new Error("push: " + status); // (Cloudflare rings again, later each time)
    const now = Date.now(), at = status < 300 || status === 429 || status >= 500 ? b.at.filter((x) => x > now) : []; // (any other answer: the address is no longer good)
    if (at.length) { await this.store.put("bell", { to: b.to, at }); await this.store.setAlarm(at[0]); } else await this.drop();
  }
}

// An author's key, locked by their passkey (site/passkey.js). It is kept as it is: only that passkey opens it. An id is
// never another key's, and whoever knows it has the passkey, or had it. The keys of the author's Android apps (m.app) are
// kept beside it, locked by the author's own key, which alone can ask for them (author).
const HAS = $n("This key has {n} passkey already. Use it, or remove it first.|This key has {n} passkeys already. Use one of them, or remove one first.");
const boxed = (box, most) => typeof box === "string" && box.length <= most && /^[\w+/=]{16}\.[\w+/=]+$/.test(box);
// by: the passkey that allows it (vouched)
async function lock(env, m, key, by) {
  if (!/^[0-9a-f]{64}$/.test(m.id) || !boxed(m.box, m.app === true ? 1e4 : 2e4) || m.name && !boxed(m.name, 400)) refuse(400, "This request is damaged.");
  const app = m.app === true ? 1 : 0, most = app ? APPS : PASSKEYS;
  await count(env, "all", "lock", 2 * EVERYONE);
  // (whether it is still allowed is asked as the new one goes in, too: by can be removed meanwhile, or a first one added)
  const r = await env.DB.prepare("INSERT INTO boxes (id, key, box, made, app, name, synced) SELECT ?1, ?2, ?3, ?4, ?6, ?7, ?9 WHERE (EXISTS (SELECT 1 FROM boxes WHERE id = ?8 AND key = ?2 AND app = 0) OR ?8 = ?1 AND NOT EXISTS (SELECT 1 FROM boxes WHERE key = ?2 AND app = 0)) AND (SELECT COUNT(*) FROM boxes WHERE key = ?2 AND app = ?6 AND id <> ?1) < ?5 ON CONFLICT (id) DO UPDATE SET box = ?3, made = CASE app WHEN 1 THEN ?4 ELSE made END, name = ?7, synced = ?9 WHERE key = ?2 AND app = ?6").bind(m.id, key, m.box, Date.now(), most, app, m.name || "", by, !app && m.synced === true ? 1 : 0).run();
  if (!r.meta.changes) refuse(409, app ? $n("The key of {n} app is kept already. Keep this one as a file.|The keys of {n} apps are kept already. Keep this one as a file.") : HAS, { n: most });
  return {};
}
// A copy of a key can be anyone's, so whatever is asked for with it needs one of its passkeys too. That is named by its id (m.by), which only the
// passkey tells: the list says a mark of it. Whoever has a passkey can remove the others, but never the last one.
const mark = (id) => sha(enc.encode(id)), each = (l, f) => Promise.all(l.map(f));
const OTHER = $n("You are logged out: this device was removed from your account."), OLD = $n("Load the page again: it is an older one."); // (from when the key was enough)
const others = (env, key) => { if (key === env.ADMIN_KEY) refuse(403, "This is the owner's key, which only opens the owner's page. Use a different key."); };
const boxAsk = (env, key, by) => env.DB.prepare("SELECT 1 FROM boxes WHERE id = ? AND key = ? AND app = 0").bind(typeof by === "string" ? by : "", key);
const held = (m, row) => { if (typeof m.by !== "string") refuse(400, OLD); if (!row) refuse(401, OTHER); }, holds = async (env, key, m) => { others(env, key); held(m, await boxAsk(env, key, m.by).first()); }; // (401: the page logs out)
// how many passkeys open a key, and whether its author has a way back when a device is lost: a second one, or one that is synced (lone: neither).
// safe: they can publish, as they have one or said that they go on without it (alone)
const waysAsk = (env, key) => env.DB.prepare("SELECT COUNT(*) AS n, MAX(synced) AS synced, (SELECT alone FROM keys WHERE key = ?1) AS alone FROM boxes WHERE key = ?1 AND app = 0").bind(key), ways = async (env, key) => waysOf(await waysAsk(env, key).first());
const waysOf = ({ n, synced, alone }) => { const lone = n < 2 && synced !== 1; return { passkeys: n, lone, safe: !lone || alone === 1 }; };
const letter = (env, key, maker, till) => mac(env, `device ${key} ${maker} ${till}`), GONE = $n("This link was used already, or it is older than 10 minutes. Make a new one on your other device.");
// the passkey that lets a new one in: m.by, or the one that made the link which gave m.pass. The first one of a new key needs none, also when it is sent once more
async function vouched(env, key, m) {
  if (m.pass == null && m.by == null) return (await ways(env, key)).passkeys && await holds(env, key, { by: m.id }), m.id;
  if (m.pass == null) return await holds(env, key, m), m.by;
  const [, maker, till, sum] = /^([0-9a-f]{64})\.(\d{13})\.([0-9a-f]{64})$/.exec(m.pass) || [];
  const it = sum && +till > Date.now() && sum === await letter(env, key, maker, till) && await marked(env, key, maker);
  return it ? it.id : refuse(409, GONE); // (nor by a passkey that was removed since)
}
const marked = async (env, key, m) => (await each((await env.DB.prepare("SELECT id FROM boxes WHERE key = ? AND app = 0").bind(key).all()).results, async (p) => ({ ...p, mark: await mark(p.id) }))).find((p) => p.mark === m);
async function drop(env, m, key) {
  const it = await marked(env, key, m.id); if (it && it.id === m.by) refuse(409, "You are logged in with this passkey. Remove it on another device.");
  const gone = it && await env.DB.batch([
    env.DB.prepare("DELETE FROM boxes WHERE id = ?1 AND key = ?2 AND app = 0 AND EXISTS (SELECT 1 FROM boxes o WHERE o.key = ?2 AND o.app = 0 AND o.id <> ?1)").bind(it.id, key),
    env.DB.prepare("DELETE FROM uploads WHERE id IN (SELECT id FROM stories WHERE key = ?2) AND NOT EXISTS (SELECT 1 FROM boxes WHERE id = ?1)").bind(it.id, key)]); // (one that it signed could still come)
  if (gone && !gone[0].meta.changes) refuse(409, "This is your only passkey. Add another device first.");
  return {};
}
// An author's key for another device of theirs: locked by a secret that is only in the link, which never reaches this place.
// A new one takes the last one's place, and the first to ask for it gets it.
async function lend(req, env, m, key) {
  if (!/^[0-9a-f]{64}$/.test(m.id) || !boxed(m.box, 2e4)) refuse(400, "This request is damaged.");
  if ((await env.DB.prepare("SELECT COUNT(*) AS n FROM boxes WHERE key = ? AND app = 0").bind(key).first()).n >= PASSKEYS) refuse(409, HAS, { n: PASSKEYS }); // (the other device couldn't add its own)
  await countAddress(req, env, "lend", LIMITS.lend); // (no limit for all together, which anyone could use up: a key has one row, for a day at most)
  await env.DB.prepare("INSERT INTO lent (key, id, box, made, maker) VALUES (?, ?, ?, ?, ?) ON CONFLICT (key) DO UPDATE SET (id, box, made, maker) = (excluded.id, excluded.box, excluded.made, excluded.maker)").bind(key, m.id, m.box, Date.now(), await mark(m.by)).run();
  return {};
}
async function take(req, env) {
  const { id } = await asked(req, env), x = await env.DB.prepare("DELETE FROM lent WHERE id = ? RETURNING key, box, made, maker").bind(id).first(), till = Date.now() + LENT; // (pass: what lets this device's own passkey in)
  return x && x.made > Date.now() - LENT ? { box: x.box, name: (await keyRow(env, x.key)).name, pass: `${x.maker}.${till}.${await letter(env, x.key, x.maker, till)}` } : refuse(404, GONE);
}
async function asked(req, env) {
  let id, synced; try { ({ id, synced } = JSON.parse(await body(req, 1000))); } catch (e) { if (e instanceof Refused) throw e; }
  if (typeof id !== "string" || !/^[0-9a-f]{64}$/.test(id)) refuse(400, "This request is damaged.");
  await countAddress(req, env, "passkey", LIMITS.passkey); return { id, synced };
}
async function unlock(req, env) {
  const { id, synced } = await asked(req, env), x = (await env.DB.prepare("SELECT key, box, synced FROM boxes WHERE id = ? AND app = 0").bind(id).first()) || refuse(404, "This passkey opens no key here. Pick a different one.");
  if (typeof synced === "boolean" && +synced !== x.synced) await env.DB.prepare("UPDATE boxes SET synced = ? WHERE id = ? AND app = 0").bind(+synced, id).run(); // (that can be turned on and off)
  return { box: x.box };
}

// The stories in an author's editor. What is in them was locked there, and stays so here. A device says which rev of a story it last had: when
// that isn't the last one, another device changed it meanwhile, and nothing is replaced. The files come one by one, those that aren't here yet
const IN = "(SELECT j.value FROM drafts d, json_each(d.files) j WHERE d.key = ?1)", ELSEWHERE = $n("Another of your devices has just changed this story.");
// what the author's other stories take, but for the files of this one
const BESIDE = "(SELECT COALESCE(SUM(size), 0) FROM bits WHERE key = ?1 AND name IN (SELECT j.value FROM drafts d, json_each(d.files) j WHERE d.key = ?1 AND d.id <> ?2) AND name NOT IN (SELECT value FROM json_each(?3)))";
const bitAt = (key, b) => `drafts/${key}/${b.name}.${b.made}`;
async function draft(req, env) {
  const { m, key } = await signed(req, env); await countAddress(req, env, "draft", LIMITS.draft); await holds(env, key, m);
  const all = (sql, ...with_) => env.DB.prepare(sql).bind(key, ...with_).all().then((r) => r.results), id = String(m.id), rev = Number.isSafeInteger(m.rev) ? m.rev : -1;
  if (m.do === "drafts") return { drafts: await all("SELECT id, rev, changed, gone, head, (SELECT COALESCE(SUM(size), 0) FROM bits b WHERE b.key = ?1 AND b.name IN (SELECT value FROM json_each(files))) AS size, json_extract(files, '$[0]') AS main FROM drafts WHERE key = ?1 ORDER BY changed DESC"), used: (await all(`SELECT COALESCE(SUM(size), 0) AS n FROM bits WHERE key = ?1 AND name IN ${IN}`))[0].n, most: DRAFTS };
  if (m.do === "bit") {
    const [b] = await all("SELECT name, made FROM bits WHERE key = ?1 AND name = ?2 AND ready = 1", String(m.name)), f = b && await env.FILES.get(bitAt(key, b));
    return f ? new Response(f.body, { headers: { "content-type": "application/octet-stream", "content-length": String(f.size) } }) : refuse(404, ELSEWHERE);
  }
  if (!/^[0-9a-f-]{36}$/.test(id)) refuse(400, "This request is damaged.");
  const one = async (sql, ...with_) => { const [r] = await all(sql + " RETURNING rev, changed", id, rev, ...with_); return r || refuse(409, ELSEWHERE); };
  if (m.do === "bin") return one("UPDATE drafts SET gone = ?4, changed = ?4, rev = rev + 1 WHERE key = ?1 AND id = ?2 AND rev = ?3 AND gone = 0", Date.now());
  if (m.do === "unbin") return one("UPDATE drafts SET gone = 0, changed = ?4, rev = rev + 1 WHERE key = ?1 AND id = ?2 AND rev = ?3 AND gone > 0 AND head <> ''", Date.now());
  if (m.do === "burn") { const r = await one("UPDATE drafts SET head = char(), files = json_array(), rev = rev + 1 WHERE key = ?1 AND id = ?2 AND rev = ?3 AND gone > 0"); await loose(env, "key = ?1 AND ready = 1", key); return r; }
  if (m.do !== "draft" || !boxed(m.head, 4000) || !Array.isArray(m.files) || !m.files.length || m.files.length > 1000 || !m.files.every((f) => f && /^[0-9a-f]{64}$/.test(f.name) && Number.isSafeInteger(f.size) && f.size > 0)) refuse(400, "This request is damaged.");
  if ((await keyRow(env, key)).blocked) refuse(403, "This key can't publish here any more.");
  const files = [...new Map(m.files.map((f) => [f.name, f])).values()], names = JSON.stringify(files.map((f) => f.name)), [was] = await all("SELECT rev, files FROM drafts WHERE key = ?1 AND id = ?2", id);
  if ((was ? was.rev : 0) !== rev) refuse(409, ELSEWHERE);
  const have = new Map((await all("SELECT name, size, ready FROM bits WHERE key = ?1 AND name IN (SELECT value FROM json_each(?2))", names)).map((b) => [b.name, b])), sizeOf = (l) => l.reduce((n, f) => n + (have.get(f.name)?.ready ? have.get(f.name).size : f.size), 0);
  if (sizeOf(files) > STORY) refuse(413, "The story is {size} MB. The library takes up to {most} MB.", { size: (sizeOf(files) / 1e6).toFixed(1), most: MAX / 1e6 });
  const [{ n, many, bits }] = await all(`SELECT ${BESIDE} AS n, (SELECT COUNT(*) FROM drafts WHERE key = ?1 AND id <> ?2 AND head <> char()) AS many, (SELECT COALESCE(SUM(json_array_length(files)), 0) FROM drafts WHERE key = ?1 AND id <> ?2) AS bits`, id, names);
  const fulled = () => refuse(507, "Your account is full. Delete stories you no longer need, those under \"Deleted\" too."); if (n + sizeOf(files) > DRAFTS || many >= MOST || bits + files.length > BITS) fulled();
  const missing = files.filter((f) => !have.get(f.name)?.ready);
  if (missing.length) {
    // (what an author sent for no story, or never sent, makes way after an hour, but for what this one needs)
    const more = sizeOf(missing), now = Date.now(), hour = now - 36e5; await loose(env, "key = ?1 AND made < ?2 AND name NOT IN (SELECT value FROM json_each(?3))", key, hour, names);
    // all in one statement, so that several requests at once can't pass a limit together. What is on its way counts for an hour: two stories an author, no more
    const r = await env.DB.prepare(`INSERT INTO bits (key, name, size, made) SELECT ?1, value ->> 'name', value ->> 'size', ?3 FROM json_each(?2) WHERE ${USED} + (SELECT COALESCE(SUM(size), 0) FROM uploads) + (SELECT COALESCE(SUM(size), 0) FROM bits WHERE ready = 0 AND made >= ?4) + ?5 <= ${ALL}
      AND (SELECT COALESCE(SUM(size), 0) FROM bits WHERE ready = 1 OR made >= ?4) + ?5 <= ${DRAFTS_ALL} AND (SELECT COALESCE(SUM(size), 0) FROM bits WHERE key = ?1 AND ready = 0 AND name NOT IN (SELECT value FROM json_each(?6))) + ?5 <= ${2 * STORY}
      AND (SELECT COALESCE(SUM(size), 0) FROM bits WHERE key = ?1 AND name NOT IN (SELECT value FROM json_each(?6))) + ?5 <= ${DRAFTS + 3 * STORY} AND (SELECT COUNT(*) FROM bits WHERE key = ?1) + ?7 <= ${2 * BITS}
      ON CONFLICT (key, name) DO UPDATE SET size = excluded.size, made = excluded.made, tries = 0 WHERE ready = 0`).bind(key, JSON.stringify(missing), now, hour, more, names, missing.length).run();
    // (nothing written: there is no room, or another device has just sent them)
    if (!r.meta.changes && (await all("SELECT COUNT(*) AS n FROM bits WHERE key = ?1 AND name IN (SELECT value FROM json_each(?2)) AND (ready = 1 OR made >= ?3)", names, hour))[0].n < files.length) refuse(507, "The library is full, so this story can't be synced now.");
    // (what was asked for before and never arrived isn't counted again)
    const fresh = missing.reduce((n, f) => n + Math.max(0, f.size - (have.get(f.name)?.size || 0)), 0); if (fresh) try { await countAddress(req, env, "sent", SENT, fresh); } catch (e) { await loose(env, "key = ?1 AND ready = 0 AND name IN (SELECT value FROM json_each(?2))", key, names); throw e; }
    return { at: key, missing: missing.map((f) => f.name) };
  }
  const [r] = await all(`INSERT INTO drafts (key, id, rev, changed, head, files) SELECT ?1, ?2, ?3 + 1, ?4, ?5, ?6 WHERE (SELECT COUNT(*) FROM bits WHERE key = ?1 AND ready = 1 AND name IN (SELECT value FROM json_each(?6))) = ?7 AND (?3 = 0 OR EXISTS (SELECT 1 FROM drafts WHERE key = ?1 AND id = ?2)) AND ${BESIDE.replace("?3", "?6")} + (SELECT COALESCE(SUM(size), 0) FROM bits WHERE key = ?1 AND name IN (SELECT value FROM json_each(?6))) <= ${DRAFTS}
    ON CONFLICT (key, id) DO UPDATE SET (rev, changed, gone, head, files) = (?3 + 1, ?4, 0, ?5, ?6) WHERE rev = ?3 RETURNING rev, changed`, id, rev, Date.now(), m.head, names, files.length);
  if (!r) refuse(409, ELSEWHERE);
  if (was) await loose(env, "key = ?1 AND ready = 1 AND name IN (SELECT value FROM json_each(?2))", key, was.files);
  return r;
}
// takes away those of these files that no draft has, 5,000 at most. (The names that drafts have are put together once: looked for file by file it takes minutes)
async function loose(env, which, ...with_) {
  const mine = which.startsWith("key = ?1"), has = mine ? `name NOT IN ${IN}` : "(key, name) NOT IN (SELECT d.key, j.value FROM drafts d, json_each(d.files) j)";
  const { results } = await env.DB.prepare(`DELETE FROM bits WHERE rowid IN (SELECT rowid FROM bits WHERE ${which} AND ${has} LIMIT 5000) AND ${has} RETURNING key, name, made`).bind(...with_).all();
  for (let at = 0; at < results.length; at += 1000) await env.FILES.delete(results.slice(at, at + 1000).map((b) => bitAt(b.key, b)));
  return results.length;
}
async function bit(req, env, key, name) {
  // no signature here, as for a story: only the file that a signed request named fits, and it has five tries
  const b = await env.DB.prepare("UPDATE bits SET tries = tries + 1 WHERE key = ? AND name = ? AND ready = 0 AND tries < 5 AND made >= ? RETURNING name, size, made").bind(key, name, Date.now() - 36e5).first();
  if (!b) { if (await env.DB.prepare("SELECT 1 FROM bits WHERE key = ? AND name = ? AND ready = 1").bind(key, name).first()) return {}; refuse(404, "Nothing waits for this upload."); } // (here already, from another device)
  if (+req.headers.get("content-length") !== b.size || !req.body) refuse(400, "The upload was cut off.");
  try { await env.FILES.put(bitAt(key, b), req.body, { sha256: name }); } catch (e) { console.log("draft: " + e.message); refuse(400, "The upload was damaged on its way."); }
  const r = await env.DB.prepare("UPDATE bits SET ready = 1 WHERE key = ? AND name = ? AND made = ?").bind(key, name, b.made).run();
  if (!r.meta.changes) await env.FILES.delete(bitAt(key, b)); // (asked for once more meanwhile)
  return {};
}

const API = { "/api/ending": ["POST", ending], "/api/jot": ["POST", jot], "/api/draft": ["POST", draft], "/api/name": ["POST", free], "/api/passkey": ["POST", unlock], "/api/device": ["POST", take], "/api/publish": ["POST", publish], "/api/author": ["POST", author], "/api/admin": ["POST", admin] };

export default {
  async fetch(req, env, ctx) {
    const url = new URL(req.url), api = url.pathname.startsWith("/api/"), lang = language(req);
    const cors = { ...SAFE, "access-control-allow-origin": url.pathname === "/api/ending" && INAPPS.includes(req.headers.get("origin")) ? req.headers.get("origin") : env.SITE, "access-control-allow-methods": "GET, POST, PUT", "access-control-allow-headers": "content-type", "access-control-max-age": "86400", vary: "origin" };
    const json = (status, x) => new Response(JSON.stringify(x), { status, headers: { ...cors, "content-type": "application/json", "cache-control": "no-store" } });
    try {
      if (url.pathname === "/" || url.pathname === "/index.html") return Response.redirect(env.SITE + "/stories/", 302);
      if (url.pathname === "/robots.txt") return new Response("User-agent: *\nDisallow: /\n");
      if (url.pathname === "/.well-known/assetlinks.json") return new Response(LINKS, { headers: { ...SAFE, "content-type": "application/json", "cache-control": "public, max-age=3600" } });
      const base = /^\/app\/([0-9a-f]{64})\.apk$/.exec(url.pathname);
      if (req.method === "GET" && url.pathname === "/open.js") {
        const to = url.searchParams.get("lang"), l = Object.hasOwn(OPENS, to) ? to : "en"; // (in its address, so that every language is kept apart)
        return new Response(new Blob([`"use strict";\nconst LANG = "${l}", WORDS = ${JSON.stringify(OPENS[l] || {})};\n`, OPEN]), { headers: { ...SAFE, "content-type": "text/javascript; charset=utf-8", "cache-control": "public, max-age=300" } });
      }
      if (req.method === "GET" && base) {
        const f = await env.FILES.get(`base/${base[1]}.apk`); if (!f) return gone(env, lang);
        return new Response(f.body, { headers: { ...SAFE, "content-type": "application/octet-stream", "content-length": String(f.size), "cross-origin-resource-policy": "same-origin", "cache-control": "public, max-age=31536000, immutable" } });
      }
      if (!api) {
        if (!["GET", "HEAD", "POST"].includes(req.method)) refuse(405, "This can't be done here.");
        return await read(req, env, ctx, url, lang);
      }
      if (req.method === "OPTIONS") return new Response(null, { status: 204, headers: cors });
      if (url.pathname === "/api/stories" && req.method === "GET") return await index(req, env, ctx);
      if (url.pathname === "/api/push" && ["GET", "POST"].includes(req.method)) return json(200, await push(req, env));
      const up = /^\/api\/upload\/([A-Za-z0-9-]{1,80})$/.exec(url.pathname);
      if (up && req.method === "PUT") { const done = upload(req, env, up[1]); ctx.waitUntil(done.catch(() => {})); return json(200, await done); } // (finished even if the author leaves)
      const bitOf = /^\/api\/draft\/([0-9a-f]{64})\/([0-9a-f]{64})$/.exec(url.pathname); if (bitOf && req.method === "PUT") return json(200, await bit(req, env, bitOf[1], bitOf[2]));
      const [how, run] = (Object.hasOwn(API, url.pathname) && API[url.pathname]) || [];
      if (!run || req.method !== how) refuse(404, "There is nothing here.");
      const x = await run(req, env); if (!(x instanceof Response)) return json(200, x);
      for (const [k, v] of Object.entries({ ...cors, "cache-control": "no-store" })) x.headers.set(k, v); return x;
    } catch (e) {
      if (!(e instanceof Refused)) console.error(e.stack || e);
      const { status, text, fill } = e instanceof Refused ? e : { status: 500, text: $n("Something went wrong here. Wait a little and repeat it.") };
      return api ? json(status, { error: english(text, fill), ...(fill && { text, fill }) }) : page(lang, status, TALK[lang](text, fill), "");
    }
  },
  // once a day: what was never uploaded, old counts, and files that no story has (an upload can break off at any point)
  async scheduled(event, env) {
    const old = Date.now() - DAY;
    await env.DB.batch([
      env.DB.prepare("DELETE FROM uploads WHERE signed < ?").bind(old), env.DB.prepare("DELETE FROM lent WHERE made < ?").bind(Date.now() - LENT),
      // (one that was out before, so changed since it was made, was deleted: it goes back to that, and its address stays its author's)
      env.DB.prepare("UPDATE stories SET status = 'deleted' WHERE status = 'wait' AND (changed <> made OR listed < 0) AND signed < ? AND id NOT IN (SELECT id FROM uploads)").bind(old),
      env.DB.prepare("DELETE FROM stories WHERE status = 'wait' AND changed = made AND listed = 0 AND signed < ? AND id NOT IN (SELECT id FROM uploads)").bind(old),
      env.DB.prepare("DELETE FROM hits WHERE day < ?").bind(Math.floor(old / DAY))]);
    // the older versions whose time is up
    const past = await env.DB.prepare("SELECT v.id, json_group_array(json_object('until', until, 'since', since)) AS all_, s.status = 'deleted' AND s.changed < ? AS over FROM versions v JOIN stories s ON s.id = v.id GROUP BY v.id").bind(Date.now() - GONE_FOR).all();
    await discard(env, past.results.flatMap((v) => { const all = JSON.parse(v.all_).map((x) => ({ ...x, id: v.id })); return v.over ? all : spare(all, Date.now()); }));
    await env.DB.prepare("DELETE FROM reports WHERE id IN (SELECT id FROM stories WHERE status = 'deleted') AND id NOT IN (SELECT id FROM versions)").run();
    await env.DB.batch([env.DB.prepare("DELETE FROM ends WHERE n = 0 OR story IN (SELECT id FROM stories WHERE status = 'deleted' AND id NOT IN (SELECT id FROM versions))"), env.DB.prepare("UPDATE stories SET ends = 0 WHERE ends > 0 AND id NOT IN (SELECT story FROM ends)"),
      ...["coauthors", "apps"].map((x) => env.DB.prepare(`DELETE FROM ${x} WHERE story NOT IN (SELECT id FROM stories WHERE status <> 'deleted' UNION SELECT id FROM versions)`))]);
    // notes the author is long done with, and tester links of no use any more
    for (const [q, ...with_] of [["DELETE FROM jots WHERE done > 0 AND done < ?", Date.now() - JOT_DONE], ["DELETE FROM testers WHERE story NOT IN (SELECT id FROM stories WHERE status <> 'deleted' UNION SELECT id FROM versions)"], ["DELETE FROM jots WHERE tester NOT IN (SELECT id FROM testers)"], ["DELETE FROM testers WHERE ended > 0 AND id NOT IN (SELECT tester FROM jots)"]]) await env.DB.prepare(q).bind(...with_).run();
    // drafts that were deleted long ago, and files that belong to none
    await env.DB.prepare("UPDATE drafts SET head = char(), files = json_array(), rev = rev + 1 WHERE gone > 0 AND gone < ? AND head <> ''").bind(Date.now() - DRAFT_GONE).run(); 
    await env.DB.prepare("DELETE FROM drafts WHERE head = char() AND changed < ? AND gone < ?").bind(Date.now() - 730 * DAY, Date.now() - 730 * DAY).run(); // (no device still has it)
    await (async () => { for (let n = 0; n < 200 && await loose(env, "made < ?1", old) === 5000;) n++; })().catch((e) => console.error("drafts: " + e.message)); // (the rest of the cleaning goes on)
    const { results } = await env.DB.prepare("SELECT id, file FROM stories WHERE file > 0 UNION SELECT id, file FROM versions UNION SELECT id, signed FROM uploads").all(), has = new Set(results.map((r) => `${r.id}/${r.file}`));
    const apps = await env.DB.prepare("SELECT json_extract(app, '$.base') AS base FROM stories WHERE app IS NOT NULL UNION SELECT json_extract(app, '$.base') FROM versions WHERE app IS NOT NULL UNION SELECT json_extract(app, '$.base') FROM uploads WHERE app IS NOT NULL").all();
    for (const { base } of apps.results) has.add(`base/${base}.apk`);
    for (let cursor, more = true; more;) {
      const r = await env.FILES.list({ cursor }), bits = r.objects.map((o) => /^drafts\/(\w+)\/(\w+)\./.exec(o.key)?.slice(1)).filter(Boolean);
      if (bits.length) for (const b of (await env.DB.prepare("SELECT b.key, b.name, b.made FROM json_each(?) j JOIN bits b ON b.key = j.value ->> 0 AND b.name = j.value ->> 1").bind(JSON.stringify(bits)).all()).results) has.add(bitAt(b.key, b));
      const lost = r.objects.filter((o) => o.uploaded.getTime() < (env.SWEEP_ALL ? Infinity : old) && !has.has(o.key)).map((o) => o.key);
      if (lost.length) await env.FILES.delete(lost);
      more = r.truncated; cursor = r.cursor;
    }
  },
};
