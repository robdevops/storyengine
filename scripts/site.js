#!/usr/bin/env node
/* Builds https://campfires.ink into a folder:

     node scripts/site.js OUT [BASE.apk]

   index.html     site/index.html, with the player's icon and font
   play/          the player without its parts for commercial games, with what lets a browser install it
   starter/       the same, on the starter story (starter/story.zip, also the download)
   example/       the same, on the Between floors story
   app/           the app builder: a story in, an Android app out, made from BASE.apk (mobile/base.sh)
   write/         the story editor: site/write.html, and play.html, the player as its live preview,
                  and page.html, the player that Export web page puts a story in
   reader.html    the player without its screens, which reads and checks a story for the app builder and publish/
   publish/, stories/, by/ (an author's page), settings/, edit/, admin/, 404.html
                  the stories library's pages, only when LIBRARY says where it runs: LIBRARY=https://stories.campfires.ink
   campfire.js    the story format for Twine */
"use strict";
const fs = require("fs"), path = require("path"), zlib = require("zlib"), crypto = require("crypto");
const WORDS = require("./words.js");
const { cut, inkAt } = require("./storyonly.js"), { noInk } = require("../site/oneskin.js"), { inPhone } = require("./phone.js"), { format } = require("./twineformat.js"), { WATCH } = require("./watch.js");
const ROOT = path.join(__dirname, ".."), HOME = "https://campfires.ink/";

// A zip of a folder's story and media, in a folder of its name.
function zipOf(dir) {
  const base = path.basename(dir), names = fs.readdirSync(dir, { recursive: true, withFileTypes: true }).filter((f) => f.isFile() && f.name !== "playthrough-results.json" && !f.name.startsWith("."))
    .map((f) => path.relative(dir, path.join(f.parentPath, f.name)).split(path.sep).join("/")).sort();
  const parts = [], index = []; let at = 0;
  for (const n of names) {
    const raw = fs.readFileSync(path.join(dir, n)), data = zlib.deflateRawSync(raw, { level: 9 }), name = Buffer.from(base + "/" + n);
    const h = Buffer.alloc(26); // what both headers share: version, flags, method, time, date, checksum, sizes, name length
    h.writeUInt16LE(20, 0); h.writeUInt16LE(0x800, 2); h.writeUInt16LE(8, 4); h.writeUInt16LE(0x5a21, 8);
    h.writeUInt32LE(zlib.crc32(raw), 10); h.writeUInt32LE(data.length, 14); h.writeUInt32LE(raw.length, 18); h.writeUInt16LE(name.length, 22);
    parts.push(Buffer.from("PK\x03\x04"), h, name, data);
    const tail = Buffer.alloc(14); tail.writeUInt32LE(at, 10);
    index.push(Buffer.from("PK\x01\x02\x14\x00", "latin1"), h, tail, name);
    at += 30 + name.length + data.length;
  }
  const dirs = Buffer.concat(index), end = Buffer.alloc(18);
  end.writeUInt16LE(names.length, 4); end.writeUInt16LE(names.length, 6); end.writeUInt32LE(dirs.length, 8); end.writeUInt32LE(at, 12);
  return Buffer.concat([...parts, dirs, Buffer.from("PK\x05\x06"), end]);
}

// The player as the app builder's reader of stories: it opens nothing by itself, and gives readStory(list, choose, $t), which
// takes what was dropped as the player does and gives the files to put in the app, and dropped(dataTransfer), that list.
function reader(player) {
  const end = "\nboot();\n})();\n</script>";
  if (player.split(end).length !== 2) throw new Error("web/player.html doesn't end as it did");
  return player.replace(end, () => `
window.dropped = filesFromDataTransfer;
window.readStory = async (list, choose, $t) => { // ($t: the page's own, so that this speaks its language, and what the player itself says of a story too)
  window.$t = $t;
  const slips = [], stops = new Set(), bullet = "\\n\\n• ";
  toast = (s) => { slips.push(s); };
  ask = async (text, buttons) => { if (buttons.length > 1) return choose($t("Which story?"), buttons); slips.push(...text.split(bullet).slice(1)); return buttons[0].value; };
  const kept = await chatGather(list, () => {});
  if (!kept) throw new Error($t("There is no chat story in these files. A story needs a line like [chat Alice]."));
  const files = [...kept.values()].map((f) => ({ name: f.name.slice(4), blob: f.blob })), text = [];
  for (const f of files) if (!f.name.startsWith("media/")) text.push({ name: f.name, text: await f.blob.text() });
  const [s] = CHATS.stories(text).stories, missing = new Set(), told = [], any = Object.values(CHAT_MEDIA).flat(), odd = new Set(); let title = "", author = "", about = "";
  for (const v of s.langs) {
    let S; try { S = v.make(); } catch (e) { throw new Error(v.name + ": " + (e.message || e)); }
    if (!S.chats.length && !S.cast.length) throw new Error($t("{file}: nobody can speak in this story: it needs a [chat Alice] line.", { file: v.name }));
    for (const l of CHATS.stops(S)) stops.add(l); title = title || S.title || s.title; told.push({ file: v.name, title: S.title || s.title });
    const own = text.find((t) => t.name === v.name).text, says = (twee, ink) => ((new RegExp("^:: *" + twee + "\\\\b[^\\\\n]*\\\\n+(?!::)([^\\\\n]+)", "m").exec(own) || new RegExp("^[ \\\\t]*# *" + ink + " *: *(.+)", "mi").exec(own) || [])[1] || "").trim();
    author = author || says("StoryAuthor", "author"); about = about || says("StorySubtitle", "about");
    for (const n of [...S.tracks, ...S.faces, ...[...own.matchAll(/\\[(?:picture|voice|video|sound)\\s+([^\\[\\]:]+)/g)].map((m) => m[1].trim())]) if (/\\.[a-z][a-z0-9]{1,4}$/i.test(n) && !any.includes(extOf(n)) && !n.includes("$")) odd.add($t("{file} can't be played: pictures are PNG or JPEG, sounds MP3 and videos MP4.", { file: n }));
    for (const [, n] of own.matchAll(/\\[(?:voice|sound)\\s+([^\\[\\]:]+\\.mp3)/gi)) { const f = files.find((x) => x.name.toLowerCase() === "media/" + n.trim().toLowerCase()); if (f && f.blob.size > 2097152) odd.add($t("{file} is too large: a voice message or sound can be up to 2 MB.", { file: n.trim() })); }
    for (const n of twineNames(S, own)) if (!files.some((f) => f.name.toLowerCase() === "media/" + n.toLowerCase())) missing.add(n);
  }
  for (const f of files) if (f.name.startsWith("media/") && !await chatMediaKind(f.blob, f.name)) odd.add($t("{file} can't be used: it is too large (pictures and fonts can be up to 2 MB, sounds 20 MB, skin.css 256 KB), or isn't what its name says.", { file: f.name.slice(6) }));
  let icon = files.find((f) => f.name.toLowerCase() === "media/icon.png"); const mark = (n) => /(^|\\/)icon\\.png$/i.test(n) && !/(^|\\/)(\\.|__MACOSX\\/)/.test(n);
  icon = icon ? icon.blob : (list.find((f) => mark(f.path || f.file.name)) || {}).file;
  if (!icon) for (const f of list) if (extOf(f.path || f.file.name) === "zip") { const e = (await listZip(f.file)).find((x) => mark(x.name)); if (e) { icon = await extractZip(e); break; } }
  return { title, author, about, files, told, skin: chatSkinLock(s.langs), languages: s.langs.length, slips: [...slips, ...odd], stops: [...stops], missing: [...missing], icon: icon || null };
};
})();
</script>`);
}

// The player as the editor's live preview: it opens nothing by itself, keeps nothing, tells nobody, and gives playStory(files, how),
// which plays a story from the place the last one was at, looks, its skins, and lockedLook(files). After each step it calls the editor's heard({at, vars, chat, came}): came is how the passage was come to, for how.been.
function preview(player) {
  const end = "\nboot();\n})();\n</script>";
  if (player.split(end).length !== 2) throw new Error("web/player.html doesn't end as it did");
  for (const [was, now] of [["window.parent.campfireLook(M.", "window.parent.roomLook(M."], ["window.parent.campfireSheet()", "window.parent.roomSheet()"]]) { if (player.split(was).length !== 2) throw new Error("web/player.html doesn't tell its look as it did"); player = player.replace(was, now); }
  return player.replace(end, () => `
const mem = new Map(); lsGet = (k) => mem.get(k) ?? null; lsSet = (k, v) => { mem.set(k, String(v)); return true; }; lsDel = (k) => { mem.delete(k); };
toast = () => {}; tabTakes = () => {}; tabKeeps = () => true; notifyLines = () => {}; notifyLate = () => {}; unsaved = () => {};
history.pushState = () => { throw new Error("The editor keeps its own history."); };
for (const k of Object.keys(prefs)) delete prefs[k]; Object.assign(prefs, { music: false, sound: false, lang: {}, delays: {} });
const ID = "editor-preview"; G.only = true; G.tw = { id: ID, trial: false, quick: false, async beside() {}, keep() {}, foot: [] };
const heard = (now) => parent.heard(now);
${WATCH}window.looks = LOOKS;
// dressed: the editor's desktop mode has the theme's room around this page, and so asks what it looks like, by names of its own:
// with web/phone.html's, the player would take the editor for that page
// sheer(share): the editor's map shows through behind a chat. The theme's own background, with what its open chat or list of chats
// lays over it, is drawn again on a sheet of its own, which lets some light through, less where the theme is dark and the editor light
// or the other way round
const sheet = document.createElement("div"), of = (id) => document.getElementById(id), chatEl = of("cs"), root = document.documentElement, outside = parent.matchMedia("(prefers-color-scheme:dark)"); let share = 0; sheet.hidden = true; sheet.id = "sheet"; document.body.prepend(sheet);
document.head.append(Object.assign(document.createElement("style"), { textContent: "#sheet{position:fixed;inset:0}#sheet div{position:absolute}#sheet[hidden]{display:none}html.sheer,html.sheer body,html.sheer :is(#cs,#csChat,#csList,#csLog)[id]{background:none!important}html.sheer #app{visibility:hidden}" }));
const thin = () => {
  root.classList.remove("sheer"); sheet.hidden = !share || chatEl.hidden; if (sheet.hidden) return;
  sheet.replaceChildren(...["cs", "csChat", "csList", "csLog"].map(of).filter((e) => e && e.offsetWidth).map((e) => { const c = getComputedStyle(e), d = document.createElement("div"), at = e.getBoundingClientRect(); for (const k of ["left", "top", "width", "height"]) d.style[k] = at[k] + "px"; for (const k of ["Color", "Image", "Size", "Position", "Repeat"]) d.style["background" + k] = c["background" + k]; return d; }));
  sheet.style.opacity = (getComputedStyle(chatEl).colorScheme === "dark") === outside.matches ? 1 - share : 1 - share * .45; root.classList.add("sheer");
};
new MutationObserver(thin).observe(chatEl, { attributes: true, attributeFilter: ["class", "style", "hidden"] }); { const o = new ResizeObserver(thin); for (const n of ["cs", "csChat", "csList", "csLog"]) o.observe(of(n)); }
{ const own = skinSheet; skinSheet = (...a) => { setTimeout(() => { thin(); parent.furnish(); }); return own(...a); }; } // (a story's own style sheet comes later)
outside.addEventListener("change", thin); window.sheer = (n) => { share = n; thin(); };
// the skin that a story keeps to, "" when the reader can choose. files: [{name, text}]
window.lockedLook = (files) => { try { const l = CHATS.stories(files).stories.map((s) => chatSkinLock(s.langs)); return l.every((x) => x === l[0]) ? l[0] || "" : ""; } catch (e) { return ""; } };
// the story's infinite loops and whether it can get to an ending; null for a text that isn't a story. hushStory: nothing of it plays on
window.walkStory = (text) => { try { return CHATS.walk(text); } catch (e) { return null; } };
window.hushStory = () => { clearTimeout(G.timer); chatStop(); stopFade(false); setMusic(null, null, {}); };
window.playStory = async (list, how) => {
  if (!how.again) { answered(how.hand || []); if (CS.on) csSave(); }
  hold = how.hold; been = how.been || null; if (how.again) { if (how.of !== whose) last = null; whose = how.of; if (hold && (how.hand || []).length) last = { ...last, ...Object.fromEntries(how.hand) }; again(); chatStop(); mem.clear(); }
  const was = CS.on, flat = !CHATS.sniff(list[0].name, await list[0].blob.text()); plain = flat && !how.again && !CS.on && E && E.twee ? E.getPlayerData() : null; clearTimeout(G.timer); if (!flat) E = null;
  prefs.sound = prefs.music = how.loud; if (how.loud) G.unlocked = true; prefs.night = how.night ? "on" : "off"; prefs.delays[ID] = !how.skip;
  if (flat) {
    await startGame(new Map(list.map((f, i) => { const name = i ? f.name.slice(6).toLowerCase() : authorTwee(f.name); return [name, { name, path: f.name, blob: f.blob }]; })), true); plain = null; // (Reset progress starts afresh)
    E.setGameSpeed(how.skip ? "chat" : "normal"); E.retime(); refresh({ full: true }); return;
  }
  try { await startChat(new Map(list.map((f) => ["cst/" + f.name, { name: "cst/" + f.name, path: "cst/" + f.name, blob: f.blob }])), true); } catch (e) { if (how.again) chatStop(); throw e; }
  if ((how.again || !was) && CHATLOOK.at == null && CS.chats.length) CHATLOOK.jump(CS.chats[0].id);
  tell();
};
})();
</script>`);
}

// The page the editor puts a story in, for one file that plays by itself: site/write.js (asPage) fills in its title, its story and
// OLD, what it says in a browser too old for it. The player in it is packed, so that the page is half as large; the story's zip is packed
// already, and stands in the open, where the editor and the publish page find it again (site/shelf.js, inside).
function single(player) {
  const s = player.replace(/\n<meta (?:property="og:|name="twitter:card|name="robots)[^\n]*/g, ""), body = "\n<body>\n", icon = /<link rel="icon"[^>]*>/.exec(s);
  if (s.split(body).length !== 2 || !icon) throw new Error("the player has not one body, or no icon");
  const about = /<meta name="description" content="([^"]*)">/.exec(player)[1], at = s.indexOf(body) + body.length;
  return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="color-scheme" content="dark">
${icon[0]}
<title>{{TITLE}}</title>
<meta name="description" content="${about}">
<meta property="og:type" content="website">
<meta property="og:title" content="{{TITLE}}">
<meta property="og:description" content="${about}">
<style>html{background:#121B35;color:#fff;font:18px/1.5 system-ui,sans-serif}p{margin:20vh auto;padding:0 24px;max-width:30em}</style>
</head>
<body>
<script type="text/plain" id="ownStory" data-id="{{ID}}">{{STORY}}</script>
<p id="old" hidden>{{OLD}}</p>
<script type="text/plain" id="packed" data-top="${Buffer.byteLength(s.slice(0, at))}">${zlib.deflateRawSync(s, { level: 9 }).toString("base64")}</script>
<script>
(${unpack})();
</script>
</body>
</html>
`;
}
// Runs in that page: the player takes the page's place, and the story stays where it was. data-top: how many bytes of the player come before it.
async function unpack() {
  try {
    if (document.readyState !== "complete") await new Promise((done) => { addEventListener("load", done, { once: true }); });
    const own = document.getElementById("ownStory"), title = document.title, packed = document.getElementById("packed"), top = +packed.dataset.top, zip = Uint8Array.from(atob(packed.textContent), (c) => c.charCodeAt(0));
    const all = await new Response(new Blob([zip]).stream().pipeThrough(new DecompressionStream("deflate-raw"))).arrayBuffer(), text = (a, b) => new TextDecoder().decode(new Uint8Array(all.slice(a, b)));
    document.open(); document.write(text(0, top)); document.title = title; document.body.append(own); document.write(text(top)); document.close();
  } catch (e) { console.error(e); const old = document.getElementById("old"); if (old) old.hidden = false; }
}

// A page that can run its own code only, and send to nowhere but this site and the library: for the pages where an author
// chooses a key file, the reader inside them, and those that show what others wrote. (GitHub Pages sends no headers.)
// play: for the player where stories are opened: it can also fetch what a reader pastes the address of.
// the themes' rooms and phones, for the editor's desktop mode: web/phone.html's style and drawings, without its script
function rooms(phone) {
  const m = /<style>[^]*?<\/style>/.exec(phone), at = phone.indexOf("\n<template id=") + 1, end = phone.lastIndexOf("</template>");
  if (!m || !at || end < at) throw new Error("web/phone.html is not as it was");
  return m[0] + "\n" + phone.slice(at, end + 11) + "\n";
}

function lock(html, library, play = false) {
  const mine = [...html.matchAll(/<script(?: type="module")?>([^]*?)<\/script>/g)].map((m) => ` 'sha256-${crypto.createHash("sha256").update(m[1]).digest("base64")}'`).join("");
  const top = '<meta charset="utf-8">\n';
  if (html.split(top).length !== 2) throw new Error("a page doesn't begin as it did");
  return html.replace(top, () => `${top}<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src${play ? "" : " 'self'"}${mine}; style-src 'self' 'unsafe-inline' blob:; img-src 'self' data: blob:${library ? " " + library : ""}; media-src ${play ? "'self' " : ""}data: blob:; font-src 'self' data: blob:; connect-src 'self' blob: data:${play ? " https:" : ""}${library ? " " + library : ""}; worker-src 'self'; manifest-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'">\n`);
}

function build(out, base, library) {
  const pages = []; // the .html files made here
  const put = (name, data) => { const f = path.join(out, name); if (name.endsWith(".html")) pages.push(f); fs.mkdirSync(path.dirname(f), { recursive: true }); fs.writeFileSync(f, data); };
  const read = (name) => fs.readFileSync(path.join(ROOT, name), "utf8"), whole = read("web/player.html");
  const player = cut(whole).replace('content="og.png"', `content="${HOME}og.png"`);
  const AT = '\nlet LIBRARY = "";'; if (player.split(AT).length !== 2) throw new Error("web/player.html has no LIBRARY, or more than one"); const online = player.replace(AT, () => `\nlet LIBRARY = ${JSON.stringify(library || "")};`); // (the start page's Top and New)
  const own = (html, story) => (inkAt(path.join(ROOT, story)) ? html : noInk(html)); // (the page of one story)
  const icon = /<link rel="icon"[^>]*>/.exec(whole), font = /\n  ChatFig: \["300 900", "([^"]+)"/.exec(whole);
  if (!icon || !font) throw new Error("web/player.html has no icon, or no Figtree, where they were");
  const home = read("site/index.html"), flame = /<svg viewBox="24 [^]*?<\/svg>/.exec(home)[0];
  // what is only for the library stands between <!-- library --> and <!-- /library -->, and what is only for a site without it between <!-- alone --> and <!-- /alone -->
  const page = (html) => html.replace(/<!-- library -->([^]*?)<!-- \/library -->/g, library ? "$1" : "").replace(/<!-- alone -->([^]*?)<!-- \/alone -->/g, library ? "" : "$1").replaceAll("LIBRARY", () => library || "").replace("<!-- icon -->", () => icon[0]).replace("<!-- flame -->", () => flame);
  // the pages people see, in every language: English at the top, the others each in a folder (scripts/words.js)
  for (const lang of ["en", ...Object.keys(WORDS.LANGS)]) {
    const dir = lang === "en" ? "" : lang + "/"; put(dir + "words.js", WORDS.script(read("site/words.js"), lang));
    for (const [name, at] of Object.entries(WORDS.PAGES)) {
      if (!library && ["publish", "stories", "author", "settings", "edit"].includes(name)) continue;
      const html = page(WORDS.pageIn(read(`site/${name}.html`), name, lang)); put(dir + at + "index.html", name === "index" ? html : lock(html, library));
    }
  }
  put("write/play.html", lock(preview(noInk(player)), library)); put("write/rooms.txt", rooms(read("web/phone.html"))); put("write/page.html", single(inPhone(noInk(player))));
  if (library) for (const [name, from] of [["admin/index.html", "admin.html"], ["404.html", "404.html"]]) put(name, lock(page(read("site/" + from)), library));
  for (const f of ["site.css", "make.css", "story.js", "apk.js", "oneskin.js", "write.css", "write.js", "hint.js", "twee.js", "translate.js", "shelf.js", ...(library ? ["library.js", "passkey.js", "account.js", "drafts.js", "cards.js", "own.js", "qr.js"] : [])]) put(f, read("site/" + f));
  if (library) put("play/keep.html", lock(page(read("site/keep.html")), library)); // (in a hidden frame of a published story: web/player.html, libLink)
  if (library) put(".well-known/assetlinks.json", read("site/assetlinks.json")); // (with it, Android opens the links in the Campfires app)
  put("reader.html", lock(reader(player), library));
  if (base) for (const kind of [".apk", ".aab"]) { const f = base.replace(/\.apk$/, kind); if (fs.existsSync(f)) put("app/base" + kind, fs.readFileSync(f)); } // (the bundle stands beside it: mobile/base.sh)
  put("figtree.woff2", Buffer.from(font[1], "base64"));
  put("figtree-license.txt", read("web/OFL.txt"));
  put("og.png", fs.readFileSync(path.join(ROOT, "web/og.png")));
  for (const [name, story] of [["play"], ["starter", "starter"], ["example", "testdata/between-floors"]]) {
    // (the starter, which the home page shows, leads on to the library at its end)
    put(name + "/index.html", lock(story ? inPhone(own(name === "starter" ? online.replace("\n<title>", '\n<meta name="campfire-more" content="../play/">\n<title>') : player, story)) : online.replace("\n<title>", '\n<link rel="manifest" href="player.webmanifest">\n<link rel="apple-touch-icon" href="icon-192.png">\n<meta name="theme-color" content="#121B35">\n<title>'), library, true));
    if (story) put(name + "/story.zip", zipOf(path.join(ROOT, story)));
  }
  // play/'s service worker: notifications, and it opens without a connection (keepPage in the player)
  for (const f of ["player.webmanifest", "icon-192.png", "icon-512.png", "icon-round.png"]) put("play/" + f, fs.readFileSync(path.join(ROOT, "web", f))); // (with them a browser can install it)
  put("play/sw.js", fs.readFileSync(path.join(ROOT, "web/sw.js"), "utf8").replace('const PUSH = ""', `const PUSH = ${JSON.stringify(library && library + "/api/push")}`));
  put("campfire.js", format(whole));
  // a page names the scripts and styles it was made with, so that a browser that has kept an older one doesn't mix the two
  for (const f of new Set(pages)) {
    fs.writeFileSync(f, fs.readFileSync(f, "utf8").replace(/(<script src="|<link rel="stylesheet" href=")((?:\.\.\/|\/)*[\w-]+\.(?:js|css))"/g, (all, tag, at) => {
      const to = at.startsWith("/") ? path.join(out, at) : path.join(path.dirname(f), at); return `${tag}${at}?v=${crypto.createHash("sha256").update(fs.readFileSync(to)).digest("hex").slice(0, 10)}"`;
    }));
  }
  // and the player in a frame of it, as it is now: a reload of the page alone leaves a browser its older one
  for (const f of new Set(pages)) {
    fs.writeFileSync(f, fs.readFileSync(f, "utf8").replace(/(<iframe [^>]*src=")((?:\.\.\/)*(?:write\/)?(?:play|reader)\.html)"/g, (all, tag, at) => `${tag}${at}?v=${crypto.createHash("sha256").update(fs.readFileSync(path.join(path.dirname(f), at))).digest("hex").slice(0, 10)}"`));
  }
}

if (require.main === module) {
  if (process.argv.length < 3 || process.argv.length > 4) { console.error("usage: site.js OUT [BASE.apk]"); process.exit(2); }
  try { build(process.argv[2], process.argv[3], (process.env.LIBRARY || "").replace(/\/$/, "")); } catch (e) { console.error("site: " + e.message); process.exit(1); }
}
module.exports = { build };
