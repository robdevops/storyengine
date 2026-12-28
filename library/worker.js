/* The stories library: a Cloudflare Worker at stories.campfires.ink (library/README.md).

     GET  /ID/             the story, played in the story-only player
     GET  /ID/story.zip    its files, for that page
     GET  /ID/cover        its picture
     GET  /ID/report       a form to report it, and POST to send that
     GET  /api/stories     the index: the stories the owner approved
     POST /api/publish     a new story or an update, signed: answers {id}, and then takes
     PUT  /api/upload/ID   its zip, whose SHA-256 was in what was signed
     POST /api/author      an author's own: "mine", "delete"
     POST /api/admin       the owner's page
     POST /api/push        when to wake the player's service worker (web/sw.js), and GET for the key it needs

   There are no accounts. A signed request is {m, key, sign}: m is JSON as text, key the author's public key and sign
   its signature of m. Whoever holds the key that published a story can change it, and nobody else but the owner. */
import { BEFORE, HASHES, GENRES } from "./out/page.js";
import REST from "./out/player.bin";

const MAX = 25e6, ALL = 9e9, COVER = 80e3, FRESH = 10 * 60e3, DAY = 864e5;
const LIMITS = { publish: 10, author: 100, report: 10, push: 500 }, EVERYONE = 100; // a day: from one address, and stories published in all
const PICTURES = 3e8; // all covers, in the database
const HIDE = 3; // reports that hide a story the owner hasn't approved
const REASONS = { copied: "It copies someone else's work", harm: "It is hateful, or harms someone", adult: "It is sexual or very violent, and not marked as adult", person: "It is about a real person", other: "Something else" };
const enc = new TextEncoder();

class Refused extends Error { constructor(status, text) { super(text); this.status = status; } }
const refuse = (status, text) => { throw new Refused(status, text); };
const hex = (b) => [...new Uint8Array(b)].map((x) => x.toString(16).padStart(2, "0")).join("");
const sha = async (b) => hex(await crypto.subtle.digest("SHA-256", b));
const esc = (s) => s.replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);
const unbase = (s) => { try { return Uint8Array.from(atob(s), (c) => c.charCodeAt(0)); } catch (e) { return refuse(400, "This request is damaged."); } };
const line = (s, most) => (typeof s === "string" ? [...s.replace(/[\p{Cc}\p{Zl}\p{Zp}\u202a-\u202e\u2066-\u2069]+/gu, " ").replace(/ +/g, " ").trim()].slice(0, most).join("") : "");
// a story's address: six letters and digits, without those that look alike (0 O, 1 l I)
const LETTERS = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789";
const newId = (long) => { let s = ""; while (s.length < long) s += LETTERS[crypto.getRandomValues(new Uint8Array(1))[0] & 63] || ""; return s; };
// one that no story ever had: three taken in a row mean that this length is filling up, so the next is a letter longer
async function freeId(taken) { for (let n = 0; ; n++) { const id = newId(Math.min(6 + Math.floor(n / 3), 12)); if (!await taken(id)) return id; } }

const SAFE = { "x-content-type-options": "nosniff", "referrer-policy": "same-origin", "x-frame-options": "DENY", "cross-origin-opener-policy": "same-origin", "strict-transport-security": "max-age=31536000" };
const PLAIN = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'";
// the player can run its own code only, and reach nothing but this address
const PLAYER = `default-src 'none'; script-src ${HASHES}; style-src 'unsafe-inline' blob:; img-src data: blob:; media-src data: blob:; font-src data: blob:; connect-src 'self' blob: data:; base-uri 'none'; form-action 'none'; frame-src 'self'; frame-ancestors 'self'`;

function page(status, title, body) {
  return new Response(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="robots" content="noindex"><title>${esc(title)}</title>
<style>:root{color-scheme:light dark}body{font:18px/1.5 system-ui,sans-serif;max-width:34rem;margin:12vh auto;padding:0 20px;background:light-dark(#fbfaf7,#121b35);color:light-dark(#1b2340,#eef1fb)}h1{font-size:28px;line-height:1.2}a{color:inherit}label{display:block;margin:12px 0}textarea{width:100%;box-sizing:border-box;font:inherit;height:6em}button{font:inherit;font-weight:700;min-height:48px;padding:0 22px;border:0;border-radius:24px;background:#ff8f3f;color:#26120a}</style></head><body><h1>${esc(title)}</h1>${body}</body></html>`,
  { status, headers: { ...SAFE, "content-type": "text/html; charset=utf-8", "content-security-policy": PLAIN, "cache-control": "no-store" } });
}
const gone = (env) => page(404, "There is no story here", `<p>It was taken down, or the link is wrong.</p><p><a href="${esc(env.SITE)}/stories/">See the other stories</a></p>`);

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
  const spki = unbase(r.key), alg = { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" };
  if (spki.length !== 422 && spki.length !== 294) refuse(400, "This isn't a key made here."); // (RSA, 3072 bits; 2048 in the first keys)
  let good = false;
  try { good = await crypto.subtle.verify(alg, await crypto.subtle.importKey("spki", spki, alg, false, ["verify"]), unbase(r.sign), enc.encode(r.m)); } catch (e) { /* not a key */ }
  if (!good || m.to !== new URL(req.url).host) refuse(403, "The signature doesn't fit.");
  if (!Number.isSafeInteger(m.at) || Math.abs(Date.now() - m.at) > FRESH) refuse(400, "This device's clock is wrong. Put it right, then send this once more.");
  return { m, key: await sha(spki), more: r };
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
async function count(env, from, what, most) {
  const r = await env.DB.prepare("INSERT INTO hits VALUES (?1, ?2, ?3, 1) ON CONFLICT DO UPDATE SET n = n + 1 WHERE n < ?4 RETURNING n").bind(Math.floor(Date.now() / DAY), from, what, most).first();
  if (!r) refuse(429, from === "all" ? "The library has taken all it can today. It takes stories again tomorrow." : "That is enough for one day. Go on tomorrow.");
}
async function countAddress(req, env, what, most) {
  const near = await who(req, env, 3), at = await who(req, env, 4);
  await count(env, at, what, most); if (near !== at) await count(env, near, what + " near", 3 * most);
}
const keyRow = async (env, key) => (await env.DB.prepare("SELECT blocked, trusted FROM keys WHERE key = ?").bind(key).first()) || { blocked: 0, trusted: 0 };
const story = (env, id) => env.DB.prepare("SELECT id, key, status, listed, title, author, about, langs, genre, tags, sha, file, size, changed, signed, cover IS NOT NULL AS pic FROM stories WHERE id = ?").bind(id).first();

async function publish(req, env) {
  const { m, key, more } = await signed(req, env);
  if (m.do !== "publish") refuse(400, "This request is damaged.");
  const known = await keyRow(env, key);
  if (known.blocked) refuse(403, "This key can't publish here any more.");
  const title = line(m.title, 80), author = line(m.author, 40), about = line(m.about, 300), langs = (Array.isArray(m.langs) ? m.langs : []).filter((l) => /^[a-z]{2,3}(-[a-z0-9]{2,8})?$/i.test(l)).slice(0, 40).join(" ");
  const tags = [...new Set((Array.isArray(m.tags) ? m.tags : []).map((t) => line(t, 30).replace(/[#,]/g, "").trim().toLowerCase()).filter(Boolean))].slice(0, 10).join(",");
  if (!title) refuse(400, "The story needs a title.");
  if (!author) refuse(400, "The story needs an author's name. It can be made up.");
  if (!GENRES.includes(m.genre)) refuse(400, "The story needs a main genre.");
  if (!/^[0-9a-f]{64}$/.test(m.sha) || !Number.isSafeInteger(m.size) || m.size < 22) refuse(400, "This request is damaged.");
  if (m.size > MAX) refuse(413, `The story is ${(m.size / 1e6).toFixed(1)} MB. The library takes up to ${MAX / 1e6} MB.`);
  let cover = null;
  if (m.cover) {
    cover = unbase(String(more.cover || ""));
    if (cover.length > COVER || await sha(cover) !== m.cover || !(cover[0] === 0xff && cover[1] === 0xd8 && cover[2] === 0xff)) refuse(400, "The picture can't be used.");
  }
  const old = m.id == null ? null : await story(env, String(m.id));
  if (m.id != null && (!old || old.key !== key || old.status === "deleted")) refuse(403, "This key has no such story.");
  if (old && m.at <= old.signed) refuse(409, "A newer request was here already. Publish once more.");
  await countAddress(req, env, "publish", LIMITS.publish);
  if (!known.trusted) await count(env, "all", "publish", EVERYONE);
  // (an update counts beside the version it will replace, as both are there for a moment)
  const sum = (what) => `(SELECT COALESCE(SUM(${what}), 0) FROM stories) + (SELECT COALESCE(SUM(${what}), 0) FROM uploads WHERE id <> ?1)`;
  const { n, pics } = await env.DB.prepare(`SELECT ${sum("size")} AS n, ${sum("LENGTH(cover)")} AS pics`).bind(old ? old.id : "").first();
  if (n + m.size > ALL || pics > PICTURES) refuse(507, "The library is full. Nothing was published.");
  const id = old ? old.id : await freeId((x) => story(env, x)), todo = [];
  if (old) todo.push(env.DB.prepare("UPDATE stories SET signed = ?2 WHERE id = ?1 AND signed < ?2").bind(id, m.at));
  else todo.push(env.DB.prepare("INSERT INTO stories (id, key, status, made, changed, signed) VALUES (?1, ?2, 'wait', ?3, ?3, ?3)").bind(id, key, m.at));
  todo.push(env.DB.prepare("INSERT OR REPLACE INTO uploads (id, sha, size, signed, title, author, about, langs, genre, tags, cover) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)").bind(id, m.sha, m.size, m.at, title, author, about, langs, m.genre, tags, cover));
  try { await env.DB.batch(todo); } catch (e) { if (/UNIQUE/.test(e.message)) refuse(409, "This was sent already."); throw e; }
  return { id };
}

async function upload(req, env, id) {
  // no signature here: only the file that a signed request named fits, and it has five tries
  if (+req.headers.get("content-length") > MAX) refuse(413, "The story is too large.");
  const up = await env.DB.prepare("UPDATE uploads SET tries = tries + 1 WHERE id = ? AND sha = ? AND tries < 5 RETURNING sha, size, signed").bind(id, new URL(req.url).searchParams.get("sha") || "").first();
  if (!up) refuse(404, "Nothing waits for this upload. Publish again.");
  if (+req.headers.get("content-length") !== up.size || !req.body) refuse(400, "The upload was cut off. Publish once more.");
  const at = `${id}/${up.signed}`;
  try { await env.FILES.put(at, req.body, { sha256: up.sha, httpMetadata: { contentType: "application/zip" } }); } catch (e) { console.log("upload: " + e.message); refuse(400, "The upload was damaged on its way. Publish once more."); }
  const old = await story(env, id), trusted = old ? (await keyRow(env, old.key)).trusted : 0;
  // an update leaves the index until the owner has seen it, unless they trust this author
  const [r] = await env.DB.batch([
    env.DB.prepare(`UPDATE stories SET file = ?3, status = CASE status WHEN 'wait' THEN 'live' ELSE status END, listed = CASE WHEN ?5 = 1 THEN listed ELSE 0 END, changed = ?4,
      (sha, size, title, author, about, langs, genre, tags, cover) = (SELECT sha, size, title, author, about, langs, genre, tags, COALESCE(cover, stories.cover) FROM uploads WHERE id = ?1)
      WHERE id = ?1 AND status <> 'deleted' AND EXISTS (SELECT 1 FROM uploads WHERE id = ?1 AND sha = ?2 AND signed = ?3)`).bind(id, up.sha, up.signed, Date.now(), trusted),
    env.DB.prepare("DELETE FROM uploads WHERE id = ?1 AND sha = ?2 AND signed = ?3").bind(id, up.sha, up.signed),
  ]);
  const now = await story(env, id);
  if (!now || now.file !== up.signed) await env.FILES.delete(at);
  if (!r.meta.changes) refuse(409, "The story was changed meanwhile. Publish again.");
  if (old.file && old.file !== now.file) await env.FILES.delete(`${id}/${old.file}`);
  return { id, listed: !!now.listed };
}

async function erase(env, s) {
  // the row stays, so that the address is never another story's
  const [had, sent] = await env.DB.batch([
    env.DB.prepare("SELECT file FROM stories WHERE id = ?").bind(s.id), env.DB.prepare("SELECT signed AS file FROM uploads WHERE id = ?").bind(s.id),
    env.DB.prepare("UPDATE stories SET status = 'deleted', listed = 0, title = '', author = '', about = '', langs = '', genre = '', tags = '', sha = '', file = 0, size = 0, cover = NULL WHERE id = ?").bind(s.id),
    env.DB.prepare("DELETE FROM uploads WHERE id = ?").bind(s.id), env.DB.prepare("DELETE FROM reports WHERE id = ?").bind(s.id)]);
  await env.FILES.delete([...had.results, ...sent.results].map((x) => `${s.id}/${x.file}`));
}

async function author(req, env) {
  const { m, key } = await signed(req, env);
  await countAddress(req, env, "author", LIMITS.author);
  if (m.do === "mine") return { stories: (await env.DB.prepare("SELECT id, title, author, about, genre, tags, status, listed, changed FROM stories WHERE key = ? AND status IN ('live', 'hidden') ORDER BY changed DESC LIMIT 200").bind(key).all()).results };
  if (m.do !== "delete") refuse(400, "This request is damaged.");
  const s = await story(env, String(m.id));
  if (!s || s.key !== key || s.status === "deleted") refuse(403, "This key has no such story.");
  await erase(env, s);
  return {};
}

const LISTS = { "new": "status = 'live' AND listed = 0", reported: "status <> 'deleted' AND EXISTS (SELECT 1 FROM reports r WHERE r.id = s.id)", hidden: "status = 'hidden'", listed: "status = 'live' AND listed = 1" };
async function admin(req, env) {
  const { m, key } = await signed(req, env);
  if (!env.ADMIN_KEY || key !== env.ADMIN_KEY) refuse(403, "This isn't the owner's key.");
  const run = (sql, ...with_) => env.DB.prepare(sql).bind(...with_).run();
  if (m.do === "list") {
    if (!Object.hasOwn(LISTS, m.what)) refuse(400, "No such list.");
    const { results } = await env.DB.prepare(`SELECT s.id, s.key, status, listed, title, author, about, langs, genre, tags, size, changed, COALESCE(k.trusted, 0) AS trusted, COALESCE(k.blocked, 0) AS blocked,
      (SELECT json_group_array(json_object('reason', reason, 'words', words, 'at', at)) FROM reports r WHERE r.id = s.id) AS reports
      FROM stories s LEFT JOIN keys k ON k.key = s.key WHERE ${LISTS[m.what]} AND changed < ? ORDER BY changed DESC LIMIT 100`).bind(Number.isSafeInteger(m.before) ? m.before : 9e15).all();
    const { n } = await env.DB.prepare("SELECT COALESCE(SUM(size), 0) AS n FROM stories").first();
    return { stories: results.map((s) => ({ ...s, reports: JSON.parse(s.reports) })), used: n, most: ALL };
  }
  const s = await story(env, String(m.id));
  if (!s || s.status === "deleted") refuse(404, "No such story.");
  if (m.do === "peek") { const till = Date.now() + 36e5; return { path: `/${s.id}~${till}.${await mac(env, `peek ${s.id} ${till} ${s.changed}`)}/`, changed: s.changed }; } // (opens this version only)
  const trust = (what, on) => run(`INSERT INTO keys (key, ${what}) VALUES (?1, ?2) ON CONFLICT DO UPDATE SET ${what} = ?2`, s.key, on);
  if (m.do === "approve") {
    // only the version that was looked at
    const r = await run("UPDATE stories SET status = 'live', listed = 1 WHERE id = ? AND changed = ? AND status IN ('live', 'hidden')", s.id, m.changed ?? 0);
    if (!r.meta.changes) refuse(409, "The author has just changed this story. Load the list again.");
    await run("DELETE FROM reports WHERE id = ?", s.id);
  }
  else if (m.do === "unlist") { await run("UPDATE stories SET status = 'live', listed = 0 WHERE id = ? AND status IN ('live', 'hidden')", s.id); await run("DELETE FROM reports WHERE id = ?", s.id); }
  else if (m.do === "hide") await run("UPDATE stories SET status = 'hidden', listed = 0 WHERE id = ? AND status IN ('live', 'hidden')", s.id);
  else if (m.do === "adult") await run("UPDATE stories SET genre = 'adult' WHERE id = ?", s.id);
  else if (m.do === "delete") await erase(env, s);
  else if (m.do === "trust") await trust("trusted", 1);
  else if (m.do === "untrust") await trust("trusted", 0);
  else if (m.do === "unblock") await trust("blocked", 0);
  else if (m.do === "block") { await trust("blocked", 1); await run("DELETE FROM uploads WHERE id IN (SELECT id FROM stories WHERE key = ?)", s.key); await run("UPDATE stories SET status = 'hidden', listed = 0 WHERE key = ? AND status = 'live'", s.key); }
  else refuse(400, "No such thing to do.");
  await caches.default.delete(new URL("/api/stories", req.url).href);
  return {};
}

async function index(req, env, ctx) {
  const at = new URL("/api/stories", req.url).href, kept = await caches.default.match(at);
  if (kept) return kept;
  const { results } = await env.DB.prepare("SELECT id, title, author, about, langs, genre, tags, changed, cover IS NOT NULL AS cover FROM stories WHERE listed = 1 AND status = 'live' ORDER BY changed DESC LIMIT 1000").all();
  const r = new Response(JSON.stringify({ stories: results }), { headers: { ...SAFE, "content-type": "application/json", "access-control-allow-origin": "*", "cache-control": "public, max-age=60" } });
  ctx.waitUntil(caches.default.put(at, r.clone()));
  return r;
}

async function report(req, env, s) {
  if (req.method === "POST") {
    if (req.headers.get("origin") !== new URL(req.url).origin) refuse(403, "Send it from the page itself.");
    const f = new URLSearchParams(await body(req, 5e3)), reason = f.get("reason"), from = await who(req, env, 3, "report " + s.id);
    if (!Object.hasOwn(REASONS, reason)) refuse(400, "Choose a reason.");
    await countAddress(req, env, "report", LIMITS.report);
    await env.DB.prepare("INSERT OR IGNORE INTO reports VALUES (?, ?, ?, ?, ?)").bind(s.id, from, reason, line(f.get("words"), 500), Date.now()).run();
    // hidden till the owner looks, unless they have approved this very version
    await env.DB.prepare("UPDATE stories SET status = 'hidden' WHERE id = ?1 AND status = 'live' AND listed = 0 AND (SELECT COUNT(*) FROM reports WHERE id = ?1) >= ?2").bind(s.id, HIDE).run();
    return page(200, "Your report is sent", "<p>The owner of this site will look at it.</p>");
  }
  return page(200, "Report this story", `<p>${esc(s.title)}, by ${esc(s.author)}</p><form method="post">${Object.entries(REASONS).map(([k, t]) => `<label><input type="radio" name="reason" value="${k}" required> ${esc(t)}</label>`).join("")}<label>Anything else we should know?<textarea name="words" maxlength="500"></textarea></label><button>Send</button></form>`);
}

async function read(req, env, ctx, url) {
  const m = /^\/([A-Za-z0-9]{6,12})(?:~(\d{13})\.([0-9a-f]{64}))?(?:\/(story\.zip|cover|report)?)?$/.exec(url.pathname);
  if (!m) return gone(env);
  const [, id, till, sign, what] = m, s = await story(env, id);
  const peek = !!s && !!till && +till > Date.now() && sign === await mac(env, `peek ${id} ${till} ${s.changed}`);
  if (!s || !(s.status === "live" || (s.status === "hidden" && peek)) || (till && !peek)) return gone(env);
  if (s.genre === "adult" && !what && !peek && url.pathname.endsWith("/") && !/(^|;\s*)adult=yes(;|$)/.test(req.headers.get("cookie") || "")) {
    // asked once in each browser
    if (req.method === "POST" && req.headers.get("origin") === url.origin) return new Response(null, { status: 303, headers: { ...SAFE, location: `${url.origin}/${id}/`, "set-cookie": "adult=yes; Path=/; Max-Age=31536000; Secure; HttpOnly; SameSite=Lax", "cache-control": "no-store" } });
    return page(200, "This story is for adults", `<p>It can be sexual or very violent. Play it only if you are 18 or older.</p><form method="post"><button>I am 18 or older</button></form><p><a href="${esc(env.SITE)}/stories/">See other stories</a></p>`);
  }
  if (req.method === "POST" && what !== "report") refuse(405, "This can't be done here.");
  if (what === "report") return report(req, env, s);
  if (what === "cover") {
    const c = await env.DB.prepare("SELECT cover FROM stories WHERE id = ?").bind(id).first();
    return c.cover ? new Response(new Uint8Array(c.cover), { headers: { ...SAFE, "content-type": "image/jpeg", "content-security-policy": PLAIN, "cross-origin-resource-policy": "cross-origin", "cache-control": "public, max-age=300" } }) : gone(env);
  }
  if (what === "story.zip") {
    // for the player on this page, so that the library is no place to host files for others
    const site = req.headers.get("sec-fetch-site");
    if (site && site !== "same-origin") return Response.redirect(`${url.origin}/${id}/`, 302);
    const head = { ...SAFE, etag: `"${s.sha}"`, "content-type": "application/zip", "content-disposition": "attachment", "cross-origin-resource-policy": "same-origin", "cache-control": "private, no-cache" };
    if (req.headers.get("if-none-match") === head.etag) return new Response(null, { status: 304, headers: head });
    const f = await env.FILES.get(`${id}/${s.file}`);
    return f ? new Response(f.body, { headers: { ...head, "content-length": String(f.size) } }) : gone(env);
  }
  if (!url.pathname.endsWith("/")) return Response.redirect(url.href.replace(url.pathname, url.pathname + "/"), 301);
  const t = esc(s.title), about = esc(s.about || `A chat story by ${s.author}`), tag = (k, v) => `<meta property="og:${k}" content="${v}">\n`;
  const head = `${BEFORE}<title>${t}</title>\n<meta name="description" content="${about}">\n<meta name="campfire-story" content="${id}">\n${tag("type", "website")}${tag("title", t)}${tag("description", about)}${tag("image", s.pic ? `${esc(url.origin)}/${id}/cover` : `${esc(env.SITE)}/og.png`)}<meta name="twitter:card" content="summary">\n`;
  const { readable, writable } = new TransformStream();
  ctx.waitUntil((async () => { const w = writable.getWriter(); await w.write(enc.encode(head)); await w.write(new Uint8Array(REST)); await w.close(); })().catch(() => {})); // (a reader can leave before the end)
  return new Response(readable, { headers: { ...SAFE, "x-frame-options": "SAMEORIGIN", "content-type": "text/html; charset=utf-8", "content-security-policy": PLAYER, "cache-control": "private, max-age=60" } });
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
  if (req.headers.get("origin") !== env.SITE) refuse(403, "This is for the player at campfires.ink.");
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

const API = { "/api/publish": ["POST", publish], "/api/author": ["POST", author], "/api/admin": ["POST", admin] };

export default {
  async fetch(req, env, ctx) {
    const url = new URL(req.url), api = url.pathname.startsWith("/api/");
    const cors = { ...SAFE, "access-control-allow-origin": env.SITE, "access-control-allow-methods": "GET, POST, PUT", "access-control-allow-headers": "content-type", "access-control-max-age": "86400", vary: "origin" };
    const json = (status, x) => new Response(JSON.stringify(x), { status, headers: { ...cors, "content-type": "application/json", "cache-control": "no-store" } });
    try {
      if (url.pathname === "/" || url.pathname === "/index.html") return Response.redirect(env.SITE + "/stories/", 302);
      if (url.pathname === "/robots.txt") return new Response("User-agent: *\nDisallow: /\n");
      if (!api) {
        if (!["GET", "HEAD", "POST"].includes(req.method)) refuse(405, "This can't be done here.");
        return await read(req, env, ctx, url);
      }
      if (req.method === "OPTIONS") return new Response(null, { status: 204, headers: cors });
      if (url.pathname === "/api/stories" && req.method === "GET") return await index(req, env, ctx);
      if (url.pathname === "/api/push" && ["GET", "POST"].includes(req.method)) return json(200, await push(req, env));
      const up = /^\/api\/upload\/([A-Za-z0-9]{6,12})$/.exec(url.pathname);
      if (up && req.method === "PUT") { const done = upload(req, env, up[1]); ctx.waitUntil(done.catch(() => {})); return json(200, await done); } // (finished even if the author leaves)
      const [how, run] = (Object.hasOwn(API, url.pathname) && API[url.pathname]) || [];
      if (!run || req.method !== how) refuse(404, "There is nothing here.");
      return json(200, await run(req, env));
    } catch (e) {
      if (!(e instanceof Refused)) console.error(e.stack || e);
      const status = e.status || 500, text = e instanceof Refused ? e.message : "Something went wrong here. Wait a little and repeat it.";
      return api ? json(status, { error: text }) : page(status, text, "");
    }
  },
  // once a day: what was never uploaded, old counts, and files that no story has (an upload can break off at any point)
  async scheduled(event, env) {
    const old = Date.now() - DAY;
    await env.DB.batch([
      env.DB.prepare("DELETE FROM uploads WHERE signed < ?").bind(old),
      env.DB.prepare("DELETE FROM stories WHERE status = 'wait' AND made < ? AND id NOT IN (SELECT id FROM uploads)").bind(old),
      env.DB.prepare("DELETE FROM hits WHERE day < ?").bind(Math.floor(old / DAY))]);
    const { results } = await env.DB.prepare("SELECT id, file FROM stories WHERE file > 0 UNION SELECT id, signed FROM uploads").all(), has = new Set(results.map((r) => `${r.id}/${r.file}`));
    for (let cursor, more = true; more;) {
      const r = await env.FILES.list({ cursor }), lost = r.objects.filter((o) => o.uploaded.getTime() < (env.SWEEP_ALL ? Infinity : old) && !has.has(o.key)).map((o) => o.key);
      if (lost.length) await env.FILES.delete(lost);
      more = r.truncated; cursor = r.cursor;
    }
  },
};
