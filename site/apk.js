/* Turns the ready-made app (mobile/base.sh) into an author's own, all in the browser: their story, name, icon and id go
   in, and it is signed with a key made here for them (APK Signature Scheme v2: enough from Android 7, and the app needs 8).

     const { apk, keyFile, id } = await apkbuild.build({ base, files, name, icon, keyFile, page })

   base and icon (a PNG) are Uint8Arrays, files is [{name, data}], the story's folder. keyFile is the text that an
   earlier build gave, for an update of that app; without it the app is a new one, with a key and an id of its own.
   With the app come its story and app, and from them bundle() makes the .aab that Google Play takes.
   page, if given, takes the text of the player's page in the app and gives what to put in its place. */
"use strict";
// without the page's words (site/words.js), as in Node, on the owner's page and on a published story's, the texts are said in English
if (typeof $t === "undefined") { globalThis.$n = (text) => text; globalThis.$t = (text, fill = {}) => ("n" in fill && text.split("|")[+(fill.n !== 1)] || text).replace(/\{(\w+)\}/g, (x, k) => (k in fill ? fill[k] : x)); }
const apkbuild = (() => {
  const WAS = { id: "ink.campfires.story", name: "campfire story name", icon: "res/drawable-nodpi-v4/icon.png" }; // as mobile/base.sh makes it
  const enc = new TextEncoder(), dec = new TextDecoder(), subtle = crypto.subtle;
  const cat = (parts) => {
    const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
    let at = 0;
    for (const p of parts) out.set(p, at), at += p.length;
    return out;
  };
  const view = (b) => new DataView(b.buffer, b.byteOffset, b.byteLength);
  const u16 = (n) => new Uint8Array([n, n >> 8]), u32 = (n) => new Uint8Array([n, n >> 8, n >> 16, n >>> 24]);
  const sha = async (b) => new Uint8Array(await subtle.digest("SHA-256", b));

  // --- zip: entries are kept as they are stored, so that what isn't changed isn't packed again
  const crcs = Uint32Array.from({ length: 256 }, (_, n) => { for (let i = 0; i < 8; i++) n = n & 1 ? n >>> 1 ^ 0xEDB88320 : n >>> 1; return n; });
  const crc = (b) => { let c = -1; for (const x of b) c = c >>> 8 ^ crcs[(c ^ x) & 255]; return ~c >>> 0; };
  function unzip(b) {
    const v = view(b);
    let e = b.length - 22;
    while (e >= 0 && v.getUint32(e, true) !== 0x06054b50) e--;
    if (e < 0) throw new Error("not a zip file");
    const out = [];
    for (let n = v.getUint16(e + 10, true), at = v.getUint32(e + 16, true); n--;) {
      const nl = v.getUint16(at + 28, true), size = v.getUint32(at + 20, true), l = v.getUint32(at + 42, true);
      const from = l + 30 + v.getUint16(l + 26, true) + v.getUint16(l + 28, true);
      out.push({ name: dec.decode(b.subarray(at + 46, at + 46 + nl)), method: v.getUint16(at + 10, true), crc: v.getUint32(at + 16, true),
        full: v.getUint32(at + 24, true), data: b.subarray(from, from + size) });
      at += 46 + nl + v.getUint16(at + 30, true) + v.getUint16(at + 32, true);
    }
    return out;
  }
  const stored = (name, data) => ({ name, method: 0, crc: crc(data), full: data.length, data });
  // (no more is unpacked than the zip says there is)
  const counted = (most) => { let n = 0; return new TransformStream({ transform(b, to) { if ((n += b.length) > most) throw new Error("damaged zip"); to.enqueue(b); } }); };
  const through = async (b, s, most = Infinity) => new Uint8Array(await new Response(new Blob([b]).stream().pipeThrough(s).pipeThrough(counted(most))).arrayBuffer());
  const contents = (e) => e.method ? through(e.data, new DecompressionStream("deflate-raw"), e.full) : e.data;
  // {body, dir, end}: Android wants what is stored to start at a multiple of 4 (16384 for its libraries)
  function zip(entries) {
    const body = [], dir = [];
    let at = 0;
    for (const e of entries) {
      const name = enc.encode(e.name), to = e.method ? 1 : e.name.endsWith(".so") ? 16384 : 4;
      const pad = (to - (at + 30 + name.length) % to) % to;
      const head = cat([u16(20), u16(0x800), u16(e.method), u16(0), u16(0x21), u32(e.crc), u32(e.data.length), u32(e.full), u16(name.length)]);
      body.push(u32(0x04034b50), head, u16(pad), name, new Uint8Array(pad), e.data);
      dir.push(u32(0x02014b50), u16(20), head, u16(0), u16(0), u16(0), u16(0), u32(0), u32(at), name);
      at += 30 + name.length + pad + e.data.length;
    }
    if (at > 2e9 || entries.length > 65000) throw new Error($t("The story is too large for an app."));
    const d = cat(dir), n = u16(entries.length);
    return { body: cat(body), dir: d, end: cat([u32(0x06054b50), u16(0), u16(0), n, n, u32(d.length), u32(at), u16(0)]) };
  }

  // --- Android's binary XML and resource table: swap(string) gives each string's new value
  function pool(b, at, swap) {
    const v = view(b), head = v.getUint16(at + 2, true), size = v.getUint32(at + 4, true), n = v.getUint32(at + 8, true);
    const styles = v.getUint32(at + 12, true), flags = v.getUint32(at + 16, true), from = v.getUint32(at + 20, true), sfrom = v.getUint32(at + 24, true);
    const utf8 = flags & 256, offs = [], data = [];
    let len = 0;
    for (let i = 0; i < n; i++) {
      let p = at + from + v.getUint32(at + head + 4 * i, true), s;
      if (utf8) {
        p += b[p] & 128 ? 2 : 1;
        let l = b[p++];
        if (l & 128) l = (l & 127) << 8 | b[p++];
        s = b.subarray(p, p + l);
      } else {
        let l = v.getUint16(p, true); p += 2;
        if (l & 0x8000) l = (l & 0x7fff) << 16 | v.getUint16(p, true), p += 2;
        s = b.subarray(p, p + 2 * l);
      }
      const old = new TextDecoder(utf8 ? "utf-8" : "utf-16le").decode(s), now = swap(old);
      let raw = s, chars = old.length;
      if (now !== old) raw = utf8 ? enc.encode(now) : cat([...Array(now.length)].map((_, j) => u16(now.charCodeAt(j)))), chars = now.length;
      const l8 = (l) => l > 127 ? [l >> 8 | 128, l & 255] : [l], l16 = (l) => l > 0x7fff ? cat([u16(l >> 16 | 0x8000), u16(l)]) : u16(l);
      const one = utf8 ? cat([l8(chars), l8(raw.length), raw, [0]]) : cat([l16(raw.length / 2), raw, [0, 0]]);
      offs.push(u32(len)); data.push(one); len += one.length;
    }
    data.push(new Uint8Array(-len & 3)); len += -len & 3;
    const table = b.subarray(at + head + 4 * n, at + head + 4 * (n + styles)), tail = styles ? b.subarray(at + sfrom, at + size) : [];
    const start = head + 4 * (n + styles), total = start + len + tail.length;
    return cat([b.subarray(at, at + 4), u32(total), b.subarray(at + 8, at + 16), u32(flags & ~1), u32(start), u32(styles ? start + len : 0),
      b.subarray(at + 28, at + head), ...offs, table, ...data, tail]);
  }
  // a file is a header and its chunks, the string pool the first of them
  function chunked(b, swap) {
    const v = view(b), head = v.getUint16(2, true), p = pool(b, head, swap);
    const out = cat([b.subarray(0, head), p, b.subarray(head + v.getUint32(head + 4, true))]);
    view(out).setUint32(4, out.length, true);
    return out;
  }
  function manifest(b, swap, version) {
    const out = chunked(b, swap), v = view(out);
    let ids = 0;
    for (let at = 8; at < out.length; at += v.getUint32(at + 4, true)) {
      const type = v.getUint16(at, true);
      if (type === 0x180) { ids = at + 8; continue; }
      if (type !== 0x102) continue;
      for (let i = 0, a = at + 16 + v.getUint16(at + 24, true); i < v.getUint16(at + 28, true); i++, a += 20) {
        const name = v.getUint32(a + 4, true);
        if (ids + 4 * name < at && v.getUint32(ids + 4 * name, true) === 0x0101021b) { v.setUint32(a + 16, version, true); return out; } // versionCode
      }
    }
    throw new Error("no version in the app");
  }
  function resources(b, swap, id) {
    const out = chunked(b, swap), v = view(out);
    for (let at = 12; at < out.length; at += v.getUint32(at + 4, true)) {
      if (v.getUint16(at, true) !== 0x200) continue;
      for (let i = 0; i < 128; i++) v.setUint16(at + 12 + 2 * i, id.charCodeAt(i) || 0, true); // the package's name
    }
    return out;
  }

  // --- the same two files in an app bundle (.aab), which has them as Protocol Buffers. fields: what is done with each field
  // that holds others or a text, by its number (Android's Resources.proto): a function, or the fields within; the rest stays
  const varint = (n) => { const out = []; for (; n > 127; n = Math.floor(n / 128)) out.push(n % 128 | 128); return new Uint8Array([...out, n]); };
  const field = (n, b) => cat([varint(8 * n + 2), varint(b.length), b]);
  function proto(b, fields, seen) {
    const out = []; let at = 0;
    const read = () => { let n = 0, m = 1, x; do { x = b[at++]; n += (x & 127) * m; m *= 128; } while (x & 128); return n; };
    while (at < b.length) {
      const from = at, tag = read(), n = tag >>> 3, kind = tag & 7;
      if (kind === 0) { const v = read(); if (seen) seen[n] = v; } else if (kind === 1) at += 8; else if (kind === 5) at += 4;
      else if (kind === 2) {
        const size = read(), was = b.subarray(at, at + size), f = fields[n]; at += size;
        if (f) { out.push(field(n, typeof f === "function" ? f(was) : proto(was, f))); continue; }
      } else at = Infinity;
      if (at > b.length) throw new Error("damaged app bundle");
      out.push(b.subarray(from, at));
    }
    return cat(out);
  }
  const texts = (swap) => (b) => enc.encode(swap(dec.decode(b))), item = (text) => ({ 2: { 1: text }, 3: { 1: text } });
  function protoManifest(b, swap, version) {
    let found = false; const text = texts(swap);
    const attribute = (a) => {
      const seen = {}, out = proto(a, { 3: text, 6: item(text) }, seen);
      if (seen[5] !== 0x0101021b) return out; // versionCode
      found = true; const v = varint(version);
      return proto(out, { 3: () => enc.encode(String(version)), 6: () => field(7, cat([varint(8 * 6), v])) });
    };
    const element = { 4: attribute }, node = { 1: element }; element[5] = node;
    const out = proto(b, node); if (!found) throw new Error("no version in the app bundle");
    return out;
  }
  const protoResources = (b, swap) => { const text = texts(swap); const type = { 3: { 6: { 2: { 4: item(text) } } } }; return proto(b, { 2: { 3: type, 2: text } }); };

  // --- the author's key, and a certificate that says it is its own
  const der = (tag, ...parts) => {
    const b = cat(parts), n = b.length;
    return cat([[tag], n < 128 ? [n] : n < 256 ? [129, n] : [130, n >> 8, n & 255], b]);
  };
  const RSA = { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" };
  const pem = (label, b) => `-----BEGIN ${label}-----\n${btoa(String.fromCharCode(...b)).replace(/.{1,64}/g, "$&\n")}-----END ${label}-----\n`;
  async function newKey(name) { // {secret, cert}
    const pair = await subtle.generateKey({ ...RSA, modulusLength: 3072, publicExponent: new Uint8Array([1, 0, 1]) }, true, ["sign", "verify"]);
    const spki = new Uint8Array(await subtle.exportKey("spki", pair.publicKey));
    const alg = der(0x30, der(6, [0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, 0x01, 0x01, 0x0b]), [5, 0]); // sha256WithRSAEncryption
    const who = der(0x30, der(0x31, der(0x30, der(6, [0x55, 4, 3]), der(12, enc.encode([...name].slice(0, 30).join(""))))));
    const day = (y) => der(0x18, enc.encode(y + "0101000000Z")), year = new Date().getUTCFullYear();
    const serial = crypto.getRandomValues(new Uint8Array(8)); serial[0] = serial[0] & 127 | 64;
    const tbs = der(0x30, der(0xa0, der(2, [0x02])), der(2, serial), alg, who, der(0x30, day(year), day(year + 100)), who, spki);
    const sig = new Uint8Array(await subtle.sign(RSA, pair.privateKey, tbs));
    const pkcs8 = new Uint8Array(await subtle.exportKey("pkcs8", pair.privateKey));
    return { secret: pkcs8, cert: der(0x30, tbs, alg, der(3, [0], sig)) };
  }
  const line = (s) => s.replace(/[\p{Cc}\p{Zl}\p{Zp}\u202a-\u202e\u2066-\u2069]+/gu, " ").replace(/ +/g, " ").trim(); // (as the library wants a name: library/worker.js)
  // (the lines that begin with App, Id, Story and Title are read again: they are the same in every language)
  const writeKey = (k, id, name, story) => `${$t("The key of the app \"{name}\"", { name })}\n\n${$t("Keep this file safe, and to yourself. Every update of the app needs it, and this can be the only copy.")}\n\nApp: ${name}\nId: ${id}\n${story ? `Story: ${story.file}\nTitle: ${line(story.title)}\n` : ""}\n`
    + pem("PRIVATE KEY", k.secret) + pem("CERTIFICATE", k.cert);
  // the key file of an update: the same, with the story's file and title as they are now
  const rewriteKey = (text, was, story) => !was || !story || (was.file === story.file && line(was.title) === line(story.title)) ? text
    : text.replace(/^Story: .*?(\r?)$/m, (_, end) => `Story: ${story.file}${end}`).replace(/^Title: .*?(\r?)$/m, (_, end) => `Title: ${line(story.title)}${end}`);
  function readKey(text) { // {id, name, story, secret, cert}
    const said = label => (new RegExp(`^${label}: (.+?)\\r?$`, "m").exec(text) || [])[1];
    const part = label => { const m = new RegExp(`-----BEGIN ${label}-----([^-]+)-----END`).exec(text); return m && Uint8Array.from(atob(m[1].replace(/\s/g, "")), (c) => c.charCodeAt(0)); };
    let k = null;
    try { k = { id: said("Id"), name: said("App"), story: said("Story") ? { file: said("Story"), title: said("Title") || "" } : null, secret: part("PRIVATE KEY"), cert: part("CERTIFICATE") }; } catch (e) { /* not base64 */ }
    if (!k || !k.secret || !k.cert || !k.name || !/^[a-z]\w*(\.[a-z]\w*)+$/.test(k.id)) throw new Error($t("This isn't a key file that this page made."));
    return k;
  }
  async function signer({ secret, cert }) {
    const k = await subtle.importKey("pkcs8", secret, RSA, true, ["sign"]);
    const { kty, n, e } = await subtle.exportKey("jwk", k);
    const pub = await subtle.importKey("jwk", { kty, n, e }, RSA, true, ["verify"]);
    return { sign: (b) => subtle.sign(RSA, k, b).then((s) => new Uint8Array(s)), cert, spki: new Uint8Array(await subtle.exportKey("spki", pub)) };
  }

  // the sum that a signature is made of: of each 1 MB of the three parts
  async function summed({ body, dir, end }) {
    const MB = 1 << 20, sums = [];
    for (const part of [body, dir, end]) for (let i = 0; i < part.length; i += MB) {
      const c = part.subarray(i, MB + i);
      sums.push(await sha(cat([[0xa5], u32(c.length), c])));
    }
    return sha(cat([[0x5a], u32(sums.length), ...sums]));
  }
  // the block that stands between the files and their list, with the key's signature; join puts it there
  async function sign(parts, key) {
    const lp = (...p) => { const b = cat(p); return cat([u32(b.length), b]); };
    const alg = u32(0x0103), data = cat([lp(lp(alg, lp(await summed(parts)))), lp(lp(key.cert)), lp()]);
    const signer = lp(lp(lp(data), lp(lp(alg, lp(await key.sign(data)))), lp(key.spki)));
    const pair = cat([u32(signer.length + 4), u32(0), u32(0x7109871a), signer]), size = cat([u32(pair.length + 24), u32(0)]);
    return cat([size, pair, size, enc.encode("APK Sig Block 42")]);
  }
  function join({ body, dir, end }, block) {
    const last = end.slice();
    view(last).setUint32(16, body.length + block.length, true);
    return cat([body, block, dir, last]);
  }
  // whether a block that sign() made is for these parts
  async function fits(parts, block) {
    const at = 48, sum = await summed(parts); // (where the sum stands: after the block's size, its one pair's head and seven lengths)
    return block.length > at + 32 && sum.every((x, i) => block[at + i] === x);
  }

  // An app bundle is signed as a .jar is: a list of its files' sums, a list of that list's, and the key's signature of it
  async function jar(entries, { cert, sign }) {
    const oid = (...b) => der(6, [0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, 1, ...b]), sha256 = der(0x30, der(6, [0x60, 0x86, 0x48, 1, 0x65, 3, 4, 2, 1]), [5, 0]);
    const lines = (...ls) => ls.map((l) => l.replace(/^.{70}|.{69}/g, (x, at) => (at + x.length < l.length ? x + "\r\n " : x)) + "\r\n").join("") + "\r\n", sum = async (b) => base64(await sha(b));
    const parts = await Promise.all(entries.map(async (e) => { const p = lines("Name: " + e.name, "SHA-256-Digest: " + await sum(await contents(e))); return [p, lines("Name: " + e.name, "SHA-256-Digest: " + await sum(enc.encode(p)))]; }));
    const top = lines("Manifest-Version: 1.0", "Created-By: campfires"), list = enc.encode(top + parts.map((p) => p[0]).join(""));
    const signed = enc.encode(lines("Signature-Version: 1.0", "Created-By: campfires", "SHA-256-Digest-Manifest: " + await sum(list), "SHA-256-Digest-Manifest-Main-Attributes: " + await sum(enc.encode(top))) + parts.map((p) => p[1]).join(""));
    // the certificate's number and who made it: the second and fourth of the parts in its first part
    const inside = (b, at) => { const l = b[at + 1]; return l < 128 ? [at + 2, l] : [at + 2 + (l & 127), b.subarray(at + 2, at + 2 + (l & 127)).reduce((n, x) => n * 256 + x, 0)]; };
    const of = []; for (let at = inside(cert, inside(cert, 0)[0])[0]; of.length < 4;) { const [from, n] = inside(cert, at); of.push(cert.subarray(at, from + n)); at = from + n; }
    const one = der(2, [1]), block = der(0x30, oid(7, 2), der(0xa0, der(0x30, one, der(0x31, sha256), der(0x30, oid(7, 1)), der(0xa0, cert),
      der(0x31, der(0x30, one, der(0x30, of[3], of[1]), sha256, der(0x30, oid(1, 0x01), [5, 0]), der(4, await sign(signed)))))));
    return [stored("META-INF/MANIFEST.MF", list), stored("META-INF/UPLOAD.SF", signed), stored("META-INF/UPLOAD.RSA", block), ...entries];
  }

  const whole = (z) => cat([z.body, z.dir, z.end]), pack = (files) => whole(zip(files.map((f) => stored(f.name, f.data))));
  const idOf = async (name, spki) => `story.${name.normalize("NFKD").toLowerCase().replace(/[^a-z0-9]/g, "").replace(/^\d+/, "").slice(0, 40) || "chat"}.k${[...(await sha(spki)).subarray(0, 5)].map((x) => x.toString(16).padStart(2, "0")).join("")}`;
  // The page's rule names its script by hash (scripts/applock.js), so a changed page needs a new hash.
  async function relock(html) {
    const old = /(<meta http-equiv="Content-Security-Policy" content="[^"]*?script-src [^";]*?)( 'sha256-[^";]*)/.exec(html.slice(0, 4000)); if (!old) return html;
    let mine = ""; for (const m of html.matchAll(/<script>([^]*?)<\/script>/g)) mine += ` 'sha256-${base64(await sha(enc.encode(m[1])))}'`;
    return html.slice(0, old.index) + old[1] + mine + html.slice(old.index + old[0].length);
  }
  // The app's parts, unsigned. The same is made of the same, byte for byte: a reader's browser makes the app of a published
  // story anew (remake), and the author's signature fits it. story: the zip of its files; page: as for build
  const assemble = async (o) => zip(await changed(o));
  // the ready-made app's files with the author's put in: of the .apk, or of the .aab, where they stand elsewhere (aab)
  async function changed({ base, story, id, name, icon, version, page }, aab = false) {
    const swap = (s) => (s === WAS.name ? name : s === WAS.id || s.startsWith(WAS.id + ".") ? id + s.slice(WAS.id.length) : s);
    const entries = unzip(base), change = {
      ...(aab ? { "manifest/AndroidManifest.xml": (b) => protoManifest(b, swap, version), "resources.pb": (b) => protoResources(b, swap) }
        : { "AndroidManifest.xml": (b) => manifest(b, swap, version), "resources.arsc": (b) => resources(b, swap, id) }),
      "assets/capacitor.config.json": (b) => enc.encode(JSON.stringify({ ...JSON.parse(dec.decode(b)), appId: id, appName: name })),
      "assets/public/default.zip": () => story,
      [WAS.icon]: () => icon,
      ...(page ? { "assets/public/index.html": async (b) => enc.encode(await relock(page(dec.decode(b)))) } : {}),
    };
    for (const [at, f] of Object.entries(change)) {
      const n = (aab ? "base/" : "") + at;
      const i = entries.findIndex((e) => e.name === n);
      if (i < 0) throw new Error("The ready-made app has no " + n);
      entries[i] = stored(n, await f(await contents(entries[i])));
    }
    return entries;
  }
  const base64 = (b) => { let s = ""; for (let at = 0; at < b.length; at += 8192) s += String.fromCharCode(...b.subarray(at, at + 8192)); return btoa(s); };
  const hex = (b) => [...b].map((x) => x.toString(16).padStart(2, "0")).join("");
  // story: {file, title} of the story's first file. A reader's place is kept under that file's title (startChat in
  // web/player.html), so the key file remembers it, and an update puts the same file first, whatever is added beside it.
  // Where an update's story has another file or title, the keyFile it gives has them.
  // Gives the app, and for publishing it: zip, the story's files with the icon beside them, and app, what remake needs.
  async function build({ base, files, name, icon, keyFile, story, page, skin, ink }) {
    name = line(name);
    if (!name) throw new Error($t("The app needs a name."));
    const old = keyFile ? readKey(keyFile) : null, made = old || await newKey(name), key = await signer(made);
    if (old && old.story) files = [...files.filter((f) => f.name === old.story.file), ...files.filter((f) => f.name !== old.story.file)];
    // the id: the name for people to know it by, and the key's mark so that no two authors' apps share one
    const id = old ? old.id : await idOf(name, key.spki), version = Math.floor(Date.now() / 60000); // (minutes, so that each build is newer than the last)
    const all = pack([...files.filter((f) => f.name !== "icon.png"), { name: "icon.png", data: icon }]), parts = await assemble({ base, story: all, id, name, icon, version, page }), block = await sign(parts, key);
    return { id, apk: join(parts, block), keyFile: old ? rewriteKey(keyFile, old.story, story) : writeKey(made, id, name, story), zip: all, app: { id, name, version, skin: skin || "", ink, base: hex(await sha(base)), block: base64(block) } };
  }
  // The app that build made (its zip and app) as an app bundle, for Google Play. base: the ready-made one (.aab); keyFile: the
  // one build gave, whose key Google Play then knows the author by; page: as for build
  async function bundle({ base, story, app, keyFile, page }) {
    const icon = await contents(unzip(story).find((e) => e.name === "icon.png"));
    return whole(zip(await jar(await changed({ ...app, base, story, icon, page }, true), await signer(readKey(keyFile)))));
  }
  // The app that build made, from what is published of it: the ready-made app, the story's zip, and app. page: as for build
  async function remake({ base, story, app, page }) {
    const pic = unzip(story).find((e) => e.name === "icon.png"), block = Uint8Array.from(atob(app.block), (c) => c.charCodeAt(0));
    if (!pic || pic.full > 4e6 || hex(await sha(base)) !== app.base) throw new Error($t("The app's parts don't belong together."));
    const parts = await assemble({ ...app, base, story, icon: await contents(pic), page });
    if (!await fits(parts, block)) throw new Error($t("The author's signature doesn't fit the app."));
    return join(parts, block);
  }
  // For the stories library (site/library.js): an author's key file without an app, and what signs with a key file.
  async function makeKey(name) {
    name = line(name); const k = await newKey(name), text = writeKey(k, await idOf(name, (await signer(k)).spki), name);
    return `${$t("The key of {name} in the stories library of campfires.ink", { name })}\n\n${$t("Keep this file safe, and to yourself. The library takes a change only with one of your passkeys as well,\nso this file alone changes nothing there.")}\n` + text.slice(text.indexOf("\n\nApp: ") + 1);
  }
  // --- an app's key for other tools

  const rsadsi = (...b) => der(6, [0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, ...b]), nist = (...b) => der(6, [0x60, 0x86, 0x48, 0x01, 0x65, 3, 4, ...b]), octets = (b) => der(4, b);
  const WORD = "campfires", ROUNDS = 10000, wide = (s) => cat([...s].map((c) => [0, c.charCodeAt(0)]));
  // what proves a keystore's password right and the file whole (RFC 7292, appendix B)
  async function proof(safe, salt, rounds) {
    const fill = (b, n) => Uint8Array.from({ length: n }, (_, at) => b[at % b.length]); let sum = cat([new Uint8Array(64).fill(3), fill(salt, 64), fill(cat([wide(WORD), [0, 0]]), 64)]);
    for (let n = 0; n < rounds; n++) sum = await sha(sum);
    return new Uint8Array(await subtle.sign("HMAC", await subtle.importKey("raw", sum, { name: "HMAC", hash: "SHA-256" }, false, ["sign"]), safe));
  }
  const lockOf = async (salt, iterations) => subtle.deriveKey({ name: "PBKDF2", hash: "SHA-256", salt, iterations }, await subtle.importKey("raw", enc.encode(WORD), "PBKDF2", false, ["deriveKey"]), { name: "AES-CBC", length: 256 }, false, ["encrypt", "decrypt"]);
  // The key file as authors get it: a keystore (PKCS #12) that Android Studio, keytool and apksigner open as well. WORD is its
  // password, as those tools want one, and the key's name (alias). It keeps nothing secret: the page says so. What a key file
  // says of the app (App, Id, Story, Title) goes with the key, as its unstructuredName (PKCS #9)
  async function keystore(keyFile) {
    const k = readKey(keyFile), random = () => crypto.getRandomValues(new Uint8Array(16)), rounds = der(2, [ROUNDS >> 8, ROUNDS & 255]), none = [5, 0];
    const salt = random(), iv = random(), hidden = new Uint8Array(await subtle.encrypt({ name: "AES-CBC", iv }, await lockOf(salt, ROUNDS), k.secret));
    const how = der(0x30, rsadsi(1, 5, 13), der(0x30, der(0x30, rsadsi(1, 5, 12), der(0x30, octets(salt), rounds, der(0x30, rsadsi(2, 9), none))), der(0x30, nist(1, 42), octets(iv))));
    const attribute = (n, value) => der(0x30, rsadsi(1, 9, n), der(0x31, value)), own = [attribute(20, der(0x1e, wide(WORD))), attribute(21, octets((await sha(k.cert)).subarray(0, 20)))];
    const about = attribute(2, der(12, enc.encode(keyFile.slice(0, keyFile.indexOf("-----BEGIN")))));
    const bag = (n, value, ...more) => der(0x30, der(0x30, rsadsi(0x01, 12, 10, 0x01, n), der(0xa0, value), der(0x31, ...own, ...more))), data = (b) => der(0x30, rsadsi(1, 7, 1), der(0xa0, octets(b)));
    const safe = der(0x30, data(bag(3, der(0x30, rsadsi(1, 9, 22, 1), der(0xa0, octets(k.cert))))), data(bag(2, der(0x30, how, octets(hidden)), about)));
    const second = random(); return der(0x30, der(2, [3]), data(safe), der(0x30, der(0x30, der(0x30, nist(2, 1), none), octets(await proof(safe, second, ROUNDS))), octets(second), rounds));
  }
  // A key file as it was saved, a keystore or the text that it was before: its text
  async function openKey(b) {
    if (b[0] !== 0x30) return dec.decode(b);
    const inside = (x) => { // what a DER value holds
      const all = []; for (let at = 0; at < x.length;) {
        let n = x[at + 1], from = at + 2; if (n > 127) { const m = n & 127; if (m > 3) throw 0; n = 0; for (let d = 0; d < m; d++) n = n * 256 + x[from++]; }
        if (!(from + n <= x.length)) throw 0; all.push(x.subarray(from, at = from + n));
      }
      return all;
    };
    const at = (x, ...way) => way.reduce((y, n) => { const z = inside(y)[n]; if (!z) throw 0; return z; }, x), num = (x) => { const n = x.reduce((m, d) => m * 256 + d, 0); if (n > 1e5) throw 0; return n; };
    try {
      const pfx = at(b, 0), safe = at(pfx, 0x01, 1, 0), mac = at(pfx, 2), sum = at(mac, 0, 1);
      if (hex(await proof(safe, at(mac, 1), num(at(mac, 2)))) !== hex(sum)) throw 0;
      const bag = (n) => at(safe, 0, n, 1, 0, 0, 0), key = bag(1), cert = at(bag(0), 1, 0, 1, 0), [how, hidden] = inside(at(key, 1, 0)), way = at(how, 1);
      const secret = new Uint8Array(await subtle.decrypt({ name: "AES-CBC", iv: at(way, 0x01, 1) }, await lockOf(at(way, 0, 1, 0), num(at(way, 0, 1, 0x01))), hidden));
      const said = inside(at(key, 2)).find((x) => hex(at(x, 0)) === hex(at(rsadsi(1, 9, 2), 0))), text = dec.decode(at(said, 1, 0)) + pem("PRIVATE KEY", secret) + pem("CERTIFICATE", cert);
      readKey(text); return text;
    } catch (e) { throw new Error($t("This isn't a key file that this page made.")); }
  }
  // The key for Google Play, locked so that only Google can open it: what its own tool (PEPK, with --rsa-aes-encryption and
  // --include-cert) makes. theirs: the public key that the Play Console gives for the app. The app's key is wrapped with a new
  // AES key (RFC 5649), and that one with theirs
  async function forPlay(keyFile, theirs) {
    const k = readKey(keyFile), m = /-----BEGIN PUBLIC KEY-----([A-Za-z0-9+/=\s]+)-----END PUBLIC KEY-----/.exec(theirs); let lock;
    try { lock = await subtle.importKey("spki", Uint8Array.from(atob(m[1].replace(/\s/g, "")), (c) => c.charCodeAt(0)), { name: "RSA-OAEP", hash: "SHA-1" }, false, ["encrypt"]); }
    catch (e) { throw new Error($t("This isn't the encryption key from the Play Console. Its file is called encryption_public_key.pem.")); }
    const raw = crypto.getRandomValues(new Uint8Array(32)), aes = await subtle.importKey("raw", raw, "AES-CBC", false, ["encrypt"]), iv = new Uint8Array(16);
    const one = async (b) => new Uint8Array(await subtle.encrypt({ name: "AES-CBC", iv }, aes, b)).subarray(0, 16); // (one block by itself)
    const n = Math.ceil(k.secret.length / 8), out = new Uint8Array(8 * n + 8), v = view(out); out.set([0xa6, 0x59, 0x59, 0xa6]); v.setUint32(4, k.secret.length); out.set(k.secret, 8);
    for (let j = 0, t = 0; j < 6; j++) for (let i = 8; i <= 8 * n; i += 8) {
      const b = await one(cat([out.subarray(0, 8), out.subarray(i).subarray(0, 8)])); out.set(b.subarray(8), i); out.set(b.subarray(0, 8)); v.setUint32(4, (v.getUint32(4) ^ ++t) >>> 0);
    }
    const sealed = new Uint8Array(await subtle.encrypt({ name: "RSA-OAEP" }, lock, raw)); raw.fill(0);
    return pack([{ name: "encryptedPrivateKey", data: cat([sealed, out]) }, { name: "certificate.pem", data: enc.encode(pem("CERTIFICATE", k.cert)) }]);
  }
  return { build, bundle, keystore, openKey, forPlay, readKey, line, makeKey, signer: (text) => signer(readKey(text)), pack, remake };
})();
if (typeof module !== "undefined") module.exports = apkbuild; // (for the test)
