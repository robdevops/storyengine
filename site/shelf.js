/* The editor's stories, kept in this browser (IndexedDB): each is a record of its text and what is known of it, and its
   files beside it, so that typing doesn't write its pictures anew. The publish and app pages read a story from here too. */
"use strict";
const shelf = (() => {
  let opened = null;
  const db = () => (opened ||= new Promise((done, no) => {
    const r = indexedDB.open("campfires-editor", 1); r.onupgradeneeded = () => { r.result.createObjectStore("stories", { keyPath: "id" }); r.result.createObjectStore("files"); };
    r.onsuccess = () => { r.result.onversionchange = () => r.result.close(); done(r.result); }; r.onerror = () => { opened = null; no(r.error); };
  }));
  const run = async (stores, mode, f) => { const d = await db(); return new Promise((done, no) => { const t = d.transaction(stores, mode), r = f(t); t.oncomplete = () => done(r && r.result); t.onerror = t.onabort = () => no(t.error || new Error($t("The browser couldn't store it."))); }); };
  const under = (id) => IDBKeyRange.bound([id, ""], [id, "\uffff"]);
  const get = (id) => run(["stories"], "readonly", (t) => t.objectStore("stories").get(id));
  const list = async () => (await run(["stories"], "readonly", (t) => t.objectStore("stories").getAll())).sort((a, b) => b.changed - a.changed);
  const file = (id, name) => run(["files"], "readonly", (t) => t.objectStore("files").get([id, name]));
  const put = (rec) => run(["stories"], "readwrite", (t) => t.objectStore("stories").put(rec));
  const putFile = (id, name, blob) => run(["files"], "readwrite", (t) => t.objectStore("files").put(blob, [id, name]));
  const dropFile = (id, name) => run(["files"], "readwrite", (t) => t.objectStore("files").delete([id, name]));
  const drop = async (id) => { await run(["stories", "files"], "readwrite", (t) => { t.objectStore("stories").delete(id); t.objectStore("files").delete(under(id)); }); await past.drop(id).catch(() => {}); };
  async function files(id) {
    let keys, blobs; await run(["files"], "readonly", (t) => { const s = t.objectStore("files"); keys = s.getAllKeys(under(id)); blobs = s.getAll(under(id)); });
    return new Map(keys.result.map((k, i) => [k[1], blobs.result[i]]));
  }
  // a record and its files as they are at one moment
  async function whole(id) {
    let rec, keys, blobs; await run(["stories", "files"], "readonly", (t) => { const s = t.objectStore("files"); rec = t.objectStore("stories").get(id); keys = s.getAllKeys(under(id)); blobs = s.getAll(under(id)); });
    return [rec.result, new Map(keys.result.map((k, i) => [k[1], blobs.result[i]]))];
  }
  /* older versions, in this browser only and in a database of their own, so that nothing that goes wrong here stops a story from being kept.
     A story as it was is put by before a change, once an hour at most; for a week each of them stays, then the last of each day, 200 in all.
     A file is there once however many versions have it, under the sum of its bytes */
  const past = (() => {
    const HOUR = 36e5, DAY = 24 * HOUR, MOST = 200, last = new Map(); let opened = null, line = Promise.resolve();
    const db = () => (opened ||= new Promise((done, no) => {
      const r = indexedDB.open("campfires-past", 1); r.onupgradeneeded = () => { for (const n of ["versions", "bodies", "files"]) r.result.createObjectStore(n); };
      r.onsuccess = () => { r.result.onversionchange = () => { r.result.close(); opened = null; }; done(r.result); }; r.onerror = () => { opened = null; no(r.error); };
    }));
    const ALL = ["versions", "bodies", "files"], of = (id) => IDBKeyRange.bound([id], [id, []]);
    const run = async (mode, f) => { const d = await db(); return new Promise((done, no) => { const t = d.transaction(ALL, mode), r = f((n) => t.objectStore(n)); t.oncomplete = () => done(r && r.result); t.onerror = t.onabort = () => no(t.error || new Error($t("The browser couldn't store it."))); }); };
    const pack = async (text, How) => new Uint8Array(await new Response(new Blob([text]).stream().pipeThrough(new How("deflate-raw"))).arrayBuffer()), open = async (b) => JSON.parse(new TextDecoder().decode(await pack(b, DecompressionStream)));
    const sum = async (b) => [...new Uint8Array(await crypto.subtle.digest("SHA-256", await b.arrayBuffer()))].map((n) => n.toString(16).padStart(2, "0")).join("");
    // a story's versions, the newest first: {id, changed: when it was written, at: when it was put by, title, n: its passages, files: {name: sum}}
    const list = async (id) => (await run("readonly", (s) => s("versions").getAll(of(id)))).sort((a, b) => b.changed - a.changed);
    const ids = async () => new Set((await run("readonly", (s) => s("versions").getAllKeys())).map((k) => k[0]));
    // those that stay, of a list that has the newest first
    const stay = (l, now) => { const days = new Set(); return l.filter((v) => { const d = new Date(v.changed).toDateString(), first = !days.has(d); days.add(d); return first || now - v.changed < 7 * DAY; }).slice(0, MOST); };
    async function put(rec, media, now) {
      const files = {}, blobs = new Map(); for (const [n, b] of media || await shelf.files(rec.id)) blobs.set(files[n] = await sum(b), b);
      const { id, changed, title, text, file, others, tr, about } = rec, v = { id, changed, at: now, title, n: (text.match(/^::/gm) || []).length - (text.match(/^:: ?Story(?:Title|Data)\b/gm) || []).length, files }, body = await pack(JSON.stringify({ title, text, file, others, tr, about }), CompressionStream);
      const had = await list(id), l = stay([v, ...had.filter((x) => x.changed !== changed)].sort((a, b) => b.changed - a.changed), now), on = new Set(l.map((x) => x.changed)), used = new Set(l.flatMap((x) => Object.values(x.files))), held = new Set(had.flatMap((x) => Object.values(x.files)));
      await run("readwrite", (s) => {
        s("versions").put(v, [id, changed]); s("bodies").put(body, [id, changed]); for (const [k, b] of blobs) if (!held.has(k)) s("files").put(b, [id, k]);
        for (const x of had) if (!on.has(x.changed)) { s("versions").delete([id, x.changed]); s("bodies").delete([id, x.changed]); } for (const k of held) if (!used.has(k)) s("files").delete([id, k]);
      });
    }
    // puts a version by. rec: the story as it was; media: its files, else those it has now; always: also when the last one isn't an hour old
    const add = (rec, media, always, now = Date.now()) => { const p = line.then(async () => {
      if (!last.has(rec.id)) last.set(rec.id, (await list(rec.id)).reduce((n, v) => Math.max(n, v.at), 0)); const was = last.get(rec.id);
      if (!always && was <= now && now - was < HOUR) return; await put(rec, media, now); last.set(rec.id, now);
    }); line = p.catch(() => {}); return p; };
    // a story that is new has nothing to go back to yet
    const fresh = (id) => last.set(id, Date.now());
    async function get(id, changed) {
      let v, b; await run("readonly", (s) => { v = s("versions").get([id, changed]); b = s("bodies").get([id, changed]); }); if (!v.result || !b.result) throw new Error($t("This version isn't here any more."));
      const m = new Map(); for (const [n, k] of Object.entries(v.result.files)) m.set(n, await run("readonly", (s) => s("files").get([id, k]))); return [await open(b.result), m];
    }
    const drop = (id) => { const p = line.then(async () => { last.delete(id); await run("readwrite", (s) => { for (const n of ALL) s(n).delete(of(id)); }); }); line = p.catch(() => {}); return p; };
    return { add, fresh, list, ids, get, drop };
  })();
  /* the files of names that nothing in the story uses, as a set: text is all it has written, sheet its skin.css. A name that is put
     together while it plays, like face_$mood.png, uses every file it could be; gate_de.png is used where gate.png is, and
     icon.png is the thumbnail the publish and app pages take */
  function idle(text, names, sheet) {
    const own = /"format"\s*:\s*"campfire"/i.test(text) ? text.replace(/^[ \t]*\/\/.*$/gm, "") : text, plain = new DOMParser().parseFromString(own.replace(/</g, "&lt;"), "text/html").documentElement.textContent;
    const all = [own, plain, sheet].join("\n").toLowerCase(), end = "[^\\[\\]:|\"'\\n]*?\\.(?:png|jpe?g|gif|webp|mp3|mp4|ogg|m4a|wav|woff2?|ttf|otf)(?!\\w)", made = [], safe = (t) => t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    for (const l of all.split("\n")) {
      if (/\$|<</.test(l)) for (const m of l.replace(/<<.*?>>|\$\w+/g, "\0").matchAll(new RegExp(`([^\\[\\]:|"'\\n\\0]*)\\0(?:[^\\[\\]:|"'\\n]*\\0)?(${end})`, "g"))) made.push([m[1].split(/\s/).pop(), m[2].split("\0").pop()]);
      for (const m of l.matchAll(new RegExp(`\\+\\s*["'\`](${end})`, "g"))) made.push(["", m[1]]);
    }
    const like = made.map(([a, b]) => new RegExp(`^${safe(a.split("/").pop())}.*${safe(b)}$`)), has = (n) => all.includes(n) || all.includes(encodeURI(n).toLowerCase()) || like.some((r) => r.test(n));
    return new Set(names.filter((n) => { const l = n.toLowerCase(); return l !== "skin.css" && l !== "icon.png" && !has(l) && !has(l.replace(/_(?:[a-z]{2,3}|es-419)(\.\w+)$/, "$1")); }));
  }
  const sheetOf = async (m) => { const n = [...m.keys()].find((k) => k.toLowerCase() === "skin.css"); return n ? m.get(n).text() : ""; };
  // the story as a folder's files that go out to readers, without those it doesn't use
  async function lean(rec, media) { const m = media || await files(rec.id), no = idle([rec.text, ...Object.values(rec.others || {})].join("\n"), [...m.keys()], await sheetOf(m)); return folder(rec, new Map([...m].filter(([n]) => !no.has(n)))); }
  // the story as a folder's files, [{name, blob}]: the whole project
  const folder = async (rec, media) => [{ name: rec.file, blob: new Blob([rec.text], { type: "text/plain" }) }, ...Object.entries(rec.others || {}).map(([name, text]) => ({ name, blob: new Blob([text]) })), ...[...(media || await files(rec.id))].map(([n, blob]) => ({ name: "media/" + n, blob }))];

  /* a zip, read: [{name, blob()}] */
  const counted = (most) => { let n = 0; return new TransformStream({ transform(b, to) { if ((n += b.length) > most) throw new Error($t("This isn't a zip file.")); to.enqueue(b); } }); }; // (no more is unpacked than the zip says there is)
  async function unzip(file) { // (only the parts that are asked for: an app or a project can be large)
    const part = async (from, to) => new DataView(await file.slice(from, to).arrayBuffer()), t = await part(Math.max(0, file.size - 65557), file.size), out = []; let end = t.byteLength - 22;
    while (end >= 0 && t.getUint32(end, true) !== 0x06054b50) end--; if (end < 0) throw new Error($t("This isn't a zip file."));
    const top = t.getUint32(end + 16, true), v = await part(top, top + t.getUint32(end + 12, true));
    for (let n = t.getUint16(end + 10, true), at = 0; n--;) {
      const len = v.getUint16(at + 28, true), size = v.getUint32(at + 20, true), l = v.getUint32(at + 42, true), how = v.getUint16(at + 10, true), full = v.getUint32(at + 24, true), name = new TextDecoder().decode(new Uint8Array(v.buffer, at + 46, len)); at += 46 + len + v.getUint16(at + 30, true) + v.getUint16(at + 32, true);
      const blob = async () => { const h = await part(l, l + 30), from = l + 30 + h.getUint16(26, true) + h.getUint16(28, true), data = new Blob([await file.slice(from, from + size).arrayBuffer()]); return how ? new Response(data.stream().pipeThrough(new DecompressionStream("deflate-raw")).pipeThrough(counted(full))).blob() : data; };
      if (!name.endsWith("/") && !/(^|\/)(\.|__MACOSX\/)/.test(name)) out.push({ name, blob });
    }
    return out;
  }
  // the project zip inside an app of ours (.apk, made by apk.js) or a web page the editor exported (.html); null for any other file
  async function inside(file) {
    const app = /\.apk$/i.test(file.name), zip = (b) => new File([b], "story.zip"); if (!app && !/\.html?$/i.test(file.name)) return null;
    if (app) { const e = (await unzip(file).catch(() => [])).find((x) => x.name === "assets/public/default.zip"); if (e) return zip(await e.blob()); throw new Error($t("{file} isn't a story app: only an app made on this site's app page can be opened here.", { file: file.name })); }
    const s = await file.text().catch(() => ""), m = /<script\b[^>]*\bid="ownStory"[^>]*>/.exec(s), from = m && m.index + m[0].length, all = m ? s.slice(from, s.indexOf("<", from)).replace(/\s+/g, "") : "", parts = [];
    try { for (let at = 0; at < all.length; at += 4 << 18) parts.push(Uint8Array.from(atob(all.slice(at, at + (4 << 18))), (c) => c.charCodeAt(0))); } catch { parts.length = 0; }
    if (!parts.length && s.includes("<tw-storydata")) throw new Error($t("{file} is a web page from Twine. In Twine, use Build → Export As Twee, and open the .twee file here.", { file: file.name }));
    if (!parts.length) throw new Error($t("{file} has no story in it: only a web page exported from the editor can be opened here.", { file: file.name })); return zip(new Blob(parts));
  }
  // a picture as a square PNG of at most 512 pixels
  const png = async (blob) => { const b = await createImageBitmap(blob), m = Math.min(b.width, b.height), c = document.createElement("canvas"); c.width = c.height = Math.min(512, m); c.getContext("2d").drawImage(b, (b.width - m) / 2, (b.height - m) / 2, m, m, 0, 0, c.width, c.height); return new Promise((done, no) => { c.toBlob((x) => (x ? done(x) : no(new Error("icon"))), "image/png"); }); };
  const record = (text, file) => ({ id: crypto.randomUUID(), changed: Date.now(), title: "", text, file, others: {} }), base = (n) => n.split("/").pop();
  // a story's zip as a record and its files: [record, files by name]
  async function take(file) {
    const all = await unzip(file), twees = all.filter((e) => /\.(?:twee|tw)$/i.test(e.name)), m = new Map(); if (!twees.length) throw new Error(all.some((e) => /\.(?:ink|json)$/i.test(e.name)) ? $t("This story is in ink. The editor takes stories in Twee.") : $t("There is no .twee file in this zip."));
    for (const e of twees) e.text = await (await e.blob()).text(); const own = twees.filter((e) => !e.text.includes('"translation-of"')), main = own.find((e) => /_en\.\w+$/i.test(e.name)) || own[0] || twees[0], r = record(main.text, base(main.name)); for (const e of twees) if (e !== main) r.others[base(e.name)] = e.text;
    for (const e of all) if (/\.fix\.\w+\.json$/i.test(e.name)) r.others[base(e.name)] = await (await e.blob()).text(); // (a translation as a fix file: docs/campfire/translations.md)
    for (const e of all) if (/(^|\/)media\/[^/]+$/i.test(e.name) || (base(e.name) === "skin.css" && !m.has("skin.css"))) m.set(base(e.name), await e.blob());
    // its thumbnail, beside the story or in media: icon.png, or an icon that is another kind of picture, made one
    const icons = all.filter((e) => /(?:^|\/)icon\.(?:png|jpe?g|webp)$/i.test(e.name) && !/(?:^|\/)(?:\.|__MACOSX\/)/.test(e.name)), own1 = icons.find((e) => /\.png$/i.test(e.name)), icon = own1 || icons[0];
    if (icon && ![...m.keys()].some((n) => n.toLowerCase() === "icon.png")) { const b = await icon.blob(), pic = own1 ? b : await png(b).catch(() => null); if (pic) m.set("icon.png", pic); }
    return [r, m];
  }
  // a record and its files, all or nothing. also: another record that changes with it. What another version of the story takes the place of is put by
  async function keep(r, m, also) { const [was, files] = await whole(r.id); if (was && was.changed !== r.changed) await past.add(was, files, true).catch(() => {}); return hold(r, m, also); }
  const hold = (r, m, also) => run(["stories", "files"], "readwrite", (t) => { const s = t.objectStore("stories"), f = t.objectStore("files"); if (also) s.put(also); f.delete(under(r.id)); for (const [n, b] of m) f.put(b, [r.id, n]); s.put(r); });
  // a story that is out, as take() gives it. at: the library's address; s: the story as the library lists it
  async function fetched(at, s) {
    const f = await fetch(`${at}/${s.id}/story.zip`).catch(() => null); if (!f) throw new Error($t("The stories library can't be reached. Check your connection, then press the button once more."));
    if (!f.ok) throw new Error(f.status !== 404 ? $t("The stories library had a problem. Wait a little and repeat it.") : s.status === "hidden" ? $t("This story is taken down for now, so there is nothing to fetch.") : $t("There is no such story in the library: the link is wrong, or it was taken down.")); return take(await f.blob());
  }
  // whether the library (s) has another version than the one that r came from or was published as
  const behind = (r, s) => (s.sha && r.webSha ? s.sha !== r.webSha : s.changed > (r.out || 0) + 60000); // (kept before versions were: by the time)
  return { get, list, file, put, putFile, dropFile, drop, files, whole, folder, lean, idle, sheetOf, unzip, inside, record, take, keep, hold, past, fetched, behind };
})();
