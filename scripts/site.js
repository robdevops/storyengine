#!/usr/bin/env node
/* Builds https://campfires.ink into a folder:

     node scripts/site.js OUT

   index.html     site/index.html, with the player's icon and font
   play/          the player without its parts for commercial games
   starter/       the same, on the starter story (starter/story.zip, also the download)
   example/       the same, on the Night garden story
   campfire.js    the story format for Twine */
"use strict";
const fs = require("fs"), path = require("path"), zlib = require("zlib");
const { cut } = require("./storyonly.js"), { format } = require("./twineformat.js");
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

function build(out) {
  const put = (name, data) => { const f = path.join(out, name); fs.mkdirSync(path.dirname(f), { recursive: true }); fs.writeFileSync(f, data); };
  const read = (name) => fs.readFileSync(path.join(ROOT, name), "utf8"), whole = read("web/player.html");
  const player = cut(whole).replace('content="og.png"', `content="${HOME}og.png"`);
  const icon = /<link rel="icon"[^>]*>/.exec(whole), font = /\n  ChatFig: \["300 900", "([^"]+)"/.exec(whole);
  if (!icon || !font) throw new Error("web/player.html has no icon, or no Figtree, where they were");
  put("index.html", read("site/index.html").replace("<!-- icon -->", () => icon[0]));
  put("figtree.woff2", Buffer.from(font[1], "base64"));
  put("figtree-license.txt", read("web/OFL.txt"));
  put("og.png", fs.readFileSync(path.join(ROOT, "web/og.png")));
  for (const [name, story] of [["play"], ["starter", "starter"], ["example", "testdata/night-garden"]]) {
    put(name + "/index.html", player);
    if (story) put(name + "/story.zip", zipOf(path.join(ROOT, story)));
  }
  put("campfire.js", format(whole));
}

if (require.main === module) {
  if (process.argv.length !== 3) { console.error("usage: site.js OUT"); process.exit(2); }
  try { build(process.argv[2]); } catch (e) { console.error("site: " + e.message); process.exit(1); }
}
module.exports = { build };
