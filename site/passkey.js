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
  const enc = new TextEncoder(), dec = new TextDecoder(), subtle = crypto.subtle, random = (n) => crypto.getRandomValues(new Uint8Array(n));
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
  // only: the passkey that was just made. Without it the person picks one of theirs
  async function ask(only) {
    const c = await navigator.credentials.get({ publicKey: { challenge: random(32), timeout: LONG, userVerification: "required", allowCredentials: only ? [{ type: "public-key", id: only }] : [], extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
    const s = secretOf(c); if (!s) throw new Error(NOT); const p = await parts(s); last = { id: p.id, here: c.authenticatorAttachment !== "cross-platform" }; return p;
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
    if (!half || half.name !== name) {
      const c = await navigator.credentials.create({ publicKey: { rp: { name: "campfires" }, user: { id: random(16), name, displayName: name }, challenge: random(32), timeout: LONG, pubKeyCredParams: [-7, -8, -257].map((alg) => ({ type: "public-key", alg })),
        authenticatorSelection: { residentKey: "required", requireResidentKey: true, userVerification: "required" }, extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
      const p = c.getClientExtensionResults().prf; if (!p || !(p.enabled || p.results)) throw new Error(`${NOT} ${$t("The passkey that was just made is of no use: delete it.")}`);
      half = { name, raw: c.rawId, secret: secretOf(c), here: c.authenticatorAttachment !== "cross-platform" };
    }
    const mine = half, { id, lock } = mine.secret ? await parts(mine.secret) : await ask(mine.raw); // (some give the secret only when the passkey is used)
    const text = typeof key === "string" ? key : mine.text ||= await key(); // (one that was made is the same at the next press)
    await library.call(at, "author", text, { do: "lock", id, box: await shut(lock, text), name: await shut(await names(text), device().padEnd(16)) });
    half = null; last = { id, here: mine.here }; if (typeof key !== "string") unsaved(text, true); return text;
  }
  // what a passkey is called in the list: the device it was made on, which the library can't read either. (All are
  // made equally long, as a locked text shows its length)
  const names = async (author) => (await parts(apkbuild.readKey(author).secret, "passkey name")).lock;
  function device() {
    const ua = navigator.userAgent; if (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1) return "iPad"; // (as iPads say)
    const l = { iPhone: "iPhone", iPad: "iPad", Android: "Android", CrOS: "Chromebook", Windows: "Windows", Macintosh: "Mac", Linux: "Linux" }; // (Android says Linux too)
    return l[Object.keys(l).find((k) => ua.includes(k))] || "";
  }
  // The author's passkeys, the first one first: [{id, name, made, last}]. last: it opened the key just now
  async function list(at, author) {
    const { passkeys } = await library.call(at, "author", author, { do: "passkeys" }), lock = await names(author);
    return Promise.all(passkeys.map(async (p) => ({ ...p, name: p.name && (await open(lock, p.name).catch(() => "")).trim(), last: p.id === last.id })));
  }
  const drop = (at, author, id) => library.call(at, "author", author, { do: "drop", id });
  const web = (b) => base(b).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  // Leaves the key at the library for another device of the author's, and gives the secret for the link to it.
  async function lend(at, author) {
    const secret = random(32), { id, lock } = await parts(secret, "device link"); await library.call(at, "author", author, { do: "lend", id, box: await shut(lock, author) }); return web(secret);
  }
  // The key that such a link brings. It works once.
  async function take(at, secret) {
    const { id, lock } = await parts(unbase(secret.replace(/-/g, "+").replace(/_/g, "/")), "device link"), { box } = await library.send(`${at}/api/device`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id }) });
    return unshut(lock, box);
  }
  // The key that one of the author's passkeys opens.
  async function use(at) {
    const { id, lock } = await ask(), { box } = await library.send(`${at}/api/passkey`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id }) });
    try { return await unshut(lock, box); } catch (e) { throw new Error($t("The key that this passkey opens is damaged. Use your key file.")); }
  }
  // Keeps the key file of an app beside the author's key, in place of the one kept for that app before.
  async function keep(at, author, text) {
    const { id, lock } = await parts(apkbuild.readKey(author).secret, "app key", " " + apkbuild.readKey(text).id);
    await library.call(at, "author", author, { do: "lock", app: true, id, box: await shut(lock, text) });
  }
  // The key files of the author's apps, the one kept last first.
  async function apps(at, author) {
    const { boxes } = await library.call(at, "author", author, { do: "apps" }), { lock } = await parts(apkbuild.readKey(author).secret, "app key");
    return (await Promise.all(boxes.map((b) => unshut(lock, b).catch(() => null)))).filter(Boolean);
  }
  return { can, unsaved, make, use, keep, apps, list, drop, lend, take, get last() { return last; } };
})();
