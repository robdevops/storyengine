/* Talks to the stories library (library/worker.js) with an author's key, which a passkey opens. The key stays in the browser: only its
   public half and signatures are sent. Needs apk.js. */
"use strict";
if (typeof $t === "undefined") require("./apk.js"); // (in Node: it says them in English)
const library = (() => {
  // what a story can be: it has one of these, and any tags its author likes. "adult" ones are always unlisted. They are kept
  // and sent in English in small letters, and name() has them in the page's language
  const GENRES = [$n("Action"), $n("Adventure"), $n("Comedy"), $n("Crime"), $n("Drama"), $n("Education"), $n("Family"), $n("Fan fiction"), $n("Fantasy"), $n("Horror"), $n("Isekai"), $n("Mystery"), $n("Romance"), $n("School life"), $n("Science fiction"), $n("Slice of life"), $n("Supernatural"), $n("Thriller"), $n("War"), $n("Adult")].map((g) => g.toLowerCase());
  // tags offered while one is typed: the genres, and these
  const TAGS = [...GENRES.filter((g) => g !== "adult"), ...[$n("Boys' love"), $n("Dystopian"), $n("Girls' love"), $n("Historical"), $n("Martial arts"), $n("Romance fantasy"), $n("Sports"), $n("Western")].map((t) => t.toLowerCase())].sort();
  const name = (genre) => genre && $t(genre[0].toUpperCase() + genre.slice(1));
  const tag = (t) => (LANG !== "en" && TAGS.includes(t) ? name(t) : t); // (one of the author's own is shown as it is)
  const enc = new TextEncoder(), base = (b) => { let s = ""; for (let at = 0; at < b.length; at += 8192) s += String.fromCharCode(...b.subarray(at, at + 8192)); return btoa(s); };
  const sha = async (b) => [...new Uint8Array(await crypto.subtle.digest("SHA-256", b))].map((x) => x.toString(16).padStart(2, "0")).join("");
  // (what the library refuses with comes as text and fill, and in English as error)
  async function send(url, how) {
    let r, x;
    try { r = await fetch(url, how); x = await r.json(); } catch (e) { throw new Error($t("The stories library can't be reached. Check your connection, then press the button once more.")); }
    if (!r.ok) throw Object.assign(new Error(x.error ? $t(x.text || x.error, x.fill) : $t("The stories library had a problem. Wait a little and repeat it.")), { status: r.status });
    return x;
  }
  // at: the library's address; path: "publish", "author" or "admin"; m: what is signed; more: what goes beside it; next: a second key, which signs it too.
  // The library wants to know the passkey that opened the key as well (by): a copy of the key alone changes nothing
  async function call(at, path, keyFile, m, more = {}, next = "") {
    if (m.do === "delete") forget(m.id);
    const key = await apkbuild.signer(keyFile), by = typeof passkey === "undefined" ? "" : passkey.by(keyFile), text = JSON.stringify({ ...(by && { by }), ...m, to: new URL(at).host, at: Date.now() });
    if (next) { const k = await apkbuild.signer(next); more = { ...more, next: base(k.spki), nextSign: base(await k.sign(enc.encode(text))) }; }
    return send(`${at}/api/${path}`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ ...more, m: text, key: base(key.spki), sign: base(await key.sign(enc.encode(text))) }) });
  }
  // sent: the new stories whose upload has had no answer. They can be out all the same, so sending one once more is an update of it
  const sent = new Map(), forget = (id) => { for (const [k, x] of sent) if (x === id) sent.delete(k); };
  // story: {id (of an update), title, author, about, genre, tags: [], unlisted, support: [{label, to}], langs, files: [{name, data}], cover (a JPEG)}. With an Android
  // app of it, zip and app as apkbuild.build gave them, in place of files.
  async function publish(at, keyFile, { files, zip = apkbuild.pack(files), cover, id, ...said }, more = {}) {
    const sum = await sha(zip), same = id ? "" : JSON.stringify([at, keyFile, said.title]);
    const ask = async (id) => call(at, "publish", keyFile, { do: "publish", ...said, ...(id && { id }), sha: sum, size: zip.length, ...(cover && { cover: await sha(cover) }) }, { ...more, ...(cover && { cover: base(cover) }) });
    const last = sent.get(same), r = await ask(id || last).catch((e) => { if (!last || e.status !== 403) throw e; forget(last); return ask(); }); // (it was deleted meanwhile: a new one)
    if (same) sent.set(same, r.id);
    const out = await send(`${at}/api/upload/${r.id}?sha=${sum}`, { method: "PUT", body: zip });
    forget(r.id); return { ...out, sha: sum };
  }
  // how a story that is out is shown, changed without sending the story again: {id, title, author, about, genre, tags, unlisted, support, cover}
  const edit = async (at, keyFile, { cover, ...said }) => call(at, "author", keyFile, { do: "edit", ...said, ...(cover && { cover: await sha(cover) }) }, cover ? { cover: base(cover) } : {});
  // what a page's fields say, and the languages of the story's files (a story_LANG.twee says its own)
  const FILE = /_([a-z]{2,3}(?:-[a-z0-9]+)?)\.\w+$/i, tagsOf = (text) => text.split(/[,、，]/), langsOf = (files) => files.map((f) => (FILE.exec(f) || [])[1]).filter(Boolean);
  // where the author takes donations: a link or a wallet with its label, up to GIFTS of them, and
  // filling them again for an update. was: as JSON, a list, or the only one
  const GIFTS = 5, giftRows = ($) => [...$("gifts").querySelectorAll(".gift")];
  const gifts = ($) => giftRows($).map((row) => { const [to, label] = row.querySelectorAll("input"); return { label: label.value.trim(), to: to.value.trim() }; }).filter((x) => x.to || x.label);
  let giftId = 1;
  function addGift($) {
    const row = giftRows($)[0].cloneNode(true), off = document.createElement("button"), more = $("moreGifts"); giftId++;
    for (const e of row.querySelectorAll("label")) e.htmlFor += giftId;
    for (const e of row.querySelectorAll("input")) { e.id += giftId; e.value = ""; }
    off.type = "button"; off.className = "words"; off.textContent = $t("Remove"); off.setAttribute("aria-describedby", row.querySelector("input").id);
    off.addEventListener("click", () => { row.remove(); more.hidden = false; more.focus(); more.dispatchEvent(new Event("input", { bubbles: true })); }); // (as if typed: the page looks again)
    row.append(off); more.before(row); more.hidden = giftRows($).length >= GIFTS; return row;
  }
  const giftHelp = ($) => $("moreGifts").addEventListener("click", () => addGift($).querySelector("input").focus());
  const setGifts = ($, was) => {
    const all = was ? [].concat(JSON.parse(was)) : []; for (const row of giftRows($).slice(1)) row.remove(); $("moreGifts").hidden = false;
    for (let i = 0; i < Math.max(all.length, 1); i++) { const [to, label] = (i ? addGift($) : giftRows($)[0]).querySelectorAll("input"), x = all[i] || {}; to.value = x.to || ""; label.value = x.label || ""; }
    $("gifts").open = !!all.length;
  };
  // all that a page's fields say of how it is shown, and filling them with what a story has
  const said = ($) => ({ title: $("title").value.trim(), author: $("author").value.trim(), about: $("about").value.trim(), genre: $("genre").value, tags: tagsOf($("tags").value), unlisted: $("unlisted").checked || $("genre").value === "adult", support: gifts($) });
  // a story for adults is always unlisted: its box is ticked for it, and as it was before under another genre
  function grown($) {
    const box = $("unlisted"), is = $("genre").value === "adult"; if (is && !box.disabled) box.dataset.was = box.checked ? "yes" : ""; else if (!is && box.disabled) box.checked = !!box.dataset.was;
    if (is) box.checked = true; box.disabled = is; $("grown").hidden = !is;
  }
  const listed = ($) => { $("unlisted").disabled = $("unlisted").checked = false; }; // (as for a new story)
  const fill = ($, s) => { $("unlisted").disabled = false; for (const k of ["title", "about", "author", "genre"]) $(k).value = s[k]; $("tags").value = s.tags.split(",").join(", "); $("unlisted").checked = !!s.unlisted; setGifts($, s.support); };
  // where readers find it, once it is out
  const found = (r) => r.hidden ? $t("It is taken down for now: its link works once the site's owner has looked at it.") : r.unlisted ? $t("It is unlisted: only people with the link can find it.") : r.listed ? $t("It is in the list of stories too.") : $t("It joins the list of stories here once it has been looked at.");
  // buttons under the tags for those that the last word so far can become, in English or in the page's language. The English one is put in
  function tagHelp($) {
    const box = $("tags"), hints = $("tagHints"), flat = (t) => t.toLowerCase().replace(/['’#]/g, "").trim();
    const look = () => {
      const all = box.value.split(/[,、，]/), now = flat(all.at(-1)), has = all.slice(0, -1).map(flat);
      const fit = now && has.length < 10 ? TAGS.filter((t) => { const f = flat(t); return f !== now && !has.includes(f) && [f, flat(tag(t))].some((f) => f.split(" ").some((w, i, l) => l.slice(i).join(" ").startsWith(now))); }).slice(0, 6) : [];
      hints.hidden = !fit.length; hints.replaceChildren(...fit.map((t) => { const b = document.createElement("button"); b.type = "button"; b.textContent = tag(t);
        b.addEventListener("pointerdown", (e) => e.preventDefault()); // (the keyboard stays open)
        b.addEventListener("click", () => { box.value = [...all.slice(0, -1).map((x) => x.trim()), t, ""].join(", "); box.focus(); box.dispatchEvent(new Event("input", { bubbles: true })); }); return b; }));
    };
    box.addEventListener("input", look);
  }
  const fillGenres = (select) => { for (const g of GENRES) select.append(new Option(g === "adult" ? $t("Adult (unlisted)") : name(g), g)); };
  const fingerprint = async (keyFile) => sha((await apkbuild.signer(keyFile)).spki);
  return { send, call, publish, edit, fingerprint, GENRES, name, tag, langsOf, said, fill, gifts, setGifts, giftHelp, found, fillGenres, tagHelp, grown, listed };
})();
if (typeof module !== "undefined") module.exports = library; // (for the test)
