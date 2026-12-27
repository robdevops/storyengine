#!/usr/bin/env node
/* Makes library/out for the Worker: the story-only player, cut where a story's own title goes in.

     node library/build.js

   out/files/player.txt  the player from there on, sent as it is
   out/page.js           what comes before, the genres, and the hashes of the player's code for its Content-Security-Policy */
"use strict";
const fs = require("fs"), path = require("path"), crypto = require("crypto");
const { cut } = require("../scripts/storyonly.js"), { inPhone } = require("../scripts/phone.js");
const player = inPhone(cut(fs.readFileSync(path.join(__dirname, "../web/player.html"), "utf8"))), end = '<meta name="twitter:card" content="summary_large_image">\n';
const from = player.indexOf("<title>"), to = player.indexOf(end);
if (from < 0 || to < from) throw new Error("web/player.html doesn't begin as it did");
const hashes = [...player.matchAll(/<script(?: type="module")?>([^]*?)<\/script>/g)].map((m) => `'sha256-${crypto.createHash("sha256").update(m[1]).digest("base64")}'`);
if (!hashes.length) throw new Error("web/player.html has no script");
fs.mkdirSync(path.join(__dirname, "out/files"), { recursive: true });
fs.writeFileSync(path.join(__dirname, "out/files/player.txt"), player.slice(to + end.length));
fs.writeFileSync(path.join(__dirname, "out/page.js"), `export const BEFORE = ${JSON.stringify(player.slice(0, from))}, HASHES = ${JSON.stringify(hashes.join(" "))}, GENRES = ${JSON.stringify(require("../site/library.js").GENRES)};\n`);
