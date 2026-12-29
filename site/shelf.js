/* The editor's stories, kept in this browser (IndexedDB): each is a record of its text and what is known of it, and its
   files beside it, so that typing doesn't write its pictures anew. The publish and app pages read a story from here too. */
"use strict";
const shelf = (() => {
  let opened = null;
  const db = () => (opened ||= new Promise((done, no) => {
    const r = indexedDB.open("campfires-editor", 1); r.onupgradeneeded = () => { r.result.createObjectStore("stories", { keyPath: "id" }); r.result.createObjectStore("files"); };
    r.onsuccess = () => { r.result.onversionchange = () => r.result.close(); done(r.result); }; r.onerror = () => { opened = null; no(r.error); };
  }));
  const run = async (stores, mode, f) => { const d = await db(); return new Promise((done, no) => { const t = d.transaction(stores, mode), r = f(t); t.oncomplete = () => done(r && r.result); t.onerror = t.onabort = () => no(t.error || new Error("The browser couldn't store it.")); }); };
  const under = (id) => IDBKeyRange.bound([id, ""], [id, "\uffff"]);
  const get = (id) => run(["stories"], "readonly", (t) => t.objectStore("stories").get(id));
  const list = async () => (await run(["stories"], "readonly", (t) => t.objectStore("stories").getAll())).sort((a, b) => b.changed - a.changed);
  const put = (rec) => run(["stories"], "readwrite", (t) => t.objectStore("stories").put(rec));
  const putFile = (id, name, blob) => run(["files"], "readwrite", (t) => t.objectStore("files").put(blob, [id, name]));
  const dropFile = (id, name) => run(["files"], "readwrite", (t) => t.objectStore("files").delete([id, name]));
  const drop = (id) => run(["stories", "files"], "readwrite", (t) => { t.objectStore("stories").delete(id); t.objectStore("files").delete(under(id)); });
  async function files(id) {
    let keys, blobs; await run(["files"], "readonly", (t) => { const s = t.objectStore("files"); keys = s.getAllKeys(under(id)); blobs = s.getAll(under(id)); });
    return new Map(keys.result.map((k, i) => [k[1], blobs.result[i]]));
  }
  // the story as a folder's files, [{name, blob}]: what is exported, published and made an app of
  const folder = async (rec, media) => [{ name: rec.file, blob: new Blob([rec.text], { type: "text/plain" }) }, ...Object.entries(rec.others || {}).map(([name, text]) => ({ name, blob: new Blob([text]) })), ...[...(media || await files(rec.id))].map(([n, blob]) => ({ name: "media/" + n, blob }))];

  /* a zip, read: [{name, blob()}] */
  async function unzip(file) {
    const b = new Uint8Array(await file.arrayBuffer()), v = new DataView(b.buffer), out = []; let e = b.length - 22;
    while (e >= 0 && v.getUint32(e, true) !== 0x06054b50) e--; if (e < 0) throw new Error("This isn't a zip file.");
    for (let n = v.getUint16(e + 10, true), at = v.getUint32(e + 16, true); n--;) {
      const len = v.getUint16(at + 28, true), size = v.getUint32(at + 20, true), l = v.getUint32(at + 42, true), how = v.getUint16(at + 10, true), from = l + 30 + v.getUint16(l + 26, true) + v.getUint16(l + 28, true), data = b.subarray(from, from + size);
      const name = new TextDecoder().decode(b.subarray(at + 46, at + 46 + len)); at += 46 + len + v.getUint16(at + 30, true) + v.getUint16(at + 32, true);
      if (!name.endsWith("/") && !/(^|\/)(\.|__MACOSX\/)/.test(name)) out.push({ name, blob: async () => (how ? new Response(new Blob([data]).stream().pipeThrough(new DecompressionStream("deflate-raw"))).blob() : new Blob([data])) });
    }
    return out;
  }
  const record = (text, file) => ({ id: crypto.randomUUID(), changed: Date.now(), title: "", text, file, others: {} }), base = (n) => n.split("/").pop();
  // a story's zip as a record and its files: [record, files by name]
  async function take(file) {
    const all = await unzip(file), twees = all.filter((e) => /\.(?:twee|tw)$/i.test(e.name)), m = new Map(); if (!twees.length) throw new Error(all.some((e) => /\.(?:ink|json)$/i.test(e.name)) ? "This story is in ink. The editor takes stories in Twee." : "There is no .twee file in this zip.");
    for (const e of twees) e.text = await (await e.blob()).text(); const own = twees.filter((e) => !e.text.includes('"translation-of"')), main = own.find((e) => /_en\.\w+$/i.test(e.name)) || own[0] || twees[0], r = record(main.text, base(main.name)); for (const e of twees) if (e !== main) r.others[base(e.name)] = e.text;
    for (const e of all) if (/\.fix\.\w+\.json$/i.test(e.name)) r.others[base(e.name)] = await (await e.blob()).text(); // (a translation as a fix file: docs/campfire/translations.md)
    for (const e of all) if (/(^|\/)media\/[^/]+$/i.test(e.name) || (base(e.name) === "skin.css" && !m.has("skin.css"))) m.set(base(e.name), await e.blob()); return [r, m];
  }
  // a record and its files, all or nothing. also: another record that changes with it
  const keep = (r, m, also) => run(["stories", "files"], "readwrite", (t) => { const s = t.objectStore("stories"), f = t.objectStore("files"); if (also) s.put(also); f.delete(under(r.id)); for (const [n, b] of m) f.put(b, [r.id, n]); s.put(r); });
  // a story that is out, as take() gives it. at: the library's address; s: the story as the library lists it
  async function fetched(at, s) {
    const f = await fetch(`${at}/${s.id}/story.zip`).catch(() => null); if (!f) throw new Error("The stories library can't be reached. Check your connection, then press the button once more.");
    if (!f.ok) throw new Error(f.status !== 404 ? "The stories library had a problem. Wait a little and repeat it." : s.status === "hidden" ? "This story is taken down for now, so there is nothing to fetch." : "There is no such story in the library: the link is wrong, or it was taken down."); return take(await f.blob());
  }
  // whether the library (s) has another version than the one that r came from or was published as
  const behind = (r, s) => (s.sha && r.webSha ? s.sha !== r.webSha : s.changed > (r.out || 0) + 60000); // (kept before versions were: by the time)
  return { get, list, put, putFile, dropFile, drop, files, folder, unzip, record, take, keep, fetched, behind };
})();
