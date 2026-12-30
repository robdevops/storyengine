#!/usr/bin/env node
/* Puts a Content-Security-Policy into the Android app's page: it runs the app's own code only, so that nothing written
   in a story or a package can run there. Capacitor's own script comes in before the page's rules count (Android's
   addDocumentStartJavaScript). The player for games makes code from a MonoGame game's own (new Function), so it can.

     node scripts/applock.js index.html     (changed in place) */
"use strict";
const crypto = require("crypto");

function applock(html) {
  const top = '<meta charset="utf-8">\n', mine = [...html.matchAll(/<script>([^]*?)<\/script>/g)].map((m) => ` 'sha256-${crypto.createHash("sha256").update(m[1]).digest("base64")}'`).join("");
  if (html.split(top).length !== 2 || !mine) throw new Error("applock: the page doesn't begin as it did");
  const makes = /\bnew Function\(/.test(html) ? " 'unsafe-eval'" : "";
  return html.replace(top, () => `${top}<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self'${makes}${mine}; style-src 'self' 'unsafe-inline' blob:; img-src 'self' data: blob: https:; media-src 'self' data: blob:; font-src 'self' data: blob:; connect-src 'self' data: blob: https:; base-uri 'none'; form-action 'none'">\n`);
}

if (require.main === module) {
  const fs = require("fs"), f = process.argv[2];
  if (process.argv.length !== 3) { console.error("usage: applock.js index.html"); process.exit(2); }
  try { fs.writeFileSync(f, applock(fs.readFileSync(f, "utf8"))); } catch (e) { console.error(e.message); process.exit(1); }
}
module.exports = { applock };
