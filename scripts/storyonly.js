#!/usr/bin/env node
/* Cuts the parts of web/player.html that only commercial games need, and prints
   what is left: a campfire engine that plays an author's own stories (Twee, chat
   stories in Twee or ink) and holds no reader of a game's package.

     node scripts/storyonly.js web/player.html > index.html

   The marks in the page, each on a line of its own, but for the last:
     [GAMES ... GAMES]            in a comment each: what is between them is cut
     [STORY-ONLY ... STORY-ONLY]  one comment: what is in it is put in the page
     a line ending "// GAMES"     is cut
   It fails on a mark without its pair, and when what is left still uses a name
   that only a cut part declares. */
"use strict";

const OPEN = /^\s*(?:\/\*|<!--) \[GAMES (?:\*\/|-->)$/, CLOSE = /^\s*(?:\/\*|<!--) GAMES\] (?:\*\/|-->)$/;
const OWN = /^\s*(?:\/\*|<!--) \[STORY-ONLY$/, OWN_END = /^\s*STORY-ONLY\] (?:\*\/|-->)$/;
const LINE = /\/\/ GAMES$/;

function cut(page) {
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

if (require.main === module) {
  if (process.argv.length !== 3) { console.error("usage: storyonly.js player.html > index.html"); process.exit(2); }
  try { process.stdout.write(cut(require("fs").readFileSync(process.argv[2], "utf8"))); }
  catch (e) { console.error("storyonly: " + e.message); process.exit(1); }
}
module.exports = { cut };
