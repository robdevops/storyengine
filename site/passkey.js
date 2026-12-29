/* An author's key without its file: a passkey (a fingerprint, a face, the screen lock) opens it, on every device that
   shares the passkey. The passkey gives a secret of its own (WebAuthn's prf), which never leaves the browser. The key is
   locked with that, and only the locked one is kept in the stories library (library/worker.js): nobody there can open it.
   The keys of the author's Android apps are kept there too, each locked with the author's key, so whatever opens that,
   any of their passkeys or its file, opens them as well.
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
  let last = { id: "", here: true, key: "" }; // the passkey that opened or locked a key last, and that key. here: this device's own one, not that of a phone beside it
  // what gives a new passkey the rank of an older one: the passkey (by) that opened this key here, or the pass of the link that brought it.
  // It stays when a request fails, so that the next press has it as well
  let came = { key: "", by: "", pass: "" }; const opens = (key) => { last.key = key; came = { key, by: last.id, pass: "" }; return key; };
  // only: the passkey that was just made. Without it the person picks one of theirs
  async function ask(only) {
    const c = await navigator.credentials.get({ publicKey: { challenge: random(32), timeout: LONG, userVerification: "required", allowCredentials: only ? [{ type: "public-key", id: only }] : [], extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
    const s = secretOf(c); if (!s) throw new Error(NOT); const p = await parts(s); last = { id: p.id, here: c.authenticatorAttachment !== "cross-platform", key: "" }; return p;
  }
  const shut = async (lock, text) => { const iv = random(12); return base(iv) + "." + base(new Uint8Array(await subtle.encrypt({ name: "AES-GCM", iv }, lock, enc.encode(text)))); };
  const open = async (lock, box) => { const [iv, b] = box.split(".").map(unbase); return dec.decode(await subtle.decrypt({ name: "AES-GCM", iv }, lock, b)); };
  const unshut = async (lock, box) => { const text = await open(lock, box); apkbuild.readKey(text); return text; };
  // is this the key made last in this browser, whose file nobody has saved yet? yes: notes that it is, or no longer
  let noted = null; const NOTE = "campfires-unsaved";
  function unsaved(text, yes) {
    const { id } = apkbuild.readKey(text); let was = noted; try { was ??= localStorage.getItem(NOTE); } catch (e) { /* (then this page alone knows) */ }
    if (yes === undefined || !yes && was !== id) return was === id;
    noted = yes ? id : ""; try { localStorage.setItem(NOTE, noted); } catch (e) { /* as above */ } return yes;
  }
  let half = null; // a passkey that was made, whose key didn't reach the library: the next press goes on with it
  // Locks a key with a new passkey and keeps it at the library. key: the key file's text, or what makes one. Gives the text.
  // (the passkey comes first, as some browsers show one only right after a press)
  async function make(at, name, key) {
    const { by, pass } = came.key && came.key === key ? came : {};
    if (!half || half.name !== name) {
      const c = await navigator.credentials.create({ publicKey: { rp: { name: "campfires" }, user: { id: random(16), name, displayName: name }, challenge: random(32), timeout: LONG, pubKeyCredParams: [-7, -8, -257].map((alg) => ({ type: "public-key", alg })),
        authenticatorSelection: { residentKey: "required", requireResidentKey: true, userVerification: "required" }, extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
      const p = c.getClientExtensionResults().prf; if (!p || !(p.enabled || p.results)) throw new Error(`${NOT} ${$t("The passkey that was just made is of no use: delete it.")}`);
      half = { name, raw: c.rawId, secret: secretOf(c), here: c.authenticatorAttachment !== "cross-platform" };
    }
    const mine = half, { id, lock } = mine.secret ? await parts(mine.secret) : await ask(mine.raw); // (some give the secret only when the passkey is used)
    const text = typeof key === "string" ? key : mine.text ||= await key(); // (one that was made is the same at the next press)
    await library.call(at, "author", text, { do: "lock", id, box: await shut(lock, text), name: await shut(await names(text), device().padEnd(16)), ...(by && { by }), ...(pass && { pass }) });
    half = null; last = { id, here: mine.here, key: "" }; opens(text); if (typeof key !== "string") unsaved(text, true); return text;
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
  // The author's passkeys, the first one first: [{id, name, made, behind, last}]. behind: added with the key alone; last: it opened the key just now
  async function list(at, author) {
    const { passkeys } = await library.call(at, "author", author, { do: "passkeys" }), lock = await names(author), used = await mark(last.id);
    return Promise.all(passkeys.map(async (p) => ({ ...p, name: p.name && (await open(lock, p.name).catch(() => "")).trim(), last: p.id === used })));
  }
  // the passkey that a request names, as a copy of the key alone could be anyone's: the one that opened it, or it is asked for
  const own = async (author) => (last.key === author ? last.id : (await ask()).id), by = (author) => (came.key === author ? came.by : "");
  // id: as in the list
  async function drop(at, author, id, how = "drop") {
    const by = await own(author); last.key = ""; // (refused, or gone itself, it is asked for anew)
    await library.call(at, "author", author, { do: how, id, by }); if (await mark(by) !== id) opens(author); else if (came.by === by) came.key = "";
  }
  // A new key in place of the author's, locked with the passkey that is asked for: their stories go over to it, and the old one
  // and the other passkeys open nothing any more. The keys of their apps are locked with it anew. Gives its text.
  async function replace(at, author) {
    const { id, lock } = await ask(), was = await list(at, author), all = await boxes(at, author), text = await apkbuild.makeKey(apkbuild.readKey(author).name), { secret } = apkbuild.readKey(text);
    const own = await Promise.all([...new Map((await opened(author, all)).reverse().map((t) => [apkbuild.readKey(t).id, t])).values()].reverse().map(async (t) => { // (each app's once: whoever has the key could have put it there twice)
       const p = await parts(secret, "app key", " " + apkbuild.readKey(t).id); return { id: p.id, box: await shut(p.lock, t) };
    }));
    const fit = own.filter((x) => x.box.length <= 1e4); // (the library's limit for one. An app's key takes half of it: a longer one was put there to stop this)
    const name = (was.find((p) => p.last) || { name: device() }).name; // (where it was made, a different device at times)
    unsaved(text, true); // (before it goes: the answer can get lost on its way)
    await library.call(at, "author", author, { do: "replace", id, box: await shut(lock, text), name: await shut(await names(text), name.padEnd(16)), apps: fit, had: all.length, next: await library.fingerprint(text) }, {}, text);
    return opens(text);
  }
  const web = (b) => base(b).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  // Leaves the key at the library for another device of the author's, and gives the secret for the link to it.
  async function lend(at, author) {
    const by = await own(author); last.key = ""; // (refused, it is asked for anew)
    const secret = random(32), { id, lock } = await parts(secret, "device link"); await library.call(at, "author", author, { do: "lend", id, by, box: await shut(lock, author) }); opens(author); return web(secret);
  }
  // The key that such a link brings. It works once.
  async function take(at, secret) {
    const { id, lock } = await parts(unbase(secret.replace(/-/g, "+").replace(/_/g, "/")), "device link"), { box, pass } = await library.send(`${at}/api/device`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id }) });
    const key = await unshut(lock, box); came = { key, by: "", pass }; return key;
  }
  // The key that one of the author's passkeys opens.
  async function use(at) {
    const { id, lock } = await ask(), { box } = await library.send(`${at}/api/passkey`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id }) });
    try { return opens(await unshut(lock, box)); } catch (e) { throw new Error($t("The key that this passkey opens is damaged. Use your key file.")); }
  }
  // Keeps the key file of an app beside the author's key, in place of the one kept for that app before.
  async function keep(at, author, text) {
    const { id, lock } = await parts(apkbuild.readKey(author).secret, "app key", " " + apkbuild.readKey(text).id);
    await library.call(at, "author", author, { do: "lock", app: true, id, box: await shut(lock, text) });
  }
  // The key files of the author's apps, the one kept last first.
  async function apps(at, author) {
    return opened(author, await boxes(at, author));
  }
  const boxes = async (at, author) => (await library.call(at, "author", author, { do: "apps" })).boxes;
  async function opened(author, all) { const { lock } = await parts(apkbuild.readKey(author).secret, "app key"); return (await Promise.all(all.map((b) => unshut(lock, b).catch(() => null)))).filter(Boolean); }
  return { can, unsaved, make, use, keep, apps, list, drop, by, replace, lend, take, get last() { return last; } };
})();
