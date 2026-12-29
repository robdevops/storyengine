/* The stories in the editor (shelf.js), kept in their author's account too while they are logged in, so that they are on all their
   devices. What is sent is locked with the author's key first (passkey.js, vault): the library (library/worker.js, draft) sees sizes and
   times alone. Each story goes a little after it changed: its text, and those pictures and sounds that aren't there yet.
   What this browser knows of it is kept beside the shelf: the last version (rev) it had in common with the account, and a mark
   of what was in it. The account has a newer rev: another device changed it. The mark differs: this one did. Both: the author is asked.
   A story that is only in the account is fetched when it is opened. Needs library.js, passkey.js, account.js and shelf.js. */
"use strict";
const drafts = (() => {
  const AT = account.AT, enc = new TextEncoder(), dec = new TextDecoder(), SOON = 15000, LATEST = 60000, OFTEN = 3e5, MOST = 25e6;
  const hex = (b) => [...new Uint8Array(b)].map((x) => x.toString(16).padStart(2, "0")).join(""), sum = async (b) => hex(await crypto.subtle.digest("SHA-256", b));
  const squeeze = async (b, S, how) => new Uint8Array(await new Response(new Blob([b]).stream().pipeThrough(new S(how))).arrayBuffer());

  /* what this browser knows: {id, key (whose account), rev, stamp (the mark), names: {file: [sum, name in the account, size]}, off, gone (deleted here, the account doesn't know yet)} */
  let opened = null;
  const db = () => (opened ||= new Promise((done, no) => { const r = indexedDB.open("campfires-sync", 1); r.onupgradeneeded = () => r.result.createObjectStore("sync", { keyPath: "id" }); r.onsuccess = () => { r.result.onversionchange = r.result.onclose = () => { opened = null; r.result.close(); }; done(r.result); }; r.onerror = () => { opened = null; no(r.error); }; }));
  const once = async (mode, f) => { const t = (await db()).transaction("sync", mode), r = f(t.objectStore("sync")); return new Promise((done, no) => { t.oncomplete = () => done(r?.result); t.onerror = t.onabort = () => no(t.error); }); };
  const kept = (mode, f) => once(mode, f).catch(() => { opened = null; return once(mode, f); });
  const put = (st) => kept("readwrite", (s) => s.put(st)), forget = (id) => kept("readwrite", (s) => s.delete(id)), stateOf = (id) => kept("readonly", (s) => s.get(id));
  // f gives what is known from what was, or nothing to change nothing, in one go: a tab can mark a story as deleted while the next tab sends it
  const change = (id, f) => kept("readwrite", (s) => { s.get(id).onsuccess = (e) => { const v = f(e.target.result); if (v) s.put(v); }; });
  const common = (id, key, rev, stamp, names) => change(id, (s) => ({ id, key, rev, stamp, names, ...(s?.gone && { gone: true }) })); // (here and in the account it is the same)
  // a story that is here while an author is logged in is theirs, also before it is in the account: never the next one's who logs in
  const theirs = (id, key) => change(id, (s) => s ? null : { id, key, rev: 0 }), owned = new Set();

  /* how things are, for the page. how: by story: "ok", "wait", "off", "ask" (changed on two devices), "bad" (why); without an author, "out" */
  const how = new Map(), why = new Map(), asks = new Map(), heard = []; let away = [], gone = [], room = null;
  const tell = () => { for (const f of heard) f(); }, set = (id, h, w = "") => { how.set(id, h); why.set(id, w); if (h !== "ask") asks.delete(id); };
  // the page's own part: open() gives the story that is open in it, flush saves that, place(record, files, still) puts another version in its place if still() says so, removed(id, still) closes it, and gives false if still() says it was changed
  let page = { open: () => null, flush: async () => {}, place: null, removed: () => {} };
  const others = window.BroadcastChannel ? new BroadcastChannel("campfires-sync") : null; if (others) others.onmessage = (e) => { if (e.data.removed) page.removed(e.data.removed); };

  const ask = (who, m) => library.call(AT, "draft", who, m), whose = (who) => sum(who.spki);
  // what of a record goes to the account: all but what is this browser's own
  const OWN = ["id", "handles", "sum"], bodyOf = (rec, but = OWN) => Object.fromEntries(Object.keys(rec).filter((k) => !but.includes(k) && rec[k] !== undefined).sort().map((k) => [k, rec[k]]));
  const stampOf = (rec, files) => sum(enc.encode(JSON.stringify([bodyOf(rec), [...files].map(([n, b]) => [n, b.size]).sort()]))), wordsOf = (rec) => JSON.stringify(bodyOf(rec, [...OWN, "changed", "out", "dirty", "webDirty"]));
  // a story is changed in one place at a time: its tab has this lock (write.js). Gives false when another tab has it
  const alone = (id, f) => (navigator.locks ? navigator.locks.request("editor:" + id, { ifAvailable: true }, (l) => (l ? f() : false)) : f());

  async function push(me, id, rev, st) {
    const [rec, files] = await shelf.whole(id); if (!rec) return; const stamp = await stampOf(rec, files), names = {}, list = [], data = new Map(), add = async (b) => { const x = await me.vault.shut(b), name = await sum(x); data.set(name, x); return { name, size: x.length }; };
    for (const [n, b] of files) { const plain = new Uint8Array(await b.arrayBuffer()), s = await sum(plain), was = st?.names?.[n]; const x = was && was[0] === s ? { name: was[1], size: was[2] } : await add(plain); names[n] = [s, x.name, x.size]; list.push(x); }
    const text = await add(await squeeze(enc.encode(JSON.stringify({ ...bodyOf(rec), files: names })), CompressionStream, "deflate-raw")); list.unshift(text);
    if (list.reduce((n, x) => n + x.size, 0) > MOST) throw new Error($t("The story is too large: up to {most} MB can be synced.", { most: MOST / 1e6 }));
    const m = { do: "draft", id: rec.id, rev, head: await me.vault.shutText(JSON.stringify({ title: rec.title.slice(0, 200), changed: rec.changed, on: passkey.device(), web: rec.web || "" })), files: list };
    for (let n = 0; n < 4; n++) {
      if (!await shelf.get(id) || (await stateOf(id))?.gone) return; // (deleted here while it was on its way)
      const r = await ask(me.who, m); if (!r.missing) {
        await common(id, me.key, r.rev, stamp, names); const [now, all] = await shelf.whole(id); if (!now) return;
        if (await stampOf(now, all) === stamp) return set(id, "ok"); set(id, "wait"); return soon(); // (written on meanwhile)
      }
      for (const name of r.missing) {
        if (!data.has(name)) { const f = Object.keys(names).find((k) => names[k][1] === name); await add(new Uint8Array(await files.get(f).arrayBuffer())); } // (it was there before, and isn't any more)
        await library.putBit(AT, r.at, name, data.get(name));
      }
    }
    throw new Error($t("The stories library had a problem. Wait a little and repeat it."));
  }
  // the version in the account: its record, without what is this browser's own, and with files as names has them
  const head = async (me, row) => { try { return { ...row, ...JSON.parse(await me.vault.openText(row.head)) }; } catch (e) { return { ...row, title: $t("A story that can't be read"), changed: row.changed, bad: true }; } };
  const file = async (me, name) => me.vault.open(await library.getBit(AT, me.who, name).catch((e) => { if (e.status === 404) e.status = 409; throw e; })); // (gone: that version was replaced meanwhile)
  const read = async (me, row) => JSON.parse(dec.decode(await squeeze(await file(me, row.main), DecompressionStream, "deflate-raw")));
  // puts the account's version in this browser. was: the record it replaces; still: whether that is as it was, asked once more right before
  async function pull(me, row, was, st, still = async () => true, got = null) {
    got ||= await read(me, row); const { files: names, ...rec } = got, m = new Map(), here = was ? await shelf.files(was.id) : new Map(); Object.assign(rec, { id: row.id, ...(was?.handles && { handles: was.handles }) });
    for (const [n, [s, name]] of Object.entries(names)) { const own = here.get(n), b = own && await sum(await own.arrayBuffer()) === s ? own : new Blob([await file(me, name)]); m.set(n, b); }
    const mine = was && page.open() === was.id, done = async () => { await common(row.id, me.key, row.rev, await stampOf(rec, m), names); set(row.id, "ok"); };
    const placed = mine ? await page.place(rec, m, still) : await alone(row.id, async () => { if (!await still()) return false; await shelf.keep(rec, m); return true; });
    if (placed) await done(); else set(row.id, "wait"); return placed;
  }
  // deleted on another device: here too, unless it was changed since the last look (then the next round sends it)
  async function remove(id, still) {
    let busy = true; const same = async () => { busy = false; return still(); }, done = page.open() === id ? await page.removed(id, same) : await alone(id, async () => { if (!await same()) return false; await shelf.drop(id); return true; });
    if (!done) { set(id, "wait"); if (!busy) soon(); return; } // (busy: another tab has it open, and does it) await forget(id); how.delete(id);
  }

  async function one(me, id, row) {
    await theirs(id, me.key); const st = await stateOf(id), [rec, files] = await shelf.whole(id); if (!rec || st.gone) return;
    if (st.key !== me.key || st.off) return set(rec.id, "off", st.off ? "" : $t("It belongs to another account that was open in this browser."));
    const stamp = await stampOf(rec, files), dirty = !st.rev || st.stamp !== stamp, still = async () => { const [now, all] = await shelf.whole(id); return !!now && await stampOf(now, all) === stamp; }; if (!row) return push(me, id, 0, st);
    if (row.gone) return dirty ? push(me, id, row.rev, st) : remove(id, still); // (changed here after it was deleted there: it stays)
    if (row.rev === st.rev) return dirty ? push(me, id, row.rev, st) : set(rec.id, "ok");
    if (!dirty) return pull(me, row, rec, st, still);
    const got = await read(me, row), { files: names, ...words } = got, here = files; let same = wordsOf(words) === wordsOf(rec) && here.size === Object.keys(names).length;
    if (same) for (const [n, b] of here) if (await sum(await b.arrayBuffer()) !== names[n]?.[0]) { same = false; break; }
    if (same) { await common(id, me.key, row.rev, stamp, names); return set(rec.id, "ok"); }
    set(rec.id, "ask"); asks.set(rec.id, { row: await head(me, row), here: rec.changed, title: rec.title });
  }
  const author = async () => { await account.ready; const who = account.me; return who && { who, key: await whose(who), vault: await passkey.vault(who) }; };
  const only = (f) => (navigator.locks ? navigator.locks.request("campfires-sync", f) : f()); // (one tab at a time)
  let last = 0, broken = ""; // when it last went well, and what is wrong with all of it
  async function round() {
    const me = await author(); if (!me) { how.clear(); asks.clear(); away = []; gone = []; room = null; return; }
    await page.flush(); const { drafts: rows, used, most } = await ask(me.who, { do: "drafts" }), there = new Map(rows.map((r) => [r.id, r])), known = await kept("readonly", (s) => s.getAll()), binned = new Set(); room = { used, most };
    for (const st of known) if (st.gone && st.key === me.key) { const row = there.get(st.id); if (row && !row.gone && row.rev === st.rev) Object.assign(row, await ask(me.who, { do: "bin", id: st.id, rev: st.rev }), { gone: Date.now() }); await forget(st.id); binned.add(st.id); }
    const here = await shelf.list(), ids = new Set(here.map((r) => r.id)); for (const id of [...how.keys()]) if (!ids.has(id)) { how.delete(id); asks.delete(id); }
    for (const rec of here) {
      if (binned.has(rec.id)) continue; try { await one(me, rec.id, there.get(rec.id)); } catch (e) { if (!e.status && e.offline || e.status === 401 || e.status === 429) throw e; if (e.status === 409) { set(rec.id, "wait"); soon(); } else set(rec.id, "bad", e.message || String(e)); }
      tell();
    }
    const now = new Set((await shelf.list()).map((r) => r.id)), rest = await Promise.all(rows.filter((r) => r.head && !now.has(r.id)).map((r) => head(me, r))), order = (a, b) => b.changed - a.changed;
    away = rest.filter((r) => !r.gone).sort(order); gone = rest.filter((r) => r.gone).sort((a, b) => b.gone - a.gone); last = Date.now();
  }
  let going = null, more = false;
  function sync() {
    if (going) { more = true; return going; } clearTimeout(timer); timer = first = 0;
    return going = (async () => { do { more = false; broken = ""; try { await only(round); } catch (e) { broken = e.message || String(e); for (const [id, h] of how) if (h === "ok") set(id, "wait"); } } while (more); })().finally(() => { going = null; tell(); });
  }
  let timer = 0, first = 0;
  const soon = () => { first ||= Date.now(); clearTimeout(timer); timer = setTimeout(sync, Math.max(0, Math.min(SOON, first + LATEST - Date.now()))); };
  // anything the author does with one story, one after another with the rest
  const act = async (f) => { while (going) await going; try { return await only(async () => { const me = await author(); if (!me) throw new Error($t("Log in first.")); return f(me); }); } finally { await sync(); } };
  const rowOf = async (me, id) => (await ask(me.who, { do: "drafts" })).drafts.find((r) => r.id === id);

  // the author's answer when a story was changed on two devices: "here", "there" or "both". rev: the other version they were shown
  const choose = (id, which, rev) => act(async (me) => {
    await page.flush(); const [rec, files] = await shelf.whole(id), row = await rowOf(me, id), st = await stateOf(id); if (!rec || !row || row.rev !== rev || row.gone) return; // (changed once more: the round after this asks again)
    if (which === "here") return push(me, id, rev, st);
    const stamp = await stampOf(rec, files), copy = which === "both" && crypto.randomUUID(); if (copy) await shelf.keep({ ...bodyOf(rec), id: copy, web: "", webTitle: "", webSha: "", aside: Date.now() }, files);
    let ok = false; try { ok = await pull(me, row, rec, st, async () => { const [now, all] = await shelf.whole(id); return !!now && await stampOf(now, all) === stamp; }); } finally { if (copy && !ok) await shelf.drop(copy); } // (it didn't work: they are asked again)
  });
  // a story that is only in the account, brought here
  const fetched = (id) => act(async (me) => { const none = async () => !await shelf.get(id); if (!await none()) return; const row = await rowOf(me, id); if (!row || row.gone) throw new Error($t("This story isn't in your account any more.")); await pull(me, row, null, null, none); });
  const turn = (id, on) => act(async (me) => { const st = await stateOf(id); if (on) { if (st && st.key === me.key) await put({ ...st, off: false }); else await forget(id); } else { await put({ ...(st && st.key === me.key ? st : { id, key: me.key }), off: true }); } });
  // deleted here: from the account too, unless it isn't synced or nobody is logged in. drop() takes it out of this browser, once it is marked: a round that is sending it then stops
  async function dropped(id, drop) {
    const me = account.me, key = me && await whose(me); let marked = false; await change(id, (s) => (marked = !!s && !s.off && s.key === key) && { ...s, gone: true }).catch(() => {});
    await drop(); others?.postMessage({ removed: id }); // (another tab that has it open closes it)
    if (!marked) await forget(id).catch(() => {}); how.delete(id); if (me) sync();
  }
  const doing = (what) => (id) => act(async (me) => { const row = await rowOf(me, id); if (row) await ask(me.who, { do: what, id, rev: row.rev }); });

  // Before a log out: which of this author's stories in this browser aren't in their account as they are here, and taking them all out of this browser
  async function mine() { const me = await author(), all = await shelf.list(), l = []; for (const r of all) { const st = await stateOf(r.id); if (!st || !me || st.key === me.key) l.push(r); } return l; }
  async function claim() { const me = await author(); if (me) for (const r of await mine()) await theirs(r.id, me.key); } // (what is kept in this browser is still theirs when somebody else logs in)
  async function clear() {
    clearTimeout(timer); while (going) await going; const ids = (await mine()).map((r) => r.id), all = async () => { for (const id of ids) { others?.postMessage({ removed: id }); if (page.open() === id) await page.removed(id); await shelf.drop(id); await forget(id); how.delete(id); } };
    await only(async () => { await all(); await new Promise((r) => setTimeout(r, 300)); for (const id of ids) await shelf.drop(id); }); // (what another tab was still saving)
  }

  // in the editor: begins, and goes on by itself
  function start(p) {
    page = { ...page, ...p }; account.on(() => { how.clear(); owned.clear(); tell(); sync(); });
    setInterval(() => { if (!document.hidden && account.me && Date.now() - last > OFTEN) sync(); }, 30000); addEventListener("online", () => sync());
    addEventListener("visibilitychange", () => { if (document.hidden ? first : Date.now() - last > 30000) sync(); });
  }
  const own = async (id) => { if (owned.has(id)) return; owned.add(id); try { await theirs(id, await whose(account.me)); } catch { owned.delete(id); } };
  const changed = (id) => { if (account.me) own(id); if (!account.me || how.get(id) === "off") return; if (how.get(id) !== "ask") set(id, "wait"); soon(); };
  return { start, sync, changed, choose, fetched, turn, dropped, bin: doing("bin"), back: doing("unbin"), burn: doing("burn"), mine, claim, clear, on: (f) => heard.push(f), of: (id) => (account.me ? how.get(id) || "wait" : "out"), why: (id) => why.get(id) || broken, asked: (id) => asks.get(id), get away() { return away; }, get gone() { return gone; }, get room() { return room; }, get broken() { return broken; } };
})();
