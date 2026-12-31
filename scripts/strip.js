#!/usr/bin/env node
/* Takes the comments and the indentation out of a page made from web/player.html, as nobody reads them there. Nothing
   else changes: every name and every line's own words stay, so that a fault's place can still be found.

     node scripts/strip.js web/player.html > index.html

   What is kept as it is: strings, regular expressions, the text of a template (`...`), blocks that are no script (the
   licences, in <script type="text/plain">), and the marks CS-BEGIN, CS-END, PHONE-BEGIN and PHONE-END, between
   which site/oneskin.js reads. */
"use strict";
const vm = require("vm");

// after these a "/" begins a regular expression, and after another word it divides
const BEFORE_RE = new Set("return typeof case do else in of instanceof new void delete throw await yield".split(" "));
const HEADED = new Set(["if", "while", "for", "with"]), MARK = /^\/\* (?:CS|PHONE)-(?:BEGIN|END) \*\/$/;

// What takes its place: a line's end where it held one, a space where two words would else be one, or nothing.
const gap = (out, note, next) => (note.includes("\n") ? "\n" : /[\w$+\-/*<]$/.test(out) && /^[\w$+\-/*>]/.test(next) ? " " : "");
// Lines without the space at their beginning and end, and without the empty ones.
const lines = (s) => s.replace(/[ \t]+(?=\n)/g, "").replace(/\n[ \t\n]+/g, "\n");

function js(s) {
  let code = "", at = 0, last = "", before = ""; // last, before: the last two words or signs
  const sign = (t) => { before = last; last = t; };
  // what stands open: "(" with whether an if, while, for or with is before it, "{", or "`{" for a ${ in a template
  const open = []; let headed = false;
  const kept = []; // the strings and the like: they stand as \0N\0 till the lines are done
  const keep = (t) => { code += "\0" + (kept.push(t) - 1) + "\0"; };
  const sticky = (re) => { re.lastIndex = at; const m = re.exec(s); return m && m[0]; };
  const fail = (why) => { throw new Error(`strip: ${why} in line ${s.slice(0, at).split("\n").length} of a script`); };
  const template = () => { // from after its ` or the } that ends a ${, to its end or its next ${
    const t = sticky(/(?:[^`\\$]|\\[^]|\$(?!\{))*(?:`|\$\{)/y); if (!t) fail("a template that does not end");
    keep(t); at += t.length;
    if (t.endsWith("${")) { open.push("`{"); sign("${"); } else sign("`");
  };
  if (s.includes("\0")) fail("a zero character");
  while (at < s.length) {
    const c = s[at];
    if (/\s/.test(c)) { code += c; at++; continue; }
    if (c === "/" && s[at + 1] === "/") { at = s.indexOf("\n", at); if (at < 0) at = s.length; continue; }
    if (c === "/" && s[at + 1] === "*") {
      const close = s.indexOf("*/", at + "/*".length), end = close + "*/".length; if (close < 0) fail("a comment that does not end");
      const t = s.slice(at, end); at = end; if (MARK.test(t)) code += t; else code += gap(code, t, s.slice(at, at + 1)); continue;
    }
    if (QUOTE.test(c)) { const t = sticky(STRING); if (!t) fail("a string that does not end"); keep(t); at += t.length; sign("`"); continue; }
    if (c === "`") { code += c; at++; template(); continue; }
    if (/\d/.test(c) || (c === "." && /\d/.test(s[at + 1]))) { const t = sticky(/(?:[\w.]|(?<=\b\d[\d.]*[eE])[+-])+/y); code += t; at += t.length; sign("0"); continue; }
    if (/[\w$#\u0080-\uffff]/.test(c)) { const t = sticky(/[\w$#\u0080-\uffff]+/y); code += t; at += t.length; sign(t); continue; }
    if (c === "/") {
      const word = /^[\w$#\u0080-\uffff]/.test(last) && !(BEFORE_RE.has(last) && before !== "."), closed = last === ")" ? !headed : /^(?:[\]}`]|re)$/.test(last) || (/^(?:\+\+|--)$/.test(last) && /[\w$)\]]$/.test(before));
      if (word || closed) { code += c; at++; sign("/"); continue; }
      const t = sticky(/\/(?:[^/\\[\n]|\\.|\[(?:[^\]\\\n]|\\.)*\])+\/\w*/y); if (!t) fail("a regular expression that does not end");
      keep(t); at += t.length; sign("re"); continue;
    }
    if (c === "(") open.push(HEADED.has(last) && before !== "." ? "head(" : "(");
    else if (c === "[" || c === "{") open.push(c);
    else if (c === ")" || c === "]" || c === "}") {
      const o = open.pop(); if (!o || { ")": "(", "]": "[", "}": "{" }[c] !== o.slice(-1)) fail("a " + c + " that nothing opened");
      headed = o === "head(";
      if (o === "`{") { code += c; at++; template(); continue; }
    }
    const t = sticky(/\+\+|--|=>/y) || c; code += t; at += t.length; sign(t);
  }
  if (open.length) fail("a " + open.pop() + " that does not end");
  return lines(code).replace(/\0(\d+)\0/g, (all, n) => kept[n]);
}

// a string on one line, in either kind of quotes
const QUOTE = /^["\x27]/, STRING = /(["\x27])(?:(?!\1)[^\\\n]|\\[^])*\1/y;

const css = (s) => aside(s, /(?<mark>["'])(?:(?!\k<mark>)[^\\]|\\[^])*\k<mark>|\burl\([^"')]*\)|\/\*[^]*?\*\//g, (t, at) => {
  if (!t.startsWith("/*") || MARK.test(t)) return t;
  return t.includes("\n") ? "\n" : /[\s{};,]/.test((s[at - 1] || " ") + (s[at + t.length] || " ")) ? "" : " ";
});

const strip = (page) => aside(page, /<!--[^]*?-->|(<(style|script)\b([^>]*)>)([^]*?)(<\/\2>)/g, (all, at, [, tag, kind, more, body, end]) => {
  if (!tag) return "";
  if (kind === "style") return tag + css(body) + end;
  if (/\b(?:type="text\/|src=)/.test(more)) return all;
  const code = js(body); if (!/\btype=/.test(more)) new vm.Script(code); // (it says where, if this can no longer be read)
  return tag + code + end;
});

// A text's lines cleaned, but for what re finds: that is as made() gives it.
function aside(s, re, made) {
  if (s.includes("\0")) throw new Error("strip: a zero character in the page");
  const kept = [], out = s.replace(re, (...m) => { const t = made(m[0], m.find((x) => typeof x === "number"), m); return /^\s?$/.test(t) ? t : "\0" + (kept.push(t) - 1) + "\0"; });
  return lines(out).replace(/\0(\d+)\0/g, (all, n) => kept[n]);
}

if (require.main === module) {
  if (process.argv.length !== 3) { console.error("usage: strip.js player.html > index.html"); process.exit(2); }
  try { process.stdout.write(strip(require("fs").readFileSync(process.argv[2], "utf8"))); } catch (e) { console.error(e.message); process.exit(1); }
}
module.exports = { strip, js, css };
