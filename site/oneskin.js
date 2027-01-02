/* Leaves one skin in the player: the one a story keeps to (unless "lock skin: off", docs/campfire/looks.md), for a page or an app that
   holds only that story. Used by the app builder (site/app.html), by the editor for a web
   page of a story (site/write.js, oneLook) and by scripts/storyonly.js.

     oneSkin(page, "neon")   the page without the other skins' rules, colours, doodles and fonts,
                             and, where it has the phone of web/phone.html, their phones

   It fails when a part isn't where it was, or the page has no such skin. */
"use strict";
/* storyPage({ skin, ink }) gives what makes the page of one story from the player's: skin is the one it keeps to, "" for
   them all; ink is false for a story that isn't ink. null when nothing goes. */
function storyPage({ skin, ink }) { return skin || ink === false ? (page) => { if (skin) page = oneSkin(page, skin); return ink === false ? noInk(page) : page; } : null; }
// Whether an ink story is among files, [{name, data: its bytes}].
function inkIn(files) { return files.some((f) => /\.json$/i.test(f.name) && /^\ufeff?\s*\{\s*"inkVersion"\s*:/.test(new TextDecoder().decode(f.data.subarray(0, 4096)))); }
/* The page without its player of ink stories and ink's licence. A page whose parts aren't marked, as in an older
   ready-made app, stays as it is. What this takes out must not change for a page once made: readers' browsers make published apps again (library/open.js). */
function noInk(page) {
  const parts = page.split(/\/\* INK-(?:BEGIN|END) \*\//); if (parts.length === 1) return page;
  const licence = /<script type="text\/plain" id="inklicence">[^]*?<\/script>\n?/; if (parts.length !== 7 || !licence.test(page)) throw new Error("the player's ink isn't where it was");
  return [parts[0], "const INKPLAY = null;", parts[2], "const ink = () => null;", parts[4], parts[6]].join("").replace(licence, "");
}
function oneSkin(page, id) {
  const cutAt = (text, from, to) => {
    const a = text.indexOf(from), b = a < 0 ? -1 : text.indexOf(to, a + from.length);
    if (b < 0 || text.indexOf(from, b) >= 0) throw new Error("the player has not one " + from.trim());
    return [text.slice(0, a + from.length), text.slice(a + from.length, b), text.slice(b)];
  };
  const mine = (n) => n === id, looks = cutAt(page, "\nconst LOOKS = {\n", "\n};\n"), all = new Set();
  // each skin is a line "name: { name: …", and the lines after it; the default one is what the page starts from
  const kept = looks[1].split(/\n(?= *\w+: \{ name: )/).filter((l) => { const n = /^ *(\w+): /.exec(l)[1]; all.add(n); return mine(n) || n === "default"; });
  if (!all.has(id)) throw new Error("the player has no skin " + id);
  page = looks[0] + kept.join("\n") + looks[2];
  const doodles = cutAt(page, "\nconst DOODLES = {\n", "\n};\n");
  doodles[1] = doodles[1].split("\n").filter((l) => mine(/^ *(\w+):/.exec(l)[1])).join("\n");
  page = doodles.join("");

  if (page.includes("/* PHONE-BEGIN */")) { // (its "plain" one is no skin, and stays)
    const phone = cutAt(page, "/* PHONE-BEGIN */", "/* PHONE-END */"); phone[1] = rules(phone[1]);
    phone[2] = phone[2].replace(/<template id="ph-(\w+)"[^]*?<\/template>\n?/g, (was, n) => (mine(n) || !all.has(n) ? was : "")); page = phone.join("");
  }
  const css = cutAt(page, "/* CS-BEGIN */", "/* CS-END */");
  css[1] = rules(css[1]);
  page = css.join("");
  // its movements and fonts that nothing left uses
  const uses = (n, s) => new RegExp("(?<![\\w-])" + n + "(?![\\w-])").test(s);
  page = page.replace(/^@keyframes ([\w-]+)(?=\{)[^\n]*\n/gm, (all, n, at, whole) => (uses(n, whole.slice(0, at) + whole.slice(at + all.length)) ? all : ""));
  const fonts = cutAt(page, "\nconst CHAT_FONTS = {\n", "\n};\n"), own = kept[kept.length - 1] + css[1];
  fonts[1] = fonts[1].split("\n").filter((l) => uses(/^ *(\w+): \[/.exec(l)[1], own)).join("\n");
  return fonts.join("");

  // The rules of a style sheet, without those that are only for other skins.
  function rules(s) {
    let out = "", at = 0, from = 0; // from: where the rule being read begins
    const QUOTED = /"(?:\\[^]|[^"\\])*"|\x27(?:\\[^]|[^\x27\\])*\x27/y;
    const skip = () => { // past one comment, string or character
      if (s.startsWith("/*", at)) { at = s.indexOf("*/", at) + 2; if (at < 2) throw new Error("unclosed comment"); }
      else if (/["\x27]/.test(s[at])) { QUOTED.lastIndex = at; const m = QUOTED.exec(s); if (!m) throw new Error("unclosed string"); at += m[0].length; }
      else at++;
    };
    while (at < s.length) {
      if (s[at] === ";") { at++; out += s.slice(from, at); from = at; continue; }
      if (s[at] !== "{") { skip(); continue; }
      const head = s.slice(from, at), begin = at + 1; let depth = 0;
      do { if (s[at] === "{") depth++; else if (s[at] === "}") depth--; skip(); if (at > s.length) throw new Error("a rule that does not end"); } while (depth);
      const body = s.slice(begin, at - 1), space = /^(?:\s|\/\*[^]*?\*\/)*/.exec(head)[0], sel = head.slice(space.length); from = at;
      const told = space.replace(/\/\*[^]*?\*\/[ \t]*\n?/g, ""); // (the comments are on the skins)
      if (/^@(?:media|supports)/.test(sel)) { const b = rules(body); if (b.trim()) out += told + sel + "{" + b + "}"; }
      else if (sel[0] === "@") out += told + head.slice(space.length) + "{" + body + "}";
      else { const left = split(sel).map(only).filter(Boolean); if (left.length) out += told + left.join(",") + "{" + body + "}"; }
    }
    return out + s.slice(from);
  }
  function split(sel) { // at the commas that are in no brackets
    const out = [""]; let depth = 0;
    for (const c of sel) { if ("([".includes(c)) depth++; else if (")]".includes(c)) depth--; if (c === "," && !depth) out.push(""); else out[out.length - 1] += c; }
    return out;
  }
  function only(sel) { // the selector as it is with the one skin, "" if it is for others
    let gone = false;
    const s = sel.replace(/:is\(((?:\.\w+,?)+)\)/g, (was, list) => {
      const names = list.split(",").map((n) => n.slice(1)); if (!names.some((n) => all.has(n))) return was;
      const left = names.filter((n) => mine(n) || !all.has(n)); if (!left.length) gone = true;
      return left.length === 1 ? "." + left[0] : ":is(" + left.map((n) => "." + n).join(",") + ")";
    });
    for (const [, n] of s.matchAll(/#(?:cs|ph)\.(\w+)/g)) if (all.has(n) && !mine(n)) gone = true;
    return gone ? "" : s;
  }
}
if (typeof module !== "undefined") module.exports = { oneSkin, noInk, inkIn, storyPage };
