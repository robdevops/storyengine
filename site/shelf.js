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
  return { get, list, put, putFile, dropFile, drop, files, folder, unzip };
})();
