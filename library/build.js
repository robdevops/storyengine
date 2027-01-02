#!/usr/bin/env node
/* Makes library/out for the Worker: the story-only player, cut where a story's own title goes in, and the pages' script.

     node library/build.js

   out/player.bin  the player from there on, sent as it is for a story in ink
   out/noink.bin   the same without its player of ink, for every other story
   out/open.bin    the script of a story's own page (open.js), with what it needs to make an app
   out/sw.bin      the player's service worker
   out/page.js     what comes before, the genres, the hashes of the player's code for its Content-Security-Policy, and what
                   the library's own pages (WORDS) and open.bin (OPENS) say in each language that has a site/words/LANG.json */
"use strict";
const fs = require("fs"), path = require("path"), crypto = require("crypto");
const { cut } = require("../scripts/storyonly.js"), { inPhone } = require("../scripts/phone.js"), { noInk } = require("../site/oneskin.js");
const { LANGS, texts, words } = require("../scripts/words.js"), read = (f) => fs.readFileSync(path.join(__dirname, f), "utf8");
// $t and $n as the site has them, for the Worker, for open.bin, and for the site's scripts that are read here
const site = read("../site/words.js"), talk = site.slice(site.indexOf("const COUNT ="), site.indexOf("// The same page in another language"));
if (!/^const COUNT =[^]*const \$t =[^]*const \$n =/.test(talk)) throw new Error("site/words.js isn't as it was");
Object.assign(globalThis, { LANG: "en" }, new Function("LANG", "WORDS", `${talk}\nreturn { $t, $n };`)("en", {}));
const { GENRES } = require("../site/library.js"), OPEN = ["../site/apk.js", "../site/oneskin.js", "open.js"].map(read);
const whole = cut(fs.readFileSync(path.join(__dirname, "../web/player.html"), "utf8")), player = inPhone(whole), plain = inPhone(noInk(whole)), end = '<meta name="twitter:card" content="summary_large_image">\n';
const from = player.indexOf("<title>"), to = player.indexOf(end);
if (from < 0 || to < from || !plain.startsWith(player.slice(0, to + end.length))) throw new Error("web/player.html doesn't begin as it did");
if (plain === player) throw new Error("web/player.html has no marks around its ink");
const hashes = [...new Set([player, plain].flatMap((p) => [...p.matchAll(/<script(?: type="module")?>([^]*?)<\/script>/g)].map((m) => `'sha256-${crypto.createHash("sha256").update(m[1]).digest("base64")}'`)))];
if (!hashes.length) throw new Error("web/player.html has no script");
fs.mkdirSync(path.join(__dirname, "out"), { recursive: true });
fs.writeFileSync(path.join(__dirname, "out/player.bin"), player.slice(to + end.length));
fs.writeFileSync(path.join(__dirname, "out/noink.bin"), plain.slice(to + end.length));
const PUSH = 'const PUSH = "";', worker = read("../web/sw.js"); if (worker.split(PUSH).length !== 2) throw new Error("web/sw.js has no place for the server's address");
fs.writeFileSync(path.join(__dirname, "out/sw.bin"), worker.replace(PUSH, 'const PUSH = "/api/push";'));
fs.writeFileSync(path.join(__dirname, "out/open.bin"), [talk, ...OPEN].join("\n"));
// the names of the genres and of the tags that the site offers, as site/library.js marks them for its $t
const names = [...read("../site/library.js").matchAll(/\$n\("([^"\\]*)"\)/g)].map((m) => m[1]), lost = GENRES.find((g) => !names.some((n) => n.toLowerCase() === g));
if (lost) throw new Error(`site/library.js doesn't mark the genre ${lost}`);
// the texts of each, in every language there is (one with no file yet is English)
const all = texts(false), ours = [...Object.keys(all).filter((t) => all[t].includes("library/worker.js")), ...names];
const opens = OPEN.flatMap((s) => [...s.matchAll(/\$[tn]\(("(?:[^"\\]|\\.)*")/g)].map((m) => JSON.parse(m[1])));
const said = (list) => Object.fromEntries(Object.keys(LANGS).filter((l) => fs.existsSync(path.join(__dirname, `../site/words/${l}.json`))).map((l) => { const w = words(l); return [l, Object.fromEntries(list.filter((t) => w[t]).map((t) => [t, w[t]]))]; }));
fs.writeFileSync(path.join(__dirname, "out/page.js"), `export const BEFORE = ${JSON.stringify(player.slice(0, from))}, HASHES = ${JSON.stringify(hashes.join(" "))}, LINKS = ${JSON.stringify(fs.readFileSync(path.join(__dirname, "../site/assetlinks.json"), "utf8"))}, GENRES = ${JSON.stringify(GENRES)}, TAGS = ${JSON.stringify(names.map((n) => n.toLowerCase()))}, FLAME = ${JSON.stringify(/<svg viewBox="24 [^]*?<\/svg>/.exec(fs.readFileSync(path.join(__dirname, "../site/index.html"), "utf8"))[0])};
export const WORDS = ${JSON.stringify(said(ours))};
export const OPENS = ${JSON.stringify(said(opens))};
export function speak(LANG, WORDS) {\n${talk}return { $t, $n };\n}\n`);
