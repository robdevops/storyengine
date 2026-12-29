/* An author's key: a passkey (a fingerprint, a face, the screen lock) opens it, on every device that
   shares the passkey. The passkey gives a secret of its own (WebAuthn's prf), which never leaves the browser. The key is
   locked with that, and only the locked one is kept in the stories library (library/worker.js): nobody there can open it.
   The library takes no change without one of the key's passkeys, so nobody keeps the key itself.
   The keys of the author's Android apps are kept there too, each locked with the author's key, so whatever opens that,
   any of their passkeys, opens them as well.
   Another device, whose passkeys aren't shared with this one, gets the key by a link (lend, take): what locks it on its
   way is behind the link's #, which browsers send to nobody.
   What opens a key gives {text, who}. text is the key itself, for lend and for saving. who is the author as this browser can keep them
   while they are logged in (site/account.js): it signs, and opens the keys of their apps, but no script can read the key out of it.
   Needs apk.js and library.js. */
"use strict";
const passkey = (() => {
  const enc = new TextEncoder(), dec = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }), // (exactly what was locked, or nothing)
    subtle = crypto.subtle, random = (n) => crypto.getRandomValues(new Uint8Array(n));
  const base = (b) => { let s = ""; for (const x of b) s += String.fromCharCode(x); return btoa(s); }, unbase = (s) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));
  const can = !!(window.isSecureContext && window.PublicKeyCredential && navigator.credentials);
  const SALT = enc.encode("campfires: an author's key, v1"), LONG = 3e5, RSA = { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" };
  const NOT = $t("This device's passkeys can't lock a key: it needs a newer system or browser.");
  const said = (e) => (e.name === "NotAllowedError" ? new Error($t("The passkey wasn't used. Press the button once more.")) : e.name === "SecurityError" ? new Error($t("Passkeys don't work at this address.")) : e.name === "NotSupportedError" ? new Error(NOT) : e);
  const seedOf = (secret) => subtle.importKey("raw", secret, "HKDF", false, ["deriveBits", "deriveKey"]);
  // from a secret: the name a locked key is kept under, and what locks it. One doesn't tell the other
  async function parts(k, what = "passkey", which = "") {
    const of = (info) => ({ name: "HKDF", hash: "SHA-256", salt: new Uint8Array(32), info: enc.encode(info) });
    const id = new Uint8Array(await subtle.deriveBits(of(`campfires ${what}: name${which}`), k, 256));
    return { id: [...id].map((x) => x.toString(16).padStart(2, "0")).join(""), lock: await subtle.deriveKey(of(`campfires ${what}: lock`), k, { name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]) };
  }
  // The author. kept: {by (the passkey that let them in, which the library asks for), raw (what the browser calls that), spki, key, seed}, and what else a page keeps there
  const author = (kept) => ({ ...kept, sign: async (b) => new Uint8Array(await subtle.sign(RSA, kept.key, b)) });
  async function opened(text, by, raw, user) {
    const { secret } = apkbuild.readKey(text);
    return { text, who: author({ by, raw, user, spki: (await apkbuild.signer(text)).spki, key: await subtle.importKey("pkcs8", secret, RSA, false, ["sign"]), seed: await seedOf(secret) }) };
  }
  const secretOf = (c) => { const p = c.getClientExtensionResults().prf; return p && p.results && p.results.first; };
  // whether its maker keeps a passkey in the person's account, beyond this device (the backup state, in the authenticator's data)
  const synced = (data) => !!data && !!(new Uint8Array(data)[32] & 16);
  // only: that passkey. Without it the person picks one of theirs
  async function ask(only) {
    const c = await navigator.credentials.get({ publicKey: { challenge: random(32), timeout: LONG, userVerification: "required", allowCredentials: only ? [{ type: "public-key", id: only }] : [], extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
    const s = secretOf(c); if (!s) throw new Error(NOT); return { ...await parts(await seedOf(s)), raw: c.rawId, user: c.response?.userHandle, synced: synced(c.response?.authenticatorData) };
  }
  const shut = async (lock, text) => { const iv = random(12); return base(iv) + "." + base(new Uint8Array(await subtle.encrypt({ name: "AES-GCM", iv }, lock, enc.encode(text)))); };
  const open = async (lock, box) => { const [iv, b] = box.split(".").map(unbase); return dec.decode(await subtle.decrypt({ name: "AES-GCM", iv }, lock, b)); };
  const unshut = async (lock, box) => { const text = await open(lock, box); apkbuild.readKey(text); return text; };
  let half = null; // a passkey that was made, whose key didn't reach the library: the next press goes on with it
  // Locks a key with a new passkey and keeps it at the library. brought: the key, as take gave it. Without it a new
  // one is made, for a new author, who has no name yet. (The passkey comes first, as some browsers show one only right after a press)
  async function make(at, brought = null) {
    const name = brought ? brought.name : "campfires"; // (what the device lists the passkey under, until call)
    const text = brought && brought.text; if (half && half.text && half.text !== text && (text || half.brought)) half = null; // (a key that a link brought is never a new author's)
    if (!half) {
      const user = random(16), c = await navigator.credentials.create({ publicKey: { rp: { name: "campfires" }, user: { id: user, name, displayName: name }, challenge: random(32), timeout: LONG, pubKeyCredParams: [-7, -8, -257].map((alg) => ({ type: "public-key", alg })),
        authenticatorSelection: { residentKey: "required", requireResidentKey: true, userVerification: "required" }, extensions: { prf: { eval: { first: SALT } } } } }).catch((e) => { throw said(e); });
      const p = c.getClientExtensionResults().prf; if (!p || !(p.enabled || p.results)) throw new Error(`${NOT} ${$t("The passkey that was just made is of no use: delete it.")}`);
      half = { user, raw: c.rawId, secret: secretOf(c), synced: synced(c.response?.getAuthenticatorData?.()) };
    }
    const mine = half, { id, lock, synced: kept = mine.synced } = mine.secret ? await parts(await seedOf(mine.secret)) : await ask(mine.raw); // (some give the secret only when the passkey is used)
    mine.brought = !!text; mine.text = text || mine.text || await apkbuild.makeKey("author"); // (one that was made is the same at the next press)
    const it = await opened(mine.text, id, mine.raw, mine.user);
    await library.call(at, "author", { ...it.who, by: "" }, { do: "lock", id, box: await shut(lock, it.text), name: await shut((await parts(it.who.seed, "passkey name")).lock, device().padEnd(16)), synced: kept, ...(brought && { pass: brought.pass }) });
    half = null; return it;
  }
  // what a passkey is called in the list: the device it was made on, which the library can't read either. (All are
  // made equally long, as a locked text shows its length)
  function device() {
    const ua = navigator.userAgent; if (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1) return "iPad"; // (as iPads say)
    const l = { iPhone: "iPhone", iPad: "iPad", Android: "Android", CrOS: "Chromebook", Windows: "Windows", Macintosh: "Mac", Linux: "Linux" }; // (Android says Linux too)
    return l[Object.keys(l).find((k) => ua.includes(k))] || "";
  }
  // what the list calls a passkey, as its id is only for those who have it
  const mark = async (id) => [...new Uint8Array(await subtle.digest("SHA-256", enc.encode(id)))].map((x) => x.toString(16).padStart(2, "0")).join("");
  // The author's passkeys, the first one first: [{id, name, made, synced, here}]. here: the one this browser logged in with
  async function list(at, who) {
    const { passkeys } = await library.call(at, "author", who, { do: "passkeys" }), { lock } = await parts(who.seed, "passkey name"), used = await mark(who.by);
    return Promise.all(passkeys.map(async (p) => ({ ...p, name: p.name && (await open(lock, p.name).catch(() => "")).trim(), here: p.id === used })));
  }
  // Tells the device the author's name, which it then lists the passkey under. (Not every browser can)
  const call = (who, name) => { if (who.user && window.PublicKeyCredential?.signalCurrentUserDetails) PublicKeyCredential.signalCurrentUserDetails({ rpId: location.hostname, userId: web(new Uint8Array(who.user)), name, displayName: name }).catch(() => {}); };
  // id: as in the list
  const drop = (at, who, id) => library.call(at, "author", who, { do: "drop", id });
  const web = (b) => base(b).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  // Leaves the key at the library for another device of the author's, and gives the secret for the link to it.
  async function lend(at, { text, who }) {
    const secret = random(32), { id, lock } = await parts(await seedOf(secret), "device link"); await library.call(at, "author", who, { do: "lend", id, box: await shut(lock, text) }); return web(secret);
  }
  // What locks the stories in the author's editor, for their account (drafts.js). The same file always gives the same locked one, so that
  // it is sent once: what starts it is made of the file and a second key, which nobody else has. A text is locked anew each time
  async function vault(who) {
    const { lock } = await parts(who.seed, "draft"), sum = await subtle.deriveKey({ name: "HKDF", hash: "SHA-256", salt: new Uint8Array(32), info: enc.encode("campfires draft: file") }, who.seed, { name: "HMAC", hash: "SHA-256", length: 256 }, false, ["sign"]);
    return { shutText: (t) => shut(lock, t), openText: (b) => open(lock, b), open: async (b) => new Uint8Array(await subtle.decrypt({ name: "AES-GCM", iv: b.subarray(0, 12) }, lock, b.subarray(12))),
      shut: async (b) => { const iv = new Uint8Array(await subtle.sign("HMAC", sum, b)).slice(0, 12), x = new Uint8Array(await subtle.encrypt({ name: "AES-GCM", iv }, lock, b)), out = new Uint8Array(12 + x.length); out.set(iv); out.set(x, 12); return out; } };
  }
  const post = (url, x) => library.send(url, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(x) });
  // The key that such a link brings, and the pass that lets a new passkey in, for make: {text, pass, name}. It works once.
  async function take(at, secret) {
    const { id, lock } = await parts(await seedOf(unbase(secret.replace(/-/g, "+").replace(/_/g, "/"))), "device link"), { box, pass, name } = await post(`${at}/api/device`, { id });
    return { text: await unshut(lock, box), pass, name };
  }
  // The key that one of the author's passkeys opens. only: the one that let this author in
  async function use(at, only = null) {
    const { id, lock, raw, user, synced } = await ask(only && only.raw), { box } = await post(`${at}/api/passkey`, { id, synced });
    try { return await opened(await unshut(lock, box), id, raw, user); } catch (e) { throw new Error($t("The key that this passkey opens is damaged.")); }
  }
  // Keeps the key of an app beside the author's key, in place of the one kept for that app before.
  async function keep(at, who, text) {
    const { id, lock } = await parts(who.seed, "app key", " " + apkbuild.readKey(text).id);
    await library.call(at, "author", who, { do: "lock", app: true, id, box: await shut(lock, text) });
  }
  // The keys of the author's apps, the one kept last first.
  async function apps(at, who) {
    const { boxes } = await library.call(at, "author", who, { do: "apps" }), { lock } = await parts(who.seed, "app key"); return (await Promise.all(boxes.map((b) => unshut(lock, b).catch(() => null)))).filter(Boolean);
  }
  return { can, author, make, call, use, keep, apps, list, drop, lend, take, vault, device };
})();
