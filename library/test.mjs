// The library's Worker in Cloudflare's own runtime, on this machine: node build.js && node --test test.mjs
import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { createHash, generateKeyPairSync } from "node:crypto";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";
const HERE = path.dirname(fileURLToPath(import.meta.url)), require = createRequire(import.meta.url);
const { Miniflare, convertV4MiniflareOptions } = createRequire(require.resolve("wrangler/package.json"))("miniflare");
const { speak } = await import("./out/page.js"); Object.assign(globalThis, { LANG: "en" }, speak("en", {})); // (the site's own $t and $n, for its scripts)
globalThis.apkbuild = require("../site/apk.js");
const library = require("../site/library.js");

const AT = "https://stories.test", keys = {};
const owner = await apkbuild.makeKey("Owner"), alice = await apkbuild.makeKey("Alice"), bob = await apkbuild.makeKey("Bob");
const PASS = new Map([[alice, "0b".repeat(32)], [bob, "0c".repeat(32)]]), BOX = "AAAAAAAAAAAAAAAA.BBBB"; // the passkey that opened each key
globalThis.passkey = { by: (key) => PASS.get(key) }; // (what library.js asks)
const mark = (id) => createHash("sha256").update(id).digest("hex"); // (a passkey in the list)
const read = (f) => fs.readFileSync(path.join(HERE, f), "utf8");
async function open(extra = {}) {
  const mf = new Miniflare(convertV4MiniflareOptions({
    modules: [{ type: "ESModule", path: path.join(HERE, "worker.js"), contents: read("worker.js") }, { type: "ESModule", path: path.join(HERE, "out/page.js"), contents: read("out/page.js").replace(/^export const (WORDS|OPENS) = .*$/gm, (x, k) => `export const ${k} = ${JSON.stringify((extra[k.toLowerCase()]) || {})};`) },
      { type: "Data", path: path.join(HERE, "out/player.bin"), contents: fs.readFileSync(path.join(HERE, "out/player.bin")) }, { type: "Data", path: path.join(HERE, "out/open.bin"), contents: fs.readFileSync(path.join(HERE, "out/open.bin")) }], modulesRoot: HERE,
    compatibilityDate: "2026-12-01", d1Databases: ["DB"], r2Buckets: ["FILES"],
    durableObjects: { BELLS: { className: "Bell", useSQLite: true } }, outboundService: extra.outside || (() => new Response(null, { status: 500 })),
    bindings: { SITE: "https://site.test", SALT: "0123456789abcdef0123456789abcdef", ADMIN_KEY: await library.fingerprint(owner), ...extra.vars },
  }));
  const db = await mf.getD1Database("DB"), files = await mf.getR2Bucket("FILES");
  for (const q of read("schema.sql").replace(/--.*$/gm, "").split(/;(?!\s*END)/)) if (q.trim()) await db.prepare(q).run();
  let ip = "10.0.0.1";
  const go = (url, how = {}) => mf.dispatchFetch(url, { redirect: "manual", ...how, headers: { "cf-connecting-ip": ip, ...(how.body && how.body.length !== undefined && { "content-length": String(Buffer.byteLength(how.body)) }), ...how.headers } });
  globalThis.fetch = go; // (what library.js calls)
  if (!extra.bare) for (const [key, id] of PASS) await db.prepare("INSERT INTO boxes (id, key, box, made, synced) VALUES (?, ?, ?, 5, 1)").bind(id, await library.fingerprint(key), BOX).run(); // (each author with a synced passkey)
  return { mf, db, files, go, from: (n, at = `10.0.0.${n}`) => { ip = at; }, keys: async () => (await files.list()).objects.map((o) => o.key), row: (id) => db.prepare("SELECT * FROM stories WHERE id = ?").bind(id).first() };
}
const enc = new TextEncoder(), JPEG = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3]);
const story = (o = {}) => ({ title: "The gate", author: "Alice", about: "Who left it open?", genre: "mystery", tags: ["Snow", " #ghosts, ", "snow", ""], langs: ["en"], files: [{ name: "gate_en.twee", data: enc.encode(":: Start\n[chat Alice]\nAlice: " + (o.words || "Hello.") + "\n") }], cover: JPEG, ...o.said });
const where = ({ sha, ...r }) => r; // (what publishing says, without the version's mark)
const says = (re) => (e) => { assert.match(e.message, re); return true; };
const admin = (m) => library.call(AT, "admin", owner, m);

test("publish, read, update, delete", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const { id, listed } = await library.publish(AT, alice, story());
  assert.equal(id, "the-gate"); assert.equal(listed, false);
  const front = await L.go(`${AT}/${id}/`), says_ = await front.text();
  assert.match(says_, /<h1>The gate<\/h1>/); assert.match(says_, /href="play\/">Play it here/); assert.match(says_, /href="story\.zip" download/); assert.ok(!says_.includes('id="get"') && !says_.includes("intent:")); // (no app was made)
  assert.match(front.headers.get("content-security-policy"), /default-src 'none'/); assert.equal(front.headers.get("x-frame-options"), "DENY");
  const page = await L.go(`${AT}/${id}/play/`), html = await page.text();
  assert.equal(page.status, 200); assert.match(html, /<title>The gate<\/title>/); assert.match(html, new RegExp(`campfire-story" content="${id}"`));
  assert.equal(html.match(/<title>/g).length, 1); assert.ok(html.length > 5e5); assert.match(html, /<\/html>\s*$/);
  assert.match(page.headers.get("content-security-policy"), /connect-src 'self'/); assert.equal(page.headers.get("x-frame-options"), "SAMEORIGIN"); assert.match(html, /id="ph"|campfirePhone/);
  const zip = await L.go(`${AT}/${id}/story.zip`); assert.equal((await zip.text()).slice(0, 2), "PK");
  assert.equal((await L.go(`${AT}/${id}/story.zip`, { headers: { "if-none-match": zip.headers.get("etag") } })).status, 304);
  assert.equal((await L.go(`${AT}/${id}/story.zip`, { headers: { "sec-fetch-site": "none" } })).status, 302);
  assert.equal((await L.go(`${AT}/${id}`)).headers.get("location"), `${AT}/${id}/`);
  assert.equal((await L.go(`${AT}/${id}/play`)).headers.get("location"), `${AT}/${id}/play/`); assert.equal((await L.go(`${AT}/${id}/play/story.zip`)).status, 200);
  assert.deepEqual(new Uint8Array(await (await L.go(`${AT}/${id}/cover`)).arrayBuffer()), JPEG);
  const again = await library.publish(AT, alice, { ...story({ words: "Hello again." }), id, cover: null }); assert.equal(again.id, id);
  assert.equal((await L.go(`${AT}/${id}/cover`)).status, 200); // (it keeps the picture it had)
  assert.equal((await L.keys()).length, 2); // (with the version before)
  assert.equal((await library.call(AT, "author", alice, { do: "mine" })).stories.length, 1);
  assert.equal((await library.call(AT, "author", alice, { do: "mine" })).stories[0].sha, again.sha); // (the editor sees by it which version it has)
  assert.equal((await library.call(AT, "author", bob, { do: "mine" })).stories.length, 0);
  await assert.rejects(library.publish(AT, bob, { ...story(), id }), says(/no such story/));
  await assert.rejects(library.call(AT, "author", bob, { do: "delete", id }), says(/no such story/));
  await library.call(AT, "author", alice, { do: "delete", id });
  assert.equal((await L.go(`${AT}/${id}/`)).status, 404); assert.equal((await L.go(`${AT}/${id}/story.zip`)).status, 404); await library.call(AT, "author", alice, { do: "clear", id }); assert.deepEqual(await L.keys(), []);
  assert.equal((await L.row(id)).title, "");
  await assert.rejects(library.publish(AT, alice, { ...story(), id }), says(/no such story/));
});

test("a key of 2048 bits, as the first ones were, still works", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const old = (bits) => alice.replace(/-----BEGIN PRIVATE KEY-----[^]*?-----END PRIVATE KEY-----\n/, () => generateKeyPairSync("rsa", { modulusLength: bits }).privateKey.export({ type: "pkcs8", format: "pem" }));
  assert.equal((await apkbuild.signer(alice)).spki.length, 422);
  const k = old(2048), id = "1a".repeat(32); await library.call(AT, "author", k, { do: "lock", id, box: BOX, synced: true }); PASS.set(k, id); t.after(() => PASS.delete(k));
  assert.match((await library.publish(AT, k, story())).id, /^the-gate$/);
  await assert.rejects(library.publish(AT, old(1024), story()), says(/a key made here/));
});

test("what isn't signed right is refused", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const key = await apkbuild.signer(alice), b64 = (b) => Buffer.from(b).toString("base64");
  const raw = async (m, sign, k = key.spki) => { const text = JSON.stringify(m), r = await L.go(`${AT}/api/author`, { method: "POST", body: JSON.stringify({ m: text, key: b64(k), sign: b64(sign || await key.sign(enc.encode(text))) }) }); return r.status; };
  const m = { do: "mine", by: PASS.get(alice), to: "stories.test", at: Date.now() };
  assert.equal(await raw(m), 200);
  assert.equal(await raw(m, new Uint8Array(256)), 403);
  assert.equal(await raw({ ...m, to: "elsewhere.test" }), 403);
  assert.equal(await raw({ ...m, at: Date.now() - 7e5 }), 400);
  assert.equal(await raw(m, null, new Uint8Array(294)), 403);
  assert.equal(await raw(m, null, new Uint8Array(9)), 400);
  for (const body of ["", "{", "null", "[]", JSON.stringify({ m: "null" }), JSON.stringify({ m: "{}", key: 1, sign: 2 })]) assert.equal((await L.go(`${AT}/api/publish`, { method: "POST", body })).status, 400, body);
  assert.equal((await L.go(`${AT}/api/publish`, { method: "POST", body: "x".repeat(3e5) })).status, 413);
  await assert.rejects(library.call(AT, "admin", alice, { do: "list", what: "new" }), says(/owner's key/));
  // the same signed request sent twice makes one story
  const seen = [], was = globalThis.fetch; globalThis.fetch = (u, h) => { seen.push([u, h]); return was(u, h); };
  await library.publish(AT, alice, story());
  const again = await L.go(...seen[0]); assert.equal(again.status, 409);
  assert.equal((await L.db.prepare("SELECT COUNT(*) AS n FROM stories").first()).n, 1);
});

test("a new story sent again when the answer was lost is still one story", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const was = globalThis.fetch; let lose = true; globalThis.fetch = async (u, h) => { const r = await was(u, h); if (lose && h.method === "PUT") { await r.text(); throw new Error("lost"); } return r; };
  const count = async () => (await L.db.prepare("SELECT COUNT(*) AS n FROM stories WHERE status = 'live'").first()).n;
  await assert.rejects(library.publish(AT, alice, story()), says(/can't be reached/)); assert.equal(await count(), 1);
  await assert.rejects(library.publish(AT, alice, story()), says(/can't be reached/)); lose = false;
  assert.notEqual((await library.publish(AT, bob, story())).id, "the-gate"); assert.equal((await library.publish(AT, alice, story({ said: { title: "The bell" } }))).id, "the-bell");
  assert.equal((await library.publish(AT, alice, story())).id, "the-gate"); assert.equal(await count(), 3);
  assert.notEqual((await library.publish(AT, alice, story())).id, "the-gate"); // (answered, so it is new)
  lose = true; await assert.rejects(library.publish(AT, alice, story({ said: { title: "The lamp" } })), says(/can't be reached/)); lose = false;
  await library.call(AT, "author", alice, { do: "delete", id: "the-lamp" }); assert.equal((await library.publish(AT, alice, story({ said: { title: "The lamp" } }))).id, "the-lamp");
  L.from(2); // deleted meanwhile by someone else, it is a new one; and updated by its id, it is answered
  const cut = async (title) => { lose = true; await assert.rejects(library.publish(AT, alice, story({ said: { title } })), says(/can't be reached/)); lose = false; };
  await cut("The door"); await admin({ do: "delete", id: "the-door" }); assert.equal((await library.publish(AT, alice, story({ said: { title: "The door" } }))).id, "the-door");
  await cut("The well"); await library.publish(AT, alice, { ...story({ said: { title: "The well" } }), id: "the-well" }); assert.notEqual((await library.publish(AT, alice, story({ said: { title: "The well" } }))).id, "the-well");
});

test("the owner's key is never kept", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose()); const id = "0a".repeat(32), ask = (m) => assert.rejects(library.call(AT, "author", owner, m), says(/the owner's key/));
  for (const by of [undefined, id]) for (const m of [{ do: "lock", id, box: BOX, synced: true }, { do: "lock", app: true, id, box: BOX }, { do: "lend", id, box: BOX }, { do: "mine" }, { do: "passkeys" }]) await ask({ ...m, by });
  for (const by of [undefined, id]) await assert.rejects(library.call(AT, "publish", owner, { do: "publish", title: "A", author: "B", genre: "drama", sha: "a".repeat(64), size: 9, by }), says(/the owner's key.*different key/));
  const mark = await library.fingerprint(owner); for (const table of ["boxes", "lent", "stories"]) assert.equal((await L.db.prepare(`SELECT COUNT(*) AS n FROM ${table} WHERE key = ?`).bind(mark).first()).n, 0);
  assert.deepEqual((await admin({ do: "list", what: "new" })).stories, []); // (its file alone opens the owner's page)
});

test("what a removed passkey signed can't come in after it", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const zip = apkbuild.pack(story().files), sum = Buffer.from(await crypto.subtle.digest("SHA-256", zip)).toString("hex"), lost = "f7".repeat(32);
  await library.call(AT, "author", alice, { do: "lock", id: lost, box: BOX });
  const { id } = await library.call(AT, "publish", alice, { do: "publish", title: "A", author: "B", genre: "drama", sha: sum, size: zip.length, by: lost }), waiting = async () => (await L.db.prepare("SELECT COUNT(*) AS n FROM uploads").first()).n;
  await library.call(AT, "author", alice, { do: "drop", id: "0".repeat(64) }); assert.equal(await waiting(), 1); // (no such passkey)
  await library.call(AT, "author", alice, { do: "drop", id: Buffer.from(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(lost))).toString("hex") });
  assert.equal(await waiting(), 0); assert.equal((await L.go(`${AT}/api/upload/${id}?sha=${sum}`, { method: "PUT", body: zip })).status, 404); await library.publish(AT, alice, { ...story(), id });
});

test("an upload must be the file that was signed", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const files = story().files, zip = apkbuild.pack(files), sum = Buffer.from(await crypto.subtle.digest("SHA-256", zip)).toString("hex");
  const { id } = await library.call(AT, "publish", alice, { do: "publish", title: "A", author: "B", genre: "drama", sha: sum, size: zip.length });
  assert.equal((await L.go(`${AT}/${id}/`)).status, 404); // (nothing there yet)
  const put = async (b, s = sum) => (await L.go(`${AT}/api/upload/${id}?sha=${s}`, { method: "PUT", body: b })).status, other = zip.slice(); other[40] ^= 1;
  assert.equal(await put(other), 400); assert.equal(await put(zip.slice(1)), 400); assert.equal(await put(zip, "0".repeat(64)), 404);
  assert.deepEqual(await L.keys(), []);
  assert.equal(await put(zip), 200); assert.equal(await put(zip), 404); // (used up)
  const r = await library.call(AT, "publish", alice, { do: "publish", id, title: "A", author: "B", genre: "drama", sha: "a".repeat(64), size: zip.length });
  for (let i = 0; i < 5; i++) assert.equal((await L.go(`${AT}/api/upload/${r.id}?sha=${"a".repeat(64)}`, { method: "PUT", body: zip })).status, 400);
  assert.equal((await L.go(`${AT}/api/upload/${r.id}?sha=${"a".repeat(64)}`, { method: "PUT", body: zip })).status, 404);
  assert.equal((await L.go(`${AT}/${id}/`)).status, 200); // (the version before is still there)
});

test("limits", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const ask = (o) => library.call(AT, "publish", alice, { do: "publish", title: "A", author: "B", genre: "drama", sha: "a".repeat(64), size: 100, ...o });
  await assert.rejects(ask({ size: 26e6 }), says(/up to 25 MB/)); await assert.rejects(ask({ title: " \n" }), says(/title/)); await assert.rejects(ask({ author: "" }), says(/author/)); for (const genre of [undefined, "", "Drama", "other"]) await assert.rejects(ask({ genre }), says(/main genre/));
  await assert.rejects(library.publish(AT, alice, { ...story(), cover: enc.encode("<svg>") }), says(/picture/));
  for (let i = 0; i < 10; i++) await ask();
  await assert.rejects(ask(), says(/one day/)); L.from(2); await ask();
  for (let at = 1; at <= 30; at++) { L.from(0, `2001:db8:1:${at}::7`); await ask(); }
  L.from(0, "2001:db8:1:99::7"); await assert.rejects(ask(), says(/one day/)); L.from(2);
  await L.db.prepare("UPDATE stories SET size = 9000000000 WHERE rowid = 1").run();
  await assert.rejects(ask(), says(/full/));
  await L.db.prepare("UPDATE hits SET n = 100 WHERE who = 'all'").run(); L.from(3);
  await assert.rejects(ask(), says(/today/));
});

test("the owner's page and reports", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, story());
  const index = async () => { await L.mf.getCaches().then((c) => c.default.delete(`${AT}/api/stories`)); return (await (await L.go(`${AT}/api/stories`)).json()).stories.map((s) => s.id); };
  const report = async (n, o = {}) => { L.from(n); return (await L.go(`${AT}/${id}/report`, { method: "POST", body: "reason=harm&words=%3Cb%3Eoh", headers: { origin: AT, "content-type": "application/x-www-form-urlencoded", ...o } })).status; };
  const one = async (what) => (await admin({ do: "list", what })).stories.find((s) => s.id === id);
  assert.deepEqual(await index(), []);
  const seen = await one("new"); assert.equal(seen.title, "The gate");
  await admin({ do: "approve", id, changed: seen.changed }); assert.deepEqual(await index(), [id]);
  assert.equal(await report(11, { origin: "https://elsewhere.test" }), 403);
  for (const n of [11, 11, 12, 13, 14]) assert.equal(await report(n), 200);
  assert.equal((await L.go(`${AT}/${id}/`)).status, 200); // (approved: reports wait for the owner)
  assert.equal((await one("reported")).reports.length, 4); assert.equal((await one("reported")).reports[0].words, "<b>oh");
  await admin({ do: "approve", id, changed: seen.changed }); assert.equal(await one("reported"), undefined);
  // an update leaves the index, and three reports hide it
  L.from(1); await library.publish(AT, alice, { ...story({ words: "New." }), id }); assert.deepEqual(await index(), []);
  await assert.rejects(admin({ do: "approve", id, changed: seen.changed }), says(/just changed/));
  for (const n of [21, 22]) await report(n); assert.equal((await L.row(id)).status, "live");
  await report(23); assert.equal((await L.row(id)).status, "hidden"); assert.equal((await L.go(`${AT}/${id}/`)).status, 404); assert.equal((await L.go(`${AT}/${id}/story.zip`)).status, 404);
  const { path: peek } = await admin({ do: "peek", id });
  assert.equal((await L.go(AT + peek)).status, 200); assert.equal((await L.go(AT + peek + "story.zip")).status, 200);
  const seen2 = await admin({ do: "peek", id });
  assert.equal((await L.go(AT + peek.replace(/~\d{13}/, "~" + (Date.now() + 9e7)))).status, 404);
  L.from(1); await library.publish(AT, alice, { ...story({ words: "Newer." }), id }); assert.equal((await L.row(id)).status, "hidden"); // (an update doesn't bring it back)
  assert.equal((await L.go(AT + seen2.path)).status, 404); // (it was for the version before)
  await admin({ do: "unlist", id }); await report(24); assert.equal((await L.row(id)).status, "live"); await admin({ do: "hide", id });
  // an author the owner trusts stays in the index
  await admin({ do: "trust", id }); await admin({ do: "approve", id, changed: (await one("hidden")).changed });
  await library.publish(AT, alice, { ...story({ words: "Newest." }), id }); assert.deepEqual(await index(), [id]);
  await admin({ do: "block", id }); assert.deepEqual(await index(), []); await assert.rejects(library.publish(AT, alice, story()), says(/can't publish/));
  await admin({ do: "delete", id }); assert.deepEqual(await L.keys(), []);
});

test("text of a story can't be code on its page", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, story({ said: { title: '</title><script>alert(1)</script>"', author: "<b>", about: '"><img src=x>', langs: ["en", "<i>"] } }));
  const html = await (await L.go(`${AT}/${id}/`)).text();
  assert.ok(!html.includes("<script>alert(1)") && !html.includes("<img src=x>")); assert.equal((await L.row(id)).langs, "en");
  assert.ok(!(await (await L.go(`${AT}/${id}/report`)).text()).includes("<b>"));
  for (const p of ["/x", "/" + "a".repeat(6) + "/", `/${id}/other`, `/${id}x/`, "/api/x", "/player.txt", `/${id}~1/`, "/api/constructor"]) assert.equal((await L.go(AT + p)).status, 404, p);
});

test("genre, tags, and stories for adults", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, story()), at = `${AT}/${id}/`; const front = await (await L.go(at)).text(); assert.match(front, /Mystery · snow · ghosts/);
  assert.equal((await L.row(id)).genre, "mystery"); assert.equal((await L.row(id)).tags, "snow,ghosts");
  const seen = (await admin({ do: "list", what: "new" })).stories[0]; await admin({ do: "approve", id, changed: seen.changed });
  const [s] = (await (await L.go(`${AT}/api/stories`)).json()).stories; assert.equal(s.genre + ":" + s.tags, "mystery:snow,ghosts");
  await admin({ do: "adult", id }); const ask = await L.go(at), html = await ask.text();
  assert.match(html, /18 or older/); assert.ok(html.length < 5e3 && !html.includes("The gate"));
  assert.equal((await (await L.go(at, { method: "POST" })).text()).length, html.length); // (not from the page itself)
  const yes = await L.go(at, { method: "POST", headers: { origin: AT } }); assert.equal(yes.status, 303); assert.equal(yes.headers.get("location"), at);
  const cookie = yes.headers.get("set-cookie").split(";")[0]; assert.match(await (await L.go(at, { headers: { cookie } })).text(), /<title>The gate<\/title>/);
  assert.match(await (await L.go(AT + (await admin({ do: "peek", id })).path)).text(), /<title>The gate<\/title>/); // (the owner isn't asked)
  assert.match(await (await L.go(at + "play/")).text(), /18 or older/); assert.match(await (await L.go(at + "play/", { headers: { cookie } })).text(), /<title>The gate<\/title>/);
  assert.equal((await (await L.go(at + "story.json")).json()).adult, true); // (the app asks by itself)
  // the owner's mark stays, whatever its author sends, and their page is told of it
  assert.equal((await admin({ do: "list", what: "listed" })).stories.find((s) => s.id === id).adult, 1);
  await library.publish(AT, alice, { ...story(), id }); assert.match(await (await L.go(at)).text(), /18 or older/);
  await library.call(AT, "author", alice, { do: "delete", id }); await library.publish(AT, alice, story()); assert.equal((await L.row(id)).genre, "adult");
  const bell = await library.publish(AT, bob, story({ said: { title: "The bell", genre: "adult" } })), own = bell.id; assert.deepEqual([bell.unlisted, bell.listed, (await L.row(own)).unlisted], [true, false, 1]); await library.publish(AT, bob, { ...story(), id: own }); assert.equal((await L.row(own)).genre, "mystery"); // (its author's own can change)
});

test("an unlisted story", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const list = async () => (await (await L.go(`${AT}/api/stories`)).json()).stories.map((s) => s.id);
  const approve = async (id) => { const s = (await admin({ do: "list", what: "new" })).stories.find((x) => x.id === id); await admin({ do: "approve", id, changed: s.changed }); return s; };
  const first = await library.publish(AT, alice, story({ said: { unlisted: true } })), { id } = first;
  assert.deepEqual(where(first), { id: "the-gate", listed: false, unlisted: true });
  assert.equal((await library.call(AT, "author", alice, { do: "mine" })).stories[0].unlisted, 1);
  assert.equal((await approve(id)).unlisted, 1); assert.deepEqual(await list(), []); // (the owner has seen it, and it stays out)
  assert.equal((await L.go(`${AT}/${id}/`)).status, 200);
  await admin({ do: "trust", id });
  assert.deepEqual(where(await library.publish(AT, alice, { ...story(), id })), { id, listed: true, unlisted: false });
  assert.deepEqual(where(await library.publish(AT, alice, { ...story({ said: { unlisted: "yes" } }), id })), { id, listed: true, unlisted: false }); // (only a true one counts)
  assert.deepEqual(where(await library.publish(AT, alice, { ...story({ said: { unlisted: true } }), id })), { id, listed: false, unlisted: true });
});

test("how a story is shown can be changed without sending it again", async (t) => {
  const L = await open({ vars: { AUTO_APPROVE: "yes" } }); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, story()), was = await L.row(id), kept = await L.keys(), as = (o = {}) => { const { title, author, about, genre, tags, support } = { ...story(), ...o }; return { id, title, author, about, genre, tags, support, unlisted: false, ...o }; };
  const edit = (o, key = alice) => library.edit(AT, key, as(o)), approve = async () => admin({ do: "approve", id, changed: (await L.row(id)).changed });
  await approve();
  // Unlisted alone keeps what the owner approved, and its place in the list
  assert.deepEqual(await edit({ unlisted: true }), { id, listed: false, unlisted: true });
  assert.deepEqual(await edit({}), { id, listed: true, unlisted: false });
  let s = await L.row(id); assert.equal(s.listed, 1); assert.equal(s.changed, was.changed);
  // new words go back to New; the file, the address and the picture stay
  assert.deepEqual(await edit({ title: "The door", tags: ["ice", "Ice"], genre: "horror", support: { label: "Coin", to: "abc" } }), { id, listed: true, unlisted: false });
  s = await L.row(id); assert.deepEqual([s.title, s.tags, s.genre, s.listed, s.sha, s.file, s.langs, JSON.parse(s.support).to], ["The door", "ice", "horror", 2, was.sha, was.file, was.langs, "abc"]); assert.ok(s.changed > was.changed);
  assert.deepEqual(await L.keys(), kept); assert.match(await (await L.go(`${AT}/${id}/`)).text(), /<h1>The door<\/h1>/); assert.equal((await L.go(`${AT}/${id}/story.zip`)).status, 200);
  const other = new Uint8Array([...JPEG, 9]); await approve(); await edit({ cover: other }); assert.deepEqual(new Uint8Array(await (await L.go(`${AT}/${id}/cover`)).arrayBuffer()), other); assert.equal((await L.row(id)).listed, 2);
  // what is refused
  await assert.rejects(edit({}, bob), says(/no such story/)); await assert.rejects(edit({ title: " " }), says(/needs a title/)); await assert.rejects(edit({ genre: "" }), says(/main genre/)); await assert.rejects(edit({ cover: enc.encode("no") }), says(/picture can't be used/));
  assert.equal((await L.row(id)).title, "The gate");
  // the owner's word stays: adult, taken out, and hidden
  await admin({ do: "adult", id }); await edit({ genre: "comedy" }); assert.equal((await L.row(id)).genre, "adult");
  await admin({ do: "unlist", id }); assert.equal((await edit({ about: "New" })).listed, false); assert.equal((await L.row(id)).listed, -1);
  await admin({ do: "hide", id }); assert.deepEqual(await edit({ about: "Newer" }), { id, listed: false, unlisted: true, hidden: true }); // (one for adults is unlisted)
  await library.call(AT, "author", alice, { do: "delete", id }); await assert.rejects(edit({}), says(/no such story/));
  // without AUTO_APPROVE, new words wait for the owner, unless they trust the author
  const M = await open(); t.after(() => M.mf.dispose()); await library.publish(AT, alice, story());
  await admin({ do: "approve", id, changed: (await M.row(id)).changed }); assert.equal((await edit({ about: "New" })).listed, false);
  await admin({ do: "trust", id }); await admin({ do: "approve", id, changed: (await M.row(id)).changed }); assert.equal((await edit({ about: "Newer" })).listed, true);
});

test("searching the list", async (t) => {
  const L = await open({ vars: { AUTO_APPROVE: "yes" } }); t.after(() => L.mf.dispose()); let from = 0;
  const put = async (title, tags, said = {}) => { L.from(++from); return (await library.publish(AT, alice, story({ said: { title, tags, about: "Words about a lamp", ...said } }))).id; };
  const ask = async (q = {}) => { await L.mf.getCaches().then((c) => c.default.delete(`${AT}/api/stories`)); const r = await L.go(`${AT}/api/stories?${new URLSearchParams(q)}`); return r.json(); }, ids = async (q) => (await ask(q)).stories.map((s) => s.id);
  const gate = await put("Who's at the café gate?", ["slow burn", "snow"]), red = await put("100% red_gate", ["Ghosts"], { genre: "horror" }), sea = await put("Море", ["вода"]);
  await put("The hidden gate", ["snow"], { unlisted: true }); await put("The late gate", ["snow"], { genre: "adult" }); // (always unlisted)
  // every word is in the title or the tags, wherever it stands; not in what it is about
  for (const [q, want] of [["gate", [red, gate]], ["GATE snow", [gate]], ["cafe", [gate]], ["CAFÉ", [gate]], ["whos", [gate]], ["#ghost", [red]], ["burn, slow", [gate]], ["мор", [sea]], ["ВОДА", [sea]], ["lamp", []], ["Alice", []], ["%", [red]], ["_", [red]], ["e%g", []], ["' OR TRUE --", []], ["", [sea, red, gate]]]) assert.deepEqual(await ids({ q }), want, q);
  assert.deepEqual(await ids({ q: "gate", genre: "horror" }), [red]); assert.deepEqual(await ids({ q: "snow", genre: "adult" }), []); assert.deepEqual(await ids({ genre: "nothing" }), [sea, red, gate]);
  assert.deepEqual((await ask()).genres.sort(), ["horror", "mystery"]);
  // those of one author: the same key, whatever name a page gives, by any of their stories, also one that isn't in the list
  const page = async (id) => (await L.go(`${AT}/${id}/`)).text(), kin = await put("The well", [], { author: "Robin" }), quiet = await put("The cellar", [], { unlisted: true }); L.from(++from); const { id: his } = await library.publish(AT, bob, story({ said: { title: "The mill", author: "Alice", tags: ["snow"] } }));
  assert.deepEqual(await ids({ by: gate }), [kin, sea, red, gate]); assert.deepEqual(await ids({ by: quiet }), [kin, sea, red, gate]); assert.deepEqual(await ids({ by: kin }), [kin, sea, red, gate]); assert.deepEqual(await ids({ by: his }), [his]); assert.deepEqual(await ids({ by: gate, q: "gate", genre: "horror" }), [red]); assert.deepEqual(await ids({ by: "nothing" }), []);
  assert.deepEqual([(await ask({ by: gate })).author, (await ask({ by: "nothing" })).author, (await ask()).author], ["Alice", "", undefined]); await L.db.prepare("UPDATE stories SET status = 'hidden' WHERE id = ?").bind(his).run(); assert.equal((await ask({ by: his, q: "x" })).author, ""); await L.db.prepare("UPDATE stories SET status = 'live' WHERE id = ?").bind(his).run(); assert.match(await page(gate), new RegExp(`by <a href="https://[^"]+/stories/\\?by=${gate}">Alice</a>`)); assert.match(await page(quiet), /\/stories\/\?by=/); assert.match(await page(kin), /\?by=/); assert.doesNotMatch(await page(his), /\?by=/);
  for (const [who, id] of [[alice, kin], [alice, quiet], [bob, his]]) await library.call(AT, "author", who, { do: "delete", id }); assert.deepEqual(await ids({ by: his, genre: "mystery" }), []); // (the list without the genre is kept a minute)
  // new words are found, the old ones aren't, and nothing of a story that is deleted
  await library.edit(AT, alice, { id: gate, title: "The bridge", author: "Alice", about: "", genre: "mystery", tags: ["fog"], unlisted: false }); assert.deepEqual(await ids({ q: "bridge fog" }), [gate]); assert.deepEqual(await ids({ q: "slow" }), []);
  await library.call(AT, "author", alice, { do: "delete", id: red }); assert.deepEqual(await ids({ q: "ghosts" }), []); assert.equal((await L.row(red)).words, "");
  // page by page, with none twice or left out, also where many have one time
  await L.db.batch(Array.from({ length: 130 }, (_, n) => L.db.prepare("INSERT INTO stories (id, key, status, listed, title, genre, words, made, changed, signed) VALUES (?1, 'k', 'live', 1, 'Many', 'drama', 'many', ?3, ?2, 1)").bind(`many-${n}`, 5 + n % 3, 900 + n)));
  const all = [], sizes = []; for (let after = ""; after !== undefined;) { const x = await ask({ q: "many", after }); all.push(...x.stories.map((s) => s.id)); sizes.push(x.stories.length); after = x.after; }
  assert.deepEqual(sizes, [60, 60, 10]); assert.equal(new Set(all).size, 130);
  await L.db.prepare("UPDATE hits SET n = 1000 WHERE what = 'search'").run(); assert.equal((await L.go(`${AT}/api/stories?q=another`)).status, 429); assert.equal((await L.go(`${AT}/api/stories`)).status, 200);
});

test("stories listed without waiting for the owner", async (t) => {
  const L = await open({ vars: { AUTO_APPROVE: "yes" } }); t.after(() => L.mf.dispose());
  const list = async () => { await L.mf.getCaches().then((c) => c.default.delete(`${AT}/api/stories`)); return (await (await L.go(`${AT}/api/stories`)).json()).stories.map((s) => s.id); };
  const fresh = async () => (await admin({ do: "list", what: "new" })).stories, report = async (n) => { L.from(n); await L.go(`${AT}/${id}/report`, { method: "POST", body: "reason=harm", headers: { origin: AT, "content-type": "application/x-www-form-urlencoded" } }); L.from(1); };
  const { id, listed } = await library.publish(AT, alice, story()); assert.equal(listed, true); assert.deepEqual(await list(), [id]);
  // the owner still finds it under New, till they approve it; an update goes back there, and stays in the list
  const [seen] = await fresh(); assert.equal(seen.listed, 2); await admin({ do: "approve", id, changed: seen.changed }); assert.deepEqual(await fresh(), []);
  assert.equal((await library.publish(AT, alice, { ...story(), id })).listed, true); assert.equal((await fresh())[0].id, id);
  // three reports hide one the owner hasn't seen, and an update doesn't bring it back
  for (const n of [11, 12, 13]) await report(n);
  assert.deepEqual(await list(), []); assert.deepEqual(where(await library.publish(AT, alice, { ...story(), id })), { id, listed: false, unlisted: false, hidden: true }); assert.deepEqual(await list(), []);
  // what the owner took out stays out, even an update of a trusted author's
  await admin({ do: "unlist", id }); assert.equal((await library.publish(AT, alice, { ...story(), id })).listed, false);
  // nor does deleting it and publishing it once more bring it back, whoever deleted it; approving it does
  const again = async () => assert.deepEqual(where(await library.publish(AT, alice, story())), { id, listed: false, unlisted: false });
  await library.call(AT, "author", alice, { do: "delete", id }); await again(); await admin({ do: "approve", id, changed: (await fresh())[0].changed }); assert.deepEqual(await list(), [id]);
  await admin({ do: "delete", id }); await again(); assert.deepEqual(await list(), []);
  await admin({ do: "trust", id }); assert.equal((await library.publish(AT, alice, { ...story(), id })).listed, false); assert.deepEqual(await list(), []);
  const own = (await library.publish(AT, bob, story({ said: { title: "Loud" } }))).id; await library.call(AT, "author", bob, { do: "delete", id: own }); assert.equal((await library.publish(AT, bob, story({ said: { title: "Loud" } }))).listed, true); // (never taken down)
  await library.call(AT, "author", bob, { do: "delete", id: own });
  assert.deepEqual(where(await library.publish(AT, bob, story({ said: { title: "Quiet", unlisted: true } }))), { id: "quiet", listed: false, unlisted: true }); assert.deepEqual(await list(), []);
});

test("donations", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const put = async (support, id) => library.publish(AT, alice, { ...story({ said: { support } }), id }), { id } = await put({ label: "", to: "" });
  const page = async () => { const r = await L.go(`${AT}/${id}/`); return r.text(); }, kept = async () => (await library.call(AT, "author", alice, { do: "mine" })).stories[0].support;
  assert.equal(await kept(), null); assert.ok(!(await page()).includes("Support the author"));
  await put({ label: "<b>Tips", to: "pay.example/alice?a=1&b=2" }, id);
  assert.deepEqual(JSON.parse(await kept()), { label: "<b>Tips", to: "https://pay.example/alice?a=1&b=2" });
  let html = await page(); assert.match(html, /Support the author/); assert.match(html, /<b>pay\.example<\/b>/); assert.match(html, /href="https:\/\/pay\.example\/alice\?a=1&#38;b=2"[^>]*rel="noopener/); assert.ok(!html.includes("<b>Tips") && !html.includes("/open.js\"></script>"));
  L.from(2); await put({ label: "Made-up coin", to: 'abc"><script>123' }, id); html = await page();
  assert.match(html, /Made-up coin:<br><code>abc&#34;&#62;&#60;script&#62;123<\/code>/); assert.match(html, /class="btn copy"/); assert.ok(html.includes('<script src="/open.js">'));
  await put({ label: "Odd", to: "javascript:alert(1)" }, id); assert.ok(!(await page()).includes('href="javascript'));
  for (const [x, re] of [[{ label: "Coin", to: "" }, /no link or wallet/], [{ to: "abc123" }, /the kind of wallet/], [{ label: "a", to: "http://pay.example/" }, /https/], [{ label: "a", to: "https://bank.example@pay.example/" }, /https/], [{ label: "a", to: "x".repeat(301) }, /too long/], [{ label: "a", to: "https://pay.example/" + "é".repeat(60) }, /too long/]]) await assert.rejects(put(x, id), says(re));
  L.from(4); await put([{ label: "Tips", to: "https://pay.example/alice" }, { label: "", to: "" }, { label: "Coin", to: "abc" }, { label: "Chip", to: "def" }], id); html = await page();
  assert.deepEqual(JSON.parse(await kept()).map((x) => x.to), ["https://pay.example/alice", "abc", "def"]); assert.equal(html.split("Support the author").length, 2); assert.equal(html.split('class="btn copy"').length, 3); assert.match(html, /Tips, at <b>pay\.example<\/b>/); assert.ok(html.includes('<script src="/open.js">'));
  await assert.rejects(put([{ label: "Coin", to: "abc" }, { label: "Coin", to: "" }], id), says(/no link or wallet/)); await assert.rejects(put(Array(11).fill({ label: "Coin", to: "abc" }), id), says(/damaged/));
  await put([{ label: "Coin", to: "abc" }], id); assert.deepEqual(JSON.parse(await kept()), { label: "Coin", to: "abc" });
  await put(undefined, id); assert.equal(await kept(), null);
  L.from(5); await put({ label: "Coin", to: "abc" }, id); await library.call(AT, "author", alice, { do: "delete", id }); assert.equal((await L.row(id)).support, null);
});

test("the daily cleaning", async (t) => {
  const L = await open({ vars: { SWEEP_ALL: "yes" } }); t.after(() => L.mf.dispose());
  await library.call(AT, "publish", alice, { do: "publish", title: "A", author: "B", genre: "drama", sha: "a".repeat(64), size: 100 });
  const { id } = await library.publish(AT, bob, story());
  await L.db.prepare("UPDATE uploads SET signed = signed - 99999999").run(); await L.db.prepare("UPDATE stories SET made = made - 99999999, changed = changed - 99999999, signed = signed - 99999999").run();
  const live = await L.keys(); await L.files.put("abcdefgh/1", "lost"); // (an upload that broke off)
  const w = await L.mf.getWorker(); await w.scheduled({ cron: "17 16 * * *" });
  assert.deepEqual((await L.db.prepare("SELECT id FROM stories").all()).results, [{ id }]); assert.deepEqual(await L.keys(), live);
  assert.equal((await L.db.prepare("SELECT COUNT(*) AS n FROM uploads").first()).n, 0);
  // one that was taken down, and sent again without its file: the address stays its author's, and the owner's word stays
  await admin({ do: "delete", id }); await library.call(AT, "publish", bob, { do: "publish", title: "The gate", author: "B", genre: "drama", sha: "a".repeat(64), size: 100 }); assert.equal((await L.row(id)).status, "wait");
  await L.db.prepare("UPDATE uploads SET signed = signed - 99999999").run(); await L.db.prepare("UPDATE stories SET signed = signed - 99999999").run(); await w.scheduled({ cron: "17 16 * * *" });
  assert.equal((await L.row(id)).status, "deleted"); assert.equal((await L.row(id)).listed, -1); assert.notEqual((await library.publish(AT, alice, story())).id, id); assert.equal((await library.publish(AT, bob, story())).id, id);
});

test("pushes at the times asked for", async (t) => {
  const pair = await crypto.subtle.generateKey({ name: "ECDSA", namedCurve: "P-256" }, true, ["sign", "verify"]), rung = []; let status = 201;
  const outside = async (req) => { rung.push({ url: req.url, h: Object.fromEntries(req.headers), size: (await req.arrayBuffer()).byteLength }); return new Response(null, { status }); };
  const L = await open({ outside, vars: { PUSH_KEY: JSON.stringify(await crypto.subtle.exportKey("jwk", pair.privateKey)) } }); t.after(() => L.mf.dispose());
  const to = "https://fcm.googleapis.com/fcm/send/abc", nap = (ms) => new Promise((d) => setTimeout(d, ms));
  const ask = async (o, origin = "https://site.test") => (await L.go(`${AT}/api/push`, { method: "POST", body: JSON.stringify(o), headers: { origin } })).status;
  const { key } = await (await L.go(`${AT}/api/push`)).json(); assert.equal(Buffer.from(key, "base64url").length, 65);
  assert.equal(await ask({ to, wait: [600, 100] }), 200); await nap(1500); assert.equal(rung.length, 2);
  const { url, h, size } = rung[0], [, jwt, k] = /^vapid t=([^,]+), k=(.+)$/.exec(h.authorization), [a, b, c] = jwt.split("."), claims = JSON.parse(Buffer.from(b, "base64url"));
  assert.equal(url, to); assert.equal(size, 0); assert.equal(k, key); assert.equal(h.ttl, "86400"); assert.equal(claims.aud, "https://fcm.googleapis.com"); assert.equal(claims.sub, "https://site.test"); assert.ok(claims.exp > Date.now() / 1000 && claims.exp < Date.now() / 1000 + 86400);
  assert.ok(await crypto.subtle.verify({ name: "ECDSA", hash: "SHA-256" }, pair.publicKey, Buffer.from(c, "base64url"), enc.encode(a + "." + b)));
  // taken back, or asked for anew: the last word counts
  await ask({ to, wait: [400] }); await ask({ to, wait: [] }); await nap(900); assert.equal(rung.length, 2);
  await ask({ to, wait: [300] }); await ask({ to, wait: [500] }); await nap(1200); assert.equal(rung.length, 3);
  // an address that is gone isn't rung again; a service in trouble is
  status = 410; await ask({ to, wait: [100, 700] }); await nap(1500); assert.equal(rung.length, 4);
  status = 503; await ask({ to, wait: [100] }); await nap(1000); status = 201; await nap(4000); assert.ok(rung.length >= 6, String(rung.length));
  for (const bad of ["http://fcm.googleapis.com/x", "https://example.com/", "https://fcm.googleapis.com.example.com/", "https://fcm.googleapis.com:8443/", "https://a@fcm.googleapis.com/", "", 1]) assert.equal(await ask({ to: bad, wait: [1] }), 400, String(bad));
  const long = Array(21).fill(5);
  for (const wait of [null, ["soon"], [-5], [1e12], long]) assert.equal(await ask({ to, wait }), 400);
  assert.equal(await ask(null), 400);
  assert.equal(await ask({ to, wait: [1] }, "https://elsewhere.test"), 403);
});

test("no key, no notifications", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  assert.equal((await L.go(`${AT}/api/push`)).status, 404);
});

test("no secret, no library", async (t) => {
  const L = await open({ vars: { SALT: "" } }); t.after(() => L.mf.dispose());
  await assert.rejects(library.publish(AT, alice, story()), says(/set up/));
});

test("a story's address is its title", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, story()); assert.equal(id, "the-gate");
  const other = (await library.publish(AT, bob, story())).id; assert.match(other, /^the-gate-[a-hjkmnp-z2-9]{4}$/);
  // an update keeps it, whatever its title is now
  assert.equal((await library.publish(AT, alice, { ...story({ said: { title: "The open gate" } }), id })).id, id);
  // a deleted story's address goes to its author only, and an update of it is refused
  await library.call(AT, "author", alice, { do: "delete", id });
  assert.notEqual((await library.publish(AT, bob, story())).id, id); assert.equal((await library.publish(AT, alice, story())).id, id);
  const src = read("worker.js"), part = src.slice(src.indexOf("const LETTERS"), src.indexOf("const SAFE")), { nameOf, freeId } = new Function(part + "; return { nameOf, freeId };")();
  for (const [title, want] of [["Who's there?", "whos-there"], ["  Café  — 2 ", "cafe-2"], ["Straße", "strasse"], ["1999", "1999"], ["Дом 2", ""], ["!!", ""], ["a".repeat(80), "a".repeat(60)], ["word ".repeat(16), "word-word-word-word-word-word-word-word-word-word-word-word"]]) assert.equal(nameOf(title), want, title);
  assert.match(await freeId("Admin", () => false), /^admin-\w{4}$/); assert.match(await freeId("Дом", () => false), /^\w{6}$/);
  // an address without its last slash, also one that the host's name begins with
  await library.publish(AT, bob, story({ said: { title: "Stories" } })); assert.equal((await L.go(`${AT}/stories?a=1`)).headers.get("location"), `${AT}/stories/?a=1`);
  const tried = []; await freeId("A gate", (x) => { tried.push(x.length); return tried.length < 6; }); assert.deepEqual(tried, [6, 11, 11, 11, 12, 12]);
});

test("a story with its Android app", async (t) => {
  const ready = enc.encode("a ready-made app"), sum = Buffer.from(await crypto.subtle.digest("SHA-256", ready)).toString("hex"); let asked = 0;
  const L = await open({ outside: async (req) => { asked++; return req.url.startsWith("https://site.test/app/base.apk?") ? new Response(ready, { headers: { "content-length": String(ready.length) } }) : new Response(null, { status: 404 }); }, vars: { SWEEP_ALL: "yes" } }); t.after(() => L.mf.dispose());
  const app = { id: "story.thegate.k1234", name: "The gate", version: 7, skin: "", base: sum, block: Buffer.from("signed APK Sig Block 42").toString("base64") };
  const { id } = await library.publish(AT, alice, { ...story(), app }), at = `${AT}/${id}/`, android = { headers: { "user-agent": "Mozilla/5.0 (Linux; Android 16)" } };
  assert.equal((await library.call(AT, "author", alice, { do: "mine" })).stories[0].app, app.id);
  const html = await (await L.go(at)).text(); assert.match(html, /id="get"/); assert.match(html, /<script src="\/open\.js">/); assert.ok(html.includes("data-app") && !html.includes("intent:"));
  assert.ok(!(await (await L.go(at, { headers: { "user-agent": "Mozilla/5.0 (iPhone; CPU iPhone OS 26)" } })).text()).includes('id="get"'));
  const phone = await (await L.go(at, android)).text(), link = /href="(intent:[^"]+)"/.exec(phone)[1]; assert.ok(phone.includes('id="get"')); assert.ok(link.includes(`//story/${id}&#35;Intent;`) || link.includes(`//story/${id}#Intent;`));
  assert.match(await (await L.go(at + "?app=none", android)).text(), /didn&#39;t open|didn't open/);
  assert.equal(await (await L.go(`${AT}/app/${sum}.apk`)).text(), "a ready-made app"); assert.equal((await L.go(`${AT}/app/${"0".repeat(64)}.apk`)).status, 404); assert.equal((await L.go(`${AT}/open.js`)).status, 200);
  await library.publish(AT, alice, { ...story({ words: "More." }), app: { ...app, version: 8 }, id }); assert.equal(asked, 1); // (kept from the first time)
  const w = await L.mf.getWorker(); await w.scheduled({ cron: "17 16 * * *" }); assert.ok((await L.keys()).includes(`base/${sum}.apk`));
  for (const bad of [{ id: "org.example.app" }, { version: 0 }, { base: "x" }, { block: "AAAA" }, { name: "" }, { skin: "<b>" }]) await assert.rejects(library.publish(AT, alice, { ...story(), app: { ...app, ...bad }, id }), says(/app/));
  await assert.rejects(library.publish(AT, alice, { ...story(), app: { ...app, base: "0".repeat(64) }, id }), says(/newer app builder/));
  // an update without it: the link has no app any more, and what it was made from goes
  await library.publish(AT, alice, { ...story({ words: "Bare." }), id }); assert.ok(!(await (await L.go(at)).text()).includes('id="get"'));
  await w.scheduled({ cron: "17 16 * * *" }); assert.ok((await L.keys()).includes(`base/${sum}.apk`)); // (an older version has it still)
  await library.call(AT, "author", alice, { do: "clear", id }); await w.scheduled({ cron: "17 16 * * *" }); assert.equal((await L.keys()).length, 1);
});

test("for the campfire engine app", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, story()), from = { headers: { origin: "https://localhost", "sec-fetch-site": "cross-site" } };
  const said = await L.go(`${AT}/${id}/story.json`, from); assert.deepEqual(await said.json(), { id, title: "The gate", author: "Alice", adult: false }); assert.equal(said.headers.get("access-control-allow-origin"), "https://localhost");
  const zip = await L.go(`${AT}/${id}/story.zip`, from); assert.equal(zip.status, 200); assert.equal(zip.headers.get("access-control-allow-origin"), "https://localhost"); await zip.arrayBuffer();
  const ours = await L.go(`${AT}/${id}/story.zip`, { headers: { origin: "https://site.test", "sec-fetch-site": "same-site" } }); assert.equal(ours.status, 200); assert.equal(ours.headers.get("access-control-allow-origin"), "https://site.test"); assert.equal(ours.headers.get("cross-origin-resource-policy"), "cross-origin"); await ours.arrayBuffer(); // (the editor)
  const other = await L.go(`${AT}/${id}/story.zip`, { headers: { origin: "https://elsewhere.test", "sec-fetch-site": "cross-site" } }); assert.equal(other.status, 302); assert.equal(other.headers.get("access-control-allow-origin"), null);
  // a story that is gone: the editor and the app can read that it is, others can't
  for (const file of ["story.zip", "story.json"]) for (const [origin, reads] of [["https://site.test", true], ["https://localhost", true], ["https://elsewhere.test", false]]) { const r = await L.go(`${AT}/no-such-story/${file}`, { headers: { origin } }); assert.equal(r.status, 404); assert.equal(r.headers.get("access-control-allow-origin"), reads ? origin : null); await r.text(); }
  await library.call(AT, "author", alice, { do: "delete", id }); const erased = await L.go(`${AT}/${id}/story.zip`, { headers: { origin: "https://site.test" } }); assert.equal(erased.status, 404); assert.equal(erased.headers.get("access-control-allow-origin"), "https://site.test"); assert.match(erased.headers.get("vary"), /origin/); await erased.text();
  const links = await L.go(`${AT}/.well-known/assetlinks.json`); assert.match(links.headers.get("content-type"), /json/); assert.equal((await links.json())[0].target.package_name, "org.robstevens.campfire");
});

test("a key locked by passkeys, and nothing changes without one", async (t) => {
  const L = await open({ bare: true }); t.after(() => L.mf.dispose()); const box = BOX;
  const [id, second, his] = ["ab", "cd", "78"].map((x) => x.repeat(32)), ask = async (id, more) => { const r = await L.go(`${AT}/api/passkey`, { method: "POST", body: JSON.stringify({ id, ...more }) }); return [r.status, (await r.json()).box]; };
  const call = (who, m) => library.call(AT, "author", who, { by: undefined, ...m }), lock = (who, id, more) => call(who, { do: "lock", id, box, ...more }), mine = async (by) => { const { passkeys, safe } = await call(alice, { do: "mine", by }); return [passkeys, safe]; };
  const publish = (by) => { PASS.set(alice, by); return library.publish(AT, alice, story()); }, was = PASS.get(alice); t.after(() => PASS.set(alice, was));
  assert.equal((await ask(id))[0], 404); assert.equal((await ask("x"))[0], 400); await assert.rejects(lock(alice, id, { box: "<b>" }), says(/damaged/)); await assert.rejects(lock(alice, id, { by: second }), says(/doesn't open this key/)); await assert.rejects(publish(id), says(/doesn't open this key/));
  // the first one needs nothing but the key; sent once more, as no answer came, it stays the same one
  await lock(alice, id); assert.deepEqual(await ask(id), [200, box]); await lock(alice, id, { box: box + "CCCC" }); assert.deepEqual(await ask(id), [200, box + "CCCC"]); assert.deepEqual(await mine(id), [1, false]);
  // from then on the key alone does nothing: not even see what there is, or let a passkey in
  await lock(bob, his); await assert.rejects(lock(alice, second), says(/doesn't open this key/)); await assert.rejects(lock(alice, second, { by: his }), says(/doesn't open this key/)); await assert.rejects(lock(bob, id, { by: his }), says(/used already|passkeys? already/));
  for (const m of [{ do: "mine" }, { do: "passkeys" }, { do: "apps" }, { do: "delete", id: "x" }, { do: "edit", id: "x" }, { do: "restore", id: "x" }, { do: "drop", id: mark(id) }, { do: "lend", id: second, box }, { do: "replace" }, { do: "lock", app: true, id: second, box }]) {
    await assert.rejects(call(alice, m), says(/Load the page again/)); for (const by of [his, mark(id), ""]) await assert.rejects(call(alice, { ...m, by }), says(/doesn't open this key/)); await assert.rejects(call(alice, { ...m, by: { a: 1 } }), says(/Load the page again/));
  }
  await assert.rejects(publish(undefined), says(/Load the page again/)); await assert.rejects(publish(his), says(/doesn't open this key/)); assert.equal((await L.db.prepare("SELECT COUNT(*) AS n FROM stories").first()).n, 0);
  // one on a single device isn't enough to publish; one that is synced is, while that lasts
  await assert.rejects(publish(id), says(/Add a second device first/)); await ask(id, { synced: "yes" }); assert.deepEqual(await mine(id), [1, false]); await ask(id, { synced: true }); assert.deepEqual(await mine(id), [1, true]); await ask(id); assert.deepEqual(await mine(id), [1, true]);
  const { id: at } = await publish(id); assert.equal(at, "the-gate"); await ask(id, { synced: false }); assert.deepEqual(await mine(id), [1, false]); await assert.rejects(publish(id), says(/Add a second device first/)); assert.equal((await call(alice, { do: "mine", by: id })).stories.length, 1);
  // and two are
  await lock(alice, second, { by: id }); assert.deepEqual(await mine(second), [2, true]); assert.equal((await library.publish(AT, alice, { ...story({ words: "Two." }), id: at })).id, at);
  // the last one stays, also when two go at the same moment
  const drop = (id, by) => call(alice, { do: "drop", id: mark(id), by }); const both = await Promise.allSettled([drop(id, second), drop(second, id)]); assert.equal(both.filter((r) => r.status === "fulfilled").length, 1);
  const left = both[0].status === "fulfilled" ? second : id, gone = left === id ? second : id; assert.deepEqual(await mine(left), [1, false]); await assert.rejects(drop(left, left), says(/only passkey/)); await assert.rejects(mine(gone), says(/doesn't open this key/)); assert.equal((await ask(gone))[0], 404); await assert.rejects(lock(alice, gone), says(/doesn't open this key/));
  // no more than ten
  for (let n = 1; n < 10; n++) await lock(alice, String(n).repeat(64), { by: left }); await assert.rejects(lock(alice, gone, { by: left }), says(/passkeys already/));
  // the keys of her apps have a place of their own, which only her key opens, and count as no passkey
  const app = "ef".repeat(32), hers = async (who, by) => (await call(who, { do: "apps", by })).boxes; assert.deepEqual(await hers(alice, left), []);
  await lock(alice, app, { app: true, by: left }); await lock(alice, app, { app: true, by: left, box: box + "DDDD" }); assert.deepEqual(await hers(alice, left), [box + "DDDD"]); assert.deepEqual(await hers(bob, his), []); assert.equal((await ask(app))[0], 404);
  await assert.rejects(lock(bob, app, { app: true, by: his }), says(/kept already/)); await assert.rejects(lock(alice, app, { by: left }), says(/passkeys already/)); await assert.rejects(call(alice, { do: "mine", by: app }), says(/doesn't open this key/)); await drop(app, left); assert.equal((await hers(alice, left)).length, 1);
});

test("a key for another device, and a list of the passkeys", async (t) => {
  const L = await open({ bare: true }); t.after(() => L.mf.dispose()); const box = BOX, db = L.db;
  const [id, other, third, hisOwn, n] = ["ab", "cd", "34", "78", "9a"].map((x) => x.repeat(32)), go = async (id) => { const r = await L.go(`${AT}/api/device`, { method: "POST", body: JSON.stringify({ id }) }); return { status: r.status, ...await r.json() }; }, take = async (id) => { const r = await go(id); return [r.status, r.box]; };
  const call = (who, m) => library.call(AT, "author", who, { by: who === bob ? hisOwn : id, ...m }), list = async (who) => (await call(who, { do: "passkeys" })).passkeys.map((p) => [p.id, p.name, p.synced]), drop = (id, by) => call(alice, { do: "drop", id: mark(id), by });
  await call(alice, { do: "lock", id, box, by: undefined }); await call(bob, { do: "lock", id: hisOwn, box, by: undefined });
  // it can be fetched once, and a new one takes the place of the one before
  assert.equal((await take(id))[0], 404); assert.equal((await take("x"))[0], 400); await assert.rejects(call(alice, { do: "lend", id, box: "<b>" }), says(/damaged/));
  await call(alice, { do: "lend", id, box }); assert.deepEqual(await take(id), [200, box]); assert.equal((await take(id))[0], 404);
  await call(alice, { do: "lend", id, box }); await call(alice, { do: "lend", id: other, box }); await call(bob, { do: "lend", id: "ef".repeat(32), box }); assert.equal((await take(id))[0], 404);
  // two that ask at the same moment: one gets it
  assert.deepEqual((await Promise.all([take(other), take(other)])).map((r) => r[0]).sort(), [200, 404]);
  // not after ten minutes
  await call(alice, { do: "lend", id, box }); await db.prepare("UPDATE lent SET made = made - 600001").run(); assert.equal((await take(id))[0], 404);
  // its pass lets one more passkey in, for that key and for ten minutes
  await call(alice, { do: "lend", id: "56".repeat(32), box }); const { pass } = await go("56".repeat(32)), past = Date.now() - 1; await call(alice, { do: "lock", id: other, box, pass, by: undefined, synced: true, name: "CCCCCCCCCCCCCCCC.DDDD" });
  for (const [who, p] of [[bob, pass], [alice, pass.replace(/^../, "00")], [alice, pass.replace(/\.\d+\./, `.${past}.`)], [alice, "x"], [alice, { a: 1 }]]) await assert.rejects(call(who, { do: "lock", id: n, box, pass: p, by: undefined }), says(/used already/));
  // the passkeys: an app's key isn't one
  await call(alice, { do: "lock", app: true, id: "12".repeat(32), box }); assert.deepEqual((await list(alice)).sort(), [[mark(id), "", 0], [mark(other), "CCCCCCCCCCCCCCCC.DDDD", 1]].sort()); assert.deepEqual(await list(bob), [[mark(hisOwn), "", 0]]); await assert.rejects(call(alice, { do: "lock", id: third, box, name: "Alice's phone" }), says(/damaged/));
  await call(bob, { do: "drop", id: mark(id) }); assert.equal((await list(alice)).length, 2); // (not another author's)
  // a passkey that was removed brings none along: not by its pass, or a link that is still out
  await call(alice, { do: "lock", id: third, box }); await call(alice, { do: "lend", id: "57".repeat(32), box }); const early = (await go("57".repeat(32))).pass; await call(alice, { do: "lend", id: "58".repeat(32), box }); await drop(id, other); const since = (await go("58".repeat(32))).pass;
  for (const p of [early, since]) await assert.rejects(call(alice, { do: "lock", id: n, box, pass: p, by: undefined }), says(/used already/)); await call(alice, { do: "lock", id, box, by: third }); await drop(third, other);
  // how many links one address can make in a day
  await db.prepare("DELETE FROM hits").run(); for (let n = 0; n < 30; n++) await call(bob, { do: "lend", id, box }); await assert.rejects(call(bob, { do: "lend", id, box }), says(/enough for one day/)); L.from(2); await call(bob, { do: "lend", id: other, box });
  // with no room for one more passkey there is no link either
  for (let n = 1; n < 9; n++) await call(alice, { do: "lock", id: String(n).repeat(64), box }); await assert.rejects(call(alice, { do: "lend", id, box }), says(/passkeys already/));
});

test("a new key in place of a stolen one", async (t) => {
  const L = await open({ bare: true }), had = [...PASS]; t.after(() => { PASS.clear(); for (const [k, id] of had) PASS.set(k, id); return L.mf.dispose(); }); const at = AT, next = await apkbuild.makeKey("Alice"), box = "AAAAAAAAAAAAAAAA.BBBB", name = "CCCCCCCCCCCCCCCC.DDDD", first = "ab".repeat(32), thief = "cd".repeat(32), app = (n) => ({ id: String(n).repeat(64), box: box + n });
  const his = "12".repeat(32), first_ = (who, id) => library.call(at, "author", who, { do: "lock", id, box, by: undefined, synced: true }); PASS.set(alice, first); PASS.set(next, first); PASS.set(bob, his); await first_(alice, first); await first_(bob, his);
  const call = (who, m, ...more) => library.call(at, "author", who, m, ...more), fp = library.fingerprint, open_ = async (id) => { const r = await L.go(`${at}/api/passkey`, { method: "POST", body: JSON.stringify({ id }) }); return (await r.json()).box; };
  const swap = async (m = {}, who = alice, by = next) => call(who, { do: "replace", id: first, by: first, box: box + "EEEE", name, apps: [app(7), app(8)], had: 2, next: await fp(next), ...m }, {}, by), rows = async (sql) => (await L.db.prepare(sql).all()).results;
  const one = await library.publish(at, alice, story()), two = await library.publish(at, alice, { ...story(), title: "Snowed in" }), bobs = await library.publish(at, bob, { ...story(), title: "Bob\x27s own" }); await call(alice, { do: "delete", id: two.id });
  await call(alice, { do: "lock", id: first, box, name, synced: true }); await call(alice, { do: "lock", id: thief, box, name }); for (const n of [1, 2]) await call(alice, { do: "lock", app: true, ...app(n) }); await call(alice, { do: "lend", id: "ef".repeat(32), box, by: first });
  // not with a passkey that isn't its own or isn't the one that asks, another key's signature or a key in use, or any of it for the owner's key
  const was = JSON.stringify([await rows("SELECT * FROM stories ORDER BY id"), await rows("SELECT * FROM boxes ORDER BY id"), await rows("SELECT * FROM keys")]);
  for (const [m, says, who, by] of [[{ id: thief }, /damaged/], ...["99".repeat(32), mark(first), his].map((id) => [{ id, by: id }, /doesn't open/]), [{}, /damaged/, alice, bob], [{ next: await fp(bob) }, /changed meanwhile/, alice, bob], [{ next: await fp(alice) }, /damaged/, alice, alice], [{ had: 1 }, /changed meanwhile/], [{ box: "<b>" }, /damaged/], [{ apps: [{ id: "x", box }] }, /damaged/], [{ apps: [app(7), app(7)] }, /damaged/], [{}, /the owner's key/, owner], [{ next: await fp(owner) }, /damaged/, alice, owner]]) await assert.rejects(swap(m, who, by), says);
  await assert.rejects(call(alice, { do: "replace", id: first, box, name, apps: [], had: 2, next: await fp(next) }), /damaged/);
  assert.equal(JSON.stringify([await rows("SELECT * FROM stories ORDER BY id"), await rows("SELECT * FROM boxes ORDER BY id"), await rows("SELECT * FROM keys")]), was);
  // two at the same moment: one gets it. What was signed with the old key before and not sent yet doesn't count after
  await L.db.prepare("INSERT INTO uploads (id, sha, size, signed, title, author, about, langs, genre, tags) VALUES (?, ?, 1, ?, 'x', 'x', '', '', 'war', '')").bind(one.id, "a".repeat(64), Date.now()).run();
  const rival = await apkbuild.makeKey("Mallory"); PASS.set(rival, first); const both = await Promise.allSettled([swap(), swap({ next: await fp(rival) }, alice, rival)]); assert.deepEqual(both.map((r) => r.status).sort(), ["fulfilled", "rejected"]);
  const mine = both[0].status === "fulfilled" ? next : rival, now_ = await fp(mine), old = await fp(alice);
  assert.equal((await rows("SELECT * FROM uploads")).length, 0); assert.equal((await rows("SELECT * FROM lent")).length, 0); assert.deepEqual(await rows(`SELECT key, blocked FROM keys WHERE key = '${old}'`), [{ key: old, blocked: 2 }]);
  assert.deepEqual((await rows("SELECT id, key FROM stories")).filter((r) => r.key === now_).map((r) => r.id).sort(), [one.id, two.id].sort()); assert.equal((await L.row(bobs.id)).key, await fp(bob)); assert.equal((await rows(`SELECT * FROM boxes WHERE key = '${old}'`)).length, 0);
  assert.equal(await open_(first), box + "EEEE"); assert.equal(await open_(thief), undefined); assert.deepEqual((await call(mine, { do: "apps" })).boxes, [app(7).box, app(8).box]); assert.equal((await call(mine, { do: "passkeys" })).passkeys.length, 1);
  await library.call(at, "admin", owner, { do: "block", id: one.id }); assert.deepEqual((await rows("SELECT key, blocked FROM keys WHERE blocked > 0")).sort((a, b) => a.blocked - b.blocked), [{ key: now_, blocked: 1 }, { key: old, blocked: 2 }]); await library.call(at, "admin", owner, { do: "unblock", id: one.id });
  // the old key can do nothing any more, and the page can tell why
  for (const m of [{ do: "mine" }, { do: "lock", id: thief, box }, { do: "delete", id: one.id }, { do: "lend", id: thief, box }]) await assert.rejects(call(alice, m), (e) => e.status === 410 && /replaced by a newer/.test(e.message));
  await assert.rejects(library.publish(at, alice, { ...story(), id: one.id }), /replaced by a newer/); await assert.rejects(library.publish(at, alice, story()), /replaced by a newer/); await assert.rejects(swap(), /replaced by a newer/);
  assert.equal((await library.publish(at, mine, { ...story(), id: one.id })).id, one.id); assert.equal((await call(mine, { do: "mine" })).stories.some((s) => s.id === one.id), true);
  // the passkey is the best one of the new key, so that she can do it again; and one with no apps
  const third = await apkbuild.makeKey("Alice"); PASS.set(third, first); await swap({ next: await fp(third) }, mine, third); assert.equal((await L.row(one.id)).key, await fp(third));
});

test("a key has one name, on all its stories", async (t) => {
  const L = await open({ vars: { AUTO_APPROVE: "yes" } }); t.after(() => L.mf.dispose()); const call = (who, m) => library.call(AT, "author", who, m), put = (who, title, author, id) => library.publish(AT, who, { ...story({ words: title + author }), title, author, id });
  const one = await put(alice, "The gate", "Alice"), gone = await put(alice, "Snowed in", "Alice"), other = await put(alice, "The door", "Mallory"), his = await put(bob, "The hatch", "Alice"), by = async (x) => (await L.row(x.id)).author; await put(alice, "The gate", "Alice", one.id); await call(alice, { do: "delete", id: gone.id });
  assert.deepEqual([await by(one), await by(other)], ["Alice", "Alice"]); // (what a page says later doesn't count)
  await L.db.prepare("UPDATE stories SET listed = 1 WHERE id = ?").bind(one.id).run(); const was = await L.row(one.id), older = async (x) => (await call(alice, { do: "versions", id: x.id })).versions, n = (await older(one)).length; assert.ok(n);
  assert.deepEqual(await call(alice, { do: "rename", name: " Carol " }), { name: "Carol" });
  assert.deepEqual([await by(one), await by(other), await by(his), await by(gone)], ["Carol", "Carol", "Alice", ""]); const now_ = await L.row(one.id); assert.deepEqual([now_.changed, now_.listed], [was.changed, 2]); // (the owner looks at it once more)
  assert.equal((await older(one)).length, n); assert.equal((await L.db.prepare("SELECT COUNT(*) AS n FROM versions WHERE author = 'Alice'").first()).n, 0);
  await call(alice, { do: "restore", id: gone.id, until: (await older(gone))[0].until }); assert.equal(await by(gone), "Carol");
  await library.edit(AT, alice, { id: one.id, title: "The bridge", author: "Alice", about: "", genre: "drama", tags: [], unlisted: false }); assert.equal(await by(one), "Carol"); await put(alice, "The gate", "Alice", one.id); assert.equal(await by(one), "Carol");
  const told = async (who) => (await (await L.go(`${AT}/api/passkey`, { method: "POST", body: JSON.stringify({ id: PASS.get(who) }) })).json()).name; assert.deepEqual([await told(alice), await told(bob)], ["Carol", "Alice"]);
  await assert.rejects(call(alice, { do: "rename", name: " " }), says(/needs an author/)); await assert.rejects(call(owner, { do: "rename", name: "Eve" }), says(/owner's key/));
  // approving is for the name the owner saw; a name changed while an update or an edit is on its way stays changed
  const admin = (m) => library.call(AT, "admin", owner, m), seen = await admin({ do: "peek", id: one.id }); await call(alice, { do: "rename", name: "Dora" }); await assert.rejects(admin({ do: "approve", id: one.id, changed: seen.changed, author: seen.author }), says(/just changed/));
  assert.deepEqual([(await call(alice, { do: "mine" })).name, (await call(alice, { do: "passkeys" })).name], ["Dora", "Dora"]); const m = { ...story({ words: "Late." }), title: "The gate", author: "Alice", id: one.id }; await L.db.prepare("CREATE TRIGGER late AFTER INSERT ON uploads BEGIN UPDATE keys SET name = 'Carol' WHERE name = 'Dora'; END").run(); await library.publish(AT, alice, m); assert.equal(await by(one), "Carol"); await L.db.prepare("DROP TRIGGER late").run();
  // a key from before names were kept goes by its newest story's
  await L.db.prepare("UPDATE keys SET name = ''").run(); assert.equal(await told(alice), "Carol"); await library.edit(AT, alice, { id: one.id, title: "The arch", author: "Test", about: "", genre: "drama", tags: [], unlisted: false }); assert.equal(await by(one), "Carol");
  await library.call(AT, "admin", owner, { do: "block", id: one.id }); await assert.rejects(call(alice, { do: "rename", name: "Eve" }), says(/can't publish here/)); assert.equal(await by(one), "Carol");
});

test("which older versions are kept", () => {
  const src = read("worker.js"), spare = new Function(`${/^const WEEK = .*$/m.exec(src)[0]}\n${/^function spare[^]*?^}/m.exec(src)[0]}\nreturn spare;`)();
  const H = 36e5, D = 24 * H, now = Date.UTC(2026, 5, 20, 12), v = (until, long) => ({ until, since: until - long }), left = (all, at = now) => { const go = spare(all, at); return all.filter((x) => !go.includes(x)); };
  const good = v(now - 5 * H, 40 * D), junk = [4, 3, 2, 1].map((h) => v(now - h * H, H)); assert.deepEqual(left([good, ...junk]).includes(good), true); assert.equal(left([good, ...junk]).length, 3);
  // a change an hour for five years: about one a day, a month and a year are left, whether sifted once or every day
  const all = []; for (let t = now - 5 * 365 * D; t <= now; t += 7 * H) all.push(v(t, 7 * H - (t % 1000))); const once = left(all), n = once.length; assert.ok(n >= 7 + 3 + 12 + 2 && n <= 8 + 4 + 13 + 4 + 1, String(n));
  let kept = []; for (let t = now - 5 * 365 * D, i = 0; t <= now; t += D) { while (i < all.length && all[i].until <= t) kept.push(all[i++]); kept = left(kept, t); assert.ok(kept.length <= 30); } assert.ok(kept.length >= 7 + 3 + 12 + 2, String(kept.length)); assert.ok(kept.some((x) => now - x.until > 2 * 365 * D));
  const old = [...Array(6).keys()].slice(1).map((y) => v(now - (3 + y) * 365 * D, y * D)); assert.deepEqual(left(old), [old[0], old[3], old[4]]); assert.deepEqual(left([]), []);
});

test("older versions of a story", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose()); const do_ = (who, m) => library.call(AT, "author", who, m), older = async (id, who = alice) => (await do_(who, { do: "versions", id })).versions;
  const text = async (id) => Buffer.from(await (await L.go(`${AT}/${id}/story.zip`)).arrayBuffer()).toString("latin1"), first = "ab".repeat(32), box = BOX, D = 864e5;
  const { id } = await library.publish(AT, alice, story({ words: "One." })), one = await L.row(id); await library.publish(AT, alice, { ...story({ words: "Two.", said: { title: "The door" } }), id, cover: null });
  let [v, ...none] = await older(id); assert.deepEqual(none, []); assert.deepEqual([v.title, v.since, v.size], ["The gate", one.changed, one.size]); assert.equal((await do_(alice, { do: "mine" })).stories[0].older, 1);
  // new words alone make one too, with the same file; Unlisted alone makes none
  const said = { title: "The hatch", author: "Alice", about: "", genre: "drama", tags: [], unlisted: false }; await do_(alice, { do: "edit", id, ...said }); await do_(alice, { do: "edit", id, ...said, unlisted: true }); assert.deepEqual((await older(id)).map((x) => x.title), ["The door", "The gate"]); assert.equal((await L.keys()).length, 2);
  // back to the first, with its picture and words; it stays unlisted, and what was there before can be had again
  await assert.rejects(do_(bob, { do: "versions", id }), says(/no such story/)); await assert.rejects(do_(bob, { do: "restore", id, until: v.until }), says(/no such story/)); await assert.rejects(do_(alice, { do: "restore", id, until: 5 }), says(/isn't there any more/));
  assert.deepEqual(await do_(alice, { do: "restore", id, until: v.until }), { id, listed: false, unlisted: true }); let s = await L.row(id); assert.deepEqual([s.title, s.genre, s.tags, s.file, s.sha, s.unlisted], ["The gate", one.genre, one.tags, one.file, one.sha, 1]); assert.equal((await L.go(`${AT}/${id}/story.zip`)).status, 200);
  assert.ok((await older(id)).every((x) => x.title !== "The gate")); assert.ok((await older(id)).some((x) => x.title === "The hatch")); // (what is out isn't listed as older)
  // deleted: its link is dead, its files stay, and it comes back as it was, by the author's passkey
  await do_(alice, { do: "delete", id }); assert.equal((await L.go(`${AT}/${id}/`)).status, 404); let m = await do_(alice, { do: "mine" }); assert.deepEqual([m.stories.length, m.gone.map((x) => [x.id, x.title])], [0, [[id, "The gate"]]]); assert.deepEqual((await do_(bob, { do: "mine" })).gone, []);
  await do_(alice, { do: "lock", id: first, box, name: box }); [v] = await older(id); assert.equal(v.title, "The gate");
  for (const doing of ["restore", "clear"]) { await assert.rejects(do_(alice, { do: doing, id, until: v.until, by: undefined }), says(/Load the page again/)); await assert.rejects(do_(alice, { do: doing, id, until: v.until, by: "ef".repeat(32) }), says(/doesn't open this key/)); }
  assert.equal((await do_(alice, { do: "restore", id, until: v.until, by: first })).unlisted, true); assert.equal((await L.row(id)).status, "live"); assert.equal((await L.go(`${AT}/${id}/`)).status, 200); assert.deepEqual((await do_(alice, { do: "mine" })).gone, []);
  // the owner's word stays: one marked as adult comes back so, one taken down stays down
  await admin({ do: "adult", id }); [v] = await older(id); await admin({ do: "hide", id }); await do_(alice, { do: "restore", id, until: v.until, by: first }); s = await L.row(id); assert.deepEqual([s.genre, s.status, s.listed], ["adult", "hidden", -1]);
  // for good
  await do_(alice, { do: "clear", id, by: first }); assert.deepEqual(await older(id), []); assert.equal((await L.keys()).length, 1);
  // 90 days after it was deleted nothing is left; the owner's deleting leaves nothing at once
  const w = await L.mf.getWorker(); await do_(alice, { do: "delete", id }); await L.db.prepare("UPDATE stories SET changed = changed - ? WHERE id = ?").bind(89 * D, id).run(); await w.scheduled({}); assert.equal((await L.keys()).length, 1); await L.db.prepare("UPDATE stories SET changed = changed - ? WHERE id = ?").bind(2 * D, id).run(); await w.scheduled({}); assert.deepEqual(await L.keys(), []); assert.deepEqual(await older(id), []);
  const other = (await library.publish(AT, bob, story({ words: "Mine." }))).id; await library.publish(AT, bob, { ...story({ words: "Mine too." }), id: other }); assert.equal((await L.keys()).length, 2); await admin({ do: "delete", id: other }); assert.deepEqual(await L.keys(), []); assert.deepEqual((await do_(bob, { do: "mine" })).gone, []);
  // a story deleted right after an update comes back with that update, although others were out longer; unlisted, and hidden, as it was then
  const long = (await library.publish(AT, bob, story({ words: "V1." }))).id, day = (n) => L.db.batch([L.db.prepare("UPDATE stories SET changed = changed - ? WHERE id = ?").bind(n * D, long), L.db.prepare("UPDATE versions SET since = since - ?1, until = ?1 - until WHERE id = ?2").bind(n * D, long), L.db.prepare("UPDATE versions SET until = -until WHERE id = ?").bind(long)]); // (by way of below zero, so that no two are the same meanwhile)
  for (const [n, title] of [[90, "V2"], [40, "V3"], [58, "V4"], [2, "V5"]]) { await day(n); await library.publish(AT, bob, { ...story({ words: title, said: { title, unlisted: title === "V5" } }), id: long }); }
  await L.db.prepare("UPDATE stories SET status = 'hidden', listed = -1 WHERE id = ?").bind(long).run(); await L.db.prepare("INSERT INTO reports VALUES (?, 'x', 'other', '', 1)").bind(long).run(); await do_(bob, { do: "delete", id: long }); await w.scheduled({});
  const back = await older(long, bob); assert.equal(back[0].title, "V5"); assert.deepEqual((await do_(bob, { do: "mine" })).gone.map((x) => x.title), ["V5"]); assert.equal((await L.db.prepare("SELECT COUNT(*) AS n FROM reports").first()).n, 1);
  await do_(bob, { do: "restore", id: long, until: back.at(-1).until }); s = await L.row(long); assert.deepEqual([s.title, s.unlisted, s.status, s.listed], ["The gate", 1, "hidden", -1]); assert.equal((await L.go(`${AT}/${long}/`)).status, 404);
  const before = (await older(long, bob)).length; await do_(bob, { do: "delete", id: long }); assert.ok(before > 2); await admin({ do: "delete", id: long }); assert.deepEqual([await older(long, bob), await L.keys()], [[], []]); await assert.rejects(admin({ do: "delete", id: long }), says(/No such story/)); // (the owner can take a deleted one away too)
  await L.db.prepare("DELETE FROM hits").run();
  // a full library: older versions make way for a story that fits then, and stay for one that wouldn't even so
  const full = (await library.publish(AT, bob, story({ words: "Full." }))).id; await library.publish(AT, bob, { ...story({ words: "Fuller." }), id: full }); await L.db.prepare("UPDATE stories SET size = 8999999000 WHERE id = ?").bind(full).run(); await L.db.prepare("UPDATE versions SET size = 900 WHERE id = ?").bind(full).run();
  const try_ = (title, size) => library.call(AT, "publish", alice, { do: "publish", title, author: "A", genre: "drama", sha: "a".repeat(64), size }); await assert.rejects(try_("Too big", 2000), says(/full/)); assert.equal((await older(full, bob)).length, 1); await try_("Fits", 700); assert.equal((await older(full, bob)).length, 0); assert.equal((await L.keys()).length, 1);
});

test("the pages are in the reader's language", async (t) => {
  // (invented words, so that the real ones can change)
  const de = { "Play it here": "HIER", "by {author}": "VON {author}", "Mystery": "RÄTSEL", "Sports": "SPORT", "Send": "LOS", "At {place}": "BEI {place}", "Report this story": "MELDEN", "It is about a real person": "ECHT", "There is no story here": "NICHTS", "This story is for adults": "ERWACHSEN", "Choose a reason.": "WARUM?",
    "The story as a .zip. Open it in the {app}campfire engine app{end} on Android, or put it in the stories folder of your {bot}storyengine bot{end}.": "{bot}BOT{end} ODER {app}APP{end}" };
  const L = await open({ words: { de, ru: { "Play it here": "ТУТ" } }, opens: { de: { "Copied": "KOPIERT" } } }); t.after(() => L.mf.dispose());
  const { id } = await library.publish(AT, alice, { ...story(), tags: ["snow", "sports", "send"], support: { to: "https://give.test/a" } }), at = `${AT}/${id}/`;
  const get = async (url, l, how = {}) => { const r = await L.go(url, { ...how, headers: { ...how.headers, ...(l && { "accept-language": l }) } }); return { r, html: await r.text() }; };
  const { r, html } = await get(at, "de-AT,de;q=0.9,en;q=0.8"); assert.match(html, /<html lang="de">/); assert.match(html, />HIER</); assert.match(html, /VON Alice/); assert.match(html, /RÄTSEL · snow · SPORT · send</); // (only the tags that the site offers have a name)
  assert.match(html, /BEI <b>give\.test<\/b>/);
  assert.match(html, /<a href="https:[^"]+readme">BOT<\/a> ODER <a href="https:[^"]+">APP<\/a>/); assert.match(html, /More stories/); // (what has no translation is English)
  assert.match(r.headers.get("vary"), /accept-language/); assert.match(r.headers.get("cache-control"), /private/);
  for (const [l, lang, says] of [["", "en", "Play it here"], ["en-AU,de;q=0.7", "en", "Play it here"], ["de;q=0.3, ru;q=0.8", "ru", "ТУТ"], ["it,de;q=0.5", "de", "HIER"], ["fr", "en", "Play it here"], ["de;q=0", "en", "Play it here"], ["constructor,__proto__,;q=x", "en", "Play it here"]]) { const { html } = await get(at, l); assert.match(html, new RegExp(`<html lang="${lang}">[^]*>${says}<`), l); }
  assert.match((await get(at + "report", "de")).html, /<h1>MELDEN<\/h1>[^]*value="person" required> ECHT</);
  assert.match((await get(at + "report", "de", { method: "POST", body: "a=1", headers: { origin: AT } })).html, /<html lang="de">[^]*<h1>WARUM\?<\/h1>/);
  const gone = await get(`${AT}/nothing/story.json`, "de"); assert.match(gone.html, /<h1>NICHTS<\/h1>/); assert.match(gone.r.headers.get("vary"), /accept-language/); assert.match(gone.r.headers.get("vary"), /origin/);
  await admin({ do: "adult", id }); const ask = await get(at, "de"); assert.match(ask.html, /<h1>ERWACHSEN<\/h1>/); assert.match(ask.r.headers.get("vary"), /accept-language/); assert.equal(ask.r.headers.get("cache-control"), "no-store");
  // the script of a page has the words of the language in its address, and any other one is English
  const script = async (q) => new Function((await get(`${AT}/open.js${q}`, "de")).html.split("\n/*")[0] + "\nreturn [LANG, $t(\"Copied\")];")();
  assert.deepEqual(await script("?lang=de"), ["de", "KOPIERT"]); assert.deepEqual(await script(""), ["en", "Copied"]); assert.deepEqual(await script("?lang=constructor"), ["en", "Copied"]);
  const paid = await library.publish(AT, alice, story({ said: { title: "Wallet", support: { label: "Coins", to: "abc" } } })), own = (await get(`${AT}/${paid.id}/`, "de")).html; assert.match(own, /<script src="\/open\.js\?lang=de">/); assert.match((await get(`${AT}/${paid.id}/`)).html, /<script src="\/open\.js">/);
});

test("a refusal with something filled in", async (t) => {
  const L = await open(); t.after(() => L.mf.dispose());
  const body = async (m) => { const key = await apkbuild.signer(alice), text = JSON.stringify({ ...m, by: PASS.get(alice), to: new URL(AT).host, at: Date.now() }), b64 = (b) => Buffer.from(b).toString("base64"); return (await L.go(`${AT}/api/publish`, { method: "POST", body: JSON.stringify({ m: text, key: b64(key.spki), sign: b64(await key.sign(enc.encode(text))) }) })).json(); };
  const m = { do: "publish", title: "Big", author: "Alice", genre: "drama", sha: "0".repeat(64), size: 30.1e6 };
  // whole in English, and the text and what goes in it, for the site to say in its own language
  assert.deepEqual(await body(m), { error: "The story is 30.1 MB. The library takes up to 25 MB.", text: "The story is {size} MB. The library takes up to {most} MB.", fill: { size: "30.1", most: 25 } });
  assert.deepEqual(await body({ ...m, title: "" }), { error: "The story needs a title." });
});
