#!/usr/bin/env node
/* Cuts the parts of web/player.html that only commercial games need, and prints
   what is left: a campfire engine that plays an author's own stories (Twee, chat
   stories in Twee or ink) and holds no reader of a game's package.

     node scripts/storyonly.js web/player.html [STORY_FOLDER] > index.html

   The comments and the indentation are taken out too (scripts/strip.js).
   With the folder of a story, the page has no skin but its own, unless it says "lock skin: off",
   and plays ink only if the story is ink.

   The marks in the page, each on a line of its own, but for the last:
     [GAMES ... GAMES]            in a comment each: what is between them is cut
     [STORY-ONLY ... STORY-ONLY]  one comment: what is in it is put in the page
     a line ending "// GAMES"     is cut
   It fails on a mark without its pair, and when what is left still uses a name
   that only a cut part declares. */
"use strict";
const { strip } = require("./strip.js"), { inkIn, storyPage } = require("../site/oneskin.js");

const OPEN = /^\s*(?:\/\*|<!--) \[GAMES (?:\*\/|-->)$/, CLOSE = /^\s*(?:\/\*|<!--) GAMES\] (?:\*\/|-->)$/;
const OWN = /^\s*(?:\/\*|<!--) \[STORY-ONLY$/, OWN_END = /^\s*STORY-ONLY\] (?:\*\/|-->)$/;
const LINE = /\/\/ GAMES$/;

const cut = (page) => strip(only(page));
function only(page) {
  const kept = [], gone = [];
  let at = null, from = 0;
  page.split("\n").forEach((l, i) => {
    const bad = (why) => { throw new Error("line " + (i + 1) + ": " + why); };
    const mark = OPEN.test(l) ? "open" : CLOSE.test(l) ? "close" : OWN.test(l) ? "own" : OWN_END.test(l) ? "ownEnd" : null;
    if (!mark && /\[GAMES|GAMES\]|\[STORY-ONLY|STORY-ONLY\]/.test(l)) bad("a mark that is not written as one: " + l.trim());
    if (mark === "open" || mark === "own") { if (at) bad("a part begins inside the one of line " + from); at = mark; from = i + 1; }
    else if (mark) { if (at !== (mark === "close" ? "open" : "own")) bad("the end of a part that did not begin"); at = null; }
    else if (at === "open" || (!at && LINE.test(l))) gone.push(l);
    else kept.push(l);
  });
  if (at) throw new Error("line " + from + ": a part that does not end");
  if (!gone.length) throw new Error("nothing is marked in this page: is it cut already?");
  const left = missing(kept.join("\n"), gone);
  if (left.length) throw new Error("what is left uses what was cut: " + left.join(", "));
  return kept.join("\n");
}

// The script's code without its comments, and without the text of its plain strings.
const bare = (s) => s.replace(/\/\*[^]*?\*\//g, " ").replace(/(^|[\s;{}(),])\/\/.*$/gm, "$1").replace(/\x27(?:[^\x27\\\n]|\\.)*\x27|"(?:[^"\\\n]|\\.)*"/g, `""`);

// The names that a top-level line declares.
function declared(line) {
  const f = /^(?:async )?(?:function\*? |class )([\w$]+)/.exec(line);
  if (f) return [f[1]];
  const v = /^(?:const|let|var) (.*)$/.exec(line);
  if (!v) return [];
  const names = []; let depth = 0, next = true;
  for (const [t] of bare(v[1]).matchAll(/[\w$]+|[^\w\s]/g)) {
    if (next && /^[\w$]/.test(t)) { names.push(t); next = false; }
    else if ("([{".includes(t)) depth++; else if (")]}".includes(t)) depth--;
    else if (t === "," && depth === 0) next = true;
  }
  return names;
}

function missing(page, gone) {
  const js = bare((/\n<script>\n([^]*?)\n<\/script>/.exec(page) || [])[1] || page), out = [];
  for (const n of new Set(gone.flatMap(declared))) {
    const name = n.replace(/\$/g, "\\$"), has = (re) => new RegExp(re).test(js);
    if (!has("(?<![\\w$.])" + name + "(?![\\w$]|\\s*:)")) continue;
    if (!has("\\b(?:function|class|const|let|var)\\s+" + name + "(?![\\w$])|\\b(?:const|let|var)\\b[^\\n;]*[,{\\[]\\s*" + name + "(?![\\w$])|[(,]\\s*" + name + "\\s*(?:,[^()]*)?\\)\\s*(?:=>|\\{)")) out.push(n);
  }
  return out;
}

// The skin that the stories in a folder keep to, as the page itself reads them, "" if they don't all lock the same one.
function lockedIn(page, dir) {
  const fs = require("fs"), path = require("path");
  const files = fs.readdirSync(dir, { recursive: true }).filter((n) => /\.(?:twee|json)$/i.test(n)).sort().map((n) => ({ name: path.basename(n), text: fs.readFileSync(path.join(dir, n), "utf8") }));
  const part = (from, to) => { const a = page.indexOf(from), b = page.indexOf(to, a); if (a < 0 || b < 0) throw new Error("the page has no " + from.trim()); return page.slice(a, b + 1); };
  const code = part("\nconst stripBom", ";\n") + part("\nconst TWEE_SPECIAL", "\n/* ====") + part("\nconst SHA_K", "\n// The story's directives") + part("\nconst INKPLAY = ", "\n/* ---------- chat stories: the look")
    + part("\nconst LOOKS = ", "\n/* A doodle") + part("\nconst LOOK_VARS = ", "\n// The looks' fonts") + part("\nconst SHEET = ", "\n/* The parts a story's style sheet");
  try {
    const locks = Function("files", '"use strict";' + code + "return CHATS.stories(files).stories.map((s) => chatSkinLock(s.langs));")(files);
    return locks.every((x) => x === locks[0]) ? locks[0] || "" : "";
  } catch (e) { console.error("storyonly: the story can't be read, so every skin stays: " + e.message); return ""; }
}

// Whether the stories in a folder need the player of ink: one is ink, or KEEP_INK is set, for a ready-made app whose story is put in later (mobile/base.sh).
function inkAt(dir) {
  const fs = require("fs"), path = require("path");
  return !!process.env.KEEP_INK || inkIn(fs.readdirSync(dir, { recursive: true }).filter((n) => /\.json$/i.test(n)).map((n) => ({ name: n, data: fs.readFileSync(path.join(dir, n)) })));
}

if (require.main === module) {
  if (process.argv.length < 3 || process.argv.length > 4) { console.error("usage: storyonly.js player.html [STORY_FOLDER] > index.html"); process.exit(2); }
  try {
    const whole = require("fs").readFileSync(process.argv[2], "utf8"), page = cut(whole), dir = process.argv[3], one = dir && storyPage({ skin: lockedIn(whole, dir), ink: inkAt(dir) });
    process.stdout.write(one ? one(page) : page);
  }
  catch (e) { console.error("storyonly: " + e.message); process.exit(1); }
}
module.exports = { cut, only, inkAt };
