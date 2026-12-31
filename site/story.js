/* What the pages of stories share: small things first, and after them what those that take a story do (app.html, publish.html): choosing or
   dropping it, reading it with the player itself (reader.html), and saying what is odd in it. */
"use strict";
const $ = (id) => document.getElementById(id), bytes = async (b) => new Uint8Array(await b.arrayBuffer());
const plural = (n, one, many) => `${n} ${n === 1 ? one : many || one + "s"}`;
const save = (a, data, type, name) => { URL.revokeObjectURL(a.href); a.href = URL.createObjectURL(new Blob([data], { type })); a.download = name; };
const fileName = (name) => name.replace(/[\\/:*?"<>|]+/g, " ").replace(/\s+/g, "-").replace(/^[-.]+|[-.]+$/g, "").toLowerCase();

// what a step has to say: a line, and a list under it
function say(id, text, list = [], bad = false) {
  const at = $(id); at.replaceChildren(); at.classList.toggle("bad", bad); if (!text) return;
  const p = document.createElement("p"); p.textContent = text; at.append(p);
  if (list.length) { const ul = document.createElement("ul"); for (const l of list) { const li = document.createElement("li"); li.textContent = l; ul.append(li); } at.append(ul); }
}
// a picture cut to a square of this size
async function square(blob, size, type, quality) {
  const url = URL.createObjectURL(blob), img = new Image();
  try {
    img.src = url; await img.decode();
    const c = document.createElement("canvas"), w = img.naturalWidth || size, h = img.naturalHeight || size, s = Math.min(w, h); c.width = c.height = size;
    const x = c.getContext("2d"); if (type === "image/jpeg") { x.fillStyle = "#fff"; x.fillRect(0, 0, size, size); } // (it has no see-through parts)
    x.drawImage(img, (w - s) / 2, (h - s) / 2, s, s, 0, 0, size, size);
    return await new Promise((r) => { c.toBlob(r, type, quality); });
  } finally { URL.revokeObjectURL(url); }
}

// the thumbnail a published story is shown with
async function cover(blob) {
  let jpeg; for (const q of [0.85, 0.7, 0.5]) { jpeg = await square(blob, 400, "image/jpeg", q); if (jpeg.size < 78e3) break; }
  return jpeg;
}
// The field for a story's thumbnail (#cover, #coverNow, #coverSaid): {data, own (whether it was chosen here), blob (what was chosen here), set(blob, own), clear(), show(address)}
function pictureField(changed) {
  const at = $("coverNow"); let turn = 0, x = null; // (a picture that took longer to read than the next one is dropped)
  const put = (url) => { URL.revokeObjectURL(at.src); if (url) at.src = url; else at.removeAttribute("src"); };
  x = {
    data: null, own: false, blob: null,
    async set(blob, own) { const mine = ++turn, jpeg = await cover(blob), data = await bytes(jpeg); if (mine !== turn) return; x.data = data; x.own = own; x.blob = own ? blob : null; put(URL.createObjectURL(jpeg)); if (own) changed(); },
    show(url) { turn++; x.data = x.blob = null; x.own = false; put(url); }, clear() { x.show(""); },
  };
  $("cover").addEventListener("change", async (e) => {
    const f = e.target.files[0]; e.target.value = ""; if (!f) return;
    say("coverSaid", ""); try { await x.set(f, true); } catch (y) { say("coverSaid", $t("{file} isn't a picture this browser can read.", { file: f.name }), [], true); }
  });
  return x;
}
const when = new Intl.DateTimeFormat(LANG === "en" ? "en-GB" : LANG, { dateStyle: "medium", timeStyle: "short" });
const copies = (button, link) => button.addEventListener("click", async () => { try { await navigator.clipboard.writeText(link.href); button.textContent = $t("Copied"); } catch (e) { getSelection().selectAllChildren(link); } });

/* the story: read by the player itself (reader.html), so that what it can't open or finds odd is told here */
const reader = new Promise((done, no) => {
  const f = $("reader"); if (!f) return; // (a page that takes none)
  const look = () => { const w = f.contentWindow; if (w && w.readStory) done(w.readStory); else if (w && w.document.readyState === "complete" && w.location.href !== "about:blank") no(new Error($t("The page didn't load whole. Load it again."))); };
  f.addEventListener("load", look); look();
});
reader.catch(() => {});
function choose(text, buttons) {
  return new Promise((done) => {
    const d = $("ask"); let picked = buttons[0].value; $("askText").textContent = text; $("askButtons").replaceChildren();
    for (const b of buttons) { const e = document.createElement("button"); e.textContent = b.label; if (b.bad) e.className = "gone"; e.addEventListener("click", () => { picked = b.value; d.close(); }); $("askButtons").append(e); }
    d.addEventListener("close", () => done(picked), { once: true }); d.showModal();
  });
}

/* a story that comes from the editor (write/), whose address ends in #story=ID: it is read from the browser's shelf, so the step
   that asks for a story is left out, unless there is something to say about this one, and what
   the page makes of it, like its address and keys, is written back there */
let shelved = null;
async function fromEditor(take, then) {
  const id = /^#story=([\w-]+)$/.exec(location.hash), rec = id && await shelf.get(id[1]).catch(() => null); if (!rec) { if (id) say("story", $t("This story isn't in this browser. Open it in the editor and publish it from there, or choose its files here."), [], true); return; }
  const back = document.createElement("p"), a = document.createElement("a"); a.href = "../write/"; a.className = "btn"; back.style.margin = "0 0 30px"; a.textContent = $t("Back to the editor"); back.append(a);
  const step = $("drop").closest("li"), ask = [...step.querySelectorAll(":scope > .soft"), $("drop")]; $("fromEditor").append(back); for (const e of ask) e.hidden = true;
  await take((await shelf.lean(rec)).map((f) => ({ file: new File([f.blob], f.name.split("/").pop()), path: "story/" + f.name, folder: true })));
  if ($("story").classList.contains("bad")) for (const e of ask) e.hidden = false; else step.hidden = !$("story").querySelector("li");
  shelved = rec; await then(rec);
}
async function shelve(more) {
  const was = shelved, r = was && await shelf.get(was.id).catch(() => null); if (!r) return;
  if (r.changed !== was.changed) { more = { ...more }; if ("webDirty" in more) more.webDirty = r.webDirty || r.changed; delete more.dirty; } // (written on in another tab since: that isn't out)
  Object.assign(r, more); shelved = { ...r, changed: was.changed, title: was.title }; await shelf.put(r).catch(() => {});
}

// Calls start() when a story is chosen, then done(story, how the reader found it) or done(null).
// Returns what takes a list of files.
// whole: a story that goes round for ever somewhere, or never gets to an ending, isn't taken.
function takeStory(start, done, whole) {
  let turn = 0;
  async function take(list) {
    if (!list.length) return;
    const mine = ++turn; shelved = null; start(); say("story", $t("Reading the story …"));
    let s = null;
    try {
      // (an app or a web page made here holds its story's zip. Beside other files, a web page is just one of them)
      list = await Promise.all(list.map(async (f) => { const n = f.file.name; if (!/\.apk$/i.test(n) && !(list.length === 1 && /\.html?$/i.test(n))) return f; return { file: await shelf.inside(f.file), path: "story.zip", folder: false }; }));
      s = await (await reader)(list, choose, $t); if (mine !== turn) return;
      if (whole && s.stops.length) { say("story", $t("The story can't be published yet:"), s.stops, true); await done(null); return; }
      const media = s.files.filter((f) => f.name.startsWith("media/")).length, odd = [...s.slips, ...s.missing.map((n) => $t("{file} isn't in the media folder.", { file: n }))];
      const told = $t("{title}: {languages}, {media}.", { title: s.title, languages: $t("{n} language|{n} languages", { n: s.languages }), media: media ? $t("{n} file in media|{n} files in media", { n: media }) : $t("no pictures or sounds") });
      say("story", odd.length ? $t("{told} Worth a look first:", { told }) : told, odd.length > 8 ? [...odd.slice(0, 8), $t("… and {n} more", { n: odd.length - 8 })] : odd);
    } catch (e) { if (mine !== turn) return; say("story", e.message || String(e), [], true); }
    await done(s);
  }
  const picked = (e) => { const l = [...e.target.files].map((f) => ({ file: f, path: f.webkitRelativePath || f.name, folder: !!f.webkitRelativePath })); e.target.value = ""; return l; };
  for (const id of ["folder", "files"]) $(id).addEventListener("change", (e) => take(picked(e)));
  if (!("webkitdirectory" in $("folder")) || matchMedia("(pointer:coarse)").matches) $("folder").parentElement.hidden = true; // (phones can't pick a folder)
  for (const ev of ["dragover", "drop"]) addEventListener(ev, (e) => e.preventDefault());
  for (const ev of ["dragenter", "dragover"]) $("drop").addEventListener(ev, () => $("drop").classList.add("over"));
  for (const ev of ["dragleave", "drop"]) $("drop").addEventListener(ev, () => $("drop").classList.remove("over"));
  $("drop").addEventListener("drop", async (e) => {
    const got = $("reader").contentWindow.dropped; // (what is dropped can be read only in this very moment)
    if (got) take(await got(e.dataTransfer)); else say("story", $t("The page is still loading. Drop it again in a moment."), [], true);
  });
  return take;
}

/* an app's own key made ready for Google Play, as Google's PEPK tool does it, into box. from: the app's key file; file: what to call it */
function playKey(box, from, file) {
  const out = document.createElement("details"), head = document.createElement("summary"), list = document.createElement("ol"), said = document.createElement("div"), pick = document.createElement("input"), a = document.createElement("a");
  const p = (t) => { const e = document.createElement("p"); e.className = "soft"; e.textContent = t; return e; }, li = (t, ...more) => { const e = document.createElement("li"); e.append(t, ...more); return e; };
  const label = document.createElement("label"), row = document.createElement("div"), last = document.createElement("div"); row.className = last.className = "icon"; row.style.margin = last.style.margin = "8px 0 14px"; last.append(a); pick.type = "file"; pick.accept = ".pem"; pick.id = `play-${playKey.n = (playKey.n || 0) + 1}`; label.htmlFor = pick.id; label.textContent = $t("Choose the encryption key"); row.append(pick, label);
  out.className = "gifts"; head.textContent = $t("Use this key at Google Play too"); said.className = "said"; said.setAttribute("role", "status"); a.className = "btn"; a.hidden = true; a.textContent = $t("Save the key for Google Play");
  pick.addEventListener("change", async () => {
    const f = pick.files[0]; pick.value = ""; if (!f) return; a.hidden = true; said.textContent = ""; said.classList.remove("bad");
    try { save(a, await apkbuild.forPlay(from, await f.text()), "application/zip", file + "-key-for-google-play.zip"); a.hidden = false; } catch (e) { said.textContent = e.message || String(e); said.classList.add("bad"); }
  });
  list.append(li($t("In the Play Console, before the app's first release, choose to use your own signing key, from a Java keystore. Download the encryption key there: encryption_public_key.pem.")), li($t("Give that file to this page:"), row), li($t("Save what you get, and upload it in the Play Console. Only Google can open it."), last));
  out.append(head, p($t("Then the app from Google Play and the .apk you share can update each other. This page does what Google's own tool for it does.")), list, said); box.replaceChildren(out); return out;
}
