/* Talks to the stories library (library/worker.js) for an author who is logged in (site/account.js). Their key stays in the browser: only
   its public half and signatures are sent. Needs apk.js. */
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
  async function send(url, how, raw = false) {
    let r, x;
    try { r = await fetch(url, how); x = raw && r.ok ? new Uint8Array(await r.arrayBuffer()) : await r.json(); } catch (e) { throw Object.assign(new Error($t("The stories library can't be reached. Check your connection, then press the button once more.")), { offline: true }); }
    if (!r.ok) throw Object.assign(new Error(x.error ? $t(x.text || x.error, x.fill) : $t("The stories library had a problem. Wait a little and repeat it.")), { status: r.status });
    return x;
  }
  // at: the library's address; path: "publish", "author" or "admin"; who: the author (passkey.js), or the owner's key file; m: what is signed; more: what goes beside it.
  // The library wants to know the passkey that let them in as well (by): a copy of the key alone changes nothing
  async function call(at, path, who, m, more = {}, raw = false) {
    if (m.do === "delete") forget(m.id);
    const { sign, spki, by } = typeof who === "string" ? await apkbuild.signer(who) : who, text = JSON.stringify({ ...(by && { by }), ...m, to: new URL(at).host, at: Date.now() });
    return send(`${at}/api/${path}`, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ ...more, m: text, key: base(spki), sign: base(await sign(enc.encode(text))) }) }, raw)
      .catch((e) => { if (e.status === 401 && typeof account !== "undefined") account.lost(who, e.message); throw e; });
  }
  // a locked file of a draft (drafts.js), brought and fetched
  const putBit = (at, key, name, data) => send(`${at}/api/draft/${key}/${name}`, { method: "PUT", body: data });
  const getBit = (at, who, name) => call(at, "draft", who, { do: "bit", name }, {}, true);
  // sent: the new stories whose upload has had no answer. They can be out all the same, so sending one once more is an update of it
  const sent = new Map(), forget = (id) => { for (const [k, x] of sent) if (x === id) sent.delete(k); };
  // story: {id (of an update), title, author, about, genre, tags: [], unlisted, support (false: without its author's donation links), langs, files: [{name, data}], cover (a JPEG)}. With an Android
  // app of it, zip and app as apkbuild.build gave them, in place of files.
  async function publish(at, who, { files, zip = apkbuild.pack(files), cover, id, ...said }, more = {}) {
    const sum = await sha(zip), same = id ? "" : JSON.stringify([at, base(who.spki), said.title]);
    const ask = async (id) => call(at, "publish", who, { do: "publish", ...said, ...(id && { id }), sha: sum, size: zip.length, ...(cover && { cover: await sha(cover) }) }, { ...more, ...(cover && { cover: base(cover) }) });
    const last = sent.get(same), r = await ask(id || last).catch((e) => { if (!last || e.status !== 403) throw e; forget(last); return ask(); }); // (it was deleted meanwhile: a new one)
    if (same) sent.set(same, r.id);
    const out = await send(`${at}/api/upload/${r.id}?sha=${sum}`, { method: "PUT", body: zip });
    forget(r.id); return { ...out, sha: sum };
  }
  // how a story that is out is shown, changed without sending the story again: {id, title, author, about, genre, tags, unlisted, support, cover}
  const edit = async (at, who, { cover, ...said }) => call(at, "author", who, { do: "edit", ...said, ...(cover && { cover: await sha(cover) }) }, cover ? { cover: base(cover) } : {});
  // what a page's fields say, and the languages of the story's files (a story_LANG.twee says its own)
  const FILE = /_([a-z]{2,3}(?:-[a-z0-9]+)?)\.\w+$/i, tagsOf = (text) => text.split(/[,、，]/), langsOf = (files) => files.map((f) => { const [, l = ""] = FILE.exec(f) || []; return /^cn$/i.test(l) ? "zh" : l && languageName(l) !== l ? l : ""; }); // ("": the name doesn't say)
  // the field for the language a story is written in. l: a story's languages, that one first; it has others only through its translations
  const languages = () => WRITTEN.map((l) => [languageName(l), l]).sort((a, b) => a[0].localeCompare(b[0], LANG)), fillLangs = (select, l = languages()) => { for (const x of l) select.append(new Option(...x)); };
  const setLang = ($, l) => { const box = $("lang"); if (l && ![...box.options].some((o) => o.value === l)) box.append(new Option(languageName(l), l)); box.value = l || ""; };
  const newLang = (rec) => { const [now, was] = langsOf([rec?.file || "", rec?.webFile || ""]); return rec?.webFile && now !== was ? now : ""; }; // (changed in the editor since it was published)
  // the co-authors as their field has them (one whose name has a comma of its own, by the address of their page), and what is known of their answers
  const names = (l = []) => l.filter((x) => !x.declined).map((x) => (/[,;、，；]/.test(x.name) ? decodeURIComponent(x.at) : x.name)).join(", ");
  const answers = (l = []) => { const of = (k) => l.filter((x) => (k === "declined" ? x.declined : x.asked && !x.declined)).map((x) => x.name).join(", "), wait = of("asked"), no = of("declined"); return [wait && $t("No answer yet from {names}.", { names: wait }), no && $t("Declined: {names}.", { names: no })].filter(Boolean).join(" "); };
  const langsWith = (main, l) => [main, ...l.filter((x, n) => x !== main && (n || l.includes(main)))].filter(Boolean);
  // Rows of an address and its label, up to GIFTS of them, in the box with this id: where the author takes donations, or the links of their page.
  // Its last button adds one. was: as JSON, a list, or the only one
  const GIFTS = 5, rowsOf = (box) => [...box.querySelectorAll(".gift")], moreOf = (box) => box.querySelector(":scope > button.words");
  const gifts = ($, id = "gifts") => rowsOf($(id)).map((row) => { const [to, label] = row.querySelectorAll("input"); return { label: label.value.trim(), to: to.value.trim() }; }).filter((x) => x.to || x.label);
  let giftId = 1;
  function addGift(box) {
    const row = rowsOf(box)[0].cloneNode(true), off = document.createElement("button"), more = moreOf(box); giftId++;
    for (const e of row.querySelectorAll("label")) e.htmlFor += giftId;
    for (const e of row.querySelectorAll("input")) { e.id += giftId; e.value = ""; }
    off.type = "button"; off.className = "words"; off.textContent = $t("Remove"); off.setAttribute("aria-describedby", row.querySelector("input").id);
    off.addEventListener("click", () => { row.remove(); more.hidden = false; more.focus(); more.dispatchEvent(new Event("input", { bubbles: true })); }); // (as if typed: the page looks again)
    row.append(off); more.before(row); more.hidden = rowsOf(box).length >= GIFTS; return row;
  }
  const giftHelp = ($, id = "gifts") => moreOf($(id)).addEventListener("click", () => addGift($(id)).querySelector("input").focus());
  const setGifts = ($, was, id = "gifts") => {
    const box = $(id), all = was ? [].concat(JSON.parse(was)) : []; for (const row of rowsOf(box).slice(1)) row.remove(); moreOf(box).hidden = false;
    for (let i = 0; i < Math.max(all.length, 1); i++) { const [to, label] = (i ? addGift(box) : rowsOf(box)[0]).querySelectorAll("input"), x = all[i] || {}; to.value = x.to || ""; label.value = x.label || ""; }
    if ("open" in box) box.open = !!all.length;
  };
  // all that a page's fields say of how it is shown, and filling them with what a story has
  const said = ($) => ({ title: $("title").value.trim(), about: $("about").value.trim(), genre: $("genre").value, tags: tagsOf($("tags").value), unlisted: $("unlisted").checked || $("genre").value === "adult", support: $("gifts").checked && null, with: $("with")?.value.trim() }); // (with: undefined where there is no such field, and they stay)
  const NONE = "[]", noGifts = (support) => (support === false ? NONE : null); // (as the library keeps it: a story without its author's donation links)
  // a story for adults is always unlisted: its box is ticked for it, and as it was before under another genre
  function grown($) {
    const box = $("unlisted"), is = $("genre").value === "adult"; if (is && !box.disabled) box.dataset.was = box.checked ? "yes" : ""; else if (!is && box.disabled) box.checked = !!box.dataset.was;
    if (is) box.checked = true; box.disabled = is; $("grown").hidden = !is;
  }
  const listed = ($) => { $("unlisted").disabled = $("unlisted").checked = false; }; // (as for a new story)
  const fill = ($, s) => { $("unlisted").disabled = false; for (const k of ["title", "about", "genre"]) $(k).value = s[k]; $("tags").value = s.tags.split(",").join(", "); $("unlisted").checked = !!s.unlisted; setLang($, (s.langs || "").split(" ")[0]); $("gifts").checked = s.support !== NONE; if ($("with")) $("with").value = typeof s.with === "string" ? s.with : library.names(s.with); };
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
  const fingerprint = async (who) => sha((typeof who === "string" ? await apkbuild.signer(who) : who).spki);
  return { send, call, putBit, getBit, publish, edit, fingerprint, GENRES, name, tag, tagsOf, langsOf, languages, fillLangs, setLang, newLang, langsWith, names, answers, said, fill, noGifts, gifts, setGifts, giftHelp, found, fillGenres, tagHelp, grown, listed };
})();
if (typeof module !== "undefined") module.exports = library; // (for the test)
