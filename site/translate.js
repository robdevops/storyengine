/* A story's words apart from its workings, so that a translation is written line by line, and stays with its lines when the story changes.

     translate.segs(text)              // a passage's words: [{line, kind, who, text, still}]; still: nothing in it to translate
     translate.put(text, words, name)  // the passage again, with words[i] in place of the i-th, and name(n) for each person and chat
     translate.match(segs, pairs, pool) // what was translated before, [[kind, was, now]], found again for each: {was, now} or null
     translate.adopt(story, other)     // a translated story file (as twee.read has it) as {title, names, passages, whole, more, rest}, and how many passages of it are the story's
     translate.marks(story, passages, tr) // what the file made of tr can't show by its lines, for its StoryData: adopt reads it back

   passages: {name: pairs}; whole: {name: [the passage it was made from, its text]}, for one whose lines aren't the story's;
   more: passages the story doesn't have; rest: settings of its own; title: only when it differs;
   spare: pairs whose line the story doesn't have now, for when it is back. Looked up by name, so without a prototype (none, plain). */
"use strict";
const translate = (() => {
  const none = () => Object.create(null), fresh = () => ({ names: none(), passages: none(), whole: none(), more: [], rest: [] }), plain = (tr) => { for (const k of ["names", "passages", "whole"]) tr[k] = Object.assign(none(), tr[k]); return tr; };
  const low = (s) => s.trim().toLowerCase(), LONG = /\s+(?:\d+(?:\.\d+)?[smhd])+$/, QUIET = /^(?:set|if|else|else if|end if|wait|skip|time|music|sound)(?: |$)/, LINK = /\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g, SAID = /^(\s*)([^:[\]\n]{1,30}):\s+/;
  const still = (t) => !/\p{L}/u.test(t.replace(/\$\w+/g, ""));
  // a line's words and names, by place. lone: its passage's only choice has no words of its own, so that nobody sees it
  function cut(l, lone) {
    const parts = [], names = [], add = (kind, from, text) => { const t = text.trim(); if (t) parts.push({ kind, from: from + text.indexOf(t), to: from + text.indexOf(t) + t.length, text: t }); }, name = (from, text) => { const t = text.trim(); if (t) names.push({ from: from + text.indexOf(t), to: from + text.indexOf(t) + t.length, text: t }); };
    if (/^\s*(?:\/\/|<<.*>>\s*$|$)/.test(l)) return { parts, names };
    const m = SAID.exec(l), at = m ? m[0].length : 0, b = l.slice(at), who = m ? m[2].trim() : ""; if (m) name(m[1].length, m[2]);
    if (b.includes("[[")) {
      let end = 0; const gap = (to) => { const t = b.slice(end, to); if (!still(t)) add("text", at + end, t); };
      for (const k of b.matchAll(LINK)) { gap(k.index); end = k.index + k[0].length; const pic = /^\s*picture [^:|]+\.\w+ *(:|$)/.exec(k[1]); if (pic) { if (pic[1]) add("caption", at + k.index + 2 + pic[0].length, k[1].slice(pic[0].length)); } else if (k[2] || !lone) { add("choice", at + k.index + 2, k[1]); if (!k[2] && parts.length) parts.at(-1).to2 = k[1].trim(); } }
      gap(b.length); return { parts, names, who };
    }
    const c = /^(\s*\[)(.*?)\s*\]\s*$/.exec(b); if (!c) { add("text", at, b); return { parts, names, who }; }
    const i = c[2], from = at + c[1].length, w = /^\S*/.exec(i)[0], rest = i.slice(w.length), r = from + w.length; let x; if (QUIET.test(i)) return { parts, names, who };
    if (/^(?:picture|video|voice)$/.test(w)) { if ((x = /^ [^:]+\.\w+ *:/.exec(rest))) add("caption", r + x[0].length, rest.slice(x[0].length)); }
    else if (w === "location") add("place", r, rest); else if (w === "day" || w === "checkpoint") add(w, r, rest);
    else if (w === "ending") { const n = rest.indexOf(":"); add("ending", r, n < 0 ? rest : rest.slice(0, n)); if (n >= 0) add("last", r + n + 1, rest.slice(n + 1)); }
    else if (w === "ask") { if ((x = /^ \w+ /.exec(rest))) add("ask", r + x[0].length, rest.slice(x[0].length)); }
    else if (w === "chat") name(r, rest); else if (w === "group") { const n = rest.indexOf(":"); name(r, n < 0 ? rest : rest.slice(0, n)); if (n >= 0) { let o = r + n + 1; for (const p of rest.slice(n + 1).split(",")) { name(o, p); o += p.length + 1; } } }
    else if (w === "profile") { if ((x = /^( [^:]+?)(?: [^\s:]+\.\w+)?( *:|$)/.exec(rest))) { name(r, x[1]); if (x[2]) add("profile", r + x[0].length, rest.slice(x[0].length)); } }
    else if ((x = /^(.*\S) (?:joined|left)$/.exec(i))) name(from, x[1]); else add("system", from, i.replace(LONG, ""));
    return { parts, names, who };
  }
  const alone = (text) => { const l = [...text.replace(/^[ \t]*\/\/.*$/gm, "").matchAll(LINK)]; return l.length === 1 && !l[0][2]; };
  const segs = (text) => { const lone = alone(text); return text.split("\n").flatMap((l, line) => { const c = cut(l, lone); return c.parts.map((p) => ({ line, kind: p.kind, who: c.who || "", text: p.text, still: still(p.text) })); }); };
  // words as they can stand in their place: no line of its own, no brackets, which would end it
  function fit(now, p, who) {
    let t = now.replace(/\s*\n\s*/g, " ").trim(); if (!/[[\]]/.test(p.text) || p.kind !== "text") t = t.replace(/\[/g, "(").replace(/\]/g, ")"); if (p.kind === "choice") t = t.replace(/\|/g, "/"); if (p.kind === "ending") t = t.replace(/\s*:/g, " –");
    if (p.kind === "text" && !who && SAID.test(t)) t = t.replace(/:\s/, " – "); return p.to2 ? `${t}|${p.to2}` : t;
  }
  function put(text, words, name = (n) => n) {
    const lone = alone(text); let n = 0;
    return text.split("\n").map((l) => { const c = cut(l, lone), all = [...c.parts.map((p) => [p.from, p.to, words[n++], p]), ...c.names.map((p) => [p.from, p.to, name(p.text)])].sort((a, b) => b[0] - a[0]); for (const [a, b, now, p] of all) if (now) l = l.slice(0, a) + (p ? fit(now, p, c.who) : now) + l.slice(b); return l; }).join("\n");
  }
  // how alike two texts are, from 0 to 1: by the pairs of letters they share, which works in any script
  const pairsOf = (t) => { const s = ` ${low(t)} `, m = new Map(); for (let at = 1; at < s.length; at++) { const k = s[at - 1] + s[at]; m.set(k, (m.get(k) || 0) + 1); } return m; };
  const alike = (a, b) => { const x = pairsOf(a), y = pairsOf(b); let n = 0; for (const [k, v] of x) n += Math.min(v, y.get(k) || 0); return 2 * n / (low(a).length + low(b).length + 2); };
  function match(list, pairs = [], pool = new Map()) {
    const A = list.length, B = pairs.length, out = list.map(() => null), used = new Set(), same = (i, j) => list[i].kind === pairs[j][0] && list[i].text === pairs[j][1], take = (i, j) => { out[i] = { was: pairs[j][1], now: pairs[j][2] }; used.add(j); };
    let a = 0, z = 0; while (a < A && a < B && same(a, a)) { take(a, a); a++; } while (z < A - a && z < B - a && same(A - 1 - z, B - 1 - z)) { take(A - 1 - z, B - 1 - z); z++; }
    const h = A - a - z, w = B - a - z; // what changed is in between: the lines that are the same there, then those most alike, in their order
    if (h && w) { const best = Array.from({ length: h + 1 }, () => new Float64Array(w + 1)), worth = (i, j) => { if (same(a + i, a + j)) return 100; if (list[a + i].kind !== pairs[a + j][0]) return 0; const s = alike(list[a + i].text, pairs[a + j][1]); return s < .3 ? 0 : 10 * s; }, W = Array.from({ length: h }, (_, i) => Array.from({ length: w }, (_, j) => worth(i, j)));
      for (let i = h - 1; i >= 0; i--) for (let j = w - 1; j >= 0; j--) best[i][j] = Math.max(best[i + 1][j], best[i][j + 1], W[i][j] ? W[i][j] + best[i + 1][j + 1] : 0);
      for (let i = 0, j = 0; i < h && j < w;) if (W[i][j] && best[i][j] === W[i][j] + best[i + 1][j + 1]) take(a + i++, a + j++); else if (best[i][j] === best[i + 1][j]) i++; else j++; }
    // a line that moved, here or from another passage
    list.forEach((s, i) => { if (out[i]?.now) return; const j = pairs.findIndex((p, j) => !used.has(j) && p[2] && same(i, j)); if (j >= 0) { take(i, j); return; } const now = pool.get(s.kind + "\n" + s.text); if (now && (!out[i] || out[i].was !== s.text || !out[i].now)) out[i] = { was: s.text, now }; });
    return out;
  }
  // a passage's workings: its lines with every word and name taken out
  const bones = (text) => { const lone = alone(text); return text.split("\n").map((l) => { const c = cut(l, lone), all = [...c.parts.map((p) => [p.from, p.to, "\u0001" + p.kind + (p.to2 ? "|" + p.to2 : "")]), ...c.names.map((p) => [p.from, p.to, "\u0002"])].sort((a, b) => b[0] - a[0]); if (/^\s*\/\//.test(l)) return ""; for (const [a, b, s] of all) l = l.slice(0, a) + s + l.slice(b); return l.replace(/\s+/g, " ").trim().replace(/\| ?([^\]|]+)\]\]/g, (m, t) => `|${low(t)}]]`); }).filter(Boolean).join("\n"); };
  const namesIn = (text) => text.split("\n").flatMap((l) => cut(l).names.map((n) => n.text));
  function adopt(story, other) {
    const mine = new Map(story.passages.map((p) => [low(p.title), p])), votes = new Map(), out = fresh(), fits = []; let known = 0;
    const own = other.data.editor || {}, list = (l) => (Array.isArray(l) ? l.filter(Array.isArray) : []), noted = new Map(list(own.lines).map(([t, i, was, now]) => [i + "\n" + low(String(t)), [String(was), now]])), made = new Map(list(own.whole).map(([t, was]) => [low(String(t)), String(was)]));
    if (other.title && other.title !== story.title && other.title !== own.title) out.title = other.title;
    for (const q of other.passages) { const p = mine.get(low(q.title)); if (!p) { out.more.push({ title: q.title, tags: q.tags, meta: q.meta, text: q.text }); continue; } known++; if (bones(p.text) !== bones(q.text)) { out.whole[p.title] = [made.get(low(q.title)) ?? p.text, q.text]; continue; }
      const a = namesIn(p.text), b = namesIn(q.text); a.forEach((n, i) => { const v = votes.get(low(n)) || votes.set(low(n), new Map()).get(low(n)); v.set(b[i], (v.get(b[i]) || 0) + 1); }); fits.push([p, q, a, b]); }
    for (const [n, v] of votes) { const [now] = [...v].sort((a, b) => b[1] - a[1])[0]; if (low(now) !== n) out.names[n] = now; }
    for (const [p, q, a, b] of fits) { if (a.some((n, i) => low(out.names[low(n)] || n) !== low(b[i]))) { out.whole[p.title] = [made.get(low(q.title)) ?? p.text, q.text]; continue; } const x = segs(p.text), y = segs(q.text), l = x.map((s, i) => { const m = noted.get(i + "\n" + low(q.title)); return m && m[1] === y[i].text ? [s.kind, ...m] : [s.kind, s.text, y[i].text === s.text ? "" : y[i].text]; }); if (l.some((s) => s[2])) out.passages[p.title] = l; }
    for (const q of other.rest) { const r = story.rest.find((x) => x.title === q.title); if (!q.tags.includes("stylesheet") && (!r || r.text.trim() !== q.text.trim())) out.rest.push({ title: q.title, tags: q.tags, meta: q.meta, text: q.text }); }
    return { tr: out, known };
  }
  // every name of a line, changed: for a person's new name in the story itself too
  const rename = (text, name) => put(text, [], name);
  // the whole story in the other language, as twee.write takes it
  const poolOf = (tr) => new Map([tr.spare || [], ...Object.values(tr.passages)].flatMap((l) => l.filter((p) => p[2]).map((p) => [p[0] + "\n" + p[1], p[2]])));
  const naming = (tr) => (n) => tr.names[low(n)] || n;
  function text(p, tr, pool = poolOf(tr)) { if (tr.whole[p.title]) return tr.whole[p.title][1]; return put(p.text, match(segs(p.text), tr.passages[p.title], pool).map((m) => m && m.now), naming(tr)); }
  // the lines whose own in the story have changed since, and those left as they are, [passage, place, was, now]; the text a passage kept as a whole was made from, when it has changed; and the story's title.
  // passages: as they stand in the file. A line a translator changes there is not what was noted, so its note is off
  function marks(story, passages, tr) {
    const pool = poolOf(tr), own = { title: story.title }, lines = [], whole = [];
    story.passages.forEach((p, k) => { const w = tr.whole[p.title]; if (w) { if (w[0] !== p.text) whole.push([p.title, w[0]]); return; } const s = segs(p.text), m = match(s, tr.passages[p.title], pool), t = segs(passages[k].text); if (t.length === s.length) s.forEach((x, i) => { if (!x.still && m[i]?.now && (m[i].was !== x.text || t[i].text === x.text)) lines.push([p.title, i, m[i].was, t[i].text]); }); });
    if (lines.length) own.lines = lines; if (whole.length) own.whole = whole; return own;
  }
  // how far a passage is: its lines to translate, those done, and those whose line in the story has changed since
  function count(p, tr, pool = poolOf(tr)) { const s = segs(p.text), n = s.filter((x) => !x.still).length; if (tr.whole[p.title]) return { n: n || 1, done: n || 1, old: tr.whole[p.title][0] === p.text ? 0 : 1 }; const m = match(s, tr.passages[p.title], pool); return { n, done: s.filter((x, i) => !x.still && m[i]?.now).length, old: s.filter((x, i) => !x.still && m[i]?.now && m[i].was !== x.text).length }; }
  return { segs, put, match, adopt, marks, fresh, plain, rename, poolOf, naming, text, count, low };
})();
