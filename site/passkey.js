/* An author's key: a passkey (a fingerprint, a face, the screen lock) opens it, on every device that
   shares the passkey. The passkey gives a secret of its own (WebAuthn's prf), which never leaves the browser. The key is
   locked with that, and only the locked one is kept in the stories library (library/worker.js): nobody there can open it.
   The library takes no change without one of the key's passkeys, so nobody keeps the key itself.
   The keys of the author's Android apps are kept there too, each locked with the author's key, so whatever opens that,
   any of their passkeys, opens them as well.
   Another device, whose passkeys aren't shared with this one, gets the key by a link (lend, take): what locks it on its
   way is behind the link's #, which browsers send to nobody.
   Needs apk.js and library.js. */
"use strict";
const passkey = (() => {
  const enc = new TextEncoder(), dec = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }), // (exactly what was locked, or nothing)
    subtle = crypto.subtle, random = (n) => crypto.getRandomValues(new Uint8Array(n));
  const base = (b) => { let s = ""; for (const x of b) s += String.fromCharCode(x); return btoa(s); }, unbase = (s) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));
  const can = !!(window.isSecureContext && window.PublicKeyCredential && navigator.credentials);
  const SALT = enc.encode("campfires: an author's key, v1"), LONG = 3e5;
  const NOT = $t("This device's passkeys can't lock a key: it needs a newer system or browser.");
  const said = (e) => (e.name === "NotAllowedError" ? new Error($t("The passkey wasn't used. Press the button once more.")) : e.name === "SecurityError" ? new Error($t("Passkeys don't work at this address.")) : e.name === "NotSupportedError" ? new Error(NOT) : e);
  // from a secret: the name a locked key is kept under, and what locks it. One doesn't tell the other
  async function parts(secret, what = "passkey", which = "") {
    const k = await subtle.importKey("raw", secret, "HKDF", false, ["deriveBits", "deriveKey"]), of = (info) => ({ name: "HKDF", hash: "SHA-256", salt: new Uint8Array(32), info: enc.encode(info) });
    const id = new Uint8Array(await subtle.deriveBits(of(`campfires ${what}: name${which}`), k, 256));
    return { id: [...id].map((x) => x.toString(16).padStart(2, "0")).join(""), lock: await subtle.deriveKey(of(`campfires ${what}: lock`), k, { name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]) };
  }
  const secretOf = (c) => { const p = c.getClientExtensionResults().prf; return p && p.results && p.results.first; };
  let last = { id: "", here: true }; // the passkey that opened or locked a key last. here: this device's own one, not that of a phone beside it
  // of each key that was opened here: the passkey that opened it (by), which the library asks for, and the pass of the link that brought it, which lets
  // a new passkey in. They stay when a request fails, so that the next press has them as well
  const came = new Map(), opens = (key) => { came.set(key, { by: last.id }); return key; };
  // what the author is called: as they changed it since, which the library says, or else as in the key
  const called = new Map(), name = (key, now) => { if (now) called.set(key, now); return called.get(key) || apkbuild.readKey(key).name; }; // (now: what the library has just said)
  async function rename(at, key, to) { const r = await library.call(at, "author", key, { do: "rename", name: to }); called.set(key, r.name); return r.name; }
  // whether its maker keeps a passkey in the person's account, beyond this device (the backup state, in the authenticator's data)
  const synced = (data) => !!data && !!(new Uint8Array(data)[32] & 16);
  // only: the passkey that was just made. Without it the person picks one of theirs
  async function ask(only) {
    const c = await navigator.credentials.get({ publicKey: { challenge: random(32), timeout: LONG, userVerification: "required", allowCredentials: only ? [{ type: "public-key", id: only }] : [], extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
    const s = secretOf(c); if (!s) throw new Error(NOT); const p = await parts(s); last = { id: p.id, here: c.authenticatorAttachment !== "cross-platform" }; return { ...p, synced: synced(c.response?.authenticatorData) };
  }
  const shut = async (lock, text) => { const iv = random(12); return base(iv) + "." + base(new Uint8Array(await subtle.encrypt({ name: "AES-GCM", iv }, lock, enc.encode(text)))); };
  const open = async (lock, box) => { const [iv, b] = box.split(".").map(unbase); return dec.decode(await subtle.decrypt({ name: "AES-GCM", iv }, lock, b)); };
  const unshut = async (lock, box) => { const text = await open(lock, box); apkbuild.readKey(text); return text; };
  let half = null; // a passkey that was made, whose key didn't reach the library: the next press goes on with it
  // Locks a key with a new passkey and keeps it at the library. key: its text, or what makes one. Gives the text.
  // (the passkey comes first, as some browsers show one only right after a press)
  async function make(at, name, key) {
    const { by, pass } = came.get(key) || {};
    if (!half || half.name !== name) {
      const c = await navigator.credentials.create({ publicKey: { rp: { name: "campfires" }, user: { id: random(16), name, displayName: name }, challenge: random(32), timeout: LONG, pubKeyCredParams: [-7, -8, -257].map((alg) => ({ type: "public-key", alg })),
        authenticatorSelection: { residentKey: "required", requireResidentKey: true, userVerification: "required" }, extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
      const p = c.getClientExtensionResults().prf; if (!p || !(p.enabled || p.results)) throw new Error(`${NOT} ${$t("The passkey that was just made is of no use: delete it.")}`);
      half = { name, raw: c.rawId, secret: secretOf(c), here: c.authenticatorAttachment !== "cross-platform", synced: synced(c.response?.getAuthenticatorData?.()) };
    }
    const mine = half, { id, lock, synced: kept = mine.synced } = mine.secret ? await parts(mine.secret) : await ask(mine.raw); // (some give the secret only when the passkey is used)
    const text = typeof key === "string" ? key : mine.text ||= await key(); // (one that was made is the same at the next press)
    await library.call(at, "author", text, { do: "lock", id, box: await shut(lock, text), name: await shut(await names(text), device().padEnd(16)), synced: kept, ...(pass ? { pass } : by && { by }) });
    half = null; last = { id, here: mine.here }; return opens(text);
  }
  // what a passkey is called in the list: the device it was made on, which the library can't read either. (All are
  // made equally long, as a locked text shows its length)
  const names = async (author) => (await parts(apkbuild.readKey(author).secret, "passkey name")).lock;
  function device() {
    const ua = navigator.userAgent; if (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1) return "iPad"; // (as iPads say)
    const l = { iPhone: "iPhone", iPad: "iPad", Android: "Android", CrOS: "Chromebook", Windows: "Windows", Macintosh: "Mac", Linux: "Linux" }; // (Android says Linux too)
    return l[Object.keys(l).find((k) => ua.includes(k))] || "";
  }
  // what the list calls a passkey, as its id is only for those who have it
  const mark = async (id) => [...new Uint8Array(await subtle.digest("SHA-256", enc.encode(id)))].map((x) => x.toString(16).padStart(2, "0")).join("");
  // The author's passkeys, the first one first: [{id, name, made, synced, last}]. last: it opened the key just now
  async function list(at, author) {
    const { passkeys, name: now } = await library.call(at, "author", author, { do: "passkeys" }), lock = await names(author), used = await mark(last.id); name(author, now);
    return Promise.all(passkeys.map(async (p) => ({ ...p, name: p.name && (await open(lock, p.name).catch(() => "")).trim(), last: p.id === used })));
  }
  // the passkey that opened this key here, which every request names (library.call), as a copy of the key alone could be anyone's
  const by = (author) => came.get(author)?.by || "";
  // id: as in the list
  const drop = (at, author, id) => library.call(at, "author", author, { do: "drop", id });
  // A new key in place of the author's, locked with the passkey that is asked for: their stories go over to it, and the old one
  // and the other passkeys open nothing any more. The keys of their apps are locked with it anew. Gives its text.
  async function replace(at, author) {
    const { id, lock } = await ask(), was = await list(at, author), all = await boxes(at, author), /* (its name now, as the list came with it) */ text = await apkbuild.makeKey(name(author)), { secret } = apkbuild.readKey(text);
    const own = await Promise.all([...new Map((await opened(author, all)).reverse().map((t) => [apkbuild.readKey(t).id, t])).values()].reverse().map(async (t) => { // (each app's once: whoever has the key could have put it there twice)
       const p = await parts(secret, "app key", " " + apkbuild.readKey(t).id); return { id: p.id, box: await shut(p.lock, t) };
    }));
    const fit = own.filter((x) => x.box.length <= 1e4); // (the library's limit for one. An app's key takes half of it: a longer one was put there to stop this)
    const where = (was.find((p) => p.last) || { name: device() }).name; // (where it was made, a different device at times)
    await library.call(at, "author", author, { do: "replace", id, by: id, box: await shut(lock, text), name: await shut(await names(text), where.padEnd(16)), apps: fit, had: all.length, next: await library.fingerprint(text) }, {}, text);
    return opens(text);
  }
  const web = (b) => base(b).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  // Leaves the key at the library for another device of the author's, and gives the secret for the link to it.
  async function lend(at, author) {
    const secret = random(32), { id, lock } = await parts(secret, "device link"); await library.call(at, "author", author, { do: "lend", id, box: await shut(lock, author) }); return web(secret);
  }
  // The key that such a link brings. It works once.
  async function take(at, secret) {
    const { id, lock } = await parts(unbase(secret.replace(/-/g, "+").replace(/_/g, "/")), "device link"), { box, pass, name } = await library.send(`${at}/api/device`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id }) });
    const key = await unshut(lock, box); came.set(key, { ...came.get(key), pass }); called.set(key, name); return key; // (open here already, it keeps its passkey)
  }
  // The key that one of the author's passkeys opens.
  async function use(at) {
    const { id, lock, synced } = await ask(), { box, name } = await library.send(`${at}/api/passkey`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id, synced }) });
    try { const key = opens(await unshut(lock, box)); called.set(key, name); return key; } catch (e) { throw new Error($t("The key that this passkey opens is damaged.")); }
  }
  // Keeps the key of an app beside the author's key, in place of the one kept for that app before.
  async function keep(at, author, text) {
    const { id, lock } = await parts(apkbuild.readKey(author).secret, "app key", " " + apkbuild.readKey(text).id);
    await library.call(at, "author", author, { do: "lock", app: true, id, box: await shut(lock, text) });
  }
  // The keys of the author's apps, the one kept last first.
  async function apps(at, author) {
    return opened(author, await boxes(at, author));
  }
  const boxes = async (at, author) => (await library.call(at, "author", author, { do: "apps" })).boxes;
  async function opened(author, all) { const { lock } = await parts(apkbuild.readKey(author).secret, "app key"); return (await Promise.all(all.map((b) => unshut(lock, b).catch(() => null)))).filter(Boolean); }
  return { can, name, rename, make, use, keep, apps, list, drop, by, replace, lend, take, get last() { return last; } };
})();
