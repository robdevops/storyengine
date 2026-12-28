#!/usr/bin/env node
/* Makes library/out for the Worker: the story-only player, cut where a story's own title goes in, and the pages' script.

     node library/build.js

   out/player.bin  the player from there on, sent as it is
   out/open.bin    the script of a story's own page (open.js), with what it needs to make an app
   out/page.js     what comes before, the genres, and the hashes of the player's code for its Content-Security-Policy */
"use strict";
const fs = require("fs"), path = require("path"), crypto = require("crypto");
const { cut } = require("../scripts/storyonly.js"), { inPhone } = require("../scripts/phone.js");
const player = inPhone(cut(fs.readFileSync(path.join(__dirname, "../web/player.html"), "utf8"))), end = '<meta name="twitter:card" content="summary_large_image">\n';
const from = player.indexOf("<title>"), to = player.indexOf(end);
if (from < 0 || to < from) throw new Error("web/player.html doesn't begin as it did");
const hashes = [...player.matchAll(/<script(?: type="module")?>([^]*?)<\/script>/g)].map((m) => `'sha256-${crypto.createHash("sha256").update(m[1]).digest("base64")}'`);
if (!hashes.length) throw new Error("web/player.html has no script");
fs.mkdirSync(path.join(__dirname, "out"), { recursive: true });
fs.writeFileSync(path.join(__dirname, "out/player.bin"), player.slice(to + end.length));
fs.writeFileSync(path.join(__dirname, "out/open.bin"), ["../site/apk.js", "../site/oneskin.js", "open.js"].map((f) => fs.readFileSync(path.join(__dirname, f), "utf8")).join("\n"));
fs.writeFileSync(path.join(__dirname, "out/page.js"), `export const BEFORE = ${JSON.stringify(player.slice(0, from))}, HASHES = ${JSON.stringify(hashes.join(" "))}, LINKS = ${JSON.stringify(fs.readFileSync(path.join(__dirname, "../site/assetlinks.json"), "utf8"))}, GENRES = ${JSON.stringify(require("../site/library.js").GENRES)}, FLAME = ${JSON.stringify(/<svg viewBox="24 [^]*?<\/svg>/.exec(fs.readFileSync(path.join(__dirname, "../site/index.html"), "utf8"))[0])};\n`);
