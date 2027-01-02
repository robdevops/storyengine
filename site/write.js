const ICON = { past: "M4.200 13.500a8 8 0 1 0 .300-4M4 4.500v5h5M12 7.500V12l3.200 2", desk: "M3 4h18v12H3zM12 16v4M8 20h8", anew: "M6 5v14M19 5l-10 7 10 7z", gear: "M10.300 3h3.400l.5 2.600 1.900 1.100 2.500-.9 1.700 2.900-2 1.700v2.200l2 1.700-1.700 2.900-2.500-.9-1.900 1.100-.5 2.600h-3.400l-.5-2.600-1.900-1.100-2.500.9-1.700-2.900 2-1.700v-2.200l-2-1.700 1.700-2.900 2.500.9 1.900-1.100zM12 8.700a2.800 2.800 0 1 0 0 5.600a2.800 2.800 0 1 0 0-5.600", ahead: "M4 6l7 6-7 6zM13 6l7 6-7 6z", keep: "M20 4v5h-5M19.500 9A8.500 8.500 0 1 0 20.500 12M9.500 9.500l5 5M14.500 9.500l-5 5", sink: "M12 4v10.500M7.500 10l4.500 4.500 4.500-4.500M5 19.500h14", rise: "M12 15V4.500M7.500 9L12 4.500 16.500 9M5 19.500h14", prev: "M10 6l-6 6 6 6M13.500 12a3.500 3.500 0 1 0 7 0a3.500 3.500 0 1 0-7 0", next: "M14 6l6 6-6 6M3.500 12a3.500 3.500 0 1 0 7 0a3.500 3.500 0 1 0-7 0", sets: "M6.500 4h-.5a2.500 2.500 0 0 0-2.500 2.500v2.700c0 1.700-.7 2.800-1.800 2.800 1.100 0 1.800 1.100 1.800 2.800v2.700a2.500 2.500 0 0 0 2.500 2.500h.5M17.500 4h.5a2.500 2.500 0 0 1 2.500 2.500v2.700c0 1.700.7 2.800 1.800 2.800-1.100 0-1.800 1.100-1.800 2.800v2.700a2.500 2.500 0 0 1-2.500 2.500h-.5M9.800 9.800l4.400 4.400M14.200 9.800l-4.400 4.400", disk: "M5 4h11l3 3v13H5zM8.500 4v4.500h6V4M8.500 20v-6h7v6", diskbad: "M5 4h11l3 3v13H5zM12 8.500v5M12 16.500v.01", padlock: "M6 11h12v9H6zM8.500 11V8a3.500 3.500 0 0 1 7 0v3", cloudok: "M7 18.500a4.500 4.500 0 0 1-.4-9A5.800 5.800 0 0 1 17.700 8.300a5.200 5.200 0 0 1-.4 10.200zM9 13.200l2.200 2.200 4-4.200", cloudwait: "M7 18.500a4.500 4.500 0 0 1-.4-9A5.800 5.800 0 0 1 17.700 8.300a5.200 5.200 0 0 1-.4 10.200zM12 16v-5M9.800 13L12 10.800l2.200 2.200", cloudoff: "M7 18.500a4.500 4.500 0 0 1-.4-9A5.800 5.800 0 0 1 17.700 8.300a5.200 5.200 0 0 1-.4 10.200zM4 4.500l16 16", cloudout: "M7 18.500a4.500 4.500 0 0 1-.4-9A5.800 5.800 0 0 1 17.700 8.300a5.200 5.200 0 0 1-.4 10.200z", cloudbad: "M7 18.500a4.500 4.500 0 0 1-.4-9A5.800 5.800 0 0 1 17.700 8.300a5.200 5.200 0 0 1-.4 10.200zM12 10.500v3M12 16v.01", tag: "M3.500 4h8l9 9-7.500 7.500-9-9zM8 8.500v.01", code: "M7.500 3.500h9a4 4 0 0 1 4 4v9a4 4 0 0 1-4 4h-9a4 4 0 0 1-4-4v-9a4 4 0 0 1 4-4zM10 8.500L6.500 12l3.500 3.500M14 8.500l3.500 3.500-3.500 3.500", box: "M3.500 4.500h17v4.500h-17zM5 9v10.500h14V9M10 13h4", globe: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M3 12h18M12 3c-5.500 5-5.500 13 0 18M12 3c5.500 5 5.500 13 0 18", folder: "M3.500 19V5.500h6l2 2.500h7v3M3.500 19l3-8h15l-3 8z", tongues: "M3 6h10M8 4v2M11 6c-1 4-4 7-7.500 8.500M5.500 9c1 2.500 3 4.500 5.500 5.500M12.500 20.500l4.200-10 4.200 10M14 17.500h5.500", books: "M4 4.500h4v15H4zM8 4.500h4v15H8zM13 6l4-1 3.500 14-4 1z", cloud: "M7.500 18H7a4 4 0 0 1-.5-8a5.500 5.500 0 0110.700-1a4.500 4.500 0 0 1-.2 9h-.5M12 11.500v8.500M9 17l3 3 3-3", android: "M3 17.500a9 9 0 0 1 18 0zM7.500 9.700L5.500 6.300M16.500 9.700l2-3.400M8.300 14v.01M15.700 14v.01", note: "M4 6h16v12H4zM8 10.500h8M10 14h4", tick: "M5 12.500l4.500 4.500L19 7.500", speech: "M4 4h16v13H11l-5 4v-4H4zM8 9h8M8 12.500h5", place: "M12 21c4-5 7-8 7-12a7 7 0 1 0-14 0c0 4 3 7 7 12zM12 6.5a2.5 2.5 0 1 0 0 5a2.5 2.5 0 1 0 0-5", sound: "M4 9.5v5h3.5L12 19V5L7.500 9.500zM15.500 9a4.200 4.200 0 0 1 0 6M18 6.500a8 8 0 0 1 0 11", music: "M9 17.500V5l10-2v12.500M9 17.500a2.500 2.500 0 11-5 0a2.500 2.500 0 11 5 0M19 15.500a2.500 2.500 0 11-5 0a2.500 2.500 0 11 5 0", quiet: "M9 17.500V10M9 5l10-2v11M9 17.500a2.500 2.500 0 11-5 0a2.500 2.500 0 11 5 0M3 3l18 18", type: "M3 7h18v10H3zM7 10v4M10 14h7", enter: "M9 4.500a3.500 3.500 0 1 0 0 7a3.500 3.500 0 1 0 0-7M2.500 20a6.500 6.500 0 0113 0M19 8v6M16 11h6", leave: "M9 4.500a3.500 3.500 0 1 0 0 7a3.500 3.500 0 1 0 0-7M2.500 20a6.500 6.500 0 0113 0M16 11h6", hash: "M9 4L7 20M17 4l-2 16M4 9h16M4 15h16", words: "M4 7h16M4 12h16M4 17h9", people: "M9 5a3.5 3.5 0 1 0 0 7a3.5 3.5 0 1 0 0-7M2.5 20a6.5 6.5 0 0113 0M16 5.3a3.5 3.5 0 0 1 0 6.4M18.5 14.6a6.5 6.5 0 0 1 3 5.4", person: "M12 4a4 4 0 1 0 0 8a4 4 0 1 0 0-8M4.5 21a7.5 7.5 0 0115 0", send: "M12 19V5M6 11l6-6 6 6", film: "M5 5h9a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2zM16 10.5l5-3v9l-5-3", mic: "M12 3a3 3 0 0 1 3 3v5a3 3 0 0 1-6 0V6a3 3 0 0 1 3-3zM5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21", opened: "M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM3 9.5h18", lowered: "M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM7 15.5h10", plus: "M12 5v14M5 12h14", minus: "M5 12h14", x: "M6 6l12 12M18 6L6 18", menu: "M4 7h16M4 12h16M4 17h16", into: "M10 7H8a4 4 0 000 8h2M14 7h2a4 4 0 014 4M9 11h5M21 17.5h-8M16 14.5l-3 3 3 3", join: "M3 4h7v6H3zM14 14h7v6h-7zM10 7h4a3 3 0 0 1 3 3v3M14.5 10.5L17 13l2.5-2.5", copy: "M6 3h7a3 3 0 013 3v7a3 3 0 01-3 3H6a3 3 0 01-3-3V6a3 3 0 013-3zM19.500 8.500a3 3 0 011.500 2.600V18a3 3 0 01-3 3h-6.900a3 3 0 01-2.600-1.500", put: "M4 5v14M20 12H8M12 8l-4 4 4 4", trash: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5", grid: "M5.5 4h3q1.5 0 1.5 1.5v3q0 1.5-1.5 1.5h-3q-1.5 0-1.5-1.5v-3q0-1.5 1.5-1.5zM5.5 14h3q1.5 0 1.5 1.5v3q0 1.5-1.5 1.5h-3q-1.5 0-1.5-1.5v-3q0-1.5 1.5-1.5zM15.5 4h3q1.5 0 1.5 1.5v3q0 1.5-1.5 1.5h-3q-1.5 0-1.5-1.5v-3q0-1.5 1.5-1.5zM15.5 14h3q1.5 0 1.5 1.5v3q0 1.5-1.5 1.5h-3q-1.5 0-1.5-1.5v-3q0-1.5 1.5-1.5z", search: "M11 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14M16 16l5 5", back: "M19 12H5M11 6l-6 6 6 6", undo: "M8 5L4 9l4 4M4 9h10a5 5 0 0 1 0 10h-4", redo: "M16 5l4 4-4 4M20 9H10a5 5 0 0 0 0 10h4", help: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M9.5 9.5a2.5 2.5 0 11 3.5 2.3c-.7.3-1 .9-1.0 1.7M12 17v.01", panel: "M6.5 5h11a3.5 3.5 0 0 1 3.5 3.5v7a3.5 3.5 0 0 1-3.5 3.5h-11A3.5 3.5 0 0 1 3 15.5v-7A3.5 3.5 0 0 1 6.5 5zM16.5 9v6", up: "M12 16V4M7 9l5-5 5 5M4 15v5h16v-5", again: "M5 4v6h6M5.5 10a7.5 7.5 0 11-.6 5", moon: "M20 14A8.5 8.5 0 11 10 4a7 7 0 0 0 10 10z", sun: "M12 8a4 4 0 1 0 0 8a4 4 0 1 0 0-8M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.4 1.4M17.6 17.6L19 19M5 19l1.4-1.4M17.6 6.4L19 5", pin: "M12 21s7-6.5 7-11a7 7 0 0 0-14 0c0 4.5 7 11 7 11zM12 7.5a2.5 2.5 0 1 0 0 5a2.5 2.5 0 1 0 0-5", fit: "M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5", pen: "M4 20l1-4L16 5l3 3L8 19zM14 7l3 3", play: "M7 4l13 8-13 8z", palette: "M12 3a9 9 0 0 0 0 18c1.5 0 2-1.0 1.5-2-.7-1.5.3-3 2-3H18a3 3 0 0 0 3-3c0-5.5-4-10-9-10zM7.5 12v.01M9.5 7.5v.01M14.5 7.5v.01M17 11v.01", home: "M4 11l8-7 8 7M6 10v10h12V10", message: "M4 5h16v11H10l-5 4v-4H4z", choice: "M4 5h16v5H4zM4 14h16v5H4z", picture: "M4 5h16v14H4zM4 16l5-5 5 5L16 14l4 4M15 9v.01", clock: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M12 7v5l3 2", fork: "M12 21v-7L6 8V3M12 14l6-6V3", mark: "M7 3h10v18l-5-4-5 4z", flag: "M6 21V4h12l-3 4 3 4H6", chat: "M3 4h12v8H9l-3 3v-3H3zM18 9h3v8h-2v3l-3-3h-6v-2", map: "M9 4L3 6v14l6-2 6 2 6-2V4l-6 2zM9 4v14M15 6v14", phone: "M7 3h10v18H7zM11 18h2", skip: "M5 5l9 7-9 7zM18 5v14", Small: "M8 9h8v6H8z", Wide: "M3 9h18v6H3z", Tall: "M8 3h8v18H8z", Large: "M3 4h18v16H3z" };
// a button is an icon; its words are the tooltip, and what a screen reader says
// lists and dates as the page's language has them: commas(["a", "b"])
// the words of a passage. Japanese and Chinese have no spaces between them, so the browser finds them there
const passageWords = new WeakMap(), byWord = new Intl.Segmenter(LANG, { granularity: "word" });
const wordsIn = (p) => { const was = passageWords.get(p); if (was?.text === p.text) return was.n; const n = /[\u3040-\u30ff\u4e00-\u9fff]/.test(p.text) ? [...byWord.segment(p.text)].filter((x) => x.isWordLike).length : p.text.split(/\s+/).length; passageWords.set(p, { text: p.text, n }); return n; };
const commas = (l) => new Intl.ListFormat(LANG, { style: "narrow", type: "conjunction" }).format(l), REGION = (navigator.languages || []).find((l) => l.toLowerCase().split("-")[0] === LANG) || LANG, whenOf = (t) => new Date(t).toLocaleString(REGION, { dateStyle: "medium", timeStyle: "short" });
const svg = (i) => `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${ICON[i]}"/></svg>`, ib = (icon, words, more = "") => `<button data-i="${icon}" aria-label="${esc(words)}" ${more}>${svg(icon)}</button>`;
{ const s = new CSSStyleSheet(); s.insertRule(`body.over::after{content:${JSON.stringify($t("Drop it here"))}}`); document.adoptedStyleSheets = [...document.adoptedStyleSheets, s]; } // (write.css has the rest of it)
const face = (b, icon, words) => { b.dataset.i = icon; b.innerHTML = svg(icon); b.setAttribute("aria-label", words); }; document.querySelectorAll("button[data-i]").forEach((b) => face(b, b.dataset.i, b.getAttribute("aria-label")));
const $ = (i) => document.getElementById(i), esc = (s) => String(s).replace(/[&<>"']/g, (c) => `&#${c.charCodeAt()};`);
const SIZE = { Small: [170, 112], Wide: [270, 112], Tall: [170, 220], Large: [270, 200] }, SIZED = { Small: $n("Small"), Wide: $n("Wide"), Tall: $n("Tall"), Large: $n("Large") }, COLOURS = ["#dfe6f7", "#2f5fd0", "#f08a3c", "#f3c64e", "#3e9c77", "#c2548a", "#7b5cc4", "#4b5670"];
let hovered = 0; // (the passage the mouse is over on the map)
let id = 0, P = [], start = 0, sel = new Set(), open = 0, joining = 0, chosen = null;
let past = [], next = [], lastKind = "", lastAt = 0, view = { x: 0, y: 0, z: 1 };
// the passages by their number and by their name, looked up in lists that are made anew when P is another list or longer, or a name changes (rename)
let index = null; const indexed = () => { if (index?.of === P && index.n === P.length) return index; index = { of: P, n: P.length, ids: new Map(), names: new Map() }; for (const p of P) { index.ids.set(p.id, p); const k = p.title.toLowerCase(); if (!index.names.has(k)) index.names.set(k, p); } return index; };
const by = (n) => indexed().ids.get(n), named = (t) => indexed().names.get(t.trim().toLowerCase());
// what a text gives is worked out once, as a long story is drawn again at every key
const memo = (f, m = new Map()) => (t) => { let v = m.get(t); if (v === undefined) { if (m.size > 1e4) m.clear(); m.set(t, v = f(t)); } return v; };
// (a line that starts with // is the writer's own note: it is in nothing the reader sees, and no line for the arrows, labels or slips)
const live = memo((t) => t.replace(/^[ \t]*\/\/.*$/gm, ""));
const links = memo((t) => [...live(t).matchAll(/\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g)].map((m) => ({ say: m[1].trim(), to: (m[2] || m[1]).trim() })));
const toast = (t) => { const e = $("toast"); e.textContent = t; e.hidden = false; clearTimeout(toast.t); toast.t = setTimeout(() => { e.hidden = true; }, Math.max(3600, t.length * 70)); };
const pack = (swap) => JSON.stringify({ P, start, folk: [...folk], extra: [...extra], swap }); // (swap: a variable's old and new name, for the translations, which undo leaves as they are)
// one step for undo; typing in one place counts as one, up to a pause or a new line
let fresh = true;
// each passage also has an undo of its own, ten steps back, for its name, words, size and colour. id: { past, next, last }
const DEEP = 10, own = new Map(), shot = (p) => JSON.stringify([p.title, p.text, p.size, p.colour]);
const relink = (t, old, now) => t.replace(/\[\[([^\]|]+)(\|([^\]]+))?\]\]/g, (m, a, b, c) => (c || a).trim().toLowerCase() === old.toLowerCase() ? `[[${a}|${now}]]` : m);
// takes the choices to deleted passages (gone: is this name one?) out of a text, each with its line, and a condition left empty by that.
// Within a sentence of a plain Twee story the words are kept; macros on the line always are. Notes of the writer are skipped
function unlink(t, gone) {
  const LINK = /\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g, WORD = /[\p{L}\p{N}]/u, dead = (a, b) => gone((b || a).trim()), IF = /^\s*(?:\[if\b[^\]]*\]|<<if\b[^]*?>>)\s*$/i, END = /^\s*(?:\[end ?if\]|<<(?:endif|\/if)>>)\s*$/i, out = [], from = t.split("\n");
  for (let n = 0; n < from.length; n++) {
    const l = from[n]; if (/^[ \t]*\/\//.test(l) || ![...l.matchAll(LINK)].some((m) => dead(m[1], m[2]))) { out.push(l); continue; }
    const prose = WORD.test(l.replace(LINK, "").replace(/<<[^]*?>>|\[[^\]]*\]/g, "")), now = l.replace(LINK, (m, a, b) => !dead(a, b) ? m : prose && !/^\s*picture\s/i.test(a) ? a.split("^")[0].trim() : "").replace(/<<if\b[^]*?>>\s*<<(?:endif|\/if)>>/gi, "");
    if (WORD.test(now)) out.push(now.trimEnd()); else while (out.length && IF.test(out.at(-1)) && n + 1 < from.length && END.test(from[n + 1])) { out.pop(); n++; }
  }
  return out.join("\n");
}
// a passage has a new name: the steps kept for the others change with it, or an undo there would lead to a name that is gone
const relinkOwn = (old, now) => rewriteOwn((t) => relink(t, old, now));
function rewriteOwn(change) { const f = (j) => { const a = JSON.parse(j); a[1] = change(a[1]); return JSON.stringify(a); }; for (const h of own.values()) { h.past = h.past.map(f); h.next = h.next.map(f); h.last = f(h.last); } }
function note() { for (const p of P) { const now = shot(p), h = own.get(p.id); if (!h) own.set(p.id, { past: [], next: [], last: now }); else if (h.last !== now) { if (fresh || !lastKind || !h.past.length) h.past = [...h.past, h.last].slice(-DEEP); h.next = []; h.last = now; } } fresh = false; }
function rename(p, v) { const old = p.title; let n = 0; for (const q of P) { const t = relink(q.text, old, v); n += links(q.text).filter((l) => l.to.toLowerCase() === old.toLowerCase()).length; q.text = t; } relinkOwn(old, v); moveTold([[old, v]]); p.title = v; index = null; const b = run.been; if (b) { b.seen = Object.fromEntries(Object.entries(b.seen).map(([k, x]) => [k === old ? v : k, x])); if (b.last === old) b.last = v; } return n; }
function backOwn(id, redo) {
  const p = by(id), h = own.get(id), from = h && (redo ? h.next : h.past), to = h && (redo ? h.past : h.next); if (!p || !from.length) return; step(); to.push(h.last); const was = p.text; let [title, , size, colour] = JSON.parse(from.at(-1));
  if (title !== p.title && !(named(title) && named(title) !== p)) rename(p, title); const text = JSON.parse(from.pop())[1]; Object.assign(p, { text, size, colour }); h.last = shot(p); lastKind = ""; draw(); replay();
  const w = win(id); if (w && was !== text) { let n = 0; while (n < was.length && n < text.length && was.at(-1 - n) === text.at(-1 - n)) n++; w.text.focus(); w.text.setSelectionRange(text.length - n, text.length - n); }
}
function step(kind = "", swap) { const now = Date.now(); if (!kind || kind !== lastKind || now - lastAt > 1500) { past.push(pack(swap)); next = []; fresh = true; } lastKind = kind; lastAt = now; }
function back(from, to) { if (!from.length) return; const j = JSON.parse(from.pop()), [a, b] = j.swap || []; to.push(pack(a && [b, a])); if (a) told(b, a); const names = new Map(P.map((p) => [p.id, p.title])); { ({ P, start } = j); folk = new Map(j.folk); extra = new Map(j.extra); } lastKind = ""; const moved = P.filter((p) => names.has(p.id) && names.get(p.id) !== p.title).map((p) => [names.get(p.id), p.title]); for (const [x, y] of moved) relinkOwn(x, y); moveTold(moved); sel = new Set([...sel].filter(by)); draw(); replay(); }
// an ending is always black, and has its own colour back when it stops being one
const BLACK = "#000000", ends = (p) => /\[ending/.test(live(p.text)), tint = (p) => (ends(p) ? BLACK : p.colour), dot = (p) => `<i style="--c:${tint(p)}"></i>`; let pair = "", stated = "";
const dark = (h) => { const n = parseInt(h.slice(1), 16); return (n >> 16) * .3 + (n >> 8 & 255) * .59 + (n & 255) * .11 < 145; };
// the infinite loops, passages that lead on to each other by themselves, round and round, and whether an ending can be got to from the
// start: by the player's own rule (walk in web/player.html), once it is there. Only what is written counts, not where the cards are
let walker = null, strolled = null;
function paths() {
  if (!walker || !by(start)) return { rounds: [], ending: true };
  return once("paths", () => { const text = twee.write({ title: "", data: { ...D.data, start: "" }, rest: D.rest, start: by(start).title, passages: P.map((p) => ({ title: p.title, tags: p.tags, meta: null, text: p.text })) }); if (strolled?.text !== text) strolled = { text, ...(walker(text) || { rounds: [], ending: true }) }; return strolled; });
}
const loops = () => paths().rounds.map((r) => r.map(named).filter(Boolean));
const looped = (l) => $t("Infinite loop: {passages}. No choice, question, ending or [if …] leads out of it.", { passages: [...l, l[0]].map((p) => p.title).join(" → ") });
// why the story can't be published yet, each with the passages to look at
function halts() {
  const out = loops().map((l) => [looped(l), l]); if (!by(start)) out.push([$t("The story has no start. Click a passage, then “Checkpoint” and “Start the story here”."), []]);
  else if (!paths().ending) out.push([$t("No ending can be reached from the start. End the story with a line like {line}.", { line: "[ending The end]" }), [by(start)]]);
  return out;
}
function faults() {
  const round = new Set(loops().flat());
  const led = new Set([start]), out = new Map(); for (const p of P) for (const l of links(p.text)) { const t = named(l.to); if (t && t !== p) led.add(t.id); }
  for (const p of P) { const l = links(p.text), f = []; if (round.has(p)) f.push($t("Infinite loop")); if (Object.keys(slips(p)).length) f.push($t("A slip in the text")); if (!led.has(p.id)) f.push($t("Nothing leads here")); if (l.some((x) => !named(x.to))) f.push($t("Missing passage")); if (!l.length && !ends(p)) f.push($t("Dead end")); if ((live(p.text).match(/\[if /g) || []).length !== (live(p.text).match(/\[end if\]/g) || []).length) f.push($t("[if] has no [end if]")); if (f.length) out.set(p.id, f); }
  return out;
}
const box = (p) => { const [w, h] = SIZE[p.size]; return { x: p.x, y: p.y, w, h, cx: p.x + w / 2, cy: p.y + h / 2 }; };
function line(a, b) {
  const off = twos.has(b.id + " " + a.id) ? 11 : 0; // (two that lead to each other have a line each way, side by side)
  a = box(a); b = box(b); const dx = b.cx - a.cx, dy = b.cy - a.cy;
  if (Math.abs(dy) > Math.min(a.h, b.h) * .8) { const s = Math.sign(dy), x1 = a.cx + Math.max(-a.w * .3, Math.min(a.w * .3, dx * .3)) + off * s, y1 = dy > 0 ? a.y + a.h : a.y, x2 = b.cx - Math.max(-b.w * .3, Math.min(b.w * .3, dx * .3)) + off * s, y2 = dy > 0 ? b.y - 4 : b.y + b.h + 4, k = Math.max(30, Math.abs(y2 - y1) * .5) * s; return `M${x1} ${y1}C${x1} ${y1 + k} ${x2} ${y2 - k} ${x2} ${y2}`; }
  const s = Math.sign(dx) || 1, x1 = dx > 0 ? a.x + a.w : a.x, x2 = dx > 0 ? b.x - 4 : b.x + b.w + 4, k = Math.max(30, Math.abs(x2 - x1) * .5) * s; const y1 = a.cy + off * s, y2 = b.cy + off * s; return `M${x1} ${y1}C${x1 + k} ${y1} ${x2 - k} ${y2} ${x2} ${y2}`;
}
// one passage can be joined to another picked next; two only while neither leads to the other
const leads = (a, b) => links(a.text).some((l) => named(l.to) === b), canJoin = () => { const [a, b] = [...sel].map(by); return sel.size === 1 || (sel.size === 2 && !leads(a, b) && !leads(b, a)); };
const joins = () => P.flatMap((p) => [...new Set(links(p.text).map((l) => named(l.to)).filter((t) => t && t !== p))].map((t) => [p, t]));
// while the map is drawn, the characters, groups and variables are looked for once
let found = null; const once = (k, f) => (found ? (found[k] ??= f()) : f());
// a long story has only the passages and lines in and around view on the page, or every move of the map would be slow; far off they are plain blocks.
// drawn: the part of the map the page has now; lines: the two passages of each line on it; pairs: those of all lines; card: a passage's HTML
// twos: each line's two passages by number; way: the line that is picked, of which the names are shown
const MANY = 150, FAR = .3; let twos = new Set(), way = null, drawn = null, lines = [], pairs = [], card = null;
function fill() {
  const M = $("map"), W = M.clientWidth / view.z, H = M.clientHeight / view.z, x = -view.x / view.z, y = -view.y / view.z, all = P.length <= MANY, far = !all && view.z < FAR; if (!card) return;
  if (drawn && (drawn.all ? all : !all && drawn.far === far && x >= drawn.x && y >= drawn.y && x + W <= drawn.x2 && y + H <= drawn.y2 && drawn.w < W * 4)) return;
  const d = drawn = { all, far, x: x - W / 2, y: y - H / 2, x2: x + W * 1.5, y2: y + H * 1.5, w: W * 2 }, seen = (l, t, r, b) => all || (l < d.x2 && r > d.x && t < d.y2 && b > d.y);
  const at = !all && document.activeElement?.closest?.(".card")?.dataset.id; $("world").classList.toggle("far", far);
  $("cards").innerHTML = P.filter((p) => { const b = box(p); return seen(b.x, b.y, b.x + b.w, b.y + b.h); }).map(far ? block : card).join(""); if (at) $("cards").querySelector(`[data-id="${at}"]`)?.focus({ preventScroll: true });
  $("knobs").innerHTML = far ? "" : P.filter((p) => { const b = box(p); return seen(b.x, b.y, b.x + b.w, b.y + b.h) && !ends(p); }).map((p) => `<i class="${p.id === hovered ? "near" : ""}" data-from="${p.id}" title="${esc($t("Drag to the passage it leads to"))}" style="left:${box(p).cx}px;top:${p.y + box(p).h}px"></i>`).join("");
  lines = pairs.filter(([p, q]) => { const a = box(p), b = box(q); return seen(Math.min(a.x, b.x) - 60, Math.min(a.y, b.y) - 60, Math.max(a.x + a.w, b.x + b.w) + 60, Math.max(a.y + a.h, b.y + b.h) + 60); });
  const hot = ([p, q]) => sel.has(p.id) || !!way && way[0] === p.id && way[1] === q.id; lines.sort((a, b) => hot(a) - hot(b)); // (those in colour lie over the others, their heads too)
  const d1 = lines.map(([p, q]) => line(p, q)); $("lines").innerHTML = lines.map((l, n) => `<path d="${d1[n]}" marker-end="url(#${hot(l) ? "tipHot" : "tip"})" class="${hot(l) ? "hot" : ""}"/>`).join(""); $("linehits").innerHTML = d1.map((x) => `<path d="${x}"/>`).join("");
}
const block = (p) => { const { w, h } = box(p); return `<div class="card${sel.has(p.id) ? " sel" : ""}${run.at === p.id ? " now" : ""}" data-id="${p.id}" tabindex="0" role="button" aria-label="${esc(p.title)}" title="${esc(p.title)}" style="left:${p.x}px;top:${p.y}px;width:${w}px;height:${h}px;--c:${tint(p)}"></div>`; };
// passages that are dragged: only their own cards and lines move
function moveCards(moved) {
  const ids = new Set(moved.map((q) => q.id)), paths = $("lines").children, hits = $("linehits").children; for (const c of $("cards").children) if (ids.has(+c.dataset.id)) { const q = by(+c.dataset.id); c.style.left = q.x + "px"; c.style.top = q.y + "px"; }
  for (const k of $("knobs").children) if (ids.has(+k.dataset.from)) { const b = box(by(+k.dataset.from)); k.style.left = b.cx + "px"; k.style.top = b.y + b.h + "px"; }
  lines.forEach(([a, b], n) => { if (ids.has(a.id) || ids.has(b.id)) { const d = line(a, b); paths[n].setAttribute("d", d); hits[n].setAttribute("d", d); } });
}
let lastOn = 0; // the passage they were last at
// what was selected, the last at the end: {open: the window they were in, or 0, ids}. A deletion goes back to it
let trail = []; const trod = () => { if (!sel.size || drag?.box) return; const ids = [...sel], t = { open, ids }, was = trail.at(-1); if (!was || was.open !== open || was.ids.join() !== ids.join()) trail = [...trail.slice(-99), t]; };
// back to where they were before some were deleted. shutOnes: the windows those had
function goBack(shutOnes) {
  trail = trail.filter((t) => t.ids.every(by) && (!t.open || by(t.open))); const t = trail.at(-1), to = t?.open, w = to && !win(to) && shutOnes.findLast((q) => q.past.includes(to)); sel.clear(); if (open && !by(open)) open = 0; for (const q of shutOnes) if (q !== w) q.el.remove(); wins = wins.filter((q) => q === w || !shutOnes.includes(q));
  if (!t) draw(); else if (w) takeOver(w.id, to, w.past.slice(0, w.past.lastIndexOf(to))); else if (to && (win(to) || tray.includes(to))) openIt(to); else if (t.ids.length === 1) visit(by(t.ids[0])); else { sel = new Set(t.ids); open = 0; draw(); }
  if (to && win(to) && !matchMedia("(pointer:coarse)").matches) win(to).text.focus({ preventScroll: true });
}
function draw() { trod(); lastOn = picked()?.id || lastOn; for (const w of wins) if (w.text.lang !== D.lang) w.text.lang = D.lang; /* (for the spell checker) */ found = {}; try { redraw(); const pop = $("pop"), n = !pop.hidden && +pop.dataset.into, at = n && pop.contains(document.activeElement) && document.activeElement.dataset.from; if (n && by(n) && pop.dataset.kind === "into" && !linked(by(n))) pop.hidden = true; else if (n && by(n)) { const h = popList(n); if (h !== intoWas) { pop.innerHTML = intoWas = h; if (at) (pop.querySelector(`[data-from="${at}"]`) || pop.querySelector("button") || $("bar").querySelector(`[data-do=${pop.dataset.kind}]`))?.focus({ preventScroll: true }); } } } finally { found = null; } }
function redraw() {
  note(); sync(); follow(); const bad = faults(), folks = cast(), prose = isPlain(), says = (t) => !prose && (t.split("\n").some((l) => mine(SPEAKS.exec(l)?.[1].trim())) || /\[\[[^\]|]*[^\s\]|][^\]|]*\|/.test(t)), many = folks.length > 1, sets = groupsOf(); // (says: the reader does, or answers. With one character, nearly every label would say the same: the reader isn't counted)
  const told = new Map(); for (const n of jots()) { const p = jotAt(n); if (p) told.set(p.id, (told.get(p.id) || 0) + 1); }
  const known = vars(); card = (p) => { const [w, h] = SIZE[p.size], t = live(p.text), m = [[$t("Image"), "picture", /\[picture/.test(t)], [$t("Video"), "film", /\[video/.test(t)], [$t("Voice memo"), "mic", /\[voice/.test(t)], [$t("Location"), "place", /\[location/.test(t)], [$t("Sound effect"), "sound", /\[sound/.test(t)], [$t("Music"), "music", /\[music (?!off)/.test(t)], [$t("Music off"), "quiet", /\[music off\]/.test(t)], [$t("Wait"), "clock", /\[wait/.test(t) || WAITS.test(t)], [$t("Checkpoint"), "mark", /^\s*\[checkpoint /m.test(t)]].filter((x) => x[2]).map((x) => [x[0], `<span class="ic" role="img" aria-label="${esc(x[0])}" title="${esc(x[0])}">${svg(x[1])}</span>`, 31]), f = bad.get(p.id), is = win(p.id) ? "opened" : tray.includes(p.id) ? "lowered" : "", isSay = is && esc(is === "opened" ? $t("Open") : $t("Minimised")), jots = told.has(p.id) && $t("{n} note|{n} notes", { n: told.get(p.id) }), names = [...known.values()].map((v) => [v.name, v.set.includes(p.id), v.used.includes(p.id)]).filter((x) => x[1] || x[2]), tags = [...(told.has(p.id) ? [[jots, `<span class="jot" title="${esc($t("From test readers: Test notes in the menu"))}">${jots}</span>`]] : []), ...(f ? [[f[0], `<span class="bad" title="${esc(commas(f))}">${esc(f[0])}</span>`]] : []), ...m, ...names.slice(0, 4).map(([n, set, used]) => [n + (set && used ? "       " : "    "), `<span class="var" title="${esc(set ? used ? $t("Sets and uses {name}", { name: n }) : $t("Sets {name}", { name: n }) : $t("Uses {name}", { name: n }))}">${set ? svg("sets") : ""}${used ? svg("fork") : ""}${esc(n)}</span>`]), ...(names.length > 4 ? [["+9", `<span title="${esc(commas(names.slice(4).map((x) => x[0])))}">+${names.length - 4}</span>`]] : []), ...(many ? people(t) : []).map(([name, chat]) => { const c = !sets.has(low(name)) && folks.find((x) => low(x.name) === low(name)); return c ? [name, `<b class="face" role="img" aria-label="${esc(c.name)}" title="${esc(chat ? $t("{name}: opens this chat", { name: c.name }) : c.name)}" style="${look(c)}">${c.pic ? "" : esc(c.name[0].toUpperCase())}</b>`, 24] : [name + "    ", `<span class="chat" title="${esc($t("Opens this chat"))}">${svg("chat")}${esc(name)}</span>`]; }), ...(many && says(t) ? [["You", `<b class="face you" role="img" aria-label="${esc($t("You, the reader"))}" title="${esc($t("You, the reader"))}">${svg("person")}</b>`, 24]] : [])];
    let rows = 1, used = 0; for (const [x, , own] of tags) { const wide = own || Math.min(w - 18, [...x].reduce((n, c) => n + (c > "\u2e80" ? 12 : 6.6), 0) + 17); if (used && used + wide > w - 18) { rows++; used = 0; } used += wide; } const n = Math.max(0, Math.floor((h - 50 - 22 * rows) / 17.5)); // (the words give way to the labels)
    const words = (prose ? plainly(t) : t.split("\n").filter((l) => /^\w[^:[]*: *[^[]/.test(l) || /^\[ending/.test(l)).map((l) => l.replace(/^(You:[^^]*)\^.*/, "$1").replace(/^[^:]*: */, "").replace(/^\[picture [^:\]]+:? */, "").replace(/\]$/, "")).map(bare).join("\n")) || $t("Empty. Double click to write.");
    return `<div class="card${sel.has(p.id) ? " sel" : ""}${run.at === p.id ? " now" : ""}" data-id="${p.id}" tabindex="0" role="button" aria-label="${esc(p.title)}"${is ? ` aria-description="${isSay}"` : ""} style="left:${p.x}px;top:${p.y}px;width:${w}px;height:${h}px;--c:${tint(p)};--t:${dark(tint(p)) ? "#fff" : "#17203a"}"><h3>${is ? `<i title="${isSay}">${svg(is)}</i>` : ""}${p.id === start ? `<i class="start-mark" title="${esc($t("Start"))}">${svg("home")}</i>` : ""}${/\[ending/.test(t) ? `<i class="end-mark" title="${esc($t("Ending"))}">${svg("flag")}</i>` : ""}<span>${esc(p.title)}</span></h3>${n ? `<p style="--n:${n}${rows > 1 ? ";padding-bottom:0" : ""}"><span>${esc(words)}</span></p>` : ""}<footer>${tags.map((x) => x[1]).join("")}</footer></div>`; };
  pairs = joins(); twos = new Set(pairs.map(([p, q]) => p.id + " " + q.id)); if (way && ((sel.size && !(sel.size === 1 && sel.has(way.on))) || !twos.has(way.join(" ")))) way = null; drawn = null; place(); const n = bad.size, words = P.reduce((s, p) => s + wordsIn(p), 0);
  counted = { passages: $t("{n} passage|{n} passages", { n: P.length }), words: $t("{n} words|{n} words", { n: words }), check: n ? $t("{n} to check", { n }) : $t("Nothing to check") }; tell(); later(); $("bUndo").disabled = !past.length; $("bRedo").disabled = !next.length;
  const names = P.map((p) => `<option value="${esc(p.title)}">`).join(""); if (names !== listing) $("names").innerHTML = listing = names;
}
let counted = null, listing = "", barred = ""; // what the story holds and where it is kept, and which passage is selected (its card can cut the name short)
function tell() {
  const bad = readOnly || !!trouble, [icon, look, told] = keeps(), one = sel.size === 1 && by([...sel][0]);
  for (const c of ["bad", "warn", "idle"]) $("kept").classList.toggle(c, look === c); $("state").classList.toggle("bad", look === "bad"); $("state").classList.toggle("warn", readOnly); face($("kept"), icon, told); counts();
  const ends2 = !bad && way && (!one || way.on === one.id) ? way.map(by) : [], says = bad ? esc(told) : one ? dot(one) + esc(one.title) : ""; const both = ends2.map((p) => `<button type="button" data-go="${p.id}">${dot(p)}${esc(p.title)}</button>`).join(" → ") + (ends2.length ? ib("trash", $t("Delete"), "data-cut") : ""); if (says !== stated) { $("at").innerHTML = stated = says; fitTray(); } if (both !== pair) $("lineBar").innerHTML = pair = both; for (const b of $("lineBar").querySelectorAll("[data-go]")) b.setAttribute("aria-pressed", !!one && +b.dataset.go === one.id); byLine();
}
// the names of the passages an arrow joins, and a bin for it, where it was clicked. They move with the map, but not when one of the names moves it, so that the pointer stays on it
let spot = null; // where that was on the map, and where that is on the screen until the map has stopped
// the box drawn on the map with the mouse: the passages it touches are selected, and with Ctrl or ⌘ those that were stay so. It starts at a place on
// the map, so that it grows while the wheel moves that
function lasso() {
  const b = drag?.box, el = $("lasso"); el.hidden = !b?.on; if (!b?.on) return; const M = map.getBoundingClientRect(), x = (b.at[0] - M.left - view.x) / view.z, y = (b.at[1] - M.top - view.y) / view.z, l = Math.min(x, b.x), u = Math.min(y, b.y), w = Math.abs(x - b.x), h = Math.abs(y - b.y);
  Object.assign(el.style, { left: view.x + l * view.z + "px", top: view.y + u * view.z + "px", width: w * view.z + "px", height: h * view.z + "px" });
  const now = new Set([...b.had, ...P.filter((p) => { const q = box(p); return q.x < l + w && q.x + q.w > l && q.y < u + h && q.y + q.h > u; }).map((p) => p.id)]); if (now.size !== sel.size || [...now].some((n) => !sel.has(n))) { sel = now; draw(); }
}
function byLine() {
  const b = $("lineBar"); if (!way) spot = null; b.hidden = !spot || !pair || !!joining || !!tug?.moved; if (b.hidden) return; const held = going.to || performance.now() < spot.till; if (held && spot.at) { spot.x = (spot.at[0] - view.x) / view.z; spot.y = (spot.at[1] - view.y) / view.z; }
  const x = view.x + spot.x * view.z, y = view.y + spot.y * view.z, w = b.offsetWidth / 2, h = b.offsetHeight; spot.at = [x, y]; if (x < 0 || x > broad() || y < over() || y > map.clientHeight) { b.hidden = true; return; }
  b.style.left = Math.max(w + 8, Math.min(broad() - w - 8, x)) + "px"; b.style.top = (y - h - 14 < over() + 4 ? y + 18 : y - h - 14) + "px";
}
// The buttons that a passage has over it on the map and in its window alike: one list, so that both have the same ones in the same
// order. [name, icon, words, there for this selection, enabled]
// whether any passage has a link to this one
const linked = (p) => P.some((q) => links(q.text).some((l) => named(l.to) === p));
const tools = (p, many = false) => [["play", "play", $t("Play from here"), !many, true], ["mark", "flag", $t("Checkpoint"), !many, true], ["join", "join", many ? $t("Link these") : $t("Link"), true, canJoin()], ["into", "into", $t("What links here"), !many, many || linked(p)], ["looks", "palette", $t("Size and colour"), true, true], ["del", "trash", $t("Delete"), true, true]];
const beginHere = (p) => { step(); start = p.id; draw(); begin(); }, endHere = (p) => { step(); p.text = (p.text.trim() ? p.text.trimEnd() + "\n" : "") + "[ending Title: What becomes of them.]"; draw(); replay(); };
// (a checkpoint set from the map is the passage's first line, and has its name)
// a new passage near this one, which leads to it; it is then the one selected, so that another can follow
const growHere = (p) => { step(); const b = add("", p); link(p, b); sel = new Set([b.id]); draw(); replay(); const q = box(b), x = view.x + q.x * view.z, y = view.y + q.y * view.z; if (x < west() + 8 || y < over() + 60 || x + q.w * view.z > west() + broad() - 8 || y + q.h * view.z > $("map").clientHeight - 60) visit(b); toast($t("\"{from}\" now leads to \"{title}\". Change the choice's words in \"{from}\".", { from: p.title, title: b.title })); };
const markHere = (p) => { step(); p.text = `[checkpoint ${p.title.replace(/[[\]|{}]/g, "").trim()}]\n${p.text}`; draw(); replay(); }, marked2 = (p) => /^\s*\[checkpoint /m.test(live(p.text));
// what the Checkpoint button offers, in a passage's window and on the map
const rowsOf = (m, p, map = false) => m.map((x, i) => `<button data-m="${i}"${(x[2].act === "first" && p.id === start) || (x[2].act === "end" && ends(p)) || (map && !x[2].act && marked2(p)) ? " disabled" : ""}>${svg(x[1])}${esc($t(x[0]))}</button>`).join("");
function place() {
  byLine(); lasso(); fill(); there(); $("world").style.transform = `translate(${view.x}px,${view.y}px) scale(${view.z})`; $("knobs").hidden = view.z < FAR; if (tug) wired(); $("map").style.backgroundPosition = `${view.x}px ${view.y}px`; $("map").style.backgroundSize = `${26 * view.z}px ${26 * view.z}px`; $("map").style.setProperty("--one", 1 / view.z + "px"); $("map").style.setProperty("--dots", Math.round(Math.max(0, Math.min(1, (view.z - .2) / .5)) * 100) + "%"); /* (far off, the dots would run together into a darker ground) */
  const bar = $("bar"), p = sel.size && by([...sel].at(-1)); bar.hidden = !p || !!joining || !!tug?.moved || !!drag?.box?.on || (sel.size === 1 && open === p.id && !!win(p.id)); /* (its window has the same buttons; clicked on the map, open is 0) */ if (bar.hidden) { $("pop").hidden = true; return; }
  const many = sel.size > 1, b = [["grow", "plus", $t("Link a new passage from here"), !many, !ends(p)], ["edit", "pen", $t("Edit"), !many, 1], ["copy", "copy", $t("Copy title"), !many, 1], ...tools(p, many)].filter((x) => x[3]);
  const html = b.map(([k, i, t, , on]) => ib(i, t, `data-do="${k}"${on ? "" : " disabled"}`) + (k === "copy" ? "<hr>" : "")).join(""); if (html !== barred) bar.innerHTML = barred = html; const M = $("map").getBoundingClientRect(), q = box(p); bar.style.maxWidth = broad() - 16 + "px"; bar.style.overflowX = "auto";
  const w = bar.offsetWidth / 2, top = view.y + q.y * view.z - 10, under = top < 60 + over(), x = Math.max(west() + w + 8, Math.min(west() + broad() - w - 8, view.x + q.cx * view.z)), y = under ? view.y + (q.y + q.h) * view.z + 62 : top; bar.style.left = x + "px"; bar.style.top = y + "px";
  const pop = $("pop"); if (pop.dataset.into && (pop.dataset.into !== (many ? "" : p.id + "") || view.y + q.y * view.z > M.height || view.y + (q.y + q.h) * view.z < over() || view.x + q.x * view.z > west() + broad() || view.x + (q.x + q.w) * view.z < west())) pop.hidden = true; /* (a list doesn't stay without its passage) */ for (const k of ["into", "mark"]) bar.querySelector(`[data-do=${k}]`)?.setAttribute("aria-expanded", !pop.hidden && !!pop.dataset.into && pop.dataset.kind === k);
  pop.style.left = Math.max(8, x - 145) + "px"; pop.style.top = (pop.dataset.into ? Math.max(over() + 2, Math.min(y + 8, M.height - pop.offsetHeight - 8)) : y + 8) + "px";
}
// how much of the map lies under the bar at the top
const over = () => document.querySelector("header").offsetHeight;
// where the whole story lies, and how large it can be shown
function extent() { const M = $("map").getBoundingClientRect(), b = P.map(box), x = Math.min(...b.map((q) => q.x)), y = Math.min(...b.map((q) => q.y)), w = Math.max(...b.map((q) => q.x + q.w)) - x, h = Math.max(...b.map((q) => q.y + q.h)) - y; return { M, x, y, w, h, z: Math.min(1.15, (broad() - 50) / w, (M.height - over() - 120) / h) }; }
function fit() { const { M, x, y, w, h, z } = extent(); if (!M.width) return; view = { z, x: west() + (broad() - w * z) / 2 - x * z, y: over() + Math.max(24, (M.height - over() - 60 - h * z) / 2) - y * z }; place(); }
const least = () => Math.min(.25, Math.max(.02, extent().z)); // (as far off as the whole story needs)
function zoom(f, cx, cy) { const M = $("map").getBoundingClientRect(); cx ??= west() + broad() / 2; cy ??= (M.height + over()) / 2; const z = Math.max(least(), Math.min(2, view.z * f)); view.x = cx - (cx - view.x) * z / view.z; view.y = cy - (cy - view.y) * z / view.z; view.z = z; place(); }
// a new passage takes the palette's next colour, after the newest one that has a colour of the palette
const nextHue = () => COLOURS[(COLOURS.indexOf(P.findLast((p) => COLOURS.includes(p.colour))?.colour) + 1) % COLOURS.length];
function add(title, near) { let t = title || "New passage", n = 2; while (named(t)) t = `${title || "New passage"} ${n++}`; const M = $("map").getBoundingClientRect(); let x = near ? near.x + 40 : (gap() - view.x) / view.z - 85, y = near ? near.y + SIZE[near.size][1] + 70 : (M.height / 2 - view.y) / view.z - 56; // (the nearest free place)
  const [w, h] = SIZE.Small, walls = near ? [] : wins.map(({ el }) => ({ x: (el.offsetLeft - view.x) / view.z, y: (el.offsetTop - view.y) / view.z, w: el.offsetWidth / view.z, h: el.offsetHeight / view.z })), taken = (x, y) => [...P.map(box), ...walls].some((b) => { return x < b.x + b.w + 20 && x + w + 20 > b.x && y < b.y + b.h + 20 && y + h + 20 > b.y; }), spots = []; for (let i = -12; i <= 12; i++) for (let j = -12; j <= 12; j++) spots.push([i * 40, j * 40]); spots.sort((a, b) => Math.hypot(...a) - Math.hypot(...b)); const spot = spots.find(([i, j]) => !taken(x + i, y + j)) || [0, 0]; x += spot[0]; y += spot[1]; const p = { id: Math.max(id, ...P.map((q) => q.id)) + 1, title: t, x, y, size: "Small", colour: nextHue(), text: "" }; id = p.id; P.push(p); return p; }
function link(a, b) { a.text += (a.text && !a.text.endsWith("\n") ? "\n" : "") + `[[${b.title}]]`; }
function remake(p) { for (const l of links(p.text)) if (!named(l.to)) { add(l.to, p); toast($t("Made the passage \"{title}\"", { title: l.to })); } }
// the link that a place in the words is in, and where its target begins
const linkAt = (t, at) => linkIn(t, at, at);
function linkIn(t, a, b) { for (const m of t.matchAll(/\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g)) if (b >= m.index && a <= m.index + m[0].length) return { at: m.index, end: m.index + m[0].length, say: m[1], to: (m[2] || m[1]).trim(), target: m.index + 2 + (m[2] ? m[1].length + 1 : 0) }; return null; }
// asks where a passage leads. l: a link in it that is to lead elsewhere, else one is added
function join(a, l = null) { joining = a.id; chosen = l; picking(); $("join").hidden = false; $("joinSay").textContent = l ? $t("\"{choice}\" leads to", { choice: l.say.trim() }) : $t("Link \"{title}\" to", { title: a.title }); $("joinTo").value = l && named(l.to) ? l.to : ""; $("joinTo").setAttribute("list", "names"); place(); if (matchMedia("(pointer:coarse)").matches) document.activeElement?.blur(); /* (the keyboard would cover the map) */ else { $("joinTo").focus(); $("joinTo").select(); } }
// picking the passage a link leads to, on the map: its pointer is a crosshair, and a narrow map hides the open windows
function picking() { map.classList.toggle("pick", !!joining); map.classList.toggle("aim", !!joining && broad() < 700); }
function joined(b) {
  const a = by(joining), l = chosen; joining = 0; chosen = null; picking(); $("join").hidden = true; let at = -1;
  if (a && b) { step(); if (typeof b === "string") { b = b.replace(/[[\]|]/g, "").trim() || a.title; b = named(b) || add(b, a); }
    if (l) { const w = l.say.trim() === b.title ? `[[${b.title}]]` : `[[${l.say}|${b.title}]]`; a.text = a.text.slice(0, l.at) + w + a.text.slice(l.end); at = l.at + w.length; toast($t("\"{choice}\" now leads to \"{title}\".", { choice: l.say.trim(), title: b.title })); }
    else { link(a, b); at = a.text.length; toast($t("\"{from}\" now leads to \"{title}\". Change the choice's words in \"{from}\".", { from: a.title, title: b.title })); } }
  else if (a && l) at = l.end; if (a) remake(a); draw(); replay(); if (at >= 0 && win(a.id)) setTimeout(() => { const w = win(a.id); if (w) { w.text.focus(); w.text.setSelectionRange(at, at); } }, 30); // (after the click that picked it)
}
// The dot under a passage on the map: a line dragged from it to another passage, or to its window, links the two. Clicked,
// the line follows the mouse until the next click. Let go or clicked anywhere else, or with Escape, nothing changes. At the map's edge the map moves along
let tug = null, drag = null; const led = () => { const at = document.elementFromPoint(tug.x, tug.y), e = at?.closest("#cards .card,#knobs i,.edit"), p = e && by(+(e.dataset.id || e.dataset.from || e.dataset.win)); return p && p.id !== tug.id ? p : null; };
// it shows only under the passage the mouse is over (with a finger, the toolbar's Link does the same)
function hover(e) {
  if (tug) return; const at = e.type === "pointerover" && e.pointerType !== "touch" && e.target.closest("#cards .card,#knobs i"); hovered = at ? +(at.dataset.id || at.dataset.from) : 0;
  for (const k of $("knobs").children) k.classList.toggle("near", +k.dataset.from === hovered);
}
$("map").addEventListener("pointerover", hover); $("map").addEventListener("pointerleave", (e) => { if (tug?.loose) tug.out = true; hover(e); });
function wired() {
  const a = by(tug.id); if (!a) { unwire(); return; } if (!tug.moved) return; const b = box(a), M = $("map").getBoundingClientRect(), x = (tug.x - M.left - view.x) / view.z, y = (tug.y - M.top - view.y) / view.z, from = b.y + b.h; tug.to = led();
  $("wire").setAttribute("d", `M${b.cx} ${from}Q${b.cx} ${from + Math.min(90, Math.hypot(x - b.cx, y - from) / 2)} ${x} ${y}`); $("wire").toggleAttribute("hidden", false); marks(tug.to);
}
const marks = (p) => { for (const e of document.querySelectorAll(".card,.edit")) e.classList.toggle("to", !!p && +(e.dataset.id || e.dataset.win) === p.id); };
function unwire() { tug = null; $("wire").toggleAttribute("hidden", true); $("map").classList.remove("wiring"); marks(null); draw(); }
function nudge(now) {
  if (!tug?.moved) return; if (tug.out) { tug.at = now; requestAnimationFrame(nudge); return; } const M = $("map").getBoundingClientRect(), s = Math.min(50, now - (tug.at || now)) / 1000, x = tug.x - M.left, y = tug.y - M.top, near = (d) => Math.max(0, Math.min(1, (36 - d) / 36)) * 700 * s, dx = near(x - west()) - near(west() + broad() - x), dy = near(y - over()) - near(M.height - y);
  tug.at = now; if (dx || dy) { view.x += dx; view.y += dy; place(); } requestAnimationFrame(nudge);
}
function wiredUp(e) {
  const { id, moved } = tug; if (e.type === "pointercancel") { unwire(); return; } lifted = { at: e.pointerType === "touch" ? e.timeStamp : -1e4, pick: true };
  if (!moved) { Object.assign(tug, { moved: true, loose: true, since: e.timeStamp }); $("map").classList.add("wiring"); requestAnimationFrame(nudge); place(); return; } tug.x = e.clientX; tug.y = e.clientY; const b = led(); unwire(); wiredTo(by(id), b);
}
// the press that ends a line which follows the mouse: it is for nothing else, except on a button or panel, where it only lets go of the line
function pressed(e) {
  if (!$("map").contains(e.target) || (free(e) && !e.target.closest(".edit"))) { unwire(); return; } e.preventDefault(); e.stopPropagation(); lifted = { at: Infinity, pick: true };
  if (e.target.closest("#knobs i") && e.timeStamp - tug.since < TWICE) return; /* (the second of a double click) */ tug.x = e.clientX; tug.y = e.clientY; const a = by(tug.id), b = e.button === 0 && led(); unwire(); wiredTo(a, b);
}
function wiredTo(a, b) {
  if (!a || !b) return;
  sel = new Set([a.id]); open = 0; way = null; if (leads(a, b)) { draw(); toast($t("\"{from}\" leads to \"{title}\" already.", { from: a.title, title: b.title })); return; } joining = a.id; chosen = null; joined(b);
}
function tidy() {
  step(); const at = new Map([[start, 0]]), q = [by(start)]; while (q.length) { const p = q.shift(); for (const l of links(p.text)) { const t = named(l.to); if (t && !at.has(t.id)) { at.set(t.id, at.get(p.id) + 1); q.push(t); } } }
  const deep = Math.max(...at.values()), rows = []; for (const p of P) (rows[at.get(p.id) ?? deep + 1] ??= []).push(p);
  let y = 0; rows.forEach((r, n) => { if (n) r.sort((a, b) => mid(a, rows[n - 1]) - mid(b, rows[n - 1])); const w = r.reduce((s, p) => s + SIZE[p.size][0] + 60, -60); let x = -w / 2; for (const p of r) { p.x = x; p.y = y; x += SIZE[p.size][0] + 60; } y += Math.max(...r.map((p) => SIZE[p.size][1])) + 80; }); draw(); fit();
}
const mid = (p, row) => { const f = row.filter((q) => links(q.text).some((l) => named(l.to) === p)).map((q) => q.x); return f.length ? f.reduce((a, b) => a + b) / f.length : 0; };

/* what is written: windows over the map, that never overlap */
const paint = (t, bad = {}) => t.split("\n").map((l, n) => { const h = l.trim().startsWith("//") ? `<span class="mine">${esc(l)}</span>` : colours(l).slice(0, -1); return bad[n] ? `<span class="bad">${h}</span>` : h; }).join("\n") + "\n";
const colours = (t) => esc(t).replace(/^(\[(?!\[).*?\])$/gm, '<span class="k">$1</span>').replace(/^([^:[\n]{1,30}):/gm, (m, n) => `<span class="${mine(n.trim()) ? "l" : "w"}">${m}</span>`).replace(/\[\[.*?\]\]/g, '<span class="l">$&</span>') + "\n";
const chatsIn = (t) => [...t.matchAll(/^\s*\[(?:chat ([^\]]+)|group ([^:\]]+)(?::[^\]]*)?)\]\s*$/gm)].map((m) => (m[1] || m[2]).trim()), chats = () => [...new Map(P.flatMap((p) => chatsIn(p.text)).map((c) => [c.toLowerCase(), c])).values()];
// what is wrong in a passage's lines: { line, counted from 0: why }. at: the line being typed, whose bracket can still be open
const LONG = /^(?:\d+(?:\.\d+)?[smhd])+$/, SHAPES = {
  wait: [LONG, "[wait 10s]"], ask: [/^\w+(?: .+)?$/, "[ask name What's your name?]"], checkpoint: [/./, "[checkpoint The gate]"], ending: [/./, "[ending Title: What becomes of them.]"],
  chat: [/./, "[chat Alice]"], group: [/^[^:]+(?::.+)?$/, "[group Friends: Alice, Bob]"], picture: [/^[^:]+\.\w+ *(?::.*)?$/, "[picture gate.png: Our gate]"], video: [/^[^:]+\.\w+ *(?::.*)?$/, "[video fox.mp4]"], voice: [/^[^:]+\.\w+ *(?::.*)?$/, "[voice memo.mp3]"], location: [/./, "[location North gate]"],
  music: [/^(?:off|[^:]+\.\w+(?: once)?)$/, "[music rain.mp3]", "[music off]"], sound: [/^[^:]+\.\w+$/, "[sound door.mp3]"], profile: [/^[^:]+(?:\.\w+|:.*)$/, "[profile Alice alice.png: Keeps the garden.]"], set: [/^\w+(?: (?:to|[+-]) .+)?$/, "[set trust to 3]"], if: [/./, "[if has_torch]"], "else if": [/./, "[else if trust > 0]"], else: [/^$/, "[else]"], "end if": [/^$/, "[end if]"] };
const WAITS = new RegExp(`^\\s*\\[(?!(?:${Object.keys(SHAPES).join("|")})\\b)[^\\[\\]]+ (?:\\d+(?:\\.\\d+)?[smhd])+\\]\\s*$`, "m"); // (a status that ends in a length waits too)
const SENT = ["picture", "voice", "video", "location"], MEANT = { image: "picture", img: "picture", photo: "picture", pic: "picture", audio: "voice", delay: "wait", pause: "wait", endif: "end if", elseif: "else if", end: "ending", effect: "sound" };
const oneOff = (a, b) => { if (a === b || b.length < 4 || Math.abs(a.length - b.length) > 1) return false; let i = -1; do i++; while (i < a.length && a[i] === b[i]); const x = a.slice(i), y = b.slice(i); return x.slice(1) === y || x === y.slice(1) || x.slice(1) === y.slice(1) || (x[0] === y[1] && x[1] === y[0] && x.slice(2) === y.slice(2)); };
// the chats that can be open at a line of a passage, back through whatever leads there: names in small letters, "" for none yet
function openAt(p, text, end) {
  const out = new Set(), seen = new Set(), walk = (q, ls) => { let deep = 0; for (const l of ls.reverse()) { const s = l.trim(), c = chatsIn(s)[0]; if (s === "[end if]") deep++; else if (/^\[if /.test(s)) deep = Math.max(0, deep - 1); else if (c) { out.add(low(c)); if (!deep) return; } }
    if (q.id === start) out.add(""); for (const f of P) if (!seen.has(f.id) && links(f.text).some((x) => named(x.to) === q)) { seen.add(f.id); walk(f, f.text.split("\n")); } };
  walk(p, text.split("\n").slice(0, end)); return out;
}
const alone = (p, text, end) => { const g = groupsOf(), c = openAt(p, text, end); return c.size > 0 && ![...c].some((x) => g.has(x)); }; // (a passage nothing leads to yet can be in any chat)
// lines nobody can get to: what follows an ending in the same part of an [if], or after an [if] whose every part ends; and choices just before an ending
function lost(ls) {
  const out = [], up = []; let gone = false, picks = [];
  ls.forEach((raw, n) => { const s = raw.trim(); if (!s || s.startsWith("//")) return;
    if (/^\[if .+\]$/.test(s)) { up.push({ gone, picks, all: true, other: false }); picks = []; if (gone) out.push([n, LOST]); return; }
    if (/^\[else(?: if .+)?\]$/.test(s) && up.length) { const u = up.at(-1); u.all &&= gone; u.other ||= s === "[else]"; gone = u.gone; picks = []; return; }
    if (s === "[end if]" && up.length) { const u = up.pop(); gone = u.gone || (u.all && gone && u.other); picks = u.picks; return; }
    if (gone) { out.push([n, LOST]); return; }
    if (/^\[ending\b.*\]$/.test(s)) { gone = true; for (const i of picks) out.push([i, $t("The story ends below, so this choice is never offered.")]); } else if (s.includes("[[")) picks.push(n); });
  return out;
}
const LOST = $t("The story has ended by here, so nobody gets to this.");
function slips(p, text = p.text, at = -1) {
  const out = {}, ls = text.split("\n"), ifs = []; for (const [n, why] of lost(ls)) out[n] = why; const say = (n, why) => { out[n] ??= why; };
  ls.forEach((raw, n) => {
    const s = raw.trim(), who = SPEAKS.exec(s), b = who ? s.slice(who[0].length).trim() : s; if (!s || s.startsWith("//")) return; if (/^# \S/.test(s)) { say(n, $t("A note to yourself starts with //. The reader would see this line.")); return; }
    if ((b.match(/\[/g) || []).length !== (b.match(/\]/g) || []).length) { if (n !== at) say(n, b.startsWith("[[") ? $t("A choice needs [[ before it and ]] after it.") : $t("A bracket is missing.")); return; }
    if (/\[\[\s*(?:\|[^\]]*)?\]\]/.test(b)) { if (n !== at) say(n, $t("The choice has no words.")); return; } if (!/^\[(?!\[).*\]$/.test(b)) return;
    const i = b.slice(1, -0x1).trim(), word = /^(?:else if|end if)\b/.exec(i)?.[0] || i.split(" ")[0], rest = i.slice(word.length).trim(), f = Object.hasOwn(SHAPES, word) && SHAPES[word];
    if (!who && /^\S.* (?:joined|left)$/.test(i) && !f) { if (alone(p, text, n)) say(n, $t("Nobody joins or leaves a private chat. This is for groups, and is left out.")); return; }
    if (!f) { const k = Object.hasOwn(MEANT, word) ? MEANT[word] : /^[a-z]/.test(word) && Object.keys(SHAPES).find((x) => oneOff(word, x)); if (k) say(n, $t("Did you mean {line}?", { line: `[${k}${/^(?:else|end if)$/.test(k) ? "" : " …"}]` })); return; }
    if (who && /^(?:voice|video)$/.test(word) && mine(who[1].trim())) { say(n, $t("The reader can send words, a picture or a location. This line is left out.")); return; }
    if (who && !SENT.includes(word)) { say(n, word === "sound" ? $t("A sound somebody sends is a [voice …]. A [sound …] has no name before it.") : $t("{line} goes on a line of its own, with no name before it.", { line: `[${word}${rest ? " …" : ""}]` })); return; }
    if (!f[0].test(rest)) { say(n, f[2] ? $t("Write it like {line} or {other}.", { line: f[1], other: f[2] }) : $t("Write it like {line}.", { line: f[1] })); return; }
    if (n !== at && ["picture", "voice", "video", "sound", "music"].includes(word)) { const file = /^[^:]+?\.\w+/.exec(rest)?.[0]; if (file && !file.includes("$") && !fileOf(file)) { say(n, $t("There is no file {file} in this story. Drop it on the page, or add it under Pictures and sounds.", { file })); return; } }
    if (word === "if" || word === "else if") { const v = vars(), k = asked(rest).find((x) => !v.get(x)?.set.length), like = k && [...v.values()].find((x) => x.set.length && oneOff(low(k), low(x.name))); if (like) say(n, $t("Nothing sets {name}. Did you mean {other}?", { name: k, other: like.name })); }
    if (word === "if") ifs.push(n); else if (word === "end if") { if (ifs.pop() === undefined) say(n, $t("There is no [if …] before this.")); } else if (word.startsWith("else") && !ifs.length) say(n, $t("There is no [if …] before this."));
  });
  for (const n of ifs) say(n, $t("This needs an [end if] further down.")); return out;
}
// who a passage's labels name: the chats it opens, and everyone who speaks outside a group, each once (a group's name stands for its people). [name, opens this chat]
const people = (t) => { const out = new Map(chatsIn(t).map((c) => [c.toLowerCase(), [c, true]])), groups = groupsOf(); let grouped = false;
  for (const l of live(t).split("\n")) { const c = chatsIn(l)[0], m = /^\s*([^:[\]]{1,30}):\s/.exec(l); if (c) grouped = groups.has(c.toLowerCase()); else if (m && !grouped) { const k = m[1].trim(); if (!mine(k) && !out.has(k.toLowerCase())) out.set(k.toLowerCase(), [k, false]); } } return [...out.values()]; };
// the story's characters: everyone who speaks or has a chat, and those added in the panel. folk: what the writer chose for one, by name in small letters: { name, colour, pic }
let folk = new Map(); const low = (n) => n.toLowerCase(), HUES = ["#2f5fd0", "#c2447f", "#1f7a55", "#b3541e", "#6a45c4", "#0f7285", "#8a6a12", "#a8323a", "#4b5670", "#9434a3", "#5c7a1a", "#7a4a2f", "#1f3f8f", "#d0561f", "#147a78", "#8f2f5c"]; // (one each, in the order the story brings them in; the player has the same)
const groupsOf = () => once("groups", () => { const out = new Map(); for (const p of P) for (const m of p.text.matchAll(/^\s*\[group ([^:\]]+)(?::([^\]]*))?\]/gm)) { const k = low(m[1].trim()), l = (m[2] || "").split(",").map((x) => x.trim()).filter(Boolean); if (l.length || !out.has(k)) out.set(k, l); } return out; }); // (a bare [group Friends] goes back to it: its people stay)
// A text with the marks of a style (**, * or ~~) put around a..b of it, or taken away where all of that has them: {from, to, text, a, b}, what is put in
// place of from..to and what is selected then. With nothing selected it is the word at a. null: there is no word
const MARKED = { "**": (m) => /\*\*|__/.exec(m)?.[0], "*": (m) => ["*", "_"].find((c) => m.split(c).length % 2 === 0), "~~": (m) => /~~/.exec(m)?.[0] };
function restyled(v, a, b, mark, lang) {
  const one = a === b, several = v.slice(a, b).includes("\n"), parts = [], first = v.lastIndexOf("\n", a - 1) + 0x1, from = a ? first : 0; let at = from;
  for (const l of v.slice(from, (v + "\n").indexOf("\n", b)).split("\n")) {
    const start = at, lead = SPEAKS.exec(l)?.[0].length || 0; at += l.length + 1; let x = Math.max(a - start, lead), y = Math.min(b - start, l.length); if (one) { if (a - start < lead) continue; x = y = a - start; }
    if (several && /^\s*(?:\[(?!\[)|\/\/)/.test(l)) continue; // (a command among several lines stays as it is)
    const link = linkIn(l, x, y); if (link) { if (l.slice(x, link.at).trim()) y = Math.min(y, link.at); else { if (link.target === link.at + 2 || x >= link.target) continue; x = Math.max(x, link.at + 2); y = Math.min(y, link.target - 1); } } // (of a choice, only what the reader sees)
    const words = [...new Intl.Segmenter(lang || "en", { granularity: "word" }).segment(l)].filter((w) => w.isWordLike), in1 = (i) => words.find((w) => (one ? w.index <= i && w.index + w.segment.length >= i : w.index < i && w.index + w.segment.length > i)), p = in1(x), q = in1(y); if (one && !p) continue;
    if (p) x = Math.max(p.index, lead); if (q) y = q.index + q.segment.length;
    while (x < y && /\s/.test(l[x])) x++; while (y > x && /\s/.test(l[y - 1])) y--;
    while (y - x > 1 && /[*_~]/.test(l[x]) && l[x] === l[y - 1]) { x++; y--; } if (x >= y) continue; // (the marks were selected too)
    let n = 0; while (x - n > lead && /[*_~]/.test(l[x - n - 1]) && l[x - n - 1] === l[y + n]) n++;
    parts.push({ x: start + x, y: start + y, n, marks: l.slice(x - n, x) });
  }
  if (!parts.length) return null; const off = parts.every((p) => MARKED[mark](p.marks)), lo = parts[0].x - parts[0].n, z = parts.at(-1); let text = "", was = lo, na = 0, nb = 0;
  for (const p of parts) {
    const has = MARKED[mark](p.marks), m = off ? p.marks.replace(has, "") : has ? p.marks : p.marks + mark; text += v.slice(was, p.x - p.n) + m; if (p === parts[0]) na = lo + text.length; text += v.slice(p.x, p.y); nb = lo + text.length; text += [...m].reverse().join(""); was = p.y + p.n;
  }
  if (one) na = nb = Math.max(na, Math.min(nb, na + a - z.x)); return { from: lo, to: was, text, a: na, b: nb };
}
const SPEAKS = /^(?!\s*\/\/)\s*([^:[\]\n]{1,30}):\s/;
// a line of the reader's own, "You: I'm awake.", is one button, unless a [chat], [group] or [… joined] line names someone called that
const CALLED_YOU = /^\s*\[(?:chat You\s*|You joined|group [^:\]]+:(?:[^\]]*,)?\s*You\s*(?:,[^\]]*)?)\]\s*$/m;
const mine = (n) => n === "You" && !once("you", () => { const s = P.map((p) => p.text); if (s.length !== hadYou.s.length || s.some((t, i) => t !== hadYou.s[i])) hadYou = { s, is: s.some((t) => CALLED_YOU.test(t)) }; return hadYou.is; }); let hadYou = { s: [], is: false };
const cast = () => once("cast", () => {
  const out = new Map(), g = groupsOf(), reader = mine("You"), one = (n) => { if (n && !out.has(low(n)) && !g.has(low(n))) out.set(low(n), n); };
  for (const p of P) for (const l of p.text.split("\n")) { const m = SPEAKS.exec(l), c = chatsIn(l)[0]; if (c) { one(c); (g.get(low(c)) || []).forEach(one); } else if (m && !(reader && m[1].trim() === "You")) one(m[1].trim()); }
  for (const f of folk.values()) one(f.name); const faces = new Map(); for (const p of P) for (const l of live(p.text).split("\n")) { const m = PROFILE.exec(l); if (m && m[2] && !faces.has(low(m[1].trim()))) faces.set(low(m[1].trim()), url(m[2])); } return [...out.values()].map((name, n) => ({ name, colour: HUES[n % HUES.length], pic: faces.get(low(name)) || "" }));
});
const who = (n) => cast().find((c) => low(c.name) === low(n)) || { name: n, colour: HUES[0], pic: "" };
const look = (c) => `--p:${c.colour};--pt:${dark(c.colour) ? "#fff" : "#17203a"}` + (c.pic ? `;background-image:url(${c.pic})` : ""), head = (c) => `<span class="face" style="${look(c)}">${c.pic ? "" : esc(c.name[0].toUpperCase())}</span>`;
// a character's new name, everywhere it stands
function recast(old, now) {
  const same = (n) => low(n.trim()) === low(old), f = (t) => translate.rename(t, (n) => (same(n) ? now : n)).split("\n").map((l) => l.replace(/^(\s*\[)([^\]]+?)( is [^\]]*\])/, (x, a, b, c) => same(b) ? a + now + c : x)).join("\n"); for (const t of Object.values(rec.tr || {})) if (t.names[low(old)]) t.names[low(now)] = t.names[low(old)];
  for (const p of P) p.text = f(p.text); rewriteOwn(f); const k = low(old), v = folk.get(k); folk.delete(k); if (v) folk.set(low(now), { ...v, name: now });
}
// what the story remembers: each name a [set], [ask] or [if] has. kind: flag (on or off), number or words; set, used: the passages. extra: added in the panel
let extra = new Map(); const asked = (c) => c.replace(/"[^"]*"/g, "").split(/\b(?:and|or)\b/).map((x) => /^[\s(]*(?:not )?[\s(]*\$?([A-Za-z_]\w*)/.exec(x)?.[1]).filter(Boolean);
const kindOf = (v) => (v === undefined || /^(?:true|false)$/.test(v) ? "flag" : /^-?\d+(?:\.\d+)?$/.test(v) ? "number" : "words");
// plain Twee's <<set>>, which can set more than one variable: each goes through f(what is before it, its name, the value), and what that gives stands in its place
const sets = (text, f) => text.replace(/<<\s*set\s[^<>]*>>/gi, (m) => m.replace(/([\s,;])\$(\w+)\s*(?:[-+*\/]?=|to\b)((?:"[^"]*"|\x27[^\x27]*\x27|\([^()]*\)|[^,;"\x27(>])*)/gi, (x, c, k, v) => f(c, k, v.trim()) ?? x));
const vars = () => once("vars", () => {
  const out = new Map([...extra].map(([k, kind]) => [k, { name: k, kind, set: [], used: [] }])), one = (n, kind, list, p) => { let v = out.get(n); if (!v) out.set(n, v = { name: n, kind: "", set: [], used: [] }); if (kind && (!v.kind || (v.kind === "flag" && !extra.has(n)))) v.kind = kind; if (!v[list].includes(p.id)) v[list].push(p.id); };
  for (const p of P) for (const l of live(p.text).split("\n")) { let m; const s = l.trim();
    if ((m = /^\[set (\w+)(?: (to|[+-]) (.+))?\]$/.exec(s))) one(m[1], m[2] && m[2] !== "to" ? "number" : kindOf(m[3]), "set", p); else if ((m = /^\[ask (\w+)/.exec(s))) one(m[1], "words", "set", p);
    else if ((m = /^\[(?:else )?if (.+)\]$/.exec(s))) { for (const k of asked(m[1])) { const x = new RegExp(`\\b${k} (?:is not|is|[<>]=?) ("[^"]*"|[\\w.-]+)`).exec(m[1]); one(k, x ? kindOf(x[1]) : "", "used", p); } }
    const rest = sets(s, (c, k, v) => { one(k, kindOf(v), "set", p); return ` ${v} `; }); for (const x of rest.matchAll(/\$([A-Za-z_]\w*)/g)) one(x[1], "", "used", p); }
  for (const v of out.values()) v.kind ||= "flag"; return out;
});
const varLines = (old, now) => { const w = new RegExp(`(?<![\\w$])${old}(?!\\w)`, "g"); return (t) => t.split("\n").map((l) => { const m = /^(\s*\[(?:set|ask|if|else if) )(.*)$/.exec(l); if (m) l = m[1] + (/ask |set /.test(m[1]) ? m[2].replace(new RegExp(`^${old}(?!\\w)`), now) : m[2].split(/("[^"]*")/).map((x) => (x.startsWith("\"") ? x : x.replace(w, now))).join("")); return l.replace(new RegExp(`\\$${old}(?!\\w)`, "g"), () => "$" + now); }).join("\n"); };
function rename2(old, now) { had = null; const f = varLines(old, now);
  for (const p of P) p.text = f(p.text); rewriteOwn(f); told(old, now); if (extra.has(old)) { extra.set(now, extra.get(old)); extra.delete(old); } for (const o of [run.within, run.vars]) if (old in o) { o[now] = o[old]; delete o[old]; } if (run.fresh.delete(old)) run.fresh.add(now); if (old in run.forced) { run.forced[now] = run.forced[old]; delete run.forced[old]; } }
const cleanVar = (n) => n.trim().replace(/[\s-]+/g, "_").replace(/\W/g, "").replace(/^(\d)/, "_$1").slice(0, 30), TAKEN = /^(?:and|or|not|is|to|true|false|null|if|else|set)$/i;
const KINDS = { flag: ["mark", $n("True or false")], number: ["hash", $n("A number")], words: ["words", $n("Words")] };
// a line as the choices of the form, and the form as a line
const OPS = { if: [["on", $n("is true"), "flag"], ["off", $n("is false"), "flag"], ["is", $n("is"), "number words"], ["is not", $n("is not"), "number words"], [">", $n("is more than"), "number"], ["<", $n("is less than"), "number"], [">=", $n("is at least"), "number"], ["<=", $n("is at most"), "number"]], set: [["on", $n("to true"), "flag"], ["off", $n("to false"), "flag"], ["to", $n("to"), "number words"], ["+", $n("up by"), "number"], ["-", $n("down by"), "number"]] };
function readRule(l) {
  let m = /^\s*\[(if|else if) (not )?(\w+)(?: (is not|is|>=|<=|>|<) ("[^"]*"|-?[\d.]+|true|false))?\]\s*$/.exec(l); const plain = (v) => v.replace(/^"|"$/g, "");
  if (m) return m[4] ? m[2] || /^(?:true|false)$/.test(m[5]) ? null : { word: m[1], name: m[3], op: m[4], val: plain(m[5]) } : { word: m[1], name: m[3], op: m[2] ? "off" : "on", val: "" };
  m = /^\s*\[set (\w+)(?: (to|\+|-) ("[^"]*"|-?[\d.]+|true|false))?\]\s*$/.exec(l); return m && { word: "set", name: m[1], op: !m[2] || m[3] === "true" ? "on" : m[3] === "false" ? "off" : m[2], val: m[3] && !/^(?:true|false)$/.test(m[3]) ? plain(m[3]) : "" };
}
const writeRule = ({ word, name, op, val }) => { const v = /^-?\d+(?:\.\d+)?$/.test(val.trim()) ? val.trim() : `"${val.trim().replace(/["[\]]/g, "")}"`; return word === "set" ? `[set ${name}${op === "on" ? "" : op === "off" ? " to false" : ` ${op} ${v}`}]` : `[${word} ${op === "off" ? "not " : ""}${name}${op === "on" || op === "off" ? "" : ` ${op} ${v}`}]`; };
// who spoke last before a place in a passage
const lastVoice = (t) => { let v = ""; const g = groupsOf(); for (const l of t.split("\n")) { const m = SPEAKS.exec(l), c = chatsIn(l)[0]; if (c) v = g.has(low(c)) ? g.get(low(c))[0] || v : c; else if (m && !mine(m[1].trim())) v = m[1].trim(); } return v; };
// what each button puts in: @ is whoever spoke last, and the part in braces is left selected, to type over
// (last, the kind of file it is for)
const MEDIA = [[$n("Image"), "picture", "@: [picture {base-camp.png}: Look at this.]", "picture"], [$n("Video"), "film", "@: [video {tents.mp4}: Look at this.]", "video"], [$n("Voice memo"), "mic", "@: [voice {memo.mp3}]", "sound"], [$n("Location"), "place", "@: [location {North gate}]"], [$n("Sound effect"), "sound", "[sound {door.mp3}]", "sound"], [$n("Music"), "music", "[music {rain.mp3}]", "sound"], [$n("Music off"), "quiet", "[music off]"]];
const INSERT = [[$n("Switch chat"), "message", ""], [$n("Choice"), "choice", [[$n("Choice"), "choice", "[[{What they answer}|Next passage]]"], [$n("One reply, then the next line"), "send", "You: {I'm here.}"], [$n("Picture to choose"), "picture", "[[picture {gate.png}: Our gate|Next passage]]", "picture"], [$n("Typed answer"), "type", "[ask name {What's your name?}]"]]], [$n("Media"), "picture", MEDIA],
  [$n("Wait"), "clock", [[$n("Wait"), "clock", "[wait {10s}]"], [$n("Asleep, busy, away …"), "moon", "[@ is {asleep} 8h]"]]],
  [$n("If"), "fork", { word: "if" }], [$n("Set variable"), "sets", { word: "set" }]];
const MARKS = [[$n("Start the story here"), "home", { act: "first" }], [$n("End the story here"), "flag", { act: "end" }], [$n("Checkpoint"), "mark", "[checkpoint {The gate}]"]];
const WHO = [[$n("Someone joins"), "enter", "[{Bob} joined]"], [$n("Someone leaves"), "leave", "[@ left]"], [$n("Change a profile"), "person", "[profile @ {alice.png}: Keeps the garden.]"], [$n("System message"), "note", "[{signal lost}]"]];
function swatches(cur) { return `<div class="sw">${COLOURS.map((c) => `<button data-c="${c}" style="--c:${c}" class="${c === cur ? "on" : ""}" aria-label="${esc($t("Colour {code}", { code: c }))}"></button>`).join("")}<input type="color" value="${cur}" aria-label="${esc($t("Any colour"))}" title="${esc($t("Any colour"))}"></div>`; }
const sizes = (cur) => `<div class="wrap">${Object.keys(SIZE).map((s) => ib(s, $t(SIZED[s]), `data-s="${s}" class="${s === cur ? "on" : ""}"`)).join("")}</div>`;
// size and colour in one box. An ending has a size, but is always black
// the passages that link to one, from the top of the map down, each with the choices that do
// (each can be deleted, and from a window shown on the map, or from the map, where map is true, opened)
const intoList = (n, map) => {
  const from = P.map((p) => [p, [...new Set(links(p.text).filter((l) => named(l.to)?.id === n).map((l) => l.say))]]).filter(([, l]) => l.length).sort(([a], [b]) => a.y - b.y || a.x - b.x);
  return `<b>${esc($t("What links here"))}</b>` + (from.map(([p, l]) => `<div class="leads"><button data-from="${p.id}">${dot(p)}${esc(p.title)}<small>${esc(l.join(", "))}</small></button>${map ? ib("pen", $t("Open the passage"), `data-open="${p.id}"`) : ib("pin", $t("Show on the tree map"), `data-pin="${p.id}"`)}${ib("trash", $t("Delete"), `data-cut="${p.id}"`)}</div>`).join("") || `<span class="soft">${esc(start === n ? $t("The story starts here") : $t("Nothing leads here"))}</span>`);
};
// Escape and the arrow keys in such a list
const COARSE = matchMedia("(pointer:coarse)"), /* (the space bar counts as it goes down: these lists are made anew when the story changes, and a button that is gone by the time it comes up gets no click) */ spaced = (k, show) => { if (k.key !== " " || k.isComposing || k.ctrlKey || k.metaKey || k.altKey) return false; k.preventDefault(); if (!k.repeat) show(); return true; }, intoKeys = (k, box, shut, go, show) => { const row = show && document.activeElement.closest("[data-from]"); if (row && spaced(k, () => show(row))) return; const all = [...box.querySelectorAll("button:enabled:not(.leads [data-i])")], to = { ArrowDown: 1, ArrowUp: -1 }[k.key]; if (k.key === "Escape") { k.stopPropagation(); shut(); } else if (to && all.length) { k.preventDefault(); const on = document.activeElement, at = all.indexOf(on.closest(".leads")?.querySelector("[data-from]") || on); all[at < 0 && to < 0 ? all.length - 1 : (at + to + all.length) % all.length].focus(); } else if (k.key === "Enter" && go && !k.isComposing) { const b = document.activeElement.closest("[data-from]"); if (b) { k.preventDefault(); if (!k.repeat) go(b); } } };
const looks = (p) => `<b>${$t("Size")}</b>${sizes(p.size)}<b>${$t("Colour")}</b>${swatches(p.colour)}<p class="note">${$t("Endings are always black")}</p>`;
// opening a passage grows out of its card (or its place in the task bar) and closing goes back into it. Faked: an empty box moves
// and scales, which the graphics card does alone, and the real window only fades in over it; nothing is laid out anew on the way
function fly(p, [x, y, w, h], spot, el) {
  if (!w || !spot[2] || matchMedia("(prefers-reduced-motion:reduce)").matches) return; const g = document.createElement("div"), small = `translate(${spot[0] - x}px,${spot[1] - y}px) scale(${spot[2] / w},${spot[3] / h})`;
  g.className = "ghost float"; g.setAttribute("aria-hidden", "true"); g.style.cssText = `left:${x}px;top:${y}px;width:${w}px;height:${h}px;--c:${p.colour}`; map.append(g);
  const a = el ? g.animate([{ transform: small }, { transform: "none" }], { duration: 200, easing: "cubic-bezier(.2,.8,.3,1)" }) : g.animate([{ transform: "none", opacity: 1 }, { opacity: 1, offset: .7 }, { transform: small, opacity: 0 }], { duration: 170, easing: "cubic-bezier(.4,0,.6,1)" });
  if (el) el.animate([{ opacity: 0 }, { opacity: 0, offset: .45 }, { opacity: 1 }], { duration: 240 }); a.onfinish = () => g.remove();
}
const LEFT = 0, RIGHT = 1, MIDDLE = 2, GAP = 14, LEAST = 300, EASY = 360;
let row = []; // the open windows from left to right
// Windows stand at the two sides of the map, each beside the last on its side, so that the middle of the map stays in view. One can be dragged
// to the middle (row: all of them, from the left)
// One is as tall as its text needs with some lines to spare, and those with the same col stand under each other, as long as each keeps some
// below: a window that stands under the live preview, at least as wide as LEAST; while there's no preview it has a column like the others
const roomy = () => playing() && (!always() && high() >= 560 || squeezed()), below = () => (row.some((w) => w.below) && roomy() ? row.filter((w) => w.below && wins.includes(w)) : []), paneWide = () => Math.max($("live").offsetWidth, LEAST), under0 = () => over() + 2 + $("live").offsetHeight + GAP;
const stacks = () => { const l = [], not = below(); for (const w of row) if (wins.includes(w) && !not.includes(w)) { if (l.length && l.at(-1)[0].col === w.col) l.at(-1).push(w); else l.push([w]); } return l; }, stackOf = (w) => [...stacks(), below()].find((g) => g.includes(w)) || [w];
const on = (side) => stacks().filter((g) => g[0].side === side).length;
const SPARES = [48, 72, 200]; let colNext = 1; // the white space under a text: at least, at first, and at most before the window shrinks
// (what stands along the bottom of the map has this height, and none while a keyboard on the screen hides it)
const foot = () => (document.body.classList.contains("typed") ? 14 : 76), high = () => map.clientHeight - over() - foot() - 2, always = () => map.clientWidth <= 600 || document.body.classList.contains("short");
// how tall a window is without white space. Its text is measured by the coloured copy that lies under it
function needs(w) {
  const pre = w.el.querySelector(".code pre"), code = pre.parentNode, was = w.el.style.cssText, at = pre.scrollTop; if (code.offsetHeight <= 120) { w.el.style.top = w.el.style.height = ""; }
  const rest = w.el.offsetHeight - code.offsetHeight; w.el.style.cssText = was; pre.style.bottom = pre.style.height = "auto"; const text = pre.offsetHeight; pre.style.bottom = pre.style.height = ""; pre.scrollTop = at; return Math.ceil(rest + Math.max(120 - SPARES[0], text)); }
const sumOf = (l, spare) => l.reduce((n, w) => n + needs(w) + spare + GAP, -GAP), together = (l, spare = SPARES[0]) => l.length < 2 || !always() && sumOf(l, spare) <= high();
const wishOf = (w, need) => { const now = w.high ? w.high - need : 0; return need + (now >= SPARES[0] && now <= SPARES[2] ? now : SPARES[1]); };
// the heights in one column, from that far down; false when they don't fit under each other. One alone under the preview scrolls when it must
function stand(l, from = over() + 2, H = high(), low = false) {
  const need = l.map(needs), put = (w, top, h) => { w.el.style.top = h ? top + "px" : ""; w.el.style.height = h ? h + "px" : ""; w.high = h;
    // its menus at the bottom open upwards, or down where there's more room
    const foot = w.el.offsetTop + w.el.offsetHeight, up = foot - 60 - over(), down = map.clientHeight - foot - 12, less = !!h && up < 340 && down > up; w.el.classList.toggle("low", !!h); w.el.classList.toggle("down", less); w.el.style.setProperty("--free", (less ? down : up) + "px"); };
  if (always()) { for (const w of l) put(w, 0, 0); return l.length < 2; }
  const wish = l.map((w, i) => wishOf(w, need[i])), left = H - GAP * (l.length - 1);
  if (l.length < 2) { put(l[0], from, wish[0] < left ? wish[0] : low ? left : 0); return true; }
  const least = need.reduce((a, b) => a + b, 0) + SPARES[0] * l.length; if (least > left) return false; const all = wish.reduce((a, b) => a + b, 0), k = all > left ? (left - least) / (all - least) : 1;
  let top = from; l.forEach((w, i) => { const m = need[i] + SPARES[0], h = Math.floor(m + (wish[i] - m) * k); put(w, top, h); top += h + GAP; }); return true;
}
// the text of a window has changed: when its white space has run out, or there's a lot of it, the windows are measured anew
let pressing = false, tallest = [0, 0]; for (const [type, on] of [["pointerdown", true], ["pointerup", false], ["pointercancel", false], ["dragend", false]]) addEventListener(type, () => { pressing = on; }, true);
// a keyboard on the screen has taken some of the height
function squeezed() { const W = map.clientWidth, H = map.clientHeight; tallest = [W, Math.max(H, tallest[0] === W ? tallest[1] : 0)]; return matchMedia("(pointer:coarse)").matches && H < tallest[1] - 120; }
function grown(w) { if (pressing) { setTimeout(() => grown(w), 60); return; } if (!wins.includes(w) || always() || w.el.classList.contains("held")) return; const free = w.el.offsetHeight - needs(w), full = !w.high; if (w.below && roomy() ? free < SPARES[0] && !w.short || free > SPARES[2] : full ? high() - needs(w) > SPARES[1] : free < SPARES[0] || free > SPARES[2]) layout(); }
// where a column begins; l, r: what the columns left and right of it take, with the gaps
// (port: the width of what was moved to the left side, the preview and panels, where the windows begin)
const port = () => west() + cols.reduce((n, c) => n + (c.left && !c.live && c.has.some((x) => !$(x).hidden) ? c.w + GAP : 0), 0);
const standsAt = (side, l, r, wide) => { const R = room(), last = R - r - wide - GAP; return port() + (side === LEFT ? GAP + l : side === RIGHT ? last : Math.max(GAP + l, Math.min(last, (R - wide) / 2))); };
let wins = [], tray = [], trayed = "", tucked = null; // open windows, the one not used for longest first; passages in the task bar; the windows that Minimise all put there
const map = $("map"), win = (n) => wins.find((w) => w.id === n), frameOf = (w) => [w.el.offsetLeft, w.el.offsetTop, w.el.offsetWidth, w.el.offsetHeight];
const spotOf = (p) => { const b = box(p); return [view.x + b.x * view.z, view.y + b.y * view.z, b.w * view.z, b.h * view.z]; };
const chipOf = (n) => { const c = $("tray").querySelector(`[data-up="${n}"]`); if (!c) return null; const a = c.parentNode.getBoundingClientRect(), M = map.getBoundingClientRect(); return [a.left - M.left, a.top - M.top, a.width, a.height]; };
// the width there is beside an open side panel, and how many windows fit in it
// (the live preview stands furthest right, over the map, unless the window is so narrow that it has the whole of it)
const slim = matchMedia("(max-width:860px)"), playing = () => !slim.matches && !document.body.classList.contains("fold"), pane = () => (playing() ? (below().length ? paneWide() : $("live").offsetWidth) + GAP : 0), broad = () => map.clientWidth - pane();
// (the preview stands at the right, or at the left once it was moved there; west: what it takes of the map's left side. paneAt: where it begins, and what stands under it)
const west = () => (LIVE.left ? pane() : 0), paneAt = (w = paneWide()) => (LIVE.left ? GAP : map.clientWidth - GAP - w);
const room = () => broad() - (broad() > 700 ? cols.reduce((n, c) => n + (!c.live && c.has.some((x) => !$(x).hidden) ? c.w + GAP : 0), 0) : 0), holds = (w) => Math.floor((room() - GAP) / (w + GAP)), most = () => Math.max(1, Math.min(3, holds(LEAST)), holds(EASY)); // (up to three can be narrow; a wide screen takes more)
// The panels: those with DOCKS' names stay open side by side, and "side" shows one of all the others. Each is as tall as what is in it, at most as the map.
// They stand from the right, one under the other in a column (the live preview is the first) while they fit there, then in a new column left of it.
// With no room for one more column they share the last, and scroll; the one opened first makes way when that leaves too little.
// One that was moved (moved: the columns from each side of the map, under: what stands under the preview) stays where it was put, as long as it fits there.
// A panel keeps its column until one comes or goes or the window changes: what is typed in one never moves the others
let cols = [], kept_ = "", moved = null;
const DOCKS = { pCast: castPanel, pVars: varPanel, pFiles: filesPanel, pFind: () => $("look").oninput() }, SHOWS = { bFind: "pFind", bCast: "pCast", bFiles: "pFiles", bVars: "pVars" }, SPARE = 460, LOW = 180; let order = ["side", ...Object.keys(DOCKS)], redoing = false, redo = 0;
const panels = () => order.filter((n) => !$(n).hidden), noPanels = () => { for (const n of order) $(n).hidden = true; };
function tile() {
  const up = panels(); if (!up.length) { cols = []; kept_ = ""; return; } const live = $("live"), first = over() + 2, H = map.clientHeight - first - (document.body.classList.contains("short") ? 14 : foot());
  const tall = (n, w) => { const s = $(n); s.style.width = w + "px"; return s.scrollHeight + s.offsetHeight - s.clientHeight; }, likely = (n, w) => Math.max(tall(n, w), n === "pFind" ? 320 : 0); // (a search that has found nothing yet will need more)
  const plan = (names) => { const cols = playing() ? [{ live, left: LIVE.left, w: pane() - GAP, at: GAP, used: below().length ? Infinity : live.offsetHeight, has: [] }] : []; cols.tight = false;
    // those that were moved, in their places, while the map keeps room beside them
    const put = new Set(), wish = (n) => Math.min(n === "side" ? 400 : 348, broad() - 2 * GAP), fill = (c, l) => { for (const n of l) if (wish(n) <= c.w && c.used + GAP + likely(n, c.w) <= H) { c.has.push(n); c.used += GAP + likely(n, c.w); put.add(n); } };
    if (moved && broad() > 700) { const here = (l) => l.filter((n) => names.includes(n)); if (cols[0]) fill(cols[0], here(moved.under));
      for (const [left, l] of [[false, moved.right], [true, moved.left]]) for (const g of l) { const has = here(g); if (!has.length) continue; const w = Math.max(...has.map(wish)), last = cols.findLast((c) => !!c.left === left), at = last ? last.at + last.w + GAP : GAP; if (map.clientWidth - cols.reduce((a, c) => a + c.w + GAP, GAP) - w < SPARE) continue; const c = { w, at, left, used: -GAP, has: [] }; cols.push(c); fill(c, has); } }
    for (const n of names) { if (put.has(n)) continue;
      const w = Math.min(n === "side" || slim.matches ? 400 : 348, broad() - 2 * GAP), last = cols.findLast((c) => !c.left), at = last ? last.at + last.w + GAP : GAP, own = cols.filter((c) => !c.live && !c.left), port = cols.reduce((n, c) => n + (c.left ? c.w + GAP : 0), 0); let c = cols.find((c) => (!c.left || c.live) && c.w >= w && c.used + GAP + likely(n, c.w) <= H);
      if (!c && (!own.length || map.clientWidth - port - at - w >= SPARE)) cols.push(c = { w, at, used: -GAP, has: [] }); if (!c) { c = own.at(-1); cols.tight = true; } c.w = Math.max(c.w, w); c.has.push(n); c.used += GAP + likely(n, c.w);
    } return cols; };
  // as they were opened; if that doesn't fit, the tallest first, which often does
  if (!LIVE.now) LIVE.stood = [live.offsetWidth, LIVE.high]; const key = [up, playing(), below().length > 0, map.clientWidth, map.clientHeight, LIVE.stood, LIVE.left, JSON.stringify(moved)].join(), fresh = key !== kept_; kept_ = key;
  if (fresh) cols = plan(up); if (fresh && cols.tight) { const other = plan([...up].sort((a, b) => likely(b, 348) - likely(a, 348))); if (!other.tight) cols = other; }
  if (cols[0]?.live) { const more = pane() - GAP - cols[0].w; for (const c of cols) if (c.live) c.w += more; else if (!!c.left === !!LIVE.left) c.at += more; } // (while the preview is being resized they only move along with its edge)
  for (const c of cols) { if (!c.has.length) continue; let y = first + (c.live ? live.offsetHeight + GAP : 0), left = first + H - y - GAP * (c.has.length - 1), k = c.has.length; const high = new Map(c.has.map((n) => [n, tall(n, c.w)])), gets = new Map();
    for (const n of [...c.has].sort((a, b) => high.get(a) - high.get(b))) { const h = Math.min(high.get(n), Math.floor(left / k--)); gets.set(n, h); left -= h; }
    if (fresh && c.has.length > 1 && c.has.some((n) => gets.get(n) < Math.min(high.get(n), LOW))) { const least = up.slice(0, -1).find((n) => c.has.includes(n) && !$(n).contains(document.activeElement)); if (least) { $(least).hidden = true; tile(); return; } }
    for (const n of c.has) { const s = $(n); s.style.left = c.left ? c.at + "px" : ""; s.style.right = c.left ? "auto" : c.at + "px"; s.style.top = y + "px"; s.style.maxHeight = gets.get(n) + left + "px"; y += gets.get(n) + GAP; }
  }
}
// whether a panel lies over the passages, on a map too narrow to have them beside it (one under the preview doesn't)
const covers = () => broad() <= 700 && cols.some((c) => !c.live && c.has.some((n) => !$(n).hidden));
// what these panels list follows the story, but not while someone is busy in one
const relist = () => { clearTimeout(redo); redo = setTimeout(() => { for (const n of panels()) {
  const s = $(n), at = document.activeElement, inside = s.contains(at); if (!DOCKS[n] || s.hidden || inside && at.matches("input,select") || [...s.querySelectorAll("form input")].some((f) => f.value)) continue;
  const k = inside ? [...s.querySelectorAll("button")].indexOf(at) : -1; redoing = true; try { DOCKS[n](); } finally { redoing = false; } if (k >= 0 && !s.contains(document.activeElement)) s.querySelectorAll("button")[k]?.focus({ preventScroll: true });
} }, 400); };
for (const n of Object.keys(DOCKS)) { $(n).addEventListener("focusout", relist); $(n).addEventListener("mousedown", (e) => { if (e.target.closest("[data-put],[data-copy],[data-l]")) e.preventDefault(); }); } // (these buttons leave the cursor where it is, in the passage or in a name)
// a name that is being changed in one of them counts before its button does what it says: the name as it is then
const named2 = (n) => { const a = document.activeElement; if (a?.matches(".dock .name")) a.blur(); return n.value; };
// the middle of the widest part of the map that no window covers; clear: the last found, whether it has any width, and the height
let clear = { x: 0, y: 0, wide: true };
function gap() { const not = below(), f = wins.filter((w) => !not.includes(w)).map(frameOf).sort((a, b) => a[0] - b[0]); let at = port(), best = [at, at]; const end = at + room(), free = []; for (const [x, , w] of [...f, [end, 0, 0]]) { free.push([at, x]); if (x - at > best[1] - best[0]) best = [at, x]; at = x + w; } const wide = best[1] - best[0] > 150, x = wide ? (best[0] + best[1]) / 2 : end - room() / 2; clear = { x, y: (map.clientHeight + over()) / 2, wide, free, best }; return x; }
// where the map lies when a passage is centred there; the button for it is off while it is there and can be seen
const centred = (p) => { const b = box(p); return [clear.x - b.cx * view.z, clear.y - b.cy * view.z]; };
function there() { for (const w of wins) { const p = by(w.id), b = w.el.querySelector(".wmap"); if (!p || !b) continue; const [x, y] = centred(p); b.disabled = clear.wide && Math.hypot(x - view.x, y - view.y) < 2; } }
// how wide so many columns are. From the third on they give way to the map, which keeps two fifths of the width; where no more than a strip would be left, they take that too
function wideOf(n) { const R = room(), fits = Math.min(430, (R - GAP) / n - GAP), least = Math.min(LEAST, fits); return n < 3 || R - n * (least + GAP) < 150 ? fits : Math.max(least, Math.min(fits, R * .6 / n - GAP)); }
// The width a passage's window was given by its edge, kept while the story is open. Without one it takes the usual width. All of a column are as wide
// as the first that has one. Where they don't all fit, the usual ones get narrower first, and the one dragged last, last. pull: the window being dragged
const wideBy = new Map(), slimBy = new Map(); /* (the widths to go back to from the widest, 0: the usual one) */ let pull = null;
function widths(all) {
  const auto = wideOf(all.length), least = Math.min(LEAST, auto), own = (g) => (slim.matches ? 0 : wideBy.get(g.find((w) => wideBy.has(w.id))?.id) || 0), l = all.map((g) => Math.max(least, own(g) || auto));
  let much = l.reduce((a, b) => a + b, 0) - room() + GAP * (l.length + 1); const had = [...wideBy.keys()], rank = (g) => (pull && g.includes(pull) ? Infinity : own(g) ? Math.max(...g.map((w) => had.indexOf(w.id))) : -0x01);
  for (const k of [...l.keys()].sort((a, b) => rank(all[a]) - rank(all[b]))) { const cut = Math.max(0, Math.min(much, l[k] - least)); l[k] -= cut; much -= cut; } return l;
}
// a window's edges beside the map: dragged, they change its width; a double click makes it as wide as it can be, and the next as it was
function edges(e) {
  for (const g of e.querySelectorAll(".wside")) {
    let d = null; const of = () => { const w = wins.find((q) => q.el === e); return w && [w, stackOf(w)]; }, keep = (wide) => { for (const q of of()[1]) { wideBy.delete(q.id); if (wide) wideBy.set(q.id, wide); } };
    g.onpointerdown = (m) => { if (m.button || !m.isPrimary || !of()) return; m.preventDefault(); g.setPointerCapture(m.pointerId); d = { x: m.clientX, wide: e.offsetWidth, way: (g.dataset.end === "l" ? -0x01 : 1) * (of()[0].side === MIDDLE ? 2 : 1) }; };
    g.onpointermove = (m) => { if (!d || !of()) return; const by = m.clientX - d.x; if (!pull && Math.abs(by) < 3) return; pull = of()[0]; for (const q of of()[1]) slimBy.delete(q.id); e.classList.add("pulled"); keep(Math.round(Math.max(LEAST, Math.min(room() - 2 * GAP, d.wide + by * d.way)))); layout(); };
    g.onpointerup = g.onpointercancel = () => { if (!d) return; d = null; if (!pull) return; e.classList.remove("pulled"); if (of()) keep(e.offsetWidth); pull = null; layout(); };
    g.ondblclick = () => { if (!of()) return; const l = of()[1], n = l.find((q) => slimBy.has(q.id))?.id, was = n ? slimBy.get(n) : wideBy.get(l.find((q) => wideBy.has(q.id))?.id) || 0; keep(n ? was : room() - 2 * GAP); for (const q of l) if (n) slimBy.delete(q.id); else slimBy.set(q.id, was); layout(); };
  }
}
function layout() {
  if (pull && !wins.includes(pull)) pull = null; // (closed while its edge was held)
  for (const [b, n] of Object.entries(SHOWS)) $(b).setAttribute("aria-pressed", !$(n).hidden); $("bPlay").setAttribute("aria-pressed", playing());
  const under = below(); for (let k = 0; k < 2; k++) { for (const w of under) { w.el.style.width = paneWide() + "px"; w.el.style.left = paneAt() + "px"; } sized(); if (!under.length) break; }
  map.style.setProperty("--pane", pane() + "px"); if (!map.clientWidth) return; tile(); const max = most(), R = room(); const tight = squeezed(); while (!LIVE.now && !pull && stacks().length > max) lower((wins.find((w) => w.id !== open && !under.includes(w)) || stacks()[0][0]).id); row = row.filter((w) => wins.includes(w));
  const all = stacks(), n = all.length, wide = widths(all), take = (from, to) => wide.slice(from, to).reduce((a, b) => a + b + GAP, 0);
  all.forEach((g, nth) => { for (const w of g) { w.el.style.width = wide[nth] + "px"; w.el.style.zIndex = ""; w.el.style.left = standsAt(w.side, take(0, nth), take(nth + 0x01), wide[nth]) + "px"; w.el.dataset.side = "lrm"[w.side]; w.placed = true; } });
  // under the preview: with a keyboard on the screen the one in use has the height of the preview too
  for (const w of under) { w.el.dataset.side = "b"; w.placed = true; w.el.style.zIndex = tight ? 7 : ""; w.el.classList.toggle("wait", tight && w.id !== open); }
  if (under.length) { if (tight) { for (const w of under) if (w.id === open) stand([w]); } else if (!stand(under, under0(), map.clientHeight - foot() - under0(), true) && !LIVE.now && !pull && !under.some((w) => w.el.classList.contains("held"))) { const old = under.find((w) => w.id !== open) || under[0]; old.below = false; if (n < max) { old.col = colNext++; old.high = 0; } else lower(old.id); layout(); return; } for (const w of under) w.short = !!w.high && w.high - needs(w) < SPARES[0]; }
  // a column that has grown too tall: with a keyboard on the screen the one in use has it alone for the while, else the one unused longest goes beside it, or into the bar
  for (const g of all) { for (const w of g) w.el.classList.remove("wait"); if (stand(g) || LIVE.now || pull) continue; // (nothing is put away while the preview or a window is being resized)
    if (g.some((w) => w.el.classList.contains("held"))) continue; const busy = tight && (g.find((w) => w.id === open) || wins.findLast((w) => g.includes(w))); if (busy) { for (const w of g) w.el.classList.toggle("wait", w !== busy); stand([busy]); continue; }
    const old = wins.find((w) => g.includes(w) && w.id !== open) || g[0]; if (n < max) { row.splice(row.indexOf(old), 1); const k = row.indexOf(g.find((w) => w !== old)); row.splice(old.side === RIGHT ? k : k + g.length - 1, 0, old); old.col = colNext++; old.high = 0; } else lower(old.id);
    layout(); return; }
  gap(); there(); fitTray();
}
// the preview's size: its edge towards the map changes the width, its lower edge the height, that corner both, as far as there's room and the map keeps some for a
// passage. The phone in it has the same shape. Until one is moved it has the usual width and a phone's shape. The size is kept for this browser, and a
// double click on an edge brings back the usual one
// (shape: how much taller than wide the preview is, so that the screen in its frame has an iPhone Pro's proportions. usual: as wide as the toolbars above it)
const SHAPE = 2.13, barWide = () => { const w = Math.round(map.getBoundingClientRect().right - GAP - $("shows").getBoundingClientRect().left); return $("shows").offsetWidth ? Math.max(324, Math.min(430, w)) : 324; };
const LIVE = { usual: 378, least: 160, low: 240, own: 0, now: 0, left: false }; const sided = (left) => { LIVE.left = left; document.body.classList.toggle("west", left); }; try { const m = /^(\d+)(?:x(\d+))?$/.exec(localStorage.getItem("campfires-preview")); if (m) LIVE.own = [+m[1], +(m[2] || 0)]; sided(localStorage.getItem("campfires-preview-side") === "left"); } catch (e) { /* no storage: the usual one */ }
// want: the phone's width, and its height or 0 for a phone's shape.
function sized(want = LIVE.now || LIVE.own) {
  const a = $("live"); if (slim.matches || !a.offsetWidth) return; LIVE.usual = barWide(); const top = parseFloat(getComputedStyle(a).marginTop), all = map.clientHeight - top - foot(), [W, H] = want || [], held2 = squeezed() ? [] : below(), its = H ? Math.round(Math.max(LIVE.low, H)) : Math.round(Math.max(LIVE.least, W || LIVE.usual) * SHAPE); LIVE.free = all - its - GAP;
  // (what stands under it takes the height that's left, or up to half of it all where that's too little)
  const tall = held2.length ? all - GAP - Math.min(held2.reduce((n, w) => n + wishOf(w, needs(w)) + GAP, -GAP), Math.max(LIVE.free, Math.min((all - GAP) / 2, all - GAP - Math.ceil(LIVE.least * SHAPE)))) : all;
  const most = Math.floor(Math.max(LIVE.least, Math.min(H ? Infinity : tall / SHAPE, Math.max(LIVE.least, map.clientWidth - LEAST - 3 * GAP)))), w = Math.round(Math.max(LIVE.least, Math.min(most, W || LIVE.usual))), h = H ? Math.round(Math.max(LIVE.low, Math.min(tall, H))) : 0;
  document.body.style.setProperty("--live", w + "px"); const full = h || Math.round(w * SHAPE);
  a.classList.toggle("free", !!h); a.style.setProperty("--wide", w + "px"); a.style.setProperty("--tall", full + "px");
  const g = $("gripX"); g.setAttribute("aria-valuemin", LIVE.least); g.setAttribute("aria-valuemax", most); g.setAttribute("aria-valuenow", w); LIVE.high = h; LIVE.wide = w; LIVE.most = most; return [w, h];
}
// the page in the phone is at least 390 wide and 560 tall, and drawn larger only where the phone is larger both ways
new ResizeObserver(() => { const f = $("frame").parentNode, w = f.clientWidth, h = f.clientHeight; if (w && h) f.style.setProperty("--s", Math.min(w / 390, h / 560, Math.max(1, h / 803))); }).observe($("frame").parentNode);
// size: [width, height], or 0 for the usual one
function keepSize(size) { LIVE.now = 0; LIVE.own = size || 0; try { if (size) localStorage.setItem("campfires-preview", size.join("x")); else localStorage.removeItem("campfires-preview"); } catch (e) { /* no storage: until the page closes */ } layout(); }
// two fingers on the phone resize it, or a pinch on a trackpad. It keeps its shape. on: the phone's page or what is around it
function pinches(on) {
  const live = !!on.document, tap = { capture: true, passive: false }; let p = null, late = 0;
  const far = ([a, b]) => Math.hypot(a.screenX - b.screenX, a.screenY - b.screenY) || 1; // (on the screen: the page in the phone grows as it goes)
  const from = (was = 0) => { p = { was, k: 1, w: LIVE.wide, h: LIVE.high }; }, stop = (e) => { if (e.cancelable) e.preventDefault(); e.stopPropagation(); };
  const to = (k) => { const { w, h } = p; let now = sized([w * k, h * k]); if (h && now) { const f = k > 1 ? Math.min : Math.max, r = f(now[0] / w, now[1] / h); now = sized([w * r, h * r]); } LIVE.now = now || 0; };
  const end = () => { const n = LIVE.now; p = null; if (n) keepSize(!n[1] && n[0] >= LIVE.most ? [Math.max(n[0], LIVE.usual), 0] : n); };
  const none = (e) => slim.matches || desked() || !LIVE.wide || (live && e.target.closest?.(".kzoom,canvas")); // (a picture there is zoomed by itself)
  on.addEventListener("touchstart", (e) => { if (e.touches.length === 2 && !none(e)) { stop(e); from(far(e.touches)); } }, tap);
  on.addEventListener("touchmove", (e) => { if (p && p.was && e.touches.length === 2) { stop(e); to(far(e.touches) / p.was); } }, tap);
  for (const k of ["touchend", "touchcancel"]) on.addEventListener(k, (e) => { if (p && p.was && e.touches.length < 2) { stop(e); end(); } }, tap);
  on.addEventListener("wheel", (e) => { if (!e.ctrlKey || none(e)) return; stop(e); if (!p) from(); p.k *= Math.exp(-e.deltaY * (e.deltaMode ? .05 : .01)); to(p.k); clearTimeout(late); late = setTimeout(end, 250); }, tap);
  if (!navigator.maxTouchPoints) { on.addEventListener("gesturestart", (e) => { if (!none(e)) { stop(e); from(); } }, tap); on.addEventListener("gesturechange", (e) => { if (p) { stop(e); to(e.scale); } }, tap); on.addEventListener("gestureend", (e) => { if (p) { stop(e); end(); } }, tap); } // (Safari on a Mac)
}
pinches($("live"));
// on a wide page the phone's buttons are in a toolbar over its screen, shut until its handle is clicked or pulled. The handle goes with
// the pointer: it catches at the toolbar, and pulled on past that it has the variables below it too. Pushed up it is the same the other
// way. A click shuts all, or opens what was open when it was last shut; with the keyboard, the arrows go down and up a step
{ const CATCH = 40, a = $("live"), b = $("pull"), box = $("under"), f = $("facts"), is = () => a.classList.contains("drawn"), set = (on) => { a.classList.toggle("drawn", on); b.setAttribute("aria-expanded", on); }; let d = null, pulled = false, both = false;
  const put = () => { if (is()) both = listed2; toFacts(false); set(false); };
  // bar and full: how far down the toolbar reaches, and with the variables. was: where it stood (0 shut, 1 the toolbar, 2 both)
  const begun = () => { const some = f.childElementCount > 0, bar = $("anew").parentNode.offsetHeight; d.was = !is() ? 0 : f.hidden ? 1 : 2; a.classList.add("pulling"); f.hidden = !some; d.bar = bar; d.full = bar + (some ? f.offsetHeight : 0); },
    reach = (by) => { const { was, bar, full } = d, to = was === 1 ? bar + by : (was ? full + CATCH : 0) + by; return Math.max(0, Math.min(full, was === 1 || to < bar ? to : Math.max(bar, to - CATCH))); },
    ended = () => { if (!d) return; const { was, by, bar, full } = d; d = null; if (was === undefined) return; const at = now3, to = by > 0 ? (at > bar ? 2 : 1) : at < bar ? 0 : at < full ? 1 : was; a.classList.remove("pulling"); box.style.translate = box.style.clipPath = f.style.height = "";
      if (to) { set(true); toFacts(to === 2); } else put(); if (to === 2 && at < full) f.animate([{ height: at - bar + "px" }, { height: full - bar + "px" }], calm.matches ? 0 : 150); }; let now3 = 0;
  const calm = matchMedia("(prefers-reduced-motion:reduce)");
  b.onpointerdown = (e) => { if (e.button) return; d = { y: e.clientY, by: 0 }; pulled = false; b.setPointerCapture(e.pointerId); };
  b.onpointermove = (e) => { if (!d) return; d.by = e.clientY - d.y; if (d.was === undefined) { if (Math.abs(d.by) < 5) return; pulled = true; begun(); } now3 = reach(d.by); const up = Math.max(0, d.bar - now3); box.style.translate = `0 ${-up}px`; box.style.clipPath = `inset(${up}px 0 -40px round 27px 27px 0 0)`; f.hidden = now3 <= d.bar; f.style.height = now3 - d.bar + "px"; };
  b.onpointerup = b.onpointercancel = ended;
  b.onclick = (e) => { const was = e.detail && pulled; pulled = false; if (was) return; if (is()) put(); else { set(true); toFacts(both); } };
  b.onkeydown = (e) => { if (e.key === "ArrowDown") { if (is()) toFacts(true); else set(true); } else if (e.key === "ArrowUp") { if (!$("facts").hidden) toFacts(false); else put(); } else return; e.preventDefault(); e.stopPropagation(); }; } // (the click that ends a pull does nothing more)
for (const g of document.querySelectorAll(".grip")) {
  let d = null; const way = g.dataset.way, by2 = (x, y) => kept2(sized([LIVE.wide + x, $("hold").offsetHeight + y]), x, y);
  // the side that isn't moved keeps the size it's meant to have, also while there's less room for it
  const kept2 = ([w, h], x, y) => { const [W, H] = LIVE.own || [LIVE.usual, 0]; return [x ? w : W, y ? h : H || Math.round(W * SHAPE)]; };
  g.onpointerdown = (e) => { if (e.button || !e.isPrimary) return; e.preventDefault(); g.setPointerCapture(e.pointerId); d = { x: e.clientX, y: e.clientY, w: LIVE.wide, h: $("hold").offsetHeight }; $("live").classList.add("sizing"); };
  g.onpointermove = (e) => { if (!d) return; const x = (d.x - e.clientX) * (LIVE.left ? -0x01 : 1), y = e.clientY - d.y; if (!LIVE.now && Math.hypot(x, y) < 3) return; LIVE.now = sized([d.w + (way === "y" ? 0 : x), d.h + (way === "x" ? 0 : y)]); };
  g.onpointerup = g.onpointercancel = () => { if (!d) return; const size = LIVE.now; d = null; $("live").classList.remove("sizing"); if (size) keepSize(kept2(size, way !== "y", way !== "x")); };
  g.ondblclick = () => keepSize(0);
  g.onkeydown = (e) => { const wide = LIVE.left ? -20 : 20, n = { ArrowLeft: [wide, 0], ArrowRight: [-wide, 0], ArrowDown: [0, 20], ArrowUp: [0, -20] }[e.key]; if (!n && e.key !== "Home" || e.ctrlKey || e.metaKey || e.altKey) return; e.preventDefault(); e.stopPropagation(); keepSize(n ? by2(...n) : 0); };
}
// a window has come or gone, so the others share the width anew. They are in their new places at once; only their pictures slide, which costs no layout
function settle(but) {
  const was = row.filter((w) => w.placed && w !== but && wins.includes(w)).map((w) => [w, ...frameOf(w)]); layout();
  for (const [w, x, y, wide] of was) { if (!wins.includes(w)) continue; const [nx, ny, nw] = frameOf(w), a = x - nx, b = x + wide - nx - nw; slide(w, a * b > 0 ? (Math.abs(a) < Math.abs(b) ? a : b) : 0, y - ny); }
}
const slide = (w, dx, dy = 0) => { if ((dx || dy) && !matchMedia("(prefers-reduced-motion:reduce)").matches) w.el.animate([{ transform: `translate(${dx}px,${dy}px)` }, { transform: "none" }], { duration: 200, easing: "cubic-bezier(.2,.8,.3,1)" }); };
// the outline of the place where what is dragged will land
const land = document.createElement("i"); land.id = "land"; land.hidden = true; map.append(land);
function landing(e) { land.hidden = !e; if (e) Object.assign(land.style, { left: e.offsetLeft + "px", top: e.offsetTop + "px", width: e.offsetWidth + "px", height: e.offsetHeight + "px" }); }
// With Ctrl (⌘) held a window or a panel is dragged by any part of it. What is pressed then does nothing by itself, but a click without moving still does.
// (In a text the cursor goes there, as a click on a link's name needs it; a drag selects nothing)
const cmdOf = (m) => (MAC ? m.metaKey : m.ctrlKey) && m.pointerType !== "touch";
function anywhere(e, on) {
  e.addEventListener("mousedown", (m) => { if (cmdOf(m) && !m.button && on(m) && !m.target.matches("textarea")) m.preventDefault(); }, true);
  e.addEventListener("click", (m) => { if (dragged) { m.preventDefault(); m.stopImmediatePropagation(); } }, true);
}
// a window dragged by its title or its toolbar: let go, it slides into the place nearest to it. If a window has that place, the two change places
let dragged = false;
function dragging(e, n) {
  let d = null; const grip = (on) => on === e || on.matches(".head,.top,.name"), name = e.querySelector(".name");
  name.addEventListener("mousedown", (m) => { if (name !== document.activeElement && (most() > 1 || roomy())) m.preventDefault(); });
  name.addEventListener("click", () => { if (!dragged && name !== document.activeElement) { name.focus(); name.setSelectionRange(name.value.length, name.value.length); } });
  e.addEventListener("pointerdown", (m) => { if (m.button || !m.isPrimary || most() < 2 && !roomy() || m.target.matches(".wside") || !cmdOf(m) && (!grip(m.target) || m.target === document.activeElement)) return; const t = cmdOf(m) && m.target.matches("textarea") && m.target; d = { text: t, x: m.clientX, y: m.clientY, left: e.offsetLeft, top: e.offsetTop, wide: e.offsetWidth, down: below(), row: row.map((w) => [w, below().includes(w) ? -0x01 : w.side, w.col, w.el.offsetLeft, w.el.offsetTop, w.el.offsetWidth, w.side, w.below]), on: false }; });
  anywhere(e, () => most() > 1 || roomy());
  e.addEventListener("dragstart", (m) => { if (d) m.preventDefault(); }); // (the browser's own drag, of selected text, would end this one)
  e.addEventListener("pointermove", (m) => { if (!d) return; const dx = m.clientX - d.x, dy = m.clientY - d.y; if (!d.on) { if (Math.hypot(dx, dy) < 6) return; d.on = true; e.setPointerCapture(m.pointerId); e.classList.add("held"); }
    if (d.text) { const t = d.text; d.caret ??= t.selectionDirection === "backward" ? t.selectionEnd : t.selectionStart; t.setSelectionRange(d.caret, d.caret); }
    // the places: those the windows have, and while there's room for it, one more on each side and the middle
    const w = win(n), had = d.row.map(([q]) => q), me = had.indexOf(w), count = (s) => new Set(d.row.filter((q) => q[1] === s).map((q) => q[2])).size, take = (s) => [...new Map(d.row.filter((q) => q[1] === s).map((q) => [q[2], q[5] + GAP])).values()].reduce((a, b) => a + b, 0), mine = d.row[me]?.[1]; if (me < 0 || !w) return;
    // changing places, or going under another, only where each still has its white space
    const alone = d.row.filter((q) => q[2] === d.row[me][2]).length < 2, group = (c) => d.row.filter((q) => q[2] === c).map(([q]) => q), fits = (l) => { if (l.length < 2) return true; const was = l.map((q) => q.el.style.width); for (const q of l) q.el.style.width = paneWide() + "px"; const ok = sumOf(l, SPARES[0]) <= Math.max(LIVE.free, Math.min((high() - GAP) / 2, high() - GAP - Math.ceil(LIVE.least * SHAPE))); l.forEach((q, i) => { q.el.style.width = was[i]; }); return ok; }, swap = (c, out, into) => d.down.includes(out) ? fits(d.down.map((q) => (q === out ? into : q))) : together(group(c).map((q) => (q === out ? into : q)));
    d.can ||= d.row.map(([q, , c], nth) => nth === me || c === d.row[me][2] || swap(c, q, w) && swap(d.row[me][2], w, q)); d.under ||= [...new Set(d.row.map((q) => q[2]))].filter((c) => c !== d.row[me][2] && !d.row.some((q) => q[2] === c && q[1] < 0) && together([...group(c), w]));
    const top = over() + 2, spots = d.row.map(([, , , x, y], nth) => [nth, x, y]).filter(([nth]) => d.can[nth]); for (const c of d.under) { const g = d.row.filter((q) => q[2] === c), z = g.at(-1); spots.push(["u" + c, z[3], z[4] + (z[0].high || high()) + GAP]); }
    const low = d.down.includes(w), others = new Set(d.row.filter((q) => q[1] >= 0 && q[0] !== w).map((q) => q[2])).size; // (columns beside this one)
    if (roomy() && !squeezed() && !low) { const z = d.down.at(-1); if (!z || (d.low ??= fits([...d.down, w]))) spots.push(["b", paneAt(), z ? z.el.offsetTop + z.el.offsetHeight + GAP : Math.min(d.at ??= under0(), top + high() / 2)]); }
    if (others + 1 <= most() && (!alone || low || had.length - d.down.length < most()) && (d.free ??= alone && !low || (() => { // (one more column makes them all narrower, so a stack can stop fitting)
      const cols_ = stacks().map((g) => g.filter((q) => q !== w)), was = row.map((q) => [q, q.el.style.width]); widths([...cols_, [w]]).forEach((x, i) => { for (const q of cols_[i] || []) q.el.style.width = x + "px"; }); const ok = cols_.every((g) => together(g)); for (const [q, x] of was) q.el.style.width = x; return ok; })())) { if (mine !== LEFT || !alone) spots.push(["l", standsAt(LEFT, take(LEFT), 0, d.wide), top]); if (mine !== RIGHT || !alone) spots.push(["r", standsAt(RIGHT, 0, take(RIGHT), d.wide), top]); if (!count(MIDDLE)) spots.push(["m", standsAt(MIDDLE, take(LEFT) - (alone && mine === LEFT ? d.wide + GAP : 0), take(RIGHT) - (alone && mine === RIGHT ? d.wide + GAP : 0), d.wide), top]); }
    const far = (q) => Math.hypot(q[1] - d.left - dx, (q[2] - d.top - dy) / 2), to = spots.reduce((a, b) => (far(b) < far(a) ? b : a))[0]; // (sideways counts for more)
    if (to !== d.to) { const was = row.map((q) => [q, q.el.offsetLeft, q.el.offsetTop]), now = [...had]; d.to = to; for (const [q, , c, , , , s, b] of d.row) { q.side = s; q.col = c; q.below = b; } // (the others as they stood at the start, so one it only passed over goes back)
      if (typeof to === "string") w.below = to === "b"; if (to === "b") { now.splice(me, 1); w.side = RIGHT; w.col = d.down[0]?.col || (alone ? w.col : d.col ||= colNext++); now.push(w); } else if (to[0] === "u") { now.splice(me, 1); const z = now.findLastIndex((q) => "u" + q.col === to); w.side = now[z].side; w.col = now[z].col; now.splice(z + 1, 0, w); } else if (typeof to === "string") { w.col = alone ? w.col : d.col ||= colNext++; w.side = { l: LEFT, r: RIGHT, m: MIDDLE }[to]; now.splice(me, 1); const at = now.findIndex((q) => (to === "r" ? q.side === RIGHT : q.side !== LEFT)); now.splice(at < 0 ? now.length : at, 0, w); } else { const q = had[to]; now[to] = w; now[me] = q; [w.side, q.side, w.col, q.col, w.below, q.below] = [q.side, w.side, q.col, w.col, q.below, w.below]; }
      row = now.filter((q) => wins.includes(q)); layout(); for (const [q, x, y] of was) if (q !== w) slide(q, x - q.el.offsetLeft, y - q.el.offsetTop); }
    d.dx = d.left + dx - e.offsetLeft; d.dy = d.top + dy - e.offsetTop; e.style.transform = `translate(${d.dx}px,${d.dy}px)`; landing(e); });
  const drop = () => { if (!d) return; const was = d; d = null; if (!was.on) return; e.style.transform = ""; e.classList.remove("held"); landing(); const w = win(n); if (w) slide(w, was.dx, was.dy); layout(); dragged = true; setTimeout(() => { dragged = false; }); };
  e.addEventListener("pointerup", drop); e.addEventListener("pointercancel", drop);
}
// A panel dragged by its title, or with Ctrl (⌘) by any part of it: let go, it settles in the nearest place. That is where another panel stands (the two
// change places), under a column, under the preview, or a column of its own at either side of the map. Only places where all still fit
function carrying(n) {
  const e = $(n); let d = null; const all = () => panels().map((p) => [$(p), $(p).offsetLeft, $(p).offsetTop]);
  // what is where now, and the places there are: each is tried, which shows nothing yet
  const places = () => {
    const was = moved, stood = [cols, kept_], first = [e.offsetLeft, e.offsetTop], shut_ = (l) => l.map((g) => g.filter((p) => $(p).hidden)).filter((g) => g.length), copy = (a) => ({ under: [...a.under], right: a.right.map((g) => [...g]), left: a.left.map((g) => [...g]) });
    const now = { under: [...(cols.find((c) => c.live)?.has || [])], right: cols.filter((c) => !c.live && !c.left).map((c) => c.has), left: cols.filter((c) => c.left && !c.live).map((c) => c.has) }, of = (a) => [a.under, ...a.right, ...a.left], l = [];
    const swap = (q) => { const a = copy(now); for (const g of of(a)) g.forEach((p, i) => { g[i] = p === n ? q : p === q ? n : p; }); return a; }, without = () => { const a = copy(now); for (const g of of(a)) if (g.includes(n)) g.splice(g.indexOf(n), 1); return a; };
    l.push(copy(now)); for (const q of panels()) if (q !== n) l.push(swap(q)); of(now).forEach((g, i) => { if (g.includes(n) || !i && !playing()) return; const a = without(); of(a)[i].push(n); l.push(a); }); for (const side of ["right", "left"]) { const a = without(); a[side].push([n]); l.push(a);
      // (with no room for one more column, the others arrange themselves anew, but for those that were moved)
      const b = { under: [], right: [], left: [], ...was && copy(was) }; for (const g of of(b)) if (g.includes(n)) g.splice(g.indexOf(n), 1); b[side].push([n]); b.loose = side; l.push(b); }
    const up = panels(), shown = () => JSON.stringify([cols.find((c) => c.live)?.has || [], cols.filter((c) => !c.live && !c.left).map((c) => c.has), cols.filter((c) => c.left && !c.live).map((c) => c.has)]), held = [], windows = stacks().length;
    for (const a of l) { a.right = a.right.filter((g) => g.length); a.left = a.left.filter((g) => g.length); const loose = a.loose, want = loose || JSON.stringify([a.under, a.right, a.left]); delete a.loose; if (loose && held.some((h) => h.a[loose].some((g) => g[0] === n && !g[1]))) continue; if (held.some((h) => h.want === want)) continue; moved = a; tile(); const fits = up.every((p) => !$(p).hidden) && (loose ? cols.some((c) => !c.live && !!c.left === (loose === "left") && c.has[0] === n) : shown() === want) && !cols.tight && (most() >= windows || !held.length);
      if (fits || !held.length) held.push({ a, want, x: held.length ? e.offsetLeft : first[0], y: held.length ? e.offsetTop : first[1] }); for (const p of up) $(p).hidden = false; }
    for (const h of held) { h.a.under.push(...(was?.under || []).filter((p) => $(p).hidden)); h.a.right.push(...shut_(was?.right || [])); h.a.left.push(...shut_(was?.left || [])); } // (a closed one comes back where it was put)
    held[0].back = () => { moved = was; [cols, kept_] = stood; }; held[0].back(); tile(); return held; };
  const grip = (m) => cmdOf(m) || m.target === e.firstElementChild || m.target === e.querySelector("h2");
  anywhere(e, () => broad() > 700);
  e.addEventListener("pointerdown", (m) => { if (m.button || !m.isPrimary || broad() <= 700 || !grip(m) || m.target === e && m.offsetX >= e.clientWidth) return; d = { x: m.clientX, y: m.clientY, left: e.offsetLeft, top: e.offsetTop, text: cmdOf(m) && m.target.matches("textarea") && m.target }; });
  e.addEventListener("dragstart", (m) => { if (d) m.preventDefault(); });
  e.addEventListener("pointermove", (m) => { if (!d) return; const dx = m.clientX - d.x, dy = m.clientY - d.y; if (!d.on) { if (Math.hypot(dx, dy) < 6) return; if (e.hidden) { d = null; return; } d.on = true; d.places = places(); d.at = d.places[0]; e.setPointerCapture(m.pointerId); e.classList.add("held"); }
    if (d.text) { const t = d.text; d.caret ??= t.selectionStart; t.setSelectionRange(d.caret, d.caret); }
    const far = (q) => Math.hypot(q.x - d.left - dx, (q.y - d.top - dy) / 2), to = d.places.reduce((a, b) => (far(b) < far(a) ? b : a));
    if (to !== d.at) { const was = all(); d.at = to; if (to.back) to.back(); else moved = to.a; settle(); for (const [p, x, y] of was) if (p !== e) slide({ el: p }, x - p.offsetLeft, y - p.offsetTop); }
    d.dx = d.left + dx - e.offsetLeft; d.dy = d.top + dy - e.offsetTop; e.style.transform = `translate(${d.dx}px,${d.dy}px)`; landing(e); });
  const drop = () => { if (!d) return; const was = d; d = null; if (!was.on) return; e.style.transform = ""; e.classList.remove("held"); landing(); slide({ el: e }, was.dx, was.dy); layout(); dragged = true; setTimeout(() => { dragged = false; }); };
  e.addEventListener("pointerup", drop); e.addEventListener("pointercancel", drop);
}
for (const n of order) carrying(n);
// The preview is dragged by the top or the lower border of its phone, or with Ctrl (⌘) held anywhere on it, and lands left or right on the map. What
// stands under it goes along. The side is kept for this browser. on: the preview, or the page in its phone, which gets what is pressed there
let haul = null;
function unhaul() {
  const was = haul, live = $("live"); haul = null; live.classList.remove("hauled"); if (!was?.on) return; live.style.transform = ""; live.classList.remove("held"); landing(); slide({ el: live }, was.dx, was.dy);
  try { if (LIVE.left) localStorage.setItem("campfires-preview-side", "left"); else localStorage.removeItem("campfires-preview-side"); } catch (e) { /* no storage: until the page closes */ } layout(); dragged = true; setTimeout(() => { dragged = false; });
}
function hauls(on) {
  const live = $("live"), inner = !!on.document, tap = { capture: true }, no = () => slim.matches || desked() || !playing();
  const at = (m) => { if (!inner) return [m.clientX, m.clientY]; const f = $("frame"), r = f.getBoundingClientRect(), s = r.width / f.offsetWidth || 1; return [r.left + m.clientX * s, r.top + m.clientY * s]; };
  on.addEventListener("pointerdown", (m) => { if (m.button || !m.isPrimary || no() || m.target.matches?.(".grip") || !cmdOf(m) && !m.target.matches?.(".carry")) return; const [x, y] = at(m); haul = { x, y, left: live.offsetLeft, top: live.offsetTop, on: false }; if (!inner) live.classList.add("hauled"); /* (or the page in the phone would get what comes next) */ }, tap);
  on.addEventListener("mousedown", (m) => { if (haul && !m.button && !m.target.closest?.("input,textarea,select")) m.preventDefault(); }, tap); // (no text is selected on the way)
  on.addEventListener("dragstart", (m) => { if (haul) m.preventDefault(); }, tap);
  on.addEventListener("pointermove", (m) => { const d = haul; if (!d) return; const [x, y] = at(m), dx = x - d.x, dy = y - d.y; if (!d.on) { if (Math.hypot(dx, dy) < 6) return; d.on = true; (inner ? on.document.documentElement : live).setPointerCapture(m.pointerId); live.classList.add("held"); } m.stopImmediatePropagation();
    const left = d.left + dx < (map.clientWidth - live.offsetWidth) / 2; if (left !== !!LIVE.left) { const was = [...panels().map((n) => $(n)), ...below().map((w) => w.el)].map((e) => [e, e.offsetLeft, e.offsetTop]); sided(left); settle(); for (const [e, a, b] of was) slide({ el: e }, a - e.offsetLeft, b - e.offsetTop); }
    d.dx = d.left + dx - live.offsetLeft; d.dy = d.top + dy - live.offsetTop; live.style.transform = `translate(${d.dx}px,${d.dy}px)`; landing(live); }, tap);
  for (const k of ["pointerup", "pointercancel"]) on.addEventListener(k, unhaul, tap);
  on.addEventListener("click", (m) => { if (dragged) { m.preventDefault(); m.stopImmediatePropagation(); } }, tap);
}
hauls($("live"));
// the windows and the task bar follow the story, whoever changed it: another window, undo, the bar over the map
function sync() {
  if (open) lately = open; { const w = win(open); if (w && w !== wins.at(-1)) wins = [...wins.filter((q) => q !== w), w]; }
  for (const w of [...wins]) { const p = by(w.id); if (!p) { wins = wins.filter((q) => q !== w); if (open === w.id) open = 0; w.el.remove(); settle(); continue; }
    if (w.text.value !== p.text) { w.text.value = p.text; w.show(); } if (w.name !== document.activeElement) w.name.value = p.title; w.el.setAttribute("aria-label", p.title); w.el.classList.toggle("act", open === w.id); w.el.querySelector(".ppal").classList.toggle("black", ends(p)); w.el.querySelector(".wback").disabled = before(w) < 0; for (const [k, , , , on] of tools(p)) if (k !== "join") { w.el.querySelector(".w" + k).disabled = !on; if (k === "into" && !on) { w.el.querySelector(".pinto").hidden = true; w.el.querySelector(".winto").setAttribute("aria-expanded", "false"); } } /* (a window can always start a link) */ const h = own.get(w.id); w.el.querySelector(".wundo").disabled = !h.past.length; w.el.querySelector(".wredo").disabled = !h.next.length;
    w.el.querySelectorAll("[data-c]").forEach((b) => b.classList.toggle("on", b.dataset.c === p.colour)); w.el.querySelectorAll("[data-s]").forEach((b) => b.classList.toggle("on", b.dataset.s === p.size)); }
  tray = tray.filter(by); const chip = (p) => `<span><button data-up="${p.id}" data-tip="${esc(p.title)}" aria-label="${esc(p.title)}">${dot(p)}<b>${esc(p.title)}</b></button><button data-x="${p.id}" aria-label="${esc($t("Close {title}", { title: p.title }))}">×</button></span>`;
  if (tucked && !(tucked.wins = tucked.wins.filter((w) => tray.includes(w.id))).length) tucked = null;
  // what is minimised stands left of the button
  const up = wins.length > 0;
  const h = up || tray.length ? tray.map((n) => chip(by(n))).join("") + ib(up ? "sink" : "rise", up ? $t("Minimise all") : $t("Restore all"), "data-bare") : "";
  if (h !== trayed) { $("tray").innerHTML = trayed = h; $("tray").hidden = !h; fitTray(); }
}
// the task bar is as wide as what it holds, in the middle, up to the buttons at the right. Then its names give way, and at last there's only each one's colour
function fitTray() {
  const t = $("tray"), W = map.clientWidth, warn = $("warn"), s = $("state"); s.hidden = !$("at").textContent || slim.matches && !t.hidden && !s.classList.contains("bad"); if (t.hidden || !W) return; const from = s.hidden || s.offsetTop + s.offsetHeight < t.offsetTop ? GAP : s.offsetLeft + s.offsetWidth + GAP; let end = $("zoom").offsetLeft - GAP; if (!warn.hidden && warn.offsetTop + warn.offsetHeight > $("zoom").offsetTop) end = Math.min(end, warn.offsetLeft - GAP);
  const full = end - from, wide = () => { t.style.width = "max-content"; return Math.ceil(t.getBoundingClientRect().width); }; t.classList.remove("dots"); let w = wide(); if (w > full && (full - 60) / (t.children.length - 1) < 92) { t.classList.add("dots"); w = wide(); }
  w = Math.min(w, full); t.style.width = w + "px"; t.style.left = Math.max(from, Math.min((W - w) / 2, end - w)) + "px";
}
function use(n) { if (open === n && sel.size === 1 && sel.has(n)) return; open = n; sel = new Set([n]); draw(); }
function openIt(n) {
  tucked = null; if (covers()) noPanels(); if (win(n)) { use(n); if (win(n).el.classList.contains("wait")) layout(); return; } const p = by(n), from = chipOf(n) || spotOf(p), max = most(); tray = tray.filter((id) => id !== n);
  row = row.filter((w) => wins.includes(w)); const w = make(p); w.el.style.width = (wins.at(-1)?.el.offsetWidth || Math.min(430, room() - 2 * GAP)) + "px"; w.el.style.visibility = "hidden";
  // under another, the one used last first, where all of a column keep their white space
  const under = () => { for (const q of [...wins].reverse()) { const g = stackOf(q); if (!q.below && together([...g, w], SPARES[1])) { w.side = q.side; w.col = q.col; row.splice(row.indexOf(g.at(-1)) + 0x01, 0, w); return true; } }
    // or under the preview, where that leaves it its size
    const g = below(); if (!wins.length || !roomy() || squeezed() || cols.some((c) => c.live && c.has.some((x) => !$(x).hidden))) return false; const was = w.el.style.width; w.el.style.width = paneWide() + "px"; sized(); if (sumOf([...g, w], SPARES[0]) > LIVE.free) { w.el.style.width = was; return false; } w.side = RIGHT; w.below = true; w.col = g[0]?.col || colNext++; row.push(w); return true; };
  // else on the left unless more are there than on the right, next to the middle; so they fill up from both edges. No room: the oldest one's place
  for (;;) { if (under()) break; w.col = colNext++; if (stacks().length < max) { const l = on(LEFT), r = on(RIGHT), many = (s) => row.filter((q) => q.side === s).length; w.side = l > r ? RIGHT : LEFT; row.splice(w.side === LEFT ? many(LEFT) : row.length - many(RIGHT), 0, w); break; }
    const old = wins.find((q) => !below().includes(q)) || wins[0], own = stackOf(old).length < 2; if (own) { w.side = old.side; row.splice(row.indexOf(old) + 1, 0, w); } const were = trail; lower(old.id); trail = were; /* (they didn't put it there) */ row = row.filter((q) => q === w || wins.includes(q)); if (own) break; }
  w.el.style.visibility = "";
  wins.push(w); open = n; sel = new Set([n]); draw(); settle(w); place(); fly(p, frameOf(w), from, w.el);
}
// a passage takes the place of the one in this window, which remembers those it had, for its button back. One that is open elsewhere is only turned to
function takeOver(n, to, past) {
  const w = win(n), on = document.activeElement, keyed = on.matches(".wback"); if (!w) return; if (w.el.contains(on)) on.blur(); if (!by(to) || win(to)) { if (by(to)) use(to); return; }
  tucked = null; if (covers()) noPanels(); if (by(n)) remake(by(n)); tray = tray.filter((id) => id !== to); if (wideBy.has(n)) wideBy.set(to, wideBy.get(n)); else wideBy.delete(to); if (slimBy.has(n)) slimBy.set(to, slimBy.get(n)); else slimBy.delete(to); // (the window keeps its width)
  const v = Object.assign(make(by(to)), { side: w.side, col: w.col, below: w.below, past }), b = v.el.querySelector(".wback"); row[row.indexOf(w)] = v; wins = [...wins.filter((q) => q !== w), v]; w.el.remove(); open = to; sel = new Set([to]); draw(); layout(); place(); if (keyed) (b.disabled ? v.text : b).focus({ preventScroll: true });
}
// whether twice on a passage opens a window of its own: as the gear menu says (it does unless that was switched off), and with Ctrl or ⌘ the other way
const windowed = () => { let v = null; try { v = localStorage.getItem("campfires-window"); } catch (e) {} return v === null ? !slim.matches : v !== ""; /* (a phone shows one at a time, where one goes back from a link followed) */ };
const apart = (e) => windowed() !== !!(e.ctrlKey || e.metaKey);
// a passage opened from anywhere, a card, a panel or a search: it takes the place of the window one was last in, or has a window of its own
let ledTo = 0 /* where the last click on a link led */, lately = 0; const twiceOn = (p, e = {}) => { const w = win(lately) || wins.at(-1); if (w && !apart(e)) takeOver(w.id, p.id, [...w.past, w.id]); else openIt(p.id); if (COARSE.matches) return; write(p.id); if (e.type === "pointerdown") setTimeout(() => write(p.id)); /* (the press itself takes the keyboard to where it landed) */ };
// the keyboard goes to a passage's text, after its last word
const write = (n) => { const t = win(n)?.text; if (!t) return; t.focus({ preventScroll: true }); t.setSelectionRange(t.value.length, t.value.length); t.scrollTop = 1e6; };
const before = (w) => w.past.findLastIndex((id) => by(id) && !win(id)); // the last it had that is still in the story and not open elsewhere
// takes a window off the map: into its card, or into the task bar
function away(n, down) { const w = win(n), p = by(n), f = w && frameOf(w); if (!w) return; if (!joining) remake(p); wins = wins.filter((q) => q !== w); if (open === n) open = 0; if (down) tray.push(n); w.el.remove(); draw(); if (!down) settle(); fly(p, f, down && chipOf(n) || spotOf(p)); }
const lower = (n) => away(n, true), shut = (n) => { away(n); layout(); replay(); };
// puts every open passage in the task bar, and again brings those back as they stood, unless one was opened meanwhile; those put there one by one, the newest that fit
function canvas() {
  if (joining) return; if (!wins.length && !tucked) { for (const n of tray.slice(-most())) openIt(n); return; }
  if (!tucked) { const had = { wins: [...wins], row: row.filter((w) => wins.includes(w)), open }; for (const w of had.wins) lower(w.id); tucked = had; settle(); replay(); sync(); return; }
  const had = tucked; const from = new Map(had.wins.map((w) => [w, chipOf(w.id)])); tucked = null; if (covers()) noPanels();
  const back = new Map(had.wins.map((w) => [w, Object.assign(make(by(w.id)), { side: w.side, col: w.col, below: w.below, past: w.past })])); wins = [...back.values()].sort((a, b) => (a.id === had.open) - (b.id === had.open)); row = had.row.filter((w) => back.has(w)).map((w) => back.get(w));
  tray = tray.filter((id) => !win(id)); open = win(had.open) ? had.open : wins.at(-1).id; sel = new Set([open]); draw(); layout(); place(); replay(); for (const [w, v] of back) if (wins.includes(v)) fly(by(v.id), frameOf(v), from.get(w) || spotOf(by(v.id)), v.el);
}
// how the windows stand, and putting them back so after something moved them
const stoodAs = () => ({ rec, wins: wins.map((w) => ({ w, id: w.id, side: w.side, col: w.col, below: w.below, past: w.past })), row: row.filter((w) => wins.includes(w)), tray: [...tray], tucked, open, sel });
function standAgain(s) {
  if (rec !== s.rec) return; // (another story, or a newer version of it, has come meanwhile)
  const back = new Map(s.wins.filter((x) => by(x.id)).map(({ w, id, side, col, below: under, past }) => [w, Object.assign(wins.includes(w) ? w : make(by(id)), { side, col, below: under, past })])), all = [...back.values()];
  for (const w of wins) if (!all.includes(w)) w.el.remove(); wins = all; row = s.row.filter((w) => back.has(w)).map((w) => back.get(w));
  tray = s.tray.filter((id) => by(id) && !win(id)); tucked = s.tucked; open = win(s.open) ? s.open : 0; sel = new Set([...s.sel].filter(by)); draw(); layout(); place(); replay();
}
$("tray").onclick = (e) => { const b = e.target.closest("button"); if (!b) return; if ("bare" in b.dataset) { canvas(); if (!e.detail) $("tray").querySelector("[data-bare]")?.focus(); } else if (b.dataset.up) openIt(+b.dataset.up); else { tray = tray.filter((id) => id !== +b.dataset.x); draw(); } };
function make(p) {
  const n = p.id, e = document.createElement("section"), q = (c) => e.querySelector(c), me = () => by(n); e.className = "edit float"; e.dataset.win = n;
  e.innerHTML = `<span class="wside" data-end="l"></span><span class="wside" data-end="r"></span><div class="row head"><input class="name" aria-label="${esc($t("Passage name"))}" value="${esc(p.title)}">${ib("copy", $t("Copy title"), 'class="wcopy"')}${ib("minus", $t("Minimise"), 'class="min"')}${ib("x", $t("Close"), 'class="shut"')}</div><div class="top">${ib("back", $t("Back"), 'class="wback"')}${ib("pin", $t("Show on the tree map"), 'class="wmap"')}<hr>${tools(p).map(([k, i, tip]) => ib(i, tip, `class="w${k}"${k === "into" || k === "mark" ? ' aria-expanded="false"' : ""}`)).join("")}<hr>${ib("undo", $t("Undo in this passage"), 'class="wundo"')}${ib("redo", $t("Redo in this passage"), 'class="wredo"')}</div><div class="float pop ppal" hidden>${looks(p)}</div><div class="float pop pinto" tabindex="-1" hidden></div><div class="float pop pmark" hidden></div><div class="code"><pre aria-hidden="true"></pre><textarea class="text" aria-label="${esc($t("The passage"))}" spellcheck="true"></textarea></div><div class="why" role="status" hidden></div><div class="float pop pchat" hidden></div><div class="float pop pnames" hidden></div><div class="float pop pmedia" hidden></div><form class="float pop pform" hidden></form><div class="next" hidden><b>${$t("What happens next?")}</b><button data-next="reply" class="edge">${$t("Add a reply")}</button><button data-next="end" class="edge">${$t("End the story here")}</button></div><div class="ins">${INSERT.map((x, i) => ib(x[1], $t(x[0]), `data-n="${i}"`)).join("")}</div>`; $("state").before(e); dragging(e, n); edges(e);
  const t = q(".text"), name = q(".name"), pre = q("pre"), show = () => { q(".next").hidden = !live(t.value).trim() || links(t.value).length > 0 || /\[ending/.test(live(t.value)); const at = document.activeElement === t ? t.value.slice(0, t.selectionStart).split("\n").length - 1 : -5, bad = slips(me(), t.value, at), w = bad[at] || (at < 0 && Object.values(bad)[0]) || ""; pre.innerHTML = paint(t.value, bad); q(".why").textContent = w; q(".why").hidden = !w; pre.scrollTop = t.scrollTop; if (win(n)?.el === e) grown(win(n)); }; t.value = p.text; show(); t.onscroll = () => { pre.scrollTop = t.scrollTop; }; for (const v of ["keyup", "click", "focus"]) t.addEventListener(v, () => { if (me()) { show(); leading(); } });
  const rows = (t) => t.split("\n").length, typed = () => { if (rows(t.value) !== rows(me().text)) lastKind = ""; step("text" + n); me().text = t.value; show(); draw(); replay(); leading(); }; t.oninput = () => { twice(); typed(); offer(); }; e.addEventListener("pointerdown", () => { if (!joining) use(n); }); e.addEventListener("focusin", () => { if (!joining) use(n); });
  const next = (what) => { tidyEnd(); t.setSelectionRange(t.value.length, t.value.length); put(what === "end" ? "[ending {Title}: What becomes of them.]" : "[[{What they answer}]]"); };
  q(".next").onclick = (v) => { const b = v.target.closest("[data-next]"); if (b) next(b.dataset.next); };
  // Enter after a message starts the next one by the same person. Backspace there takes the name away to pick another, and Enter on it leaves a blank line
  const lineAt = () => { const a = t.selectionStart, from = t.value.lastIndexOf("\n", a - 1) + 0x1, end = t.value.indexOf("\n", a); return { a, from, l: t.value.slice(from, end < 0 ? t.value.length : end), end: a === t.selectionEnd && (end < 0 ? a === t.value.length : a === end) }; };
  // Home and End go to the first and the last letter of the line as it was typed, however many rows it takes on the screen; with Shift they select up to there
  const lineEnd = (home, more) => {
    const v = t.value, left = t.selectionDirection === "backward", a = t.selectionStart, b = t.selectionEnd, at = left || (!more && home) ? a : b, still = left ? b : a, br = v.indexOf("\n", at), to = home ? (at ? v.lastIndexOf("\n", at - 1) + 0x1 : 0) : br < 0 ? v.length : br;
    shutNames(); if (!more) t.setSelectionRange(to, to); else t.setSelectionRange(Math.min(still, to), Math.max(still, to), to < still ? "backward" : "forward"); show(); seen(to);
  };
  // scrolls the text to a place in it
  const seen = (i) => { const walk = document.createTreeWalker(pre, NodeFilter.SHOW_TEXT); let node; while ((node = walk.nextNode()) && i > node.length) i -= node.length; if (!node) return; const g = document.createRange(); g.setStart(node, i); g.setEnd(node, i); const r = g.getBoundingClientRect(), T = t.getBoundingClientRect(), by2 = r.top < T.top + 8 ? r.top - T.top - 8 : r.bottom > T.bottom - 8 ? r.bottom - T.bottom + 8 : 0; if (r.height && by2) t.scrollTop += by2; };
  // the words that are selected, or the one the cursor is in, get these marks or lose them: ** for bold, * for italics and ~~ for struck out, as the
  // player reads them. Of several lines each has its own, after the name of who speaks. Where a link leads stays as it is
  const mend = (mark) => {
    const v = t.value, a = t.selectionStart, b = t.selectionEnd, all = restyled(v, a, b, mark, D.lang); if (!all) return;
    lastKind = ""; t.setRangeText(all.text, all.from, all.to, "preserve"); t.setSelectionRange(all.a, all.b); typed(); lastKind = "";
  };
  // the name filled in gives way to another name typed after it, and to a line nobody says, like [wait 10s]
  const twice = () => { const { from, l } = lineAt(), m = /^([^:[\]\n]{1,30}: )(?:([^:[\]\n]{1,30}):|\[\[|\/\/|\[(?:wait|if|else|end|ending|chat|group|set|checkpoint|ask|music|sound)\b)/.exec(l); if (m && (!m[2] || mine(m[2].trim()) || cast().some((c) => low(c.name) === low(m[2].trim())))) t.setRangeText("", from, from + m[1].length, "preserve"); };
  const NAMED = /^(?!\s*\/\/)([^:[\]\n]{1,30}): *$/, tidyEnd = () => { const v = t.value.replace(/\n(?!\s*\/\/)[^:[\]\n]{1,30}: *$/, ""); if (v !== t.value) { t.setRangeText("", v.length, t.value.length, "preserve"); typed(); } };
  t.addEventListener("keydown", (k) => { if (k.defaultPrevented || k.isComposing || k.ctrlKey || k.metaKey || k.altKey || !names.hidden) return; const { from, l, a, end } = lineAt(); if (!end) return;
    if (k.key === "Enter" && !k.shiftKey) { const m = SPEAKS.exec(l); if (NAMED.test(l)) { k.preventDefault(); t.setRangeText("", from, a, "end"); typed(); } else if (m && l.slice(m[0].length).trim()) { const v = mine(m[1].trim()) ? lastVoice(t.value.slice(0, a)) : m[1].trim(); if (!v) return; k.preventDefault(); t.setRangeText("\n" + v + ": ", a, a, "end"); typed(); t.scrollTop = 1e6 * (a > t.value.length - 40); } }
    else if (k.key === "Backspace" && NAMED.test(l)) { k.preventDefault(); t.setRangeText("", from, a, "end"); typed(); } });
  // names complete at the start of a line, so that a slip of the finger isn't a new person
  let pick = 0, found = []; const names = q(".pnames"), shutNames = () => { names.hidden = true; found = []; };
  const offer = () => { const a = t.selectionStart, from = t.value.lastIndexOf("\n", a - 1) + 0x1, w = t.value.slice(from, a), rest = t.value.slice(a).split("\n")[0]; found = w.trim() && !rest.trim() && !/[:[\]]/.test(w) && a === t.selectionEnd ? [...cast(), ...(mine("You") ? [{ name: "You", colour: "#6a7285", pic: "" }] : [])].filter((c) => low(c.name).startsWith(low(w.trimStart()))).slice(0, 6) : []; if (!found.length) { shutNames(); return; } pick = 0; list();
    let left = from; const walk = document.createTreeWalker(pre, NodeFilter.SHOW_TEXT); let node; while ((node = walk.nextNode()) && left >= node.length) left -= node.length; if (!node) return; const g = document.createRange(); g.setStart(node, left); g.setEnd(node, Math.min(node.length, left + 1)); const b = g.getBoundingClientRect(), E = e.getBoundingClientRect(); names.style.left = b.left - E.left + "px"; names.style.top = Math.min(b.bottom - E.top + 4, map.clientHeight - e.offsetTop - names.offsetHeight - 60) + "px"; };
  const list = () => { names.innerHTML = found.map((c, i) => `<button type="button" data-p="${i}" class="${i === pick ? "on" : ""}">${head(c)}${esc(c.name)}</button>`).join(""); names.hidden = false; };
  const take = (i) => { const a = t.selectionStart, from = t.value.lastIndexOf("\n", a - 1) + 0x1; t.setRangeText(found[i].name + ": ", from, a, "end"); shutNames(); t.focus(); typed(); };
  names.onpointerdown = (d) => { const b = d.target.closest("[data-p]"); d.preventDefault(); if (b) take(+b.dataset.p); };
  t.addEventListener("keydown", (k) => { if (names.hidden || k.isComposing) return; const m = { ArrowDown: 1, ArrowUp: -1 }[k.key]; if (m) { k.preventDefault(); pick = (pick + m + found.length) % found.length; list(); } else if (k.key === "Enter" || k.key === "Tab") { k.preventDefault(); take(pick); } else if (k.key === "Escape") { k.stopPropagation(); shutNames(); } });
  t.addEventListener("blur", shutNames); t.addEventListener("click", shutNames);
  // a click on where a link leads opens that passage with Ctrl or ⌘ held, where the gear menu says, and with Alt (⌥) too the other way; the map stays where it is. For a window of its own, this one gives way only if nothing else can. With Alt alone it copies the name, and without a key it only edits the text
  const aimed = () => { const l = linkAt(t.value, t.selectionStart); return l && t.selectionStart >= l.target && t.selectionStart <= l.end - 2 ? l : null; };
  t.onclick = (k) => { if (k.detail > 1) return; ledTo = 0; const go = k.ctrlKey || k.metaKey, l = (go || k.altKey) && !k.shiftKey && t.selectionStart === t.selectionEnd && aimed(); if (!l) return; if (!go) { copied(l.to); return; } t.blur(); const to = named(l.to), w = win(n); if (!to || !w) return; ledTo = to.id; if (windowed() === k.altKey) { takeOver(n, to.id, [...w.past, n]); return; } wins = [...wins.filter((q) => q !== w), w]; openIt(to.id); };
  // (a double click: its first click did the opening. Its second can land in this window or in the new one, so the new one is put in front again)
  t.ondblclick = (k) => { if (k.ctrlKey || k.metaKey || k.altKey) { if (by(ledTo)) { t.blur(); openIt(ledTo); } return; } if (aimed()) return; const a = readRule(t.value.slice(t.value.lastIndexOf("\n", t.selectionStart - 1) + 0x1, (t.value + "\n").indexOf("\n", t.selectionStart))); if (a) rule(a.word === "set" ? "set" : "if"); };
  t.onblur = () => { if (win(n) && me()) { tidyEnd(); show(); } if (joining || !win(n) || !me()) return; const had = P.length; remake(me()); if (P.length !== had) { draw(); replay(); } };
  name.onchange = () => { const p = me(), v = name.value.replace(/[[\]|]/g, "").trim(); if (!p) return; if (!v || (named(v) && named(v) !== p)) { toast(v ? $t("Another passage has that name.") : $t("A passage needs a name.")); name.value = p.title; return; } step(); const n = rename(p, v); name.value = v; draw(); replay(); if (n) toast($t("{n} link updated.|{n} links updated.", { n })); };
  name.onkeydown = (k) => { if (!k.isComposing && (k.key === "Enter" || k.key === "Tab" && !k.shiftKey && !k.ctrlKey && !k.metaKey && !k.altKey)) { k.preventDefault(); t.focus({ preventScroll: true }); } };
  q(".wcopy").onclick = () => copied(named2(name), name); q(".shut").onclick = () => shut(n); q(".min").onclick = () => { lower(n); settle(); replay(); }; q(".winto").onclick = (k) => intoMenu(!k.detail); q(".wback").onclick = (k) => { const w = win(n), i = before(w); if (i < 0) return; const to = w.past[i], past = w.past.slice(0, i); if (!k.ctrlKey && !k.metaKey) { takeOver(n, to, past); return; } /* (else in a window of its own) */ wins = [...wins.filter((x) => x !== w), w]; openIt(to); win(to).past = past; sync(); }; q(".wundo").onclick = () => backOwn(n); q(".wredo").onclick = () => backOwn(n, true); t.onkeydown = (k) => { const c = letter(k), cmd = (k.ctrlKey || k.metaKey) && !k.altKey, mark = cmdOf(k) && cmd && { b: "**", i: "*", X: "~~" }[k.shiftKey ? c.toUpperCase() : c]; if (cmd && (c === "z" || c === "y")) { k.preventDefault(); backOwn(n, c === "y" || k.shiftKey); } else if (mark) { k.preventDefault(); if (!k.repeat && !k.isComposing) mend(mark); } else if ((c === "home" || c === "end") && !k.ctrlKey && !k.metaKey && !k.altKey && !k.isComposing) { k.preventDefault(); lineEnd(c === "home", k.shiftKey); } }; q(".wplay").onclick = () => { tidyEnd(); remake(me()); draw(); from(me()); }; q(".wdel").onclick = () => ask([n]); q(".wjoin").onclick = () => join(me(), linkAt(t.value, t.selectionStart)); const onMap = (p) => { if (!clear.wide) { lower(n); settle(); } while (!clear.wide && wins.length) { lower(wins[0].id); settle(); } if (p) sail(...centred(p)); }; q(".wmap").onclick = () => onMap(me()); const flip = (a, b) => { const el = q(a), was = el.hidden; tops(); el.hidden = !was; if (was) el.style.left = Math.max(12, Math.min(q(b).offsetLeft - 8, e.clientWidth - el.offsetWidth - 12)) + "px"; }; q(".wlooks").onclick = () => flip(".ppal", ".wlooks");
  // what links to this one: a passage in the list opens as twice on it would
  const intoMenu = (keyed) => {
    const box = q(".pinto"), was = box.hidden; tops(); q(".pchat").hidden = q(".pmedia").hidden = q(".pform").hidden = true; if (!was) return;
    box.innerHTML = intoList(n);
    box.hidden = false; q(".winto").setAttribute("aria-expanded", "true"); if (keyed) box.querySelector("button")?.focus({ preventScroll: true }); else if (!COARSE.matches) box.focus({ preventScroll: true }); // (so that the arrow keys go through it)
  };
  q(".pinto").onclick = (k) => { const x = by(+k.target.closest("[data-cut]")?.dataset.cut); if (x) { const box = q(".pinto"); cutLine(x, me()); box.innerHTML = intoList(n); if (!k.detail) (box.querySelector("button") || q(".winto")).focus({ preventScroll: true }); return; } const pinned = by(+k.target.closest("[data-pin]")?.dataset.pin); if (pinned) { sel = new Set([pinned.id]); draw(); onMap(pinned); return; } const b = k.target.closest("[data-from]"), w = win(n), to = b && +b.dataset.from; if (!b || !w || !by(to)) return; tops(); if (to === n) { t.focus(); return; } if (!apart(k)) takeOver(n, to, [...w.past, n]); else { wins = [...wins.filter((x) => x !== w), w]; openIt(to); } if (!k.detail) win(to)?.el.querySelector(".winto").focus({ preventScroll: true }); };
  q(".pinto").onkeydown = (k) => intoKeys(k, q(".pinto"), () => { tops(); q(".winto").focus(); }, (b) => q(".pinto").onclick({ target: b, detail: 0, ctrlKey: k.ctrlKey, metaKey: k.metaKey }), (b) => q(".pinto").onclick({ target: b.closest(".leads")?.querySelector("[data-pin]") || b, detail: 0 }));
  const tops = () => { q(".ppal").hidden = q(".pinto").hidden = q(".pmark").hidden = true; for (const c of [".winto", ".wmark"]) q(c).setAttribute("aria-expanded", "false"); };
  // the start, an ending, or a checkpoint after the line the cursor is in
  q(".wmark").onclick = (k) => { const box = q(".pmark"); q(".pchat").hidden = q(".pmedia").hidden = q(".pform").hidden = true; box.innerHTML = rowsOf(MARKS, me()); flip(".pmark", ".wmark"); if (box.hidden) return; q(".wmark").setAttribute("aria-expanded", "true"); if (!k.detail) box.querySelector("button:enabled")?.focus({ preventScroll: true }); };
  q(".pmark").onclick = (k) => { const b = k.target.closest("[data-m]"); if (!b) return; tops(); tidyEnd(); const w = MARKS[b.dataset.m][2]; if (w.act === "first") { beginHere(me()); if (!k.detail) q(".wmark").focus({ preventScroll: true }); } else if (w.act) next("end"); else put(w); };
  q(".pmark").onkeydown = (k) => intoKeys(k, q(".pmark"), () => { tops(); q(".wmark").focus(); });
  e.addEventListener("pointerdown", (d) => { if (!d.target.closest(".pop,.wlooks,.winto,.wmark")) tops(); if (!d.target.closest(".pchat,.pmedia,.pform,.ins")) q(".pchat").hidden = q(".pmedia").hidden = q(".pform").hidden = true; const on = document.activeElement; if (d.target.closest(".top button,.head button") || (d.pointerType === "touch" && d.target.closest("button") && (on === t || (e.contains(on) && on.closest(".pop"))))) d.preventDefault(); }); // (a tap leaves the cursor where it is, or the tabs show again below and shift the button as it is pressed)
  // after the line the cursor is in, so that no line is cut in two
  // words at the cursor itself, in the line it is in
  const voice = (w) => put(w, true), within = (w) => { const a = t.selectionEnd; if (/^\w/.test(t.value.slice(a))) w += " "; t.setRangeText(w, a, a, "end"); t.focus(); typed(); };
  const put = (w, plain) => { const b = t.value.indexOf("\n", t.selectionEnd), a = b < 0 ? t.value.length : b, pre2 = a && t.value[a - 1] !== "\n" ? "\n" : ""; if (!plain) w = w.replace("@", () => lastVoice(t.value.slice(0, a)) || (run.at === n && !groupsOf().has(low(run.who)) && run.who) || cast()[0]?.name || "Alice");
    const m = plain ? null : /\{(.*?)\}/.exec(w), c = pre2 + (plain ? w : w.replace(/[{}]/g, "")); t.setRangeText(c, a, a, "end"); t.focus(); if (m) t.setSelectionRange(a + pre2.length + m.index, a + pre2.length + m.index + m[1].length); typed(); };
  // [if …] and [set …] as a sentence, picked from lists. On such a line it changes that line, else it adds one. An [else if …] is only changed: where one can stand depends on the lines around it
  // (on a touch screen a list with the focus opens by itself, and the next tap only closes it)
  const into = (el) => { if (el && (el.tagName === "INPUT" || !matchMedia("(pointer:coarse)").matches)) el.focus(); };
  const rule = (word, b) => {
    const f = q(".pform"), a = t.selectionStart, from = t.value.lastIndexOf("\n", a - 1) + 0x1, to = (t.value + "\n").indexOf("\n", a), old = readRule(t.value.slice(from, to)), edits = old && (old.word === "set") === (word === "set"), all = [...vars().values()].sort((x, y) => x.name.localeCompare(y.name)), c = edits ? { ...old } : { word, name: all[0]?.name || "", op: "", val: "" }, opts = (l, on) => l.map(([v, w]) => `<option value="${esc(v)}"${v === on ? " selected" : ""}>${esc(w)}</option>`).join("");
    const show = (at) => { const v = all.find((x) => x.name === c.name), k = v?.kind, ops = OPS[word === "set" ? "set" : "if"].filter((o) => !k || o[2].includes(k)); if (!ops.some((o) => o[0] === c.op)) c.op = ops[0][0]; const none = c.op === "on" || c.op === "off", fresh = !v;
      f.innerHTML = `<b>${word === "set" ? $t("Set") : c.word === "if" ? $t("Show this only if") : $t("Or else, if")}</b>${all.length ? `<select data-k="pick" aria-label="${esc($t("What"))}">${opts([...all.map((x) => [x.name, x.name]), ["", $t("Something new …")]], fresh ? "" : c.name)}</select>` : ""}${fresh ? `<input data-k="name" placeholder="has_torch" aria-label="${esc($t("Its name"))}" autocomplete="off" maxlength="30" value="${esc(c.name)}">` : ""}<select data-k="op" aria-label="${esc($t("How"))}">${opts(ops.map((o) => [o[0], $t(o[1])]), c.op)}</select>${none ? "" : `<input data-k="val" placeholder="${k === "words" ? "Bob" : "3"}" aria-label="${esc($t("Value"))}" autocomplete="off" ${k === "number" ? 'inputmode="decimal"' : ""} value="${esc(c.val)}">`}<button class="go">${edits ? $t("Change") : $t("Add")}</button>`; if (at) into(f.querySelector(`[data-k="${at}"]`)); };
    f.oninput = (e) => { const k = e.target.dataset.k; if (k === "name" || k === "val") c[k] = e.target.value; }; f.onchange = (e) => { const k = e.target.dataset.k; if (k === "op") { c.op = e.target.value; show(/^(?:on|off)$/.test(c.op) ? "op" : "val"); } if (k === "pick") { c.name = e.target.value; show(c.name ? "op" : "name"); } };
    f.onkeydown = (k) => { if (k.key === "Escape") { k.stopPropagation(); f.hidden = true; t.focus(); } };
    f.onsubmit = (e) => { e.preventDefault(); const n = cleanVar(c.name), k = vars().get(n)?.kind; if (!n || TAKEN.test(n)) { toast(n ? $t("That word means something else here. Pick another name.") : $t("It needs a name, like {name}.", { name: "has_torch" })); f.querySelector('[data-k="name"]')?.focus(); return; } if (c.op !== "on" && c.op !== "off" && (!c.val.trim() || ((k === "number" || /[<>+-]/.test(c.op)) && !/^\s*-?\d+(?:\.\d+)?\s*$/.test(c.val)))) { toast(c.val.trim() ? $t("That needs a number.") : $t("Is what? The last box is empty.")); f.querySelector('[data-k="val"]').focus(); return; }
      f.hidden = true; const w = writeRule({ ...c, name: n }); if (edits) { t.setRangeText(w, from, to, "end"); t.focus(); lastKind = ""; typed(); } else { put(c.word === "if" ? `${w}\n{}\n[else]\n\n[end if]` : w); } };
    show(); f.hidden = false; f.style.left = Math.max(12, Math.min((b ? b.offsetLeft : 0) - 8, e.clientWidth - f.offsetWidth - 12)) + "px"; into(f.querySelector("select,input")); };
  let menuOf = null;
  q(".ins").onclick = (v) => { const b = v.target.closest("button"); if (!b) return; tops(); tidyEnd(); const w = INSERT[b.dataset.n][2], m = q(".pmedia"), up = (m.hidden && q(".pform").hidden) || menuOf !== w; q(".pform").hidden = m.hidden = true; if (Array.isArray(w)) { q(".pchat").hidden = true; if (!up) return; menuOf = w; m.innerHTML = rowsOf(w, me()); m.setAttribute("aria-label", $t("{button}: what to add", { button: $t(INSERT[b.dataset.n][0]) })); m.hidden = false; m.style.left = Math.max(12, Math.min(b.offsetLeft - 8, e.clientWidth - m.offsetWidth - 12)) + "px"; } else { menuOf = null; if (w.word) { q(".pchat").hidden = true; if (up) { menuOf = w; rule(w.word, b); } } else whose(); } };
  q(".pmedia").onclick = (v) => { const b = v.target.closest("button"); if (!b) return; const m = q(".pmedia"), x = menuOf[b.dataset.m], k = x[3]; if (!k) { m.hidden = true; put(x[2]); return; }
    // one of the story's files, or a new one
    const line = (n) => put(x[2].replace(/\{[^}]*\}/, () => n)), have = [...media.keys()].filter((n) => kindIs(n) === k); menuOf = null; const fresh = async () => { m.hidden = true; const [f] = await choosing(k === "picture" ? "image/*" : k === "video" ? "video/mp4,.mp4" : "audio/mpeg,.mp3"), [n] = f ? await addFiles([f], true) : []; if (n) line(n); }; if (!have.length) { fresh(); return; }
    m.innerHTML = have.map((n, i) => `<button data-file="${i}">${svg(x[1])}${esc(n)}</button>`).join("") + `<button data-file="new">${svg("plus")}${$t("Choose a file …")}</button>`; m.querySelectorAll("[data-file]").forEach((c) => { c.onclick = (v) => { v.stopPropagation(); if (c.dataset.file === "new") { fresh(); return; } m.hidden = true; line(have[c.dataset.file]); }; }); };
  e.addEventListener("keydown", (k) => { if (k.key === "Escape" && !(q(".pmedia").hidden && q(".pchat").hidden && q(".pmark").hidden)) { k.stopPropagation(); tops(); q(".pmedia").hidden = q(".pchat").hidden = true; t.focus(); } });
  // the story's chats to choose from, so a name isn't typed twice: one letter off would be a chat of its own
  const whose = () => { const c = q(".pchat"); if (!c.hidden) { c.hidden = true; return; } const all = chats(), two = alone(me(), t.value, t.value.slice(0, t.selectionEnd).split("\n").length); const g = groupsOf(); all.sort((x, y) => x.localeCompare(y)); c.innerHTML = all.map((x, i) => `<button data-chat="${i}">${svg(g.has(low(x)) ? "people" : "person")}<span>${esc(x)}</span></button>`).join("") + `<button data-chat="new">${svg("plus")}${$t("New chat …")}</button><hr>` + WHO.map((x, i) => `<button data-who="${i}"${two && i < 2 ? ` disabled title="${esc($t("Only in a group"))}"` : ""}>${svg(x[1])}${esc($t(x[0]))}</button>`).join(""); c.hidden = false;
    c.onclick = (v) => { const h = v.target.closest("[data-who]"); if (h) { c.hidden = true; put(WHO[h.dataset.who][2]); return; } const b = v.target.closest("[data-chat]"); if (!b) return; if (b.dataset.chat !== "new") { c.hidden = true; const x = all[b.dataset.chat]; put(`[${g.has(low(x)) ? "group" : "chat"} ${x}]`); return; } newChat(c, all, g); }; };
  // a new chat: with one person, or a group and who is in it
  const newChat = (c, all, g) => {
    const f = document.createElement("form"), clean = (v) => v.replace(/[[\]|:]/g, "").trim(), folks = cast(); let group = false; const inIt = new Set();
    f.className = "newchat"; f.innerHTML = `<div class="two" role="group" aria-label="${esc($t("Private or group"))}"><button type="button" data-kind="0">${svg("person")}${$t("Private")}</button><button type="button" data-kind="1">${svg("people")}${$t("Group")}</button></div><input name="name" autocomplete="off" maxlength="60"><div class="in">${folks.map((x, i) => `<button type="button" data-in="${i}" aria-pressed="false">${head(x)}<span>${esc(x.name)}</span></button>`).join("")}<input name="more" autocomplete="off" placeholder="Bob, Carol" aria-label="${esc($t("People new to the story, with commas between"))}"></div><button class="go">${$t("Add")}</button>`;
    const box = f.elements.name, kind = () => { box.placeholder = group ? $t("Group name") : "Bob"; box.setAttribute("aria-label", group ? $t("The group's name") : $t("Who the chat is with")); f.querySelector(".in").hidden = !group; f.querySelectorAll("[data-kind]").forEach((b) => b.setAttribute("aria-pressed", (b.dataset.kind === "1") === group)); }; kind(); c.replaceChildren(f); box.focus();
    f.onclick = (v) => { const b = v.target.closest("button"); if (!b) return; if (b.dataset.kind) { group = b.dataset.kind === "1"; kind(); box.focus(); } else if (b.dataset.in) { const x = folks[b.dataset.in].name, on = !inIt.has(x); on ? inIt.add(x) : inIt.delete(x); b.setAttribute("aria-pressed", on); } };
    f.onsubmit = (v) => { v.preventDefault(); const n = clean(box.value), old = all.find((x) => low(x) === low(n)), more = clean(f.elements.more.value).split(/[,、，]/).map((x) => x.trim()).filter(Boolean), who = [...new Map([...inIt, ...more].map((x) => [low(x), folks.find((y) => low(y.name) === low(x))?.name || x])).values()];
      const no = (t, at) => { toast(t); at.focus(); }; if (!n) { no(group ? $t("The group needs a name.") : $t("Who is the chat with?"), box); return; } if (old && group !== g.has(low(old))) { no(group ? $t("{name} is a private chat already. Pick another name.", { name: old }) : $t("{name} is a group already. Pick another name.", { name: old }), box); return; } if (group && !old && !who.length) { no($t("Who is in the group?"), f.elements.more); return; }
      if (group && folks.some((x) => low(x.name) === low(n))) { no($t("{name} is a person in this story. Pick another name.", { name: n }), box); return; } c.hidden = true; put(group ? `[group ${old || n}${who.length ? `: ${who.join(", ")}` : ""}]` : `[chat ${old || folks.find((x) => low(x.name) === low(n))?.name || n}]`); }; };
  dress(e, [n]); return { id: n, side: LEFT, col: 0, high: 0, past: [], el: e, text: t, name, show, put, voice, within };
}
function dress(e, ids) {
  const all = (f) => { for (const i of ids) f(by(i)); draw(); };
  e.querySelectorAll("[data-c]").forEach((b) => { b.onclick = () => { step(); all((p) => { p.colour = b.dataset.c; }); mark(e, b, "[data-c]"); }; });
  const c = e.querySelector(".sw input"); if (c) { c.oninput = () => { if (c.value === BLACK) return; step("colour"); all((p) => { p.colour = c.value; }); }; c.onchange = () => { if (c.value === BLACK) toast($t("Black is only for endings. Pick another colour.")); }; }
  e.querySelectorAll("[data-s]").forEach((b) => { b.onclick = () => { step(); all((p) => { p.size = b.dataset.s; }); mark(e, b, "[data-s]"); }; });
}
const mark = (e, b, q) => { e.querySelectorAll(q).forEach((x) => x.classList.toggle("on", x === b)); };
// asks first, and says how many choices go with it
let doomed = [], surely = null; // (what the question is for, if not for passages)
function ask(ids) {
  if (!ids.length) return; if (joining) joined(); $("sureYes").textContent = $t("Delete"); if (ids.length >= P.length) { toast($t("A story needs a passage.")); return; } if (ids.every((n) => !by(n).text.trim())) { remove(ids); return; } /* (nothing is written there, and Undo brings it back) */ doomed = ids; surely = null; const one = by(ids[0]), n = P.filter((p) => !ids.includes(p.id)).flatMap((p) => links(p.text)).filter((l) => ids.includes(named(l.to)?.id)).length;
  $("sureSay").textContent = ids.length === 1 ? $t("Delete \"{title}\"?", { title: one.title }) : $t("Delete {n} passage?|Delete {n} passages?", { n: ids.length }); $("sureMore").textContent = n ? $t("{n} choice leads there and will be deleted too.|{n} choices lead there and will be deleted too.", { n }) : $t("No choice leads there."); $("sure").showModal(); $("sureNo").focus();
}
$("sureNo").onclick = () => $("sure").close(); $("sureYes").onclick = () => { $("sure").close(); const f = surely; surely = null; if (f) f(); else remove(doomed); };
// a story starts with its topmost passage when none is said to be the start (the first in the file, where they have no places yet)
const highestUp = () => P.reduce((a, b) => (b.y < a.y || (b.y === a.y && b.x < a.x) ? b : a)).id;
function remove(ids) { if (ids.length >= P.length) { toast($t("A story needs a passage.")); return; } step(); const gone = (to) => ids.includes(named(to)?.id), left = P.filter((p) => !ids.includes(p.id)), n = left.flatMap((p) => links(p.text)).filter((l) => gone(l.to)).length; for (const p of left) p.text = unlink(p.text, gone); const here = ids.includes(open) || [...sel].some((n) => ids.includes(n)), shutOnes = wins.filter((w) => ids.includes(w.id)); P = left; if (!by(start)) start = highestUp(); if (here) goBack(shutOnes); else draw(); replay(); toast(ids.length === 1 ? n ? $t("Deleted, with {n} choice that led there. Undo brings it back.|Deleted, with {n} choices that led there. Undo brings it back.", { n }) : $t("Deleted. Undo brings it back.") : $t("{n} deleted. Undo brings them back.", { n: ids.length })); }

/* the live preview: the player itself (play.html), given the story anew at each change, at the place it was at,
   and this page's $t, for what it says of the story.
   run: at, the passage it is in; from, the one it was started from, 0 for the story's start; who, the chat that is open;
   vars, what the story remembers there; forced, what the writer set by hand; within, the passages (ids) the play had come through by then, whose own lines
   for it are held to that; fresh, the names of those still to be played with; left, those that a restart came before, with their values;
   through, the passages come through now */
const run = { at: 0, from: 0, came: null, been: null, who: "", lang: "", vars: {}, forced: {}, within: {}, fresh: new Set(), left: [], through: [], last: "", busy: false, again: false, night: false, loud: false };
const player = new Promise((done) => { const f = $("frame"), look = () => { const w = f.contentWindow; if (w && w.playStory) { w.$t = $t; walker = w.walkStory; done(w); } }; f.addEventListener("load", look); look(); });
// a name as the story has it, of one as the preview shows it (in the language it plays)
const writtenAs = (n) => Object.entries(rec.tr?.[run.lang]?.names || {}).filter(([, now]) => now === n).map(([was]) => who(was).name)[0] || n;
// the story as the preview plays it: started from a passage, in the chat that would be open there, and with what was set by hand
function preview() {
  run.lang = tongue(); const tr = run.lang && rec.tr[run.lang], pool = tr && translate.poolOf(tr), said = tr ? translate.naming(tr) : (n) => n;
  const s = { title: tr?.title || D.title, data: { ...D.data, start: "" }, rest: tr ? restIn(tr) : D.rest, passages: [...P.map((p) => ({ title: p.title, tags: p.tags, meta: null, text: tr ? translate.text(p, tr, pool) : p.text })), ...(tr ? tr.more : [])], start: by(run.from || start).title }, first = s.passages.find((q) => q.title === s.start), p = by(run.from || start), hand = Object.entries(run.forced), held = (k, n) => k in run.forced && !!run.within[k]?.has(P[n]?.id);
  const say = (v) => (typeof v === "string" ? `"${v.replace(/["[\]]/g, "")}"` : v), lines = [];
  if (isPlain()) { s.passages.forEach((q, n) => { q.text = sets(q.text, (c, k) => (held(k, n) ? `${c}$${k} = ${say(run.forced[k])}` : null)); }); if (hand.length) first.text = `<<silently>>${hand.map(([k, v]) => `<<set $${k} = ${say(v)}>>`).join("")}<<endsilently>>` + first.text; return s; }
  if (hand.length) { s.passages.forEach((q, n) => { q.text = q.text.split("\n").map((l) => { const m = /^\s*\[set (\w+)/.exec(l); return m && held(m[1], n) ? `[set ${m[1]} to ${say(run.forced[m[1]])}]` : l; }).join("\n"); }); for (const [k, v] of hand) lines.push(`[set ${k} to ${say(v)}]`); }
  const own = first.text.split("\n").find((l) => l.trim() && !/^\s*\[(?:set|if)|^\s*\/\//.test(l)), was = run.been?.chat;
  if (chatsIn(own || "").length) { /* it opens its own */ } else if (was) lines.push(run.been.people ? `[group ${said(was)}: ${run.been.people.map(said).join(", ")}]` : `[chat ${said(was)}]`);
  else if (p.id !== start) { const c = [...openAt(p, "", 0)].find(Boolean), g = c && groupsOf().get(c), name = c && chats().find((x) => low(x) === c); if (name) lines.push(g ? `[group ${said(name)}: ${g.map(said).join(", ")}]` : `[chat ${said(name)}]`); }
  first.text = [...lines, first.text].join("\n"); return s;
}
let due = 0;
const replay = () => { clearTimeout(due); due = setTimeout(show, 400); };
// An edit to a passage that isn't on the preview leaves it as it is: the new text is played once somebody does something there, or the story
// comes to what was changed. had: what plays now, each passage's text by its title, and under "" all that isn't a passage's
let had = null, stale = false, latest = null;
const textsOf = (s) => new Map([["", JSON.stringify([rec.id, run.lang, s.start, s.title, s.data, s.rest])], ...s.passages.map((q) => [q.title, JSON.stringify([q.text, q.tags])])]);
// (the passage it is on, with those that one shows in its own)
const onNow = () => { const l = [by(run.at)]; for (const p of l) if (p) for (const [, , n] of p.text.matchAll(/<<\s*display\s+(["\x27])(.+?)\1/g)) { const q = named(n); if (!q || !l.includes(q)) l.push(q); } return l; };
const calm = (now) => !!run.last && !!had && !!by(run.at) && $("sorry").hidden && now.get("") === had.get("") && onNow().every((p) => p && had.has(p.title) && had.get(p.title) === now.get(p.title));
async function show(force) {
  if (run.busy) { replay(); return; } if (!P.length || document.body.classList.contains("fold") && !slim.matches && !force) return; if (run.from && !by(run.from)) run.from = 0; if (run.been && run.been.id !== (run.from || start)) { run.been = null; run.again = true; }
  const round = loops()[0]; if (round) { clearTimeout(due); run.last = ""; $("sorry").textContent = looped(round); $("sorry").hidden = false; (await player).hushStory(); return; } // (and nothing plays until it is mended)
  const s = preview(), text = twee.write(s), again = run.again, now = textsOf(s), same = text === run.last; if (!force && !again && !run.fresh.size) { if (same) { stale = false; return; } if (calm(now)) { stale = true; latest = now; facts(); return; } } run.last = text; had = now; stale = false; run.again = false; run.busy = true;
  try { const w = await player, hand = [...run.left, ...[...run.fresh].map((k) => [k, run.forced[k]])]; run.fresh.clear(); run.left = []; await w.playStory([{ name: "story_" + (run.lang || D.lang) + ".twee", blob: new Blob([text]) }, ...[...media].map(([n, blob]) => ({ name: "media/" + n, blob }))], { again, skip: lit("skip"), hold: lit("survive"), of: rec.id, night: run.night, loud: run.loud, been: run.been, hand }); $("sorry").hidden = true; }
  catch (e) { $("sorry").textContent = String(e.message || e).replace(/^story_\w*\.twee: /, ""); $("sorry").hidden = false; } finally { run.busy = false; }
}
// What is pressed in the preview after an edit to a passage that was played already waits for the new text, which plays from the same place, and is
// then pressed there: a value set there can decide what comes. (One that is still ahead comes in when the story gets to it)
const behind = () => run.through.some((id) => { const p = by(id); return !p || had.get(p.title) !== latest.get(p.title); });
const pressable = "button,a,[role=button],summary", saysOn = (b) => b.id + "|" + (b.getAttribute("aria-label") || "") + "|" + b.textContent.trim();
async function freshen(e) {
  if (!stale || run.busy || !behind() || !$("frame").contentDocument.contains(e.target)) return; const doc = $("frame").contentDocument, all = (says) => [...doc.querySelectorAll(pressable)].filter((b) => b.getClientRects().length && saysOn(b) === says), b = e.target.closest(pressable), says = b && saysOn(b), nth = b && all(says).indexOf(b);
  if (b) { e.preventDefault(); e.stopImmediatePropagation(); } clearTimeout(due); await show(true); if (!b) return; for (let i = 0; i < 40; i++) { const to = all(says); if (to.length) { (to[nth] || to[0]).click(); return; } await new Promise((r) => setTimeout(r, 25)); }
}
{ const f = () => $("frame").contentWindow.addEventListener("click", freshen, true); $("frame").addEventListener("load", f); player.then(f); }
// what the player says after each step
window.heard = ({ at, vars, chat, came, through }) => { const p = named(at || "") || null; run.vars = vars || {}; run.through = [...new Set((through || []).map(named).filter(Boolean))]; for (const q of run.through) for (const [, , n] of q.text.matchAll(/<<\s*display\s+(["\x27])(.+?)\1/g)) { const o = named(n); if (o && !run.through.includes(o)) run.through.push(o); } run.through = run.through.map((q) => q.id); run.who = writtenAs(chat || ""); const n = p ? p.id : 0; run.came = came ? { ...came, chat: writtenAs(came.chat || ""), people: came.people && came.people.map(writtenAs) } : null; $("anew").disabled = !p; { const b = $("find"); b.disabled = !p; b.setAttribute("aria-label", p ? $t("Show on the tree map: {title}", { title: p.title }) : $t("Show on the tree map")); } facts(); if (n !== run.at) { run.at = n; for (const c of $("cards").children) c.classList.toggle("now", +c.dataset.id === n); } if (stale && !run.busy) { clearTimeout(due); due = setTimeout(show); } };
const begin = (p, been) => { const old = run.from || start; run.left = [...run.fresh].map((k) => [k, run.forced[k]]); run.from = p && p.id !== start ? p.id : 0; run.been = been ? { ...been, id: run.from || start, vars: { ...been.vars, ...Object.fromEntries(Object.entries(run.forced).filter(([k]) => run.fresh.has(k) || old === (run.from || start))) } } : null; run.forced = {}; run.within = {}; run.fresh.clear(); run.again = true; clearTimeout(due); show(true); };
// (after a moment: what was pressed to end the typing stays there until it is let go)
const force = (k, v) => { run.forced[k] = v; run.within[k] = new Set(run.through); run.fresh.add(k); clearTimeout(due); due = setTimeout(show, 250, true); };
function facts() {
  $("debug").hidden = slim.matches || !vars().size; $("debug").setAttribute("aria-pressed", !noFacts()); // (on a narrow page they always show)
  if ($("facts").contains(document.activeElement) && document.activeElement.type !== "checkbox") return; const all = [...vars().values()];
  $("facts").hidden = noFacts() || !all.length; $("facts").innerHTML = all.map((v) => { const x = (run.fresh.has(v.name) ? run.forced : run.vars)[v.name]; return `<label>${v.kind === "flag" ? `<input type="checkbox" data-v="${v.name}"${x ? " checked" : ""}><span>${esc(v.name)}</span>` : `<span>${esc(v.name)}</span> <input data-v="${v.name}" data-kind="${esc(v.kind)}"${v.kind === "number" ? ' inputmode="decimal"' : ""} value="${esc(x ?? "")}">`}</label>`; }).join("");
}
$("facts").onchange = (e) => { const i = e.target, k = i.dataset.v; if (!k) return; if (i.type === "checkbox") force(k, i.checked); else if (i.dataset.kind === "number") { const n = parseFloat(i.value); if (Number.isFinite(n)) force(k, n); } else force(k, i.value); };
const lit = (k) => $(k).getAttribute("aria-pressed") === "true"; // (a button that stays down)
// the variables are shown until they're put away on a small screen, and put away until they're asked for on a wide one
let listed2 = false; // (whether the variables are pulled out, on a wide page; on a narrow one they always show)
const noFacts = () => !slim.matches && !listed2, toFacts = (on) => { listed2 = on; facts(); }; $("debug").onclick = () => toFacts(noFacts());
slim.addEventListener("change", facts);
$("again").onclick = () => begin(); $("anew").onclick = () => { const p = by(run.at); if (!p) return; const c = run.came, b = run.been; begin(p, c && !c.chat && b && b.id === p.id ? { ...c, chat: b.chat, people: b.people } : c); }; for (const k of ["skip", "survive"]) $(k).onclick = () => { $(k).setAttribute("aria-pressed", !lit(k)); show(true); };
$("lamp").onclick = () => { run.night = !run.night; $("lamp").setAttribute("aria-pressed", run.night); face($("lamp"), run.night ? "sun" : "moon", run.night ? $t("Day") : $t("Night")); show(true); };
// desktop mode: the page is the theme's room, as around a published story on a computer, with the same phone in the middle, playing on.
// The phone's page would load anew if it were moved in this page, so it stays where it is and only its place on the screen changes, to
// where web/phone.html's drawing (write/rooms.txt) has its glass. The room and the phone's back are behind it, what is drawn over it in front,
// each in a shadow root, as their style sheet and this page's know nothing of each other
const desk = { art: null, look: null, sheet: null, away: [] }, desked = () => document.body.classList.contains("desk");
window.roomLook = (id, vars, dark, own) => { desk.look = { id, vars, dark, own }; furnish(); };
// (a story's own rules for the phone. Here they do nothing: furnish takes them along)
window.roomSheet = () => { desk.sheet?.remove(); return (desk.sheet = document.head.appendChild(Object.assign(document.createElement("style"), { media: "not all" }))); };
window.furnish = () => {
  if (!desked()) return; const chat = !$("frame").contentDocument.getElementById("cs").hidden, { id, vars, dark, own } = (chat && desk.look) || { id: "plain", vars: {}, dark: true };
  const drawn = desk.art.getElementById("ph-" + id), art = own && drawn && "room" in drawn.dataset ? null : drawn, part = (at) => (art ? [...art.content.querySelectorAll(`[data-at="${at}"]`)].map((x) => document.importNode(x, true)) : []);
  const rules = chat && desk.sheet?.sheet ? [...desk.sheet.sheet.cssRules].map((r) => r.cssText).join("\n").replace(/\(\s*prefers-color-scheme\s*:\s*(\w+)\s*\)/g, (_, k) => ((k === "dark") === dark ? "(min-width: 0px)" : "(min-width: 99999px)")) : "";
  for (const [host, parts] of [["room", ["room", "back"]], ["foreground", ["front"]]]) {
    const root = $(host).shadowRoot || $(host).attachShadow({ mode: "open" }), css = (text) => Object.assign(document.createElement("style"), { textContent: text }), el = (name, ...kids) => { const e = document.createElement("div"); e.className = name; e.append(...kids); return e; }, has = (at) => (parts.includes(at) ? part(at) : []);
    const ph = el((art ? id : "plain") + " on" + (dark ? " dark" : ""), el("phroom", ...has("room")), el("phcase", el("phback", ...has("back")), el("phglass"), el("phfront", ...has("front")))); ph.id = "ph"; for (const [k, v] of Object.entries(vars)) ph.style.setProperty(k, v);
    // (the front lets every click through to the phone: an earlier layer's rule is stronger than the "keep" layer's in web/phone.html)
    root.replaceChildren(...(host === "room" ? [] : [css("@layer over{#ph,#ph *{pointer-events:none!important}}")]), css(desk.art.querySelector("style").textContent), css(rules), ...(host === "room" ? [] : [css("#ph,#ph .phcase,#ph .phglass{background:none!important;box-shadow:none!important;border-color:transparent!important}#ph .phroom,#ph .phback{display:none!important}")]), ph);
  }
  const glass = $("room").shadowRoot.querySelector(".phglass"); glazed.disconnect(); glazed.observe(glass); glazed.observe($("hold")); placed();
};
// puts the phone's page where the glass is
function placed() {
  const glass = $("room").shadowRoot?.querySelector(".phglass"); if (!desked() || !glass) return; const g = glass.getBoundingClientRect(), h = $("hold").getBoundingClientRect(), s = $("live").style;
  for (const [k, v] of Object.entries({ x: g.left - h.left, y: g.top - h.top, w: g.width, h: g.height })) s.setProperty("--desk-" + k, v + "px"); s.setProperty("--desk-r", getComputedStyle(glass).borderRadius);
}
const glazed = new ResizeObserver(placed); addEventListener("resize", () => placed());
async function toDesk(on) {
  if (on === desked()) return;
  if (on && !desk.art) { try { const r = await fetch(HOME + "write/rooms.txt", { cache: "no-cache" }); if (!r.ok) throw 0; desk.art = new DOMParser().parseFromString(await r.text(), "text/html"); } catch (e) { toast($t("Desktop mode couldn't be fetched. Check your connection, then try once more.")); return; } if (desked()) return; }
  if (on && slim.matches) return;
  // (the editor is inert behind it)
  if (on) { desk.away = [...document.body.children].filter((e) => e !== $("live") && !e.inert); } for (const e of desk.away) e.inert = on;
  document.body.classList.toggle("desk", on); for (const id of ["room", "foreground", "roomNo"]) $(id).hidden = !on; if (on) { furnish(); $("room").focus({ preventScroll: true }); } else { glazed.disconnect(); $("desk").focus({ preventScroll: true }); }
}
$("desk").onclick = () => toDesk(true); $("roomNo").onclick = () => toDesk(false); slim.addEventListener("change", () => toDesk(false));
// (Escape closes it while the room has the focus; in the phone it is the story's. No other key reaches the editor behind it)
addEventListener("keydown", (e) => { if (!desked() || e.isComposing) return; e.stopImmediatePropagation(); if (e.key === "Escape") { e.preventDefault(); toDesk(false); } }, true);
$("loud").onclick = () => { run.loud = !run.loud; $("loud").setAttribute("aria-pressed", run.loud); face($("loud"), run.loud ? "sound" : "quiet", run.loud ? $t("Sound is on") : $t("Sound is off")); show(true); };
$("find").onclick = () => { const p = by(run.at); if (!p) return; tab(false); const q = box(p); view.x = port() + room() / 2 - q.cx * view.z; view.y = (map.clientHeight + over()) / 2 - q.cy * view.z; sel = new Set([p.id]); draw(); };
// a text's Markdown, as the players and the bots read it: **bold**, *italics* or _italics_, ~~strike~~; bare: without the marks
function spans(r, wrap, text) {
  const word = (c) => c !== undefined && /^[\p{L}\p{Nd}_]$/u.test(c), blank = (c) => /^\s$/.test(c), runOf = (i) => { let n = 1; while (r[i + n] === r[i]) n++; return n; }; let out = "", flat = "";
  next: for (let i = 0; i < r.length;) {
    for (const mark of ["**", "__", "~~", "*", "_"]) { const c = mark[0], n = mark.length; if (r[i] !== c || runOf(i) < n || i + n >= r.length || blank(r[i + n]) || word(r[i - 1])) continue;
      for (let j = i + n, l; j < r.length; j += l) { l = runOf(j); if (r[j] === c && (l === n || (n === 2 && l === 3 && c !== "~")) && j > i + n && !blank(r[j - 1]) && !word(r[j + l])) { out += text(flat) + wrap(mark, spans(r.slice(i + n, j + l - n), wrap, text)); flat = ""; i = j + l; continue next; } } }
    flat += r[i++]; }
  return out + text(flat);
}
// the words of a passage in which nobody has a name: what is left without commands and choices
const plainly = (t) => bare(t.replace(/<<silently>>[^]*?<<endsilently>>|<<[^]*?>>|\[\[[^\]]*\]\]/g, "").split("\n").filter((l) => /[^\s|]/.test(l) && !/^\s*\[|^[^:[\]]{1,30}: *$/.test(l)).map((l) => l.trim()).join("\n"));
const bare = (t) => spans([...t], (m, x) => x, (x) => x);
// the live preview comes or goes; the other windows make room for it, or take its place
function paned(on) {
  document.body.classList.toggle("fold", !on); sync(); settle(); if (wins.length) place(); if (on) replay();
}
const from = (p) => { tab(true); paned(true); begin(p); };
const clean = (n) => n.replace(/[[\]|:,\n]/g, "").trim().slice(0, 30);
// (where a browser keeps the clipboard to itself, the name is marked, to copy by hand)
const copied = async (words, field) => { try { await navigator.clipboard.writeText(words); toast($t("Copied")); } catch { field?.focus(); field?.select(); } };
/* the characters' panel */
function castPanel() {
  const all = cast(), said = (c) => P.reduce((n, p) => n + p.text.split("\n").filter((l) => low(SPEAKS.exec(l)?.[1].trim() || "") === low(c.name)).length, 0), used = (c) => P.some((p) => p.text.split("\n").some((l) => low(SPEAKS.exec(l)?.[1].trim() || "") === low(c.name) || /^\s*\[(chat|group) /.test(l) && low(l).includes(low(c.name))));
  const s = side($t("Characters"), `<div class="stack">${all.map((c, i) => `<div class="person" data-who="${i}"><button class="face" data-pic aria-label="${esc($t("Picture of {name}", { name: c.name }))}" style="${look(c)}">${c.pic ? "" : esc(c.name[0].toUpperCase())}</button><input class="name" value="${esc(c.name)}" aria-label="${esc($t("Name"))}" maxlength="30">${ib("put", $t("Put into the passage"), "data-put")}${ib("copy", $t("Copy"), "data-copy")}${used(c) ? "" : ib("trash", $t("Remove"), "data-gone")}<small>${$t("{n} message|{n} messages", { n: said(c) })}</small></div>`).join("")}<form id="castNew" class="row" style="margin:0"><input id="castName" placeholder="${esc($t("New character"))}" aria-label="${esc($t("Name of the new character"))}" maxlength="30" autocomplete="off" style="flex:1;min-width:0"><button class="edge">${$t("Add")}</button></form><p class="note" style="margin:0">${$t("Click a face to choose a picture. A new name changes every line they have.")}</p></div>`, "pCast");
  const done = () => { draw(); replay(); castPanel(); };
  s.querySelectorAll("[data-who]").forEach((d) => { const c = all[d.dataset.who], n = d.querySelector(".name");
    n.onchange = () => { const v = clean(n.value); if (v === c.name) return; if (v === "You") { toast($t("\"You\" is the reader. Give the character another name.")); n.value = c.name; return; } if (!v || (low(v) !== low(c.name) && all.some((x) => low(x.name) === low(v))) || groupsOf().has(low(v))) { toast(v ? $t("Another character or group has that name.") : $t("A character needs a name.")); n.value = c.name; return; } step(); recast(c.name, v); done(); };
    n.onkeydown = (k) => { if (k.key === "Enter" && !k.isComposing) n.blur(); };
    d.querySelector("[data-put]").onclick = () => writeLine(`${clean(named2(n))}: `, undefined, "voice"); d.querySelector("[data-copy]").onclick = () => copied(clean(named2(n)), n);
    d.querySelector("[data-pic]").onclick = async () => { const [f] = await choosing("image/*"); if (!f) return; let pic; try { pic = await shrink(f, 512, true); } catch { toast($t("That file isn't a picture.")); return; } const file = await keepFile(plainName(c.name) + ".jpg", pic); step(); portrait(c.name, file); done(); };
    const g = d.querySelector("[data-gone]"); if (g) g.onclick = () => { step(); folk.delete(low(c.name)); done(); }; });
  $("castNew").onsubmit = (e) => { e.preventDefault(); const v = clean($("castName").value); if (!v) return; if (v === "You") { toast($t("\"You\" is the reader. Give the character another name.")); return; } if (all.some((x) => low(x.name) === low(v)) || groupsOf().has(low(v))) { toast($t("Another character or group has that name.")); return; } step(); folk.set(low(v), { name: v }); done(); $("castName").focus(); };
}
// a panel's button opens it, and closes it again
const shows = (b, open) => { $(b).onclick = () => { const s = $(SHOWS[b]); if (!s.hidden && map.clientWidth) s.hidden = true; else open(); }; };
shows("bCast", castPanel);
// a character's picture stands in a [profile …] line: the first they have, or a new one before the story's first line
function portrait(name, file) {
  for (const p of P) { let hit = false; const t = p.text.split("\n").map((l) => { const m = !hit && PROFILE.exec(l); if (!m || low(m[1].trim()) !== low(name)) return l; hit = true; return `[profile ${m[1].trim()} ${file}${m[3] || ""}]`; }).join("\n"); if (hit) { p.text = t; return; } }
  const p = by(start), ls = p.text.split("\n"); let at = 0; while (at < ls.length && (!ls[at].trim() || /^\s*(?:\/\/|\[(?:chat|group|music) )/.test(ls[at]))) at++; ls.splice(at, 0, `[profile ${name} ${file}]`); p.text = ls.join("\n");
}
/* the variables' panel */
function varPanel() {
  const all = [...vars().values()].sort((a, b) => a.name.localeCompare(b.name)), at = (l) => commas(l.map((i) => `<button type="button" class="to" data-to="${i}">${esc(by(i).title)}</button>`));
  const s = side($t("Variables"), `<div class="stack"><p class="note" style="margin:0">${$t("What the story keeps track of. Use them with {if} and {set} in a passage, or write {example} in a message to show one.", { if: `<b>${$t("If")}</b>`, set: `<b>${$t("Set variable")}</b>`, example: "$name" })}</p>${all.map((v, i) => `<div class="person" data-v="${i}"><span class="kind" title="${esc($t(KINDS[v.kind][1]))}">${svg(KINDS[v.kind][0])}</span><input class="name" value="${esc(v.name)}" aria-label="${esc($t("Name"))}" maxlength="30">${ib("put", $t("Put into the passage"), "data-put")}${ib("copy", $t("Copy"), "data-copy")}${v.set.length || v.used.length ? "" : ib("trash", $t("Remove"), "data-gone")}<small>${$t("{kind}.", { kind: $t(KINDS[v.kind][1]) })} ${v.set.length ? $t("Set in {passages}.", { passages: at(v.set) }) + " " : ""}${v.used.length ? $t("Used in {passages}.", { passages: at(v.used) }) : ""}${v.used.length && !v.set.length ? `<b class="wrong"> ${$t("Nothing sets it.")}</b>` : v.set.length && !v.used.length ? $t("Not used yet.") : !v.set.length ? $t("Not in the story yet.") : ""}</small></div>`).join("") || `<p>${$t("None yet.")}</p>`}<form id="varNew" class="row" style="margin:0"><input id="varName" placeholder="has_torch" aria-label="${esc($t("Name of the new variable"))}" maxlength="30" autocomplete="off" style="flex:1"><select id="varKind" aria-label="${esc($t("Kind"))}" style="width:auto">${Object.entries(KINDS).map(([k, v]) => `<option value="${k}">${$t(v[1])}</option>`).join("")}</select><button class="edge">${$t("Add")}</button></form><p class="note" style="margin:0">${$t("A new name changes every line that has it.")}</p></div>`, "pVars");
  const done = () => { draw(); replay(); varPanel(); }, fine = (n) => { const why = !n ? $t("It needs a name, like {name}.", { name: "has_torch" }) : TAKEN.test(n) ? $t("That word means something else here. Pick another name.") : vars().has(n) ? $t("There is one with that name.") : ""; if (why) toast(why); return !why; };
  s.querySelectorAll("[data-v]").forEach((d) => { const v = all[d.dataset.v], n = d.querySelector(".name"); d.querySelector("[data-put]").onclick = () => writeLine("$" + cleanVar(named2(n)), undefined, "within"); d.querySelector("[data-copy]").onclick = () => copied("$" + cleanVar(named2(n)), n); n.onchange = () => { const x = cleanVar(n.value); if (x === v.name || !fine(x)) { n.value = v.name; return; } step("", [v.name, x]); rename2(v.name, x); done(); }; n.onkeydown = (k) => { if (k.key === "Enter" && !k.isComposing) n.blur(); }; const g = d.querySelector("[data-gone]"); if (g) g.onclick = () => { step(); extra.delete(v.name); done(); }; });
  $("varNew").onsubmit = (e) => { e.preventDefault(); const x = cleanVar($("varName").value); if (!fine(x)) return; step(); extra.set(x, $("varKind").value); done(); $("varName").focus(); };
}
shows("bVars", varPanel); $("pVars").addEventListener("click", (e) => { const b = e.target.closest("[data-to]"), p = b && by(+b.dataset.to); if (p) twiceOn(p, e); }); $("side").addEventListener("click", (e) => { const b = e.target.closest("[data-to]"); if (b) { $("side").hidden = true; openIt(+b.dataset.to); } });
/* the map */
const TWICE = 400; let tap = {}; const free = (e) => e.target.closest(".float,#warn,#tray"), lineAt = (e) => { const h = !joining && view.z >= .12 && e.button === 0 && e.target.closest("#linehits path"), l = h && lines[[...$("linehits").children].indexOf(h)]; return l ? l.map((p) => p.id) : null; };
// twice on a line opens the passages at both its ends
const both2 = (l) => { for (const n of l) openIt(n); nextTo(...l); };
// the window of the second passage comes right after the first one's, in the order that Tab goes through them: it changes places with the one there
function nextTo(a, b) {
  const v = win(a), w = win(b); row = row.filter((q) => wins.includes(q)); if (!v || !w || row[row.indexOf(v) + 1] === w) return;
  const swap = (i, j) => { const p = row[i], q = row[j]; row[i] = q; row[j] = p; [p.side, q.side, p.col, q.col, p.below, q.below] = [q.side, p.side, q.col, p.col, q.below, p.below]; };
  if (row.at(-1) === v) swap(row.length - 1, row.length - 2); const i = row.indexOf(v) + 1; if (row[i] !== w) swap(row.indexOf(w), i); layout(); place();
}
// (twice on one opens it, as on the map)
// the line that is picked goes, with every choice that makes it
const cutLine = (a = by(way[0]), b = by(way[1])) => { if (joining) { joining = 0; chosen = null; picking(); $("join").hidden = true; } /* (the place of the choice being linked would be off) */ step(); a.text = unlink(a.text, (to) => named(to) === b); draw(); replay(); toast($t("Deleted. Undo brings it back.")); };
let named3 = {}; $("lineBar").onclick = (e) => { if (e.target.closest("[data-cut]")) { if (way) cutLine(); return; } const p = by(+e.target.closest("[data-go]")?.dataset.go), twice = p && named3.id === p.id && e.timeStamp - named3.at < TWICE; named3 = p && !twice ? { id: p.id, at: e.timeStamp } : {}; if (twice) { twiceOn(p, e); return; } if (p && way) { if (spot) spot.till = performance.now() + TWICE; way.on = p.id; sel = new Set([p.id]); open = 0; draw(); sail(...centred(p)); } };
map.addEventListener("pointerdown", (e) => { if (tug) { unwire(); return; } const dot = e.button === 0 && !joining && !fingers.size && e.target.closest("#knobs i"); if (dot) { const on = document.activeElement; tug = { id: +dot.dataset.from, n: e.pointerId, x: e.clientX, y: e.clientY, moved: false }; tap = {}; $("pop").hidden = true; map.setPointerCapture(e.pointerId); if (on?.closest(".edit")) on.blur(); return; }
  if (free(e)) return; const hit = lineAt(e) /* (before what follows draws the lines anew) */, c = e.button === 0 && e.target.closest(".card"), p = c && by(+c.dataset.id), idle = e.button !== 0 || !$("menu").hidden || !$("pop").hidden; $("pop").hidden = true; if (document.activeElement && document.activeElement.closest(".edit")) document.activeElement.blur();
  const l = !p && !idle && hit; if (l && e.pointerType !== "touch" && tap.line === l.join(" ") && e.timeStamp - tap.at < 450) { tap = {}; both2(l); return; }
  if (e.pointerType !== "touch" && !p && !l && !idle && !e.ctrlKey && !e.metaKey && tap.empty && e.timeStamp - tap.at < TWICE && Math.hypot(e.clientX - tap.x, e.clientY - tap.y) < 8) { tap = {}; const M = map.getBoundingClientRect(); going.to = null; zoom(e.shiftKey ? 2 / 3 : 1.5, e.clientX - M.left, e.clientY - M.top); return; } // (twice on the empty map)
  if (e.pointerType === "touch") { finger(e, p, l); if (drag && !p && idle) drag.moved = true; return; } if (joining && p) { joined(p); return; }
  if (p) { if (e.ctrlKey || e.metaKey) { sel.has(p.id) ? sel.delete(p.id) : sel.add(p.id); } else if (!sel.has(p.id)) sel = new Set([p.id]); open = 0; }
  const twice = p && tap.id === p.id && e.timeStamp - tap.at < 450; tap = { id: p ? p.id : 0, at: e.timeStamp, line: l && l.join(" "), empty: !p && !l && e.button === 0, x: e.clientX, y: e.clientY }; if (twice) { tap = {}; twiceOn(p, e); return; } // (the card is drawn anew at each click, so the browser sees no double one)
  drag = { x: e.clientX, y: e.clientY, p, line: l, was: p ? [...sel].map((i) => ({ q: by(i), x: by(i).x, y: by(i).y })) : { ...view }, moved: !p && idle }; if (!p && e.button === 0 && !e.shiftKey && !joining) { const M = map.getBoundingClientRect(); drag.box = { x: (e.clientX - M.left - view.x) / view.z, y: (e.clientY - M.top - view.y) / view.z, had: e.ctrlKey || e.metaKey ? [...sel] : [] }; } /* (with Shift, or another button, it moves the map) */ map.setPointerCapture(e.pointerId); draw(); }); // (a press that only closes a menu, or of another button, leaves the passages as they are)
map.addEventListener("mousedown", (e) => { if (e.detail > 1 && !free(e)) e.preventDefault(); }); // (or a double click selects words nearby)
// a drag on the map or by a window's frame selects no text on its way: only one that starts in a text field does
document.addEventListener("selectstart", (e) => { const t = e.target.closest ? e.target : e.target.parentElement; if (t && t.closest("#map,.edit") && !t.closest("textarea,input,select,pre")) e.preventDefault(); });
// the click that a tap sends once the finger is off isn't for a window or button the tap has just brought there; after one that picks a passage, it is for nothing
let lifted = { at: -1e4 }; addEventListener("pointerdown", (e) => { lifted = { at: -1e4 }; if (tug?.loose) pressed(e); }, true); addEventListener("pointerup", (e) => { if (lifted.at === Infinity) lifted.at = e.timeStamp; }, true);
for (const k of ["mousedown", "mouseup", "click", "dblclick"]) addEventListener(k, (e) => { if (e.timeStamp - lifted.at > 700 || !(lifted.pick || !map.contains(e.target) || free(e))) return; e.preventDefault(); e.stopPropagation(); }, true);
// touch: a finger moves the map, or the passages that are selected; two zoom it. Held on any passage, it then moves that one, with the
// others selected if it is one of them; lifted without a move, it adds the passage to those selected or takes it out
const fingers = new Map(); let pinch = null, holding = 0; const spread = () => { const [a, b] = [...fingers.values()], M = map.getBoundingClientRect(); return { d: Math.max(20, Math.hypot(a.x - b.x, a.y - b.y)), x: (a.x + b.x) / 2 - M.left, y: (a.y + b.y) / 2 - M.top }; };
function finger(e, p, l) {
  fingers.set(e.pointerId, { x: e.clientX, y: e.clientY }); map.setPointerCapture(e.pointerId); clearTimeout(holding); if (fingers.size > 1) { drag = null; pinch = fingers.size === 2 ? { ...spread(), least: least(), was: { ...view } } : null; draw(); return; }
  const soon = !joining && e.timeStamp - tap.at < 450, twice = p && soon && tap.id === p.id; if (l && soon && tap.line === l.join(" ")) { tap = {}; drag = null; both2(l); return; } tap = joining ? {} : { id: p ? p.id : 0, at: e.timeStamp, line: l && l.join(" ") }; if (twice) { twiceOn(p, e); return; }
  const on = p && !joining && sel.has(p.id) ? p : null, d = drag = { x: e.clientX, y: e.clientY, p: on, hit: p, line: l, was: on ? [...sel].map(by).filter(Boolean).map((q) => ({ q, x: q.x, y: q.y })) : { ...view }, moved: false };
  if (p && !joining) holding = setTimeout(() => { if (drag !== d || d.moved) return; d.held = true; d.p = p; tap = {}; d.had = sel.has(p.id); sel.add(p.id); open = 0; navigator.vibrate?.(12); draw(); }, 450);
}
map.addEventListener("pointermove", (e) => { if (tug) { if (tug.loose) tug.out = free(e) && !e.target.closest(".edit"); else if (e.pointerId !== tug.n || (!tug.moved && Math.hypot(e.clientX - tug.x, e.clientY - tug.y) < 5)) return; tug.x = e.clientX; tug.y = e.clientY; if (!tug.moved) { tug.moved = true; map.classList.add("wiring"); requestAnimationFrame(nudge); place(); } else wired(); return; } if (fingers.has(e.pointerId)) { fingers.set(e.pointerId, { x: e.clientX, y: e.clientY }); if (pinch && fingers.size === 2) { const n = spread(), z = Math.max(pinch.least, Math.min(2, pinch.was.z * n.d / pinch.d)), k = z / pinch.was.z; view = { z, x: n.x - (pinch.x - pinch.was.x) * k, y: n.y - (pinch.y - pinch.was.y) * k }; place(); return; } } if (!drag) return; const dx = e.clientX - drag.x, dy = e.clientY - drag.y; if (drag.box) { if (!drag.box.on && Math.hypot(dx, dy) < 5) return; if (!drag.box.on) { drag.box.on = drag.moved = true; way = null; open = 0; going.to = null; } drag.box.at = [e.clientX, e.clientY]; lasso(); place(); return; } if (!drag.moved && Math.hypot(dx, dy) < (drag.held ? 8 : 5)) return; if (!drag.moved && drag.held) { if (!drag.had) { sel = new Set([drag.p.id]); draw(); } drag.was = [...sel].map(by).filter(Boolean).map((q) => ({ q, x: q.x, y: q.y })); } if (!drag.moved && drag.p) step(); drag.moved = true; clearTimeout(holding);
  if (drag.p) { for (const { q, x, y } of drag.was) { q.x = x + dx / view.z; q.y = y + dy / view.z; } moveCards(drag.was.map((w) => w.q)); $("bar").hidden = true; } else { map.classList.add("pan"); view.x = drag.was.x + dx; view.y = drag.was.y + dy; place(); } });
const drop = (e) => { if (tug) { if (e.pointerId === tug.n && !tug.loose) wiredUp(e); return; } clearTimeout(holding); if (fingers.delete(e.pointerId)) { pinch = null; const d = drag; lifted = { at: e.timeStamp }; if (d && e.type === "pointercancel") d.moved = true; if (d && d.hit) { drag = null; map.classList.remove("pan"); if (!d.moved && joining) { lifted.pick = true; joined(d.hit); return; } if (!d.moved && !d.held) { sel = new Set([d.hit.id]); open = 0; } if (d.held && !d.moved && d.had) sel.delete(d.hit.id); draw(); return; } } if (!drag) return; if (drag.p && !drag.moved && !joining && !e.ctrlKey && !e.metaKey && sel.size > 1) sel = new Set([drag.p.id]); if (!drag.p && !drag.moved && !joining) { way = drag.line || null; const M = map.getBoundingClientRect(); spot = way && { x: (e.clientX - M.left - view.x) / view.z, y: (e.clientY - M.top - view.y) / view.z, till: 0 }; } if (!drag.p && !drag.moved && !joining && !drag.line && !$("side").hidden) { if ($("side").contains(document.activeElement)) document.activeElement.blur(); /* (what was typed there counts) */ $("side").hidden = true; layout(); } /* (the panels of the bar's buttons stay) */ else if (!drag.p && !drag.moved && !joining) { sel.clear(); open = 0; } drag = null; map.classList.remove("pan"); draw(); }; map.addEventListener("pointerup", drop); map.addEventListener("pointercancel", drop);
map.addEventListener("contextmenu", (e) => { if (!free(e)) e.preventDefault(); });
map.addEventListener("wheel", (e) => { if (e.target.closest(".edit,#side,.dock,#join,#tray")) return; e.preventDefault(); const M = map.getBoundingClientRect(); if (e.ctrlKey || e.metaKey) zoom(Math.exp(-e.deltaY * .008), e.clientX - M.left, e.clientY - M.top); else { view.x -= e.deltaX; view.y -= e.deltaY; place(); } }, { passive: false });
// The arrow keys go to the next passage that way, as the map lies, and the space bar to the one the first choice leads to. With Shift (or
// Control or Command, up and down), or with nothing selected, the arrows move the map for as long as they are held, two at once diagonally: it starts and stops softly, and a
// short press moves it a little
const ARROWS = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }, held = new Map(), going = { x: 0, y: 0, at: 0, on: false, to: null, was: null };
const glide = (now) => {
  const s = Math.max(0, Math.min(50, now - going.at)) / 1000, soft = 1 - Math.exp(-s / .07), { to } = going; let x = 0, y = 0; going.at = now;
  if (to && (going.was !== view || to.was.some((v, i) => v !== [view.x, view.y, view.z][i]))) going.to = null; // (moved in another way meanwhile)
  else if (to) { const dx = to.x - view.x, dy = to.y - view.y, there = Math.hypot(dx, dy) < 1; view.x = there ? to.x : view.x + dx * soft; view.y = there ? to.y : view.y + dy * soft; to.was = [view.x, view.y, view.z]; place(); if (there) going.to = null; }
  for (const [k, { from, up }] of held) { if (up && now - from > 90) held.delete(k); else { x -= ARROWS[k][0]; y -= ARROWS[k][1]; } }
  const v = 1000 / (Math.hypot(x, y) || 1); going.x += (x * v - going.x) * soft; going.y += (y * v - going.y) * soft; if (drag || pinch) { held.clear(); going.x = going.y = 0; }
  const on = held.size > 0 || Math.hypot(going.x, going.y) > 8; if (on) { view.x += going.x * s; view.y += going.y * s; place(); } else going.x = going.y = 0;
  going.on = on || !!going.to; if (going.on) requestAnimationFrame(glide);
};
const roll = () => { if (going.on) return; going.on = true; going.at = performance.now(); requestAnimationFrame(glide); };
const picked = () => by([...sel].at(-1)) || by(open);
// the keyboard goes to that passage's card, if it is drawn, as Enter is for the card that has it
const onCard = (n) => { const e = map.querySelector(`.card[data-id="${n}"]`); if (e) e.focus({ preventScroll: true }); else if (document.activeElement?.closest?.(".card")) document.activeElement.blur(); };
// what lies straight that way comes before what lies aside
function toward(ax, ay) {
  const here = picked(), from = box(here); let to = null, least = Infinity;
  for (const p of P) {
    if (p === here) continue; const b = box(p), dx = b.cx - from.cx, dy = b.cy - from.cy, on = dx * ax + dy * ay, off = Math.abs(dx * ay) + Math.abs(dy * ax);
    const far = on < (ax ? from.w + b.w : from.h + b.h) / 4 ? Infinity : on + 2 * off + (off > on ? 1e6 : 0); if (far < least) { least = far; to = p; }
  }
  if (to) visit(to);
}
// to where the first choice leads. With nothing selected, to where the story starts
function onward() { const here = picked(), l = here && links(here.text)[0], to = here ? l && named(l.to) : by(start); if (to) visit(to); else toast($t("The story goes no further.")); }
// selects a passage. The map stays where it is while the passage shows in full, between the windows too; else it moves only as far as it must
function visit(to) {
  sel = new Set([to.id]); open = 0; draw(); onCard(to.id);
  const mid = gap(), b = box(to), { z } = view, at = (going.was === view && going.to) || view, w = b.w * z, h = b.h * z, x = at.x + b.x * z, y = at.y + b.y * z, /* (at: where the map is on its way to) */ up = over(), low = map.clientHeight;
  const fit = (at, size, from, end) => { const edge = Math.min(90, Math.max(0, (end - from - size) / 2)); return Math.max(from + edge, Math.min(end - size - edge, at)); };
  const inX = clear.free.some(([l, r]) => x >= l + 10 && x + w <= r - 10), inY = y >= up + 10 && y + h <= low - 80; if (inX && inY) { held.clear(); going.x = going.y = 0; return; } // (the buttons at the bottom are 80 high)
  sail(at.x + (inX ? 0 : clear.wide ? fit(x, w, ...clear.best) - x : mid - w / 2 - x), at.y + (inY ? 0 : fit(y, h, up, low) - y));
}
// moves the map there, softly
function sail(x, y) {
  held.clear(); going.x = going.y = 0;
  if (matchMedia("(prefers-reduced-motion:reduce)").matches) { view.x = x; view.y = y; place(); return; } going.to = { x, y, was: [view.x, view.y, view.z] }; going.was = view; roll();
}
const LEAPS = { ArrowUp: () => arrive(by(start)), ArrowDown: () => deepest(), ArrowLeft: () => hop(-1), ArrowRight: () => hop(1) };
let walked = ""; // the key that is held down for it: one held since one of those was let go moves nothing
const PAGES = { Home: "ArrowUp", End: "ArrowDown", PageUp: "ArrowLeft", PageDown: "ArrowRight" }; // (those keys do the same, but for a panel that was clicked, which they scroll)
function steer(e) {
  const leap = PAGES[e.key]; if (leap) {
    const at = getSelection().anchorNode, on = (n) => n?.closest?.("input,textarea,select,[contenteditable],.edit,#side,.float"); if (e.shiftKey || e.ctrlKey || e.altKey || e.metaKey || !map.clientWidth || e.defaultPrevented || e.isComposing || drag || pinch || document.querySelector("dialog[open]") || (e.target.ownerDocument || document) !== document || on(e.target) || on(at?.nodeType === 3 ? at.parentNode : at)) return;
    e.preventDefault(); held.clear(); if (!e.repeat || ARROWS[leap][0]) LEAPS[leap](); return;
  }
  const pan = e.shiftKey || e.ctrlKey, far = e.metaKey || (!MAC && e.altKey); if ((e.altKey || e.metaKey) && (pan || !far || !ARROWS[e.key])) { held.clear(); return; } // (far: to the start, the furthest ending or a common point. Without a Command key, that is Alt)
  const space = e.key === " " && !e.shiftKey; if (!(ARROWS[e.key] || space) || !map.clientWidth || e.defaultPrevented || e.isComposing || drag || pinch || document.querySelector("dialog[open]") || e.target.closest?.("input,textarea,select,[contenteditable]" + (far ? "" : ",.edit,#side,.float")) || (!far && (e.target.ownerDocument || document) !== document) || (space && (joining || e.target.closest?.("button,a,summary")))) return;
  e.preventDefault(); const hidden = wins.length && broad() < 700; if (far) { held.clear(); if (!e.repeat || ARROWS[e.key][0]) LEAPS[e.key](); return; } if (space) { if (!hidden) onward(); return; }
  if (!pan && picked()) { if (!e.repeat) walked = e.key; if (walked === e.key && !joining && !hidden) toward(...ARROWS[e.key]); return; }
  walked = ""; going.to = null; if (!e.repeat || !held.has(e.key)) held.set(e.key, { from: performance.now() }); roll();
}
addEventListener("keydown", steer);
addEventListener("keyup", (e) => { const k = held.get(e.key); if (k) k.up = true; if (e.key === "Shift" || e.key === "Control" || e.key === "Meta") held.clear(); }); addEventListener("blur", () => held.clear());
// Enter opens the passage that is selected, or both of the arrow that is. (A button clicked with the mouse doesn't keep the keyboard, or Enter would press it again)
document.addEventListener("click", (e) => { const b = e.detail && e.target.closest("header button,#bar button,#zoom button,#lineBar button,aside button"); if (b) b.blur(); });
addEventListener("keydown", (e) => { if (e.key !== "Enter" || document.querySelector("dialog[open]") || open || joining || e.target.closest?.("button,input,textarea,select,a,summary")) return; const c = e.target.closest?.(".card"), n = c ? +c.dataset.id : sel.size === 1 ? [...sel][0] : 0; if (!n && !way) return; e.preventDefault(); if (n) twiceOn(by(n), e); else both2(way); write(win(n) ? n : open); });
// the map's list of what links to a passage: one clicked is selected, and the map goes there
let intoWas = ""; const popList = (n) => ($("pop").dataset.kind === "mark" ? rowsOf(MARKS, by(n), true) : intoList(n, true)), into2 = (n, kind = "into") => { const pop = $("pop"), but = () => $("bar").querySelector(`[data-do=${kind}]`); pop.dataset.into = n || ""; pop.dataset.kind = kind; pop.classList.toggle("pmark", !!n && kind === "mark"); pop.classList.toggle("pinto", !!n); pop.classList.remove("black"); pop.hidden = !n; if (n) { pop.innerHTML = intoWas = popList(n); pop.onclick = (e) => { const m = pop.dataset.into && e.target.closest("[data-m]"); if (m) { pop.hidden = true; ({ first: beginHere, end: endHere }[MARKS[m.dataset.m][2].act] || markHere)(by(n)); if (!e.detail) but()?.focus({ preventScroll: true }); return; } const x = by(+e.target.closest("[data-cut]")?.dataset.cut); if (x && pop.dataset.into) { cutLine(x, by(n)); if (!e.detail) (pop.querySelector("button") || but())?.focus({ preventScroll: true }); return; } const inner = by(+e.target.closest("[data-open]")?.dataset.open); if (inner && pop.dataset.into) { pop.hidden = true; twiceOn(inner, e); return; } const to = by(+e.target.closest("[data-from]")?.dataset.from); if (!to || !pop.dataset.into) return; pop.hidden = true; visit(to); if (!e.detail) but()?.focus({ preventScroll: true }); }; pop.onkeydown = (e) => { if (pop.dataset.into) intoKeys(e, pop, () => { pop.hidden = true; but()?.focus(); }, (b) => { const p = by(+b.dataset.from); pop.hidden = true; if (!p) return; twiceOn(p, e); win(p.id)?.text.focus({ preventScroll: true }); }, (b) => pop.onclick({ target: b, detail: 0 })); }; } place(); };
$("bar").onclick = (e) => { const d = e.target.dataset.do, ids = [...sel], p = by(ids.at(-1)), pop = $("pop"); if (!d) return; if (d === "edit") twiceOn(p, e); if (d === "grow") { growHere(p); if (!e.detail) $("bar").querySelector("[data-do=grow]")?.focus({ preventScroll: true }); } if (d === "play") from(p); if (d === "copy") copied(p.title); if (d === "del") ask(ids); if (d === "join") both(); if (d === "into" || d === "mark") { const was = !pop.hidden && !!pop.dataset.into && pop.dataset.kind === d; into2(was ? 0 : p.id, d); if (!was) (e.detail ? !COARSE.matches && pop : pop.querySelector("button:enabled"))?.focus?.({ preventScroll: true }); } if (d === "looks") { into2(0); pop.innerHTML = looks(p); pop.classList.toggle("black", ids.every((i) => ends(by(i)))); pop.hidden = false; dress(pop, ids); } };
// of two passages the one closer to Start first: by choices from it, then by place on the map
function nearer(a, b) {
  const at = new Map([[start, 0]]), q = [by(start)]; while (q.length) { const p = q.shift(); for (const l of links(p.text)) { const t = named(l.to); if (t && !at.has(t.id)) { at.set(t.id, at.get(p.id) + 1); q.push(t); } } }
  const o = box(by(start)), far = (p) => [at.get(p.id) ?? 1e9, Math.hypot(box(p).cx - o.cx, box(p).cy - o.cy)], x = far(a), y = far(b); return x[0] < y[0] || (x[0] === y[0] && x[1] <= y[1]) ? [a, b] : [b, a];
}
function both() { const s = [...sel]; if (s.length === 2) { const [a, b] = nearer(by(s[0]), by(s[1])); joining = a.id; joined(b); } else if (s.length === 1) join(by(s[0])); else toast($t("Click a passage first, or two with Control or Command held.")); }
$("joinNo").onclick = () => joined(); $("joinTo").onkeydown = (e) => {
  if (e.isComposing) return; const to = e.target;
  // Tab fills in the first name of the list, as the browser finds them; once a name is whole it goes on to the next button. The list closes by being taken away
  if (e.key === "Tab" && !e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey && to.value.trim()) { const v = low(to.value.trim()), p = named(to.value.trim()) || P.find((q) => low(q.title).includes(v)); if (p && p.title !== to.value) { e.preventDefault(); to.value = p.title; to.setSelectionRange(p.title.length, p.title.length); to.removeAttribute("list"); return; } }
  if (e.key !== "Tab" && !to.hasAttribute("list")) to.setAttribute("list", "names"); if (e.key === "Enter" && e.target.value.trim()) joined(e.target.value.trim()); if (e.key === "Escape") joined(); };
$("joinTo").oninput = (e) => { if (e.inputType === "insertReplacementText" && named(e.target.value)) joined(named(e.target.value)); };
// the house and the flag are for the passage in focus, or the one selected on the map
$("bNew").onclick = () => { tab(false); if (broad() < 700) noPanels(); $("side").hidden = true; open = 0; step(); const p = add(); sel = new Set([p.id]); draw(); }; $("bTidy").onclick = tidy;
$("bUndo").onclick = () => back(past, next); $("bRedo").onclick = () => back(next, past); $("zIn").onclick = () => zoom(1.25); $("zOut").onclick = () => zoom(.8); $("zFit").onclick = fit;
addEventListener("keydown", (e) => { if (document.querySelector("dialog[open]")) return; const typing = /INPUT|TEXTAREA|SELECT/.test(e.target.tagName); if ((e.key === "Delete" || e.key === "Backspace") /* (a Mac's delete key) */ && !typing && !e.repeat && !joining && !tug && !drag && !e.target.closest?.(".edit,#side,.dock")) { if (sel.size) ask([...sel]); else if (way) cutLine(); } if (e.key === "Escape" && !e.isComposing) leave(e, typing); });
// Shortcuts, with Control or Command. In a text, what the system does with a key comes first: copy and paste, a word to the side. On a Mac, Command
// with one of CTRL's letters is the browser's or the system's, so there those go with Control, in a text too, but for M: there that types Return.
// Browsers elsewhere keep Control with N and T for themselves, so there those go with Alt
const MAC = /Mac|iPhone|iPad/.test(navigator.platform), CTRL = "cmnrt";
// the letter of a key, small, also on a keyboard of another script; or the name of a key without one
const letter = (e) => (/^Key[A-Z]$/.test(e.code) && !/^[a-z]$/i.test(e.key) ? e.code[3] : e.key).toLowerCase();
// the open passage the shortcuts below are for: the one being written in, else the one in front. E and R belong to it only while it is in use:
// from the map, E exports the story
const inUse = () => win(+document.activeElement?.closest(".edit")?.dataset.win) || win(open);
const swap = (or) => { const w = win(+document.activeElement?.closest(".edit")?.dataset.win), name = w?.el.querySelector(".name"); if (!w) menuDo(or); else if (document.activeElement !== w.text) w.text.focus({ preventScroll: true }); else { name.focus({ preventScroll: true }); name.setSelectionRange(name.value.length, name.value.length); } };
// from anywhere to the map, with the passage they were last at selected; from the map back to that passage, or to the one selected, while it is open
let cameFrom = 0;
function toMap() {
  const w = win(+document.activeElement?.closest(".edit")?.dataset.win), back = !w && !open && [picked()?.id, cameFrom, lately, wins.at(-1)?.id].find((n) => n && by(n) && (win(n) || (n === cameFrom && tray.includes(n)))); if (joining) return;
  if (back) { tab(false); openIt(back); win(back).text.focus({ preventScroll: true }); return; }
  cameFrom = w ? w.id : open || 0; const p = w ? by(w.id) : picked() || by(lastOn) || by(start);
  document.activeElement?.blur(); arrive(p, true);
}
const KEYS = { o: () => menuDo("open", true), r: () => swap(), e: () => swap("page"), s: () => { const w = inUse(); if (w) w.el.querySelector(".wplay").click(); else if (sel.size === 1) from(by([...sel][0])); }, l: () => { const w = inUse(); if (joining) return; if (w) w.el.querySelector(".wjoin").click(); else if (canJoin()) both(); }, c: () => $("bCast").click(), t: toMap, v: () => $("bVars").click(), m: () => $("bFiles").click(), f: search, n: () => $("bNew").click(), p: () => { if (matchMedia("(max-width:860px)").matches) tab(!document.body.classList.contains("play")); else { if (document.activeElement === $("frame")) $("frame").blur(); paned(!playing()); } } };
// text of the page is selected, to be copied (a field that is no longer in use keeps its selection, which doesn't count)
const marked = (w) => { const g = w.getSelection(); return !!String(g) && g.anchorNode?.nodeType === Node.TEXT_NODE; };
function keys(e) {
  const alt = !MAC && e.altKey && !e.ctrlKey && !e.metaKey && !e.shiftKey && "nt".includes(letter(e)); // (with AltGr, Control is held too: it only types)
  if (e.defaultPrevented || e.isComposing || (e.altKey && !alt) || document.querySelector("dialog[open]")) return; const here = !e.target.ownerDocument || e.target.ownerDocument === document; // (else in the preview)
  const typing = !!e.target.closest?.("textarea,select,input:not([type=checkbox]),[contenteditable]"), cmd = e.ctrlKey || e.metaKey || alt, k = letter(e); let go = null;
  if ((typing && (!cmd || (MAC && e.ctrlKey && (k === "m" || !CTRL.includes(k))))) || (MAC && e.metaKey && CTRL.includes(k))) return;
  if (cmd && !typing && k === "z") go = () => (e.shiftKey ? back(next, past) : back(past, next)); else if (e.ctrlKey && !typing && !e.shiftKey && k === "y") go = () => back(next, past);
  else if (cmd ? !e.shiftKey && !(typing && (k === "v" || (!MAC && k === "c" && e.target.selectionStart !== e.target.selectionEnd))) && !(!MAC && k === "c" && marked(here ? window : $("frame").contentWindow)) : here && e.shiftKey && k === "p") go = Object.hasOwn(KEYS, k) && (k !== "r" || document.activeElement?.closest(".edit")) ? KEYS[k] : null;
  // the browser's own keys for its zoom are the map's here, in a text too
  const near = cmd && { "+": "zIn", "=": "zIn", "-": "zOut", _: "zOut", 0: "zFit" }[e.code === "Digit0" ? 0 : k]; if (near) { e.preventDefault(); $(near).click(); return; }
  if (!go) return; e.preventDefault(); if (e.repeat && k !== "z" && k !== "y") return; $("menu").hidden = true; $("bStory").setAttribute("aria-expanded", false); noPrefs(); go();
}
// what is selected on the map stands out while the keys go to the map (off: something else has them), less while they go to a passage, and not at all while they
// go to a panel or the preview (away)
function aims() {
  const a = document.activeElement, e = a?.closest(".edit"); map.classList.toggle("off", !!a && (a === $("frame") || !!a.closest("input,textarea,select,[contenteditable],.edit,#side,.dock")));
  map.classList.toggle("away", !!a && !e && (a === $("frame") || !!a.closest("#side,.dock"))); leading();
}
// the passages that the links in the line the cursor is in lead to (of each line, where several are selected): their cards are marked
let targets = new Set();
function leading() {
  const t = document.activeElement, v = t?.matches(".edit .text") ? t.value : "", a = v && t.selectionStart, from = a ? v.lastIndexOf("\n", a - 1) + 0x1 : 0, now = new Set(v ? links(v.slice(from, (v + "\n").indexOf("\n", t.selectionEnd))).map((l) => named(l.to)?.id) : []); now.delete(undefined);
  if (now.size === targets.size && [...now].every((n) => targets.has(n))) return; targets = now; for (const c of $("cards").children) c.classList.toggle("led", targets.has(+c.dataset.id));
}
document.addEventListener("selectionchange", leading);
for (const k of ["focusin", "focusout", "focus", "blur"]) addEventListener(k, () => setTimeout(aims));
player.then(() => { if (P.length) draw(); }); // (now the loops can be told)
addEventListener("keydown", keys); { const f = () => { const w = $("frame").contentWindow; [keys, steer].forEach((g) => w.addEventListener("keydown", (e) => { if (!desked()) g(e); })); if (w.playStory && !w.pinched) { w.pinched = true; pinches(w); hauls(w); } }; $("frame").addEventListener("load", () => { unhaul(); f(); }); player.then(f); }
$("menu").addEventListener("keydown", (e) => { const all = [...$("menu").querySelectorAll("button")], i = all.indexOf(document.activeElement), to = { ArrowDown: all[i + 1] || all[0], ArrowUp: all[i - 1] || all.at(-1) }[e.key]; if (to && !e.ctrlKey && !e.metaKey) { e.preventDefault(); to.focus(); } });
// Tab goes from one open passage's text to the next, as they lie from the left, and with Shift the other way. From a button in one it goes on as usual
addEventListener("keydown", (e) => {
  if (e.key !== "Tab" || e.defaultPrevented || e.isComposing || e.ctrlKey || e.metaKey || e.altKey || document.querySelector("dialog[open]")) return;
  const up = row.filter((w) => wins.includes(w)).sort((a, b) => (LIVE.left ? !!b.below - !!a.below : 0)), at = up.findIndex((w) => w.text === e.target), onMap = e.target === document.body || e.target === document.documentElement || !!e.target.closest?.(".card"); if (!up.length || (at < 0 ? !onMap : up.length < 2)) return;
  e.preventDefault(); const w = up.at(e.shiftKey ? (at < 0 ? up.length : at) - 1 : (at + 1) % up.length); use(w.id); w.text.focus({ preventScroll: true });
});
// Escape: out of a choice that is being joined, then out of what is open over the map, then of the passage they are in, and then of the selection
function leave(e, typing) {
  if (e.defaultPrevented || document.querySelector("dialog[open]")) return; const w = wins.find((q) => q.el.contains(e.target)) || (!typing && open && win(open)), over = ["menu", "prefs", "pop", ...order].some((n) => !$(n).hidden);
  if (tug) { unwire(); return; } if (joining) { joined(); return; } const pop = w && [...w.el.querySelectorAll(".pop")].find((q) => !q.hidden); if (pop) { pop.hidden = true; w.el.querySelector(".winto").setAttribute("aria-expanded", "false"); return; }
  if (over && !(w && w.el.contains(e.target))) { if (!typing) shutAll(); return; }
  if (w) { const n = w.id; document.activeElement?.blur(); away(n); sel = new Set([n]); draw(); onCard(n); } else if (!typing && sel.size) { sel.clear(); open = 0; draw(); document.activeElement?.closest?.(".card")?.blur(); }
}
const noPrefs = () => { $("prefs").hidden = true; $("bGear").setAttribute("aria-expanded", false); };
$("kept").onclick = () => tried(stories); slim.addEventListener("change", replay);
const shutAll = () => { $("menu").hidden = true; noPrefs(); noPanels(); $("pop").hidden = true; };
const tab = (play) => { document.body.classList.toggle("play", play); $("tPlay").classList.toggle("on", play); $("tMap").classList.toggle("on", !play); if (!play) place(); }; $("tMap").onclick = () => tab(false); $("tPlay").onclick = () => { tab(true); replay(); };
// plays the story from its start, in the preview, which comes back for it; while it is there, the button closes it
$("bPlay").onclick = () => { if (playing()) { paned(false); return; } if (!by(start)) { toast($t("The story has no start. Click a passage, then “Checkpoint” and “Start the story here”.")); return; } if (slim.matches) tab(true); else paned(true); begin(); };

/* the story: kept in this browser as it is written (shelf.js), exported, imported, opened.
   D: what of it isn't on the map. rec: its record. media: its files, by name */
let D = { title: "", data: {}, rest: [], lang: "en" }, rec = null, media = new Map(), sheet = "", urls = new Map(), stored = false, mineTo = null, readOnly = false, trouble = "";
const PROFILE = /^\s*\[profile ([^:\]]+?)(?: ([^\s:\]]+\.\w+))?( *:[^\]]*)?\]\s*$/, KIND = { picture: /\.(?:png|jpe?g)$/i, sound: /\.mp3$/i, video: /\.mp4$/i, font: /\.(?:woff2?|ttf|otf)$/i, style: /\.css$/i }, STARTER = HOME + "starter/story.zip", DAY = 864e5, FULL = 25e6;
const plainName = (n) => n.normalize("NFKD").replace(/[\u0300-\u036f]/g, "").toLowerCase().replace(/[^\p{L}\p{N}._]+/gu, "-").replace(/^[-.]+|[-.]+$/g, "") || "file", fileOf = (n) => [...media.keys()].find((k) => low(k) === low(n));
const url = (n) => { const k = fileOf(n); if (!k) return ""; if (!urls.has(k)) urls.set(k, URL.createObjectURL(media.get(k))); return urls.get(k); };
const round = Math.round, SCALE = 1.7, MEASURE = { Small: "100,100", Wide: "200,100", Tall: "100,200", Large: "200,200" };
function whole() {
  const own = { folk: [...folk.values()].map((f) => f.name).filter((n) => !P.some((p) => low(p.text).includes(low(n)))), vars: [...extra].filter(([k]) => !P.some((p) => p.text.includes(k))) }, data = { ...D.data }; delete data.editor; if (own.folk.length || own.vars.length) data.editor = own;
  return twee.write({ title: D.title, data, rest: D.rest, start: by(start).title, passages: P.map((p) => ({ title: p.title, tags: p.tags, meta: { ...p.meta, position: `${round(p.x / SCALE)},${round(p.y / SCALE)}`, size: MEASURE[p.size], ...(p.colour === COLOURS[0] ? {} : { colour: p.colour }) }, text: p.text })) });
}
// a story file read whole, before anything of the open story changes. What another program or a hand got wrong in its data is passed over
// (a plain Twee story, with no chat in it, plays in the player's other way: it isn't marked as a chat story)
const MACRO = /<<\s*(?:set|choice|silently|delay|textinput)\b/i, isPlain = () => !D.data.format && !chats().length;
function understood(text) {
  const s = twee.read(text), said = s.passages.some((p) => chatsIn(p.text).length || p.text.split("\n").some((l) => SPEAKS.test(l))), data = s.data && typeof s.data === "object" && !Array.isArray(s.data) ? s.data : {}, ours = low(String(data.format || "")) === "campfire", plain = !s.passages.some((p) => chatsIn(p.text).length) && (s.passages.some((p) => MACRO.test(p.text)) || !ours && !said); if (!ours && !said && data.format) throw new Error($t("This isn't a story told in chat messages: no line in it opens a chat, as {line} does.", { line: "[chat Alice]" }));
  const own = data.editor || {}, list = (v) => (Array.isArray(v) ? v : []), word = (v) => typeof v === "string" && !!v.trim(); delete data[OF]; let placed = 0;
  const passages = s.passages.map((p, n) => { const { position, size, colour, ...meta } = p.meta, m = /^(-?[\d.]+),(-?[\d.]+)$/.exec(String(position || "")), at = m && isFinite(m[1]) && isFinite(m[2]) && m, [w, h] = String(size || "").split(",").map(Number); if (at) placed++; return { id: n + 1, title: p.title, tags: p.tags, meta, x: at ? at[1] * SCALE : 0, y: at ? at[2] * SCALE : 0, size: w > 150 ? h > 150 ? "Large" : "Wide" : h > 150 ? "Tall" : "Small", colour: /^#[0-9a-f]{6}$/i.test(colour) && colour !== BLACK ? String(colour) : COLOURS[0], text: p.text }; });
  if (plain) { delete data.format; delete data["format-version"]; }
  return { title: s.title || "My story", rest: s.rest, passages, placed, start: s.passages.findIndex((p) => p.title === s.start) + 1, folk: new Map(list(own.folk).filter(word).map((n) => [low(n), { name: n }])), extra: new Map(list(own.vars).filter((v) => Array.isArray(v) && /^[A-Za-z_]\w*$/.test(v[0])).map(([n, kind]) => [String(n), Object.hasOwn(KINDS, String(kind)) ? kind : ""])),
    data: { ...data, ifid: word(data.ifid) ? data.ifid : crypto.randomUUID().toUpperCase(), ...(plain ? {} : { format: "campfire", "format-version": ours && data["format-version"] || "1.0.0" }) } };
}
// and put on the map
function lay(text) {
  if (document.activeElement?.closest(".edit")) document.activeElement.blur(); // (a window that is left tidies its passage: the one it had, not one of the new story)
  const s = understood(text); D = { ...D, title: s.title, rest: s.rest, data: s.data }; P = s.passages; id = P.length; ({ start, folk, extra } = s); if (!by(start)) start = highestUp();
  for (const w of wins) w.el.remove(); wins = []; row = []; tray = []; trayed = null; tucked = null; open = joining = 0; sel = new Set(); way = null; lastOn = 0; trail = []; own_clear(); Object.assign(run, { at: 0, from: 0, forced: {}, within: {}, through: [], left: [], last: "" }); run.fresh.clear();
  if (s.placed < P.length) tidy(); past = []; next = []; lastKind = ""; own_clear();
}
const own_clear = () => { moved = null; own.clear(); wideBy.clear(); slimBy.clear(); };
// opens a record: r, with its files m. fresh: it isn't kept yet, and is once something in it changes. (One after another: each has the lock of its story)
let loading = Promise.resolve(); const load = (...a) => { const l = loading.then(() => opens(...a)); loading = l.catch(() => {}); return l; };
async function opens(r, m, fresh) {
  const { text, changed } = r, css = await shelf.sheetOf(m); await flush(); lay(text); trouble = ""; for (const u of urls.values()) URL.revokeObjectURL(u); urls = new Map(); media = m; sheet = css; rec = r; readOnly = true; stored = !fresh; D.lang = /_([a-z]{2,3})\.\w+$/i.exec(r.file)?.[1].toLowerCase() || "en"; noPanels(); $("menu").hidden = true;
  await readTold(); toldWas = JSON.stringify(rec.tr || ""); rec.text = whole(); // (read before the lock is asked for: anything written till it is here counts as a change)
  readOnly = true; await mineTo?.(); mineTo = null; readOnly = !await locked("editor:" + r.id);
  if (!fresh && !readOnly) { const [now, files] = await shelf.whole(r.id);
    if (!now) { rec = null; const [next] = await shelf.list(); return next ? opens(next, await shelf.files(next.id)) : opens(...await starter().catch(blank), true); } // (deleted meanwhile, in another tab or on another device)
    if (now.text !== text || now.changed !== changed) { rec = null; return opens(now, files); } } // (another version came from the account before the lock was here)
  if (!fresh) localStorage.setItem("campfires-editor", r.id); titled(); draw(); fit(); warned(); begin(); if (AT) testsGet().catch(() => {});
}
// a story is written in one tab at a time. mineTo lets go of it, and is done once it is free. (Waits a little: the page before a reload can still have it)
const locked = (name) => !navigator.locks || new Promise((go) => { const held = navigator.locks.request(name, { signal: AbortSignal.timeout(700) }, () => new Promise((done) => { mineTo = () => { done(); return held; }; go(true); })); held.catch(() => go(false)); });
const elsewhere = async (n) => (rec?.id !== n || readOnly) && !!navigator.locks && (await navigator.locks.query()).held.some((l) => l.name === "editor:" + n);
const titled = () => { document.title = $t("{title}: campfires", { title: D.title }); }; // (the browser's tab alone shows it)
const naming = () => `${plainName(D.title)}_${D.lang}.twee`;
const cloud = typeof drafts === "undefined" ? null : drafts; // (a site without a library has no accounts)
const { record, take: takeZip } = shelf, AT = document.documentElement.dataset.library;
async function starter() { const r = await fetch(STARTER); if (!r.ok) throw new Error($t("The first story couldn't be fetched. Check your connection and load the page once more.")); return takeZip(await r.blob()); }
const blank = () => { const r = record(twee.write({ title: "My story", data: {}, rest: [], start: "Start", passages: [{ title: "Start", tags: [], meta: { position: "300,100", size: "100,100" }, text: "[chat Alice]\nAlice: Hello." }] }), "my-story_en.twee"); return [r, new Map()]; };
const tried = async (f) => { try { await f(); } catch (e) { toast(e.message || String(e)); } };

/* saved as it is typed */
let soon = 0, saving = Promise.resolve();
// where a story is kept: the icon, its look and the words. My stories has the same words
const syncs = (id) => {
  const at = id && cloud?.of(id), only = $t("Saved in this browser only"), why = id && cloud?.why(id);
  if (at === "ok") return ["cloudok", "", $t("Saved to your account")]; if (at === "ask") return ["cloudbad", "warn", $t("Changed on two devices. Press to choose")];
  if (at === "bad" || at === "wait" && cloud.broken) return ["cloudoff", "warn", at === "bad" && !cloud.broken && why ? `${only}. ${why}` : $t("Saved in this browser only. Couldn't reach your account")];
  return at === "wait" ? ["cloudwait", "", $t("Saving to your account …")] : ["disk", "", at === "off" && why && !cloud.broken ? `${only}. ${why}` : only]; // (off with a reason: another account's)
};
// where the open story is kept: the icon, its look ("bad" red, "warn" amber, "idle" faint) and the words
const keeps = () => {
  if (readOnly) return ["padlock", "warn", $t("Read only: open in another tab")]; if (trouble) return ["diskbad", "bad", trouble]; if (!stored) return ["disk", "idle", $t("Nothing to save yet")];
  return syncs(rec?.id);
};
const later = () => { relist(); clearTimeout(soon); soon = setTimeout(save, 500); };
const save = () => (saving = saving.then(async () => {
  clearTimeout(soon); if (!rec || readOnly || !P.length) return; let text = whole(); const words = JSON.stringify(rec.tr || ""), summed = () => text + "\0" + JSON.stringify([rec.about]) + words; let sum = summed(); if (text === rec.text && rec.title === D.title && stored && sum === rec.sum) return; if (!stored && text === rec.text && words === toldWas) return;
  if (!stored && older?.id === rec.id && D.title === older.title) { D.title = `${D.title} (${new Date(older.changed).toLocaleDateString(REGION, { dateStyle: "medium" })})`; text = whole(); sum = summed(); titled(); } // (an older version that was changed: its name tells it from the story)
  const now = Date.now(), changed = text !== rec.text || words !== toldWas; if (!rec.out && !rec.web) rec.file = naming(); toldWas = words; rec.others = othersOf(rec.file); const first = !stored; Object.assign(rec, { text, title: D.title, sum }); if (changed) { rec.changed = now; rec.dirty ||= now; rec.webDirty ||= now; }
  try { const put = first ? null : await shelf.get(rec.id), all = first || !put; if (put) for (const k of ["web", "webTitle", "webFile", "webSha", "key", "app", "by"]) if (put[k]) rec[k] = put[k]; if (!all) { await shelf.put(rec); if (changed) shelf.past.add(put).catch(() => {}); } else { await shelf.hold(rec, media); stored = true; shelf.past.fresh(rec.id); localStorage.setItem("campfires-editor", rec.id); navigator.storage?.persist?.(); } trouble = ""; cloud?.changed(rec.id); }
  catch (e) { trouble = $t("NOT saved: {why}. Export the project now", { why: e.message || e }); }
  tell(); warned();
}));
const flush = () => save();
// something that isn't in the text has changed: a file, or what is told of the story
const touched = async () => { rec.dirty ||= Date.now(); rec.webDirty ||= Date.now(); rec.changed = Date.now(); rec.sum = ""; await save(); if (!stored && !readOnly) { rec.text = ""; await save(); } };
addEventListener("visibilitychange", () => { if (document.hidden) flush(); }); addEventListener("pagehide", flush); addEventListener("pageshow", (e) => { if (e.persisted) location.reload(); });
const warned = () => { olderBar();  $("warn").hidden = !(rec && rec.dirty && cloud?.of(rec.id) !== "ok" && Date.now() - (rec.out || rec.dirty) > DAY); fitTray(); }; setInterval(warned, 60000); $("warn").onclick = () => exporting("zip");

/* files out: to the one chosen before, where the browser can, else as a download */
async function saveAs(kind, name, make) {
  const type = { zip: ["application/zip", ".zip"], twee: ["text/plain", ".twee"], theme: ["application/zip", ".zip"], page: ["text/html", ".html"] }[kind.split("_")[0]]; let h = rec.handles?.[kind];
  if (window.showSaveFilePicker) try {
    if (h && await h.requestPermission({ mode: "readwrite" }) !== "granted") h = null; h ||= await showSaveFilePicker({ suggestedName: name, types: [{ accept: { [type[0]]: [type[1]] } }] });
    const w = await h.createWritable(); await w.write(await make()); await w.close(); rec.handles = { ...rec.handles, [kind]: h }; toast($t("Saved to {file}.", { file: h.name })); return true;
  } catch (e) { if (e.name === "AbortError") return false; if (e.name !== "SecurityError" && e.name !== "NotAllowedError" && e.name !== "NotFoundError") throw e; }
  const a = document.createElement("a"); a.href = URL.createObjectURL(await make()); a.download = name; document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(a.href), 60000); toast($t("{file} is with your downloads.", { file: name })); return true;
}
const packed = async (list) => new Blob([apkbuild.pack(await Promise.all(list.map(async (f) => ({ name: f.name, data: new Uint8Array(await f.blob.arrayBuffer()) }))))], { type: "application/zip" });
const exporting = (kind) => tried(async () => {
  $("menu").hidden = true; const text = whole(), file = rec.out || rec.web ? rec.file : naming(), base = plainName(D.title), folder = await shelf.folder({ ...rec, text, file, others: othersOf(file) }, media);
  if (!await saveAs(kind, kind === "twee" ? file : base + ".zip", () => (kind === "twee" ? new Blob([text], { type: "text/plain" }) : packed(folder.map((f) => ({ ...f, name: base + "/" + f.name })))))) return;
  if (kind === "zip" && spare()) toast($("toast").textContent + " " + $t("Warning: zip contains {size} of unused media", { size: big(spare()) }));
  if (kind === "zip") { rec.file = file; rec.out = Date.now(); rec.dirty = 0; } rec.sum = ""; if (stored || kind === "zip") { await save(); if (!stored && !readOnly) await touched().then(() => { rec.dirty = 0; rec.sum = ""; return save(); }); } warned();
});
// one web page with the player, the story and its files in it (page.html, made by scripts/site.js)
const lockedLook = async (list) => (await player).lockedLook(await Promise.all(list.filter((f) => /\.(?:twee|json)$/i.test(f.name)).map(async (f) => ({ name: f.name, text: await f.blob.text() }))));
// the player in page, with no skin but look, the one the story keeps to. When that can't be done here, the page stays as it is
async function oneLook(page, look) {
  try {
    const all = /(id="packed" data-top=")\d+(">)([^<]+)/.exec(page), through = (data, x) => new Response(new Blob([data]).stream().pipeThrough(x)), body = "\n<body>\n";
    const s = oneSkin(await through(Uint8Array.from(atob(all[3]), (c) => c.charCodeAt(0)), new DecompressionStream("deflate-raw")).text(), look), at = s.indexOf(body); if (at < 0) throw new Error("the player has no body");
    const zip = new Uint8Array(await through(s, new CompressionStream("deflate-raw")).arrayBuffer()); let text = ""; for (let n = 0; n < zip.length; n += 8192) text += String.fromCharCode(...zip.subarray(n, n + 8192));
    return page.replace(all[0], () => all[1] + new TextEncoder().encode(s.slice(0, at + body.length)).length + all[2] + btoa(text));
  } catch (e) { console.error(e); return page; }
}
async function asPage(zip, title, look) {
  const r = await fetch(HOME + "write/page.html", { cache: "no-cache" }); if (!r.ok) throw new Error($t("The player couldn't be fetched. Check your connection, then export once more."));
  const got = await r.text(), [top, rest] = (look ? await oneLook(got, look) : got).replace("{{ID}}", () => esc(D.data.ifid)).replace("{{OLD}}", () => esc($t("This story can't be shown here. Open the page in an up-to-date browser, or get the file again."))).split("{{STORY}}").map((x) => x.replaceAll("{{TITLE}}", () => esc(title))), parts = [], step = 3 << 20; // (in parts: one text of it all could be too long for the browser)
  for (let at = 0; at < zip.size; at += step) parts.push(await new Promise((done, bad) => { const f = new FileReader(); f.onload = () => done(f.result.slice(f.result.indexOf(",") + 1)); f.onerror = () => bad(f.error); f.readAsDataURL(zip.slice(at, at + step)); }));
  return new Blob([top, ...parts, rest], { type: "text/html" });
}
const pageSize = () => (low(setting("lock skin")) === "off" ? 4.7e5 : 3e5) + (weight() - spare()) * 4 / 3; // (the player, with all skins or one, and the files it uses as text)
const exportPage = () => {
  const go = () => tried(async () => { const text = whole(), file = rec.out || rec.web ? rec.file : naming(), folder = await shelf.lean({ ...rec, text, file, others: othersOf(file) }, media); await saveAs("page", plainName(D.title) + ".html", async () => asPage(await packed(folder), D.title, await lockedLook(folder))); });
  if (pageSize() > 3e8) toast($t("Its pictures, sounds and videos are too much for one page. Publish the story, or export the project.")); else if (pageSize() > 2e7) sure($t("Export a page of about {size}?", { size: big(pageSize()) }), $t("It has to load as a whole before the story starts, and a phone can run out of memory. A published story fetches each video when it is needed."), go, $t("Export")); else go();
};
async function bring(file) { file = await shelf.inside(file) || file; if (/\.zip$/i.test(file.name)) { const [r, m] = await takeZip(file); await load(r, m, true); } else if (/\.(?:twee|tw)$/i.test(file.name)) await load(record(await file.text(), file.name.replace(/\.tw$/i, ".twee")), new Map(), true); else throw new Error($t("The editor opens projects (.zip), Twee files, and the apps (.apk) and web pages (.html) made with it.")); rec.dirty = 0; rec.text = ""; await save(); rec.dirty = 0; rec.sum = ""; await save(); }

const choosing = (accept, many) => new Promise((done) => { const f = $("pickFile"); f.value = ""; f.accept = accept; f.multiple = !!many; f.onchange = () => done([...f.files]); f.oncancel = () => done([]); f.click(); });
$("bStory").onclick = () => { const m = $("menu"); noPrefs(); m.hidden = !m.hidden; $("bStory").setAttribute("aria-expanded", !m.hidden); const it = (k, icon, words) => `<button data-t="${k}">${svg(icon)}<span>${words}</span></button>`;
  const part = (name, ...l) => `<b>${name}</b>` + l.join("");
  // (translations are out of sight until their format is settled, but for a story that has some already)
  m.innerHTML = part($t("Library"), it("new", "plus", $t("New story")), it("open", "books", $t("My stories …")), it("in", "folder", $t("Import (zip, Twee, app, web page) …")))
    + part($t("Story"), it("about", "tag", `${$t("Info")} …`), it("theme", "palette", `${$t("Theme")} …`), Object.keys(rec.tr || {}).length ? it("langs", "tongues", $t("Translations …")) : "")
    + part($t("Export"), AT ? it("pub", "up", $t("Publish to campfires.ink")) : "", it("zip", "box", $t("Export the project (zip) …")), it("twee", "code", $t("Export Twee …")), it("page", "globe", $t("Export web page ({size}) …", { size: big(pageSize()) })), it("app", "android", $t("Export Android …")))
    + (AT ? part($t("Collaboration"), it("jots", "note", jots().length ? $t("Test notes ({n}) …", { n: jots().length }) : $t("Test notes …"))) : ""); };
// the editor in another language is another page, so what is written is kept first; when that fails, the page stays
// the gear menu: how the editor itself is. Escape goes back to its button
{ const g = $("bGear"), menu = $("prefs"), help = $("bHelp"), box = $("apart"), clear2 = $("glass"), at = (e) => { const r = g.getBoundingClientRect(); e.style.right = Math.max(12, Math.min(innerWidth - r.right, innerWidth - e.offsetWidth - 12)) + "px"; };
  help.innerHTML = `${svg("help")}<span>${esc($t("Help"))}</span>`;
  g.onclick = (e) => { const on = menu.hidden; shutAll(); menu.hidden = !on; g.setAttribute("aria-expanded", on); if (on) { box.checked = windowed(); at(menu); if (!e.detail) box.focus(); } };
  box.onchange = () => { try { localStorage.setItem("campfires-window", box.checked ? "new" : ""); } catch (e) { box.checked = true; /* no storage: always new ones */ } };
  // see-through, unless switched off here or the device asks for less of that
  // the panels' opacity in percent: below 100 the map shows through them
  const seen = (n) => { const b = document.body; clear2.value = n; $("clearAt").value = n + "%"; b.classList.toggle("glass", n < 100); b.style.setProperty("--solid", n + "%"); b.style.setProperty("--filled", Math.max(n / 2, n * 1.5 - 50) + "%"); player.then((w) => w.sheer(slim.matches ? 0 : 1 - n / 100)); };
  { let v = null; try { v = localStorage.getItem("campfires-glass"); } catch (e) { /* no storage: as the device says */ } seen(+v ? Math.max(10, Math.min(100, +v)) : v === "off" || (!v && matchMedia("(prefers-reduced-transparency:reduce)").matches) ? 100 : 70); // (on, off: kept by the switch this once was)
 } slim.addEventListener("change", () => seen(+clear2.value));
  clear2.oninput = () => { seen(+clear2.value); try { localStorage.setItem("campfires-glass", clear2.value); } catch (e) { /* no storage: until the page closes */ } };
  // (another language is another page: the story is saved first)
  chooseLanguage.first = async () => { await flush(); if (trouble || readOnly && (whole() !== rec.text || JSON.stringify(rec.tr || "") !== toldWas)) { toast(trouble || $t("This story is open in another tab. Go on from there.")); return false; } return true; };
  menu.onkeydown = (e) => { const all = [box, clear2, help], to = { ArrowDown: 1, ArrowUp: -1 }[e.key]; if (e.key === "Escape") { e.stopPropagation(); noPrefs(); g.focus(); } else if (to) { e.preventDefault(); all[(all.indexOf(document.activeElement) + to + all.length) % all.length].focus(); } };
  document.addEventListener("pointerdown", (e) => { if (!e.target.closest("#prefs,#bGear,#tour")) noPrefs(); }); }
$("menu").onclick = (e) => { const t = e.target.closest("button")?.dataset.t; if (t) menuDo(t, !e.detail); };
const menuDo = (t, keyed) => { $("menu").hidden = true; ({ pub: () => tried(publishing), about: aboutPanel, theme: () => tried(() => themePanel()), langs: langsPanel, jots: jotsPanel, new: () => tried(async () => { await load(...blank(), true); toast($t("A new story. Change it, and it is saved.")); }), open: () => tried(() => stories(keyed)), in: () => tried(async () => { const [f] = await choosing(matchMedia("(pointer:coarse)").matches ? "" : ".zip,.twee,.tw,.apk,.html,.htm"); if (f) await bring(f); }), zip: () => exporting("zip"), twee: () => exporting("twee"), page: () => exportPage(), app: () => handOver("app") })[t](); };
document.addEventListener("pointerdown", (e) => { if (!e.target.closest("#menu,#bStory,#tour")) $("menu").hidden = true; });
const safeSay = () => (cloud?.of("") !== "out" && cloud ? "" : cloud ? $t("Your stories are only in this browser, and clearing its data deletes them. Log in, and they are kept in your account too.") : $t("Your stories are only in this browser. Clearing its data deletes them."));
// keyed: opened from the keyboard, which goes to the story that is open. Up and down go through the stories then, and Enter opens one
async function stories(keyed) {
  await flush(); const s = side($t("My stories"), `<div class="stack"><div class="stack" id="mine"></div><p class="note" id="mineSay" style="margin:0"></p>${AT ? '<div class="stack" id="out"></div>' : ""}<button class="asrow" id="inFile">${$t("Open file …")}</button><div id="binned"></div></div>`); $("inFile").onclick = () => menuDo("in");
  s.onkeydown = (e) => { const to = { ArrowDown: 1, ArrowUp: -1 }[e.key], l = to && $("mine") && !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey && !e.target.closest("input,summary") ? [...s.querySelectorAll(".shelf>button:first-child")].filter((b) => b.getClientRects().length) : []; if (!l.length) return; e.preventDefault(); const at = l.indexOf(e.target.closest(".shelf")?.firstElementChild); l[at < 0 ? (to > 0 ? 0 : l.length - 1) : Math.max(0, Math.min(l.length - 1, at + to))].focus(); };
  const all = await shelved(); if (keyed && $("mine") && (!s.contains(document.activeElement) || document.activeElement === $("close"))) (s.querySelector("#mine .on") || s.querySelector("#mine [data-open]") || $("close")).focus(); if (AT) tried(() => published(s, all));
}
// a story's thumbnail: its own icon.png, else the one it has in the library, else the fire. A place for it is drawn at once, and picsIn() fills it. web: the library's id
const thumb = (id, web, at = "") => `<i class="thumb" aria-hidden="true" data-pic="${esc(id)}"${web && AT ? ` data-web="${esc(`${AT}/${web}/cover?${at}`)}"` : ""}></i>`;
const picsIn = (box) => box.querySelectorAll("[data-pic]").forEach(async (e) => {
  const fire = () => { const f = document.querySelector("header a svg"); e.replaceChildren(...(f ? [f.cloneNode(true)] : [])); }, put = (src, no) => { const g = new Image(); g.alt = ""; g.onload = () => { if (src.startsWith("blob:")) URL.revokeObjectURL(src); e.replaceChildren(g); }; g.onerror = no; g.src = src; }, web = () => (e.dataset.web ? put(e.dataset.web, () => {}) : 0);
  fire(); const own = e.dataset.pic && (e.dataset.pic === rec?.id ? media.get(fileOf("icon.png")) : await shelf.file(e.dataset.pic, "icon.png").catch(() => null)); if (own) put(URL.createObjectURL(own), web); else web(); });
// the author's stories, here and in their account, with a cloud that says whether a story is the same in both
let listing_ = 0; async function shelved() {
  const turn = ++listing_, all = await shelf.list(), had = await shelf.past.ids().catch(() => new Set()), at = $("mine"); if (!at || turn !== listing_) return all;
  const away = (cloud?.away || []).filter((x) => !all.some((r) => r.id === x.id)), one = (id, title, note, on, more, pic) => `<div class="shelf"><button data-open="${id}"${on ? ' class="on"' : ""}>${pic}<span><b>${esc(title)}</b><small>${note}</small></span></button>${more}</div>`, bin = (id, title) => ib("trash", $t("Delete {title}", { title }), `data-drop="${id}"`);
  const histories = (r) => ib("past", had.has(r.id) ? $t("Older versions (stored only in your browser)") : $t("No older versions yet"), `data-past="${r.id}"${had.has(r.id) ? "" : " disabled"}`);
  const clouded = (r) => { const h = cloud.of(r.id); return ib({ ask: "cloudbad" }[h] || "cloud" + h, `${r.title}: ${syncs(r.id)[2]}`, `data-cloud="${r.id}" class="${h}"`); };
  const on = at.contains(document.activeElement) && Object.entries(document.activeElement.dataset)[0]; // (the button the keyboard is at keeps it)
  at.innerHTML = all.map((r) => one(r.id, r.title, r.web ? $t("{when}. Published", { when: whenOf(r.changed) }) : r.past ? $t("{when}. Made from an older version", { when: whenOf(r.changed) }) : r.aside ? $t("{when}. Your version, not published", { when: whenOf(r.changed) }) : whenOf(r.changed), r.id === rec?.id, (cloud ? clouded(r) : "") + histories(r) + bin(r.id, r.title), thumb(r.id, r.web, r.out))).join("")
    + away.map((x) => one(x.id, x.title, $t("{when}. In your account", { when: whenOf(x.changed) }), false, bin(x.id, x.title), thumb("", x.web, x.changed))).join("") || `<p>${$t("None yet. A story is kept once you change it.")}</p>`; $("mineSay").textContent = safeSay(); picsIn(at); if (on) (at.querySelector(`[data-${on[0]}="${CSS.escape(on[1])}"]:enabled`) || at.querySelector("[data-open]"))?.focus({ preventScroll: true });
  at.querySelectorAll("[data-open]").forEach((b) => { b.onclick = () => tried(async () => { const id = b.dataset.open; if (id === rec?.id) { $("side").hidden = true; return; } if (!all.some((r) => r.id === id)) { toast($t("Opening …")); clearTimeout(toast.t); await cloud.fetched(id); $("toast").hidden = true; } const r = await shelf.get(id); if (!r) throw new Error(cloud.broken || $t("This story isn't in your account any more.")); await load(r, await shelf.files(id)); }); });
  at.querySelectorAll("[data-past]").forEach((b) => { b.onclick = () => tried(() => versions(b.dataset.past)); });
  at.querySelectorAll("[data-cloud]").forEach((b) => { b.onclick = () => tried(async () => { const id = b.dataset.cloud, r = all.find((x) => x.id === id), h = cloud.of(id);
    if (h === "out") await account.need(); else if (h === "ask") which(id); else if (h === "off") await cloud.turn(id, true); else if (h === "bad" || cloud.broken) { toast(cloud.why(id)); await cloud.sync(); }
    else sure($t("Stop syncing \"{title}\"?", { title: r.title }), $t("Changes made in this browser then go nowhere else. The copy in your account stays as it is now."), () => tried(() => cloud.turn(id, false)), $t("Stop syncing")); }); });
  at.querySelectorAll("[data-drop]").forEach((b) => { b.onclick = () => { const id = b.dataset.drop, r = all.find((x) => x.id === id), x = r || away.find((y) => y.id === id), h = cloud?.of(id), theirs = !r || ["ok", "wait", "ask", "bad"].includes(h), more = theirs ? $t("It goes from all your devices. For 30 days it can be brought back, under \"Deleted\".") : h === "off" ? $t("Its text and files are gone from this browser. A copy in your account stays.") : $t("Its text and files are gone from this browser. This can't be undone.");
    sure($t("Delete \"{title}\"?", { title: x.title }), r?.web ? `${more} ${$t("What is published stays.")}` : more, () => tried(async () => { if (!r) { await cloud.bin(id); return; } await (cloud ? cloud.dropped(id, () => dropHere(id)) : dropHere(id)); await shelved(); })); }; });
  const gone = cloud?.gone || [], box = $("binned"), was = box.querySelector("details")?.open;
  box.innerHTML = gone.length ? `<details${was ? " open" : ""}><summary style="font-weight:600;cursor:pointer;padding:8px 0">${$t("Deleted ({n})", { n: gone.length })}</summary><div class="stack">${gone.map((x) => `<div class="shelf"><button data-back="${x.id}"><b>${esc(x.title)}</b><small>${$t("Bring it back. {n} day left|Bring it back. {n} days left", { n: Math.max(1, Math.ceil((x.gone + 30 * DAY - Date.now()) / DAY)) })}</small></button>${ib("trash", $t("Delete {title} for good", { title: x.title }), `data-burn="${x.id}"`)}</div>`).join("")}</div></details>` : "";
  if (cloud?.room && cloud.room.used > cloud.room.most * .8) box.insertAdjacentHTML("afterbegin", `<p class="note" style="margin:0">${$t("Your account holds {used} of {most} MB. Deleted stories count too.", { used: Math.ceil(cloud.room.used / 1e6), most: cloud.room.most / 1e6 })}</p>`);
  box.querySelectorAll("[data-back]").forEach((b) => { b.onclick = () => tried(() => cloud.back(b.dataset.back)); });
  box.querySelectorAll("[data-burn]").forEach((b) => { b.onclick = () => sure($t("Delete \"{title}\" for good?", { title: gone.find((x) => x.id === b.dataset.burn).title }), $t("This can't be undone."), () => tried(() => cloud.burn(b.dataset.burn))); });
  return all;
}
/* a story's older versions (shelf.js keeps them). One that is looked at is a story that isn't kept yet: nothing in it touches the one it
   comes from, and once it is changed it is a story of its own. older: {of: that story, id: the one that is open, changed} */
let older = null; const putBy = async () => { if (!stored || readOnly) return; await flush(); try { await shelf.past.add(await shelf.get(rec.id)); } catch { /* the change goes on without it */ } };
async function versions(id) {
  await flush(); const r = await shelf.get(id), l = await shelf.past.list(id); if (!r) return stories(); const on = older && older.of === id && older.id === rec?.id ? older.changed : 0;
  const one = (k, b, small) => `<div class="shelf"><button data-at="${k}"${k === on ? ' class="on"' : ""}><span><b>${b}</b><small>${small}</small></span></button></div>`, n = (v) => $t("{n} passage|{n} passages", { n: v.n }) + (v.title === r.title ? "" : `. ${esc(v.title)}`);
  const s = side($t("Older versions"), `<div class="stack"><p class="note" style="margin:0">${$t("\"{title}\" as it was before changes, once an hour. Opening one leaves the story as it is now.", { title: esc(r.title) })}</p>${one(0, $t("As it is now"), whenOf(r.changed))}${l.map((v) => one(v.changed, whenOf(v.changed), n(v))).join("")}<p class="note" style="margin:0">${$t("Older versions are only in this browser. Deleting the story deletes them too.")}</p><div class="row"><button class="edge" id="pastBack">${$t("My stories")}</button></div></div>`);
  s.querySelectorAll("[data-at]").forEach((b) => { b.onclick = () => tried(async () => { if (+b.dataset.at) await lookAt(id, +b.dataset.at); else if (rec?.id === id) $("side").hidden = true; else await asNow(id); }); }); $("pastBack").onclick = () => tried(stories);
}
async function lookAt(id, changed) {
  const [was, m] = await shelf.past.get(id, changed), r = { ...was, id: crypto.randomUUID(), changed, past: changed }; r.others ||= {}; older = { of: id, id: r.id, changed };
  await load(r, m, true); if (older?.id === r.id) older.title = D.title; if (broad() > 700) await versions(id);
}
const asNow = async (id) => { const r = await shelf.get(id); if (!r) throw new Error($t("This story isn't in this browser any more.")); await load(r, await shelf.files(id)); };
// the version that is looked at takes the story's place, which goes among the older ones itself
async function putBack() {
  const o = older; if (!o || o.id !== rec?.id || stored) return; if (await elsewhere(o.of)) throw new Error($t("The story is open in another tab. Close that tab first."));
  const [cur, files] = await shelf.whole(o.of); if (!cur) throw new Error($t("This story isn't in this browser any more.")); const [was, m] = await shelf.past.get(o.of, o.changed), now = Date.now();
  await shelf.past.add(cur, files, true); await shelf.hold({ ...cur, ...was, tr: was.tr, about: was.about, others: was.others || {}, sum: "", changed: now, dirty: cur.dirty || now, webDirty: cur.webDirty || now }, m);
  await asNow(o.of); cloud?.changed(o.of); toast($t("This version is the story now. The one before it is among the older versions."));
}
function olderBar() {
  const on = older && older.id === rec?.id, b = $("older"); if (older && (!on || stored)) { if (on) toast($t("The older version you changed is a story of its own now.")); older = null; } b.hidden = !older; if (!older || b.dataset.id === older.id) return;
  b.dataset.id = older.id; b.innerHTML = `<span><b>${$t("Version from {when}", { when: whenOf(older.changed) })}</b><small>${$t("If you change it, it becomes a story of its own.")}</small></span><button class="edge" id="olderNow">${$t("Back to the story now")}</button><button class="edge" id="olderBack">${$t("Restore this version")}</button>`;
  $("olderNow").onclick = () => tried(() => asNow(older.of)); $("olderBack").onclick = () => tried(putBack);
}
// takes a story out of this browser, and opens the next if it was open
async function dropHere(id) { const on = rec?.id === id, shown = $("mine") && !$("side").hidden; if (on) rec = null; await shelf.drop(id); if (on) { const [next] = await shelf.list(); if (next) await load(next, await shelf.files(next.id)); else await load(...await starter().catch(blank), true); if (shown) await stories(); } }
// changed on two devices: which one stays
let askedOf = ""; function which(id) {
  const x = cloud?.asked(id); if (!x) return; askedOf = id + x.row.rev; const b = (k, title, note) => `<div class="shelf"><button class="edge" data-which="${k}"><b>${title}</b><small>${note}</small></button></div>`;
  const s = side($t("Which version?"), `<div class="stack"><p style="margin:0">${$t("\"{title}\" was changed here and on another device. The version not kept is gone.", { title: esc(x.title) })}</p>${b("here", $t("The one here"), whenOf(x.here))}${b("there", $t("The other one"), x.row.on ? $t("{when}, on {device}", { when: whenOf(x.row.changed), device: esc(x.row.on) }) : whenOf(x.row.changed))}${b("both", $t("Keep both"), $t("The one here becomes a story of its own."))}</div>`);
  s.querySelectorAll("[data-which]").forEach((e) => { e.onclick = () => tried(async () => { for (const o of s.querySelectorAll("[data-which]")) o.disabled = true; try { await cloud.choose(id, e.dataset.which, x.row.rev); } finally { if (e.isConnected) s.hidden = true; } if (cloud.of(id) !== "ok" && (cloud.asked(id)?.row.rev || x.row.rev) === x.row.rev) throw new Error(cloud.why(id) || $t("That didn't work. Open My stories, and press the cloud once more.")); }); });
}
// under them: the stories that the author who is logged in has published and that aren't here, or have a newer version there; and a copy of any, by its link
async function published(s, here) {
  const at = s.querySelector("#out"), all = [], theirs = [], now = () => at.isConnected; await account.ready; const { me } = account; let bad = "";
  if (me) { at.innerHTML = `<p class="note" style="margin:0">${$t("Loading your published stories …")}</p>`; try { for (const x of (await library.call(AT, "author", me, { do: "mine" })).stories) { theirs.push(x); if (!here.some((r) => r.web === x.id && !shelf.behind(r, x)) && !(cloud?.away || []).some((r) => r.web === x.id)) all.push(x); } } catch (e) { bad = e.message; } } if (!now()) return;
  at.innerHTML = (all.length ? `<b>${$t("Published")}</b>` : "") + all.map((x, i) => `<div class="shelf"><button data-out="${i}">${thumb("", x.cover && x.id, x.changed)}<span><b>${esc(x.title)}</b>${x.status === "hidden" ? `<small>${$t("Taken down for now")}</small>` : here.some((r) => r.web === x.id) ? `<small>${$t("A newer version is in the library")}</small>` : ""}</span></button></div>`).join("") + (me ? (bad ? `<p style="margin:0">${esc(bad)}</p>` : "") : `<p style="margin:0">${$t("Log in to see the stories you have published.")}</p><button class="edge" id="outPass" style="min-height:44px">${$t("Log in")}</button>`)
    + `<details><summary style="font-weight:600;cursor:pointer;padding:8px 0">${$t("Open URL …")}</summary><label>${$t("The story's link")}<input id="outLink" type="url" inputmode="url" placeholder="${esc(AT.replace(/^https?:\/\//, ""))}/…" autocomplete="off"></label><button class="edge" id="outCopy" style="min-height:44px;margin-top:8px">${$t("Open a copy")}</button><p class="note">${$t("Published, a copy is a new story with a link of its own.")}</p></details>`;
  picsIn(at); at.querySelectorAll("[data-out]").forEach((b) => { b.onclick = () => go(all[b.dataset.out], true); });
  if (!me) $("outPass").onclick = () => tried(async () => { if (await account.need() && now()) await stories(); });
  $("outCopy").onclick = () => { const m = /([A-Za-z0-9-]{1,80})\/?(?:play\/?)?(?:[?#].*)?$/.exec($("outLink").value.trim()), mine = m && theirs.find((x) => x.id === m[1]); if (!m) toast($t("Paste the story's link.")); else if (mine) go(mine, true); else go({ id: m[1], title: "" }); };
}
let opening = false; const go = (x, k) => tried(async () => { if (opening) return; opening = true; toast($t("Opening …")); clearTimeout(toast.t); try { await reopen(x, k); } finally { opening = false; } }); // (said until it is open)
// x: the story as the library lists it; k: whether it is the author's own. Without it, a copy that is a story of its own
async function reopen(x, k) {
  const here = async () => { await flush(); const l = k ? (await shelf.list()).filter((r) => r.web === x.id) : []; return l.find((r) => !shelf.behind(r, x)) || l[0]; };
  const have = async (r, said = $t("It was in this browser already: this is what you had here.")) => { if (r.id === rec?.id) $("side").hidden = true; else await load(await shelf.get(r.id), await shelf.files(r.id)); toast(said); };
  let was = await here(), got; if (was && !shelf.behind(was, x)) return have(was);
  try { got = await shelf.fetched(AT, x); got[0].title = understood(got[0].text).title; } catch (e) { if (!was) throw e; return have(was, $t("The library has another version, which can't be opened now. This is what you had here.")); }
  was = await here(); if (was && !shelf.behind(was, x)) return have(was); if (!was || was.webDirty === 0) return takeIn(was, got, x, k);
  $("toast").hidden = true; const s = side($t("Which version?"), `<div class="stack"><p style="margin:0">${$t("The library has a newer version of \"{title}\" than this browser, and your changes here aren't published.", { title: esc(x.title) })}</p><div class="shelf"><button class="edge" id="outNew"><b>${$t("The library's")}</b><small>${x.changed ? $t("{when}. Yours stays in My stories, as a story of its own.", { when: whenOf(x.changed) }) : $t("Yours stays in My stories, as a story of its own.")}</small></button></div><div class="shelf"><button class="edge" id="outOld"><b>${$t("Yours")}</b><small>${$t("{when}. Published, it replaces the library's.", { when: whenOf(was.changed) })}</small></button></div></div>`);
  $("outNew").onclick = () => tried(async () => { if (opening) return; opening = true; try { await takeIn(was, got, x, k); } finally { opening = false; } }); $("outOld").onclick = () => tried(() => have(was)); return s;
}
// keeps and opens what was fetched. A copy here without changes becomes this version; one with changes stays as a story of its own
async function takeIn(was, [r, m], x, k) {
  if (was && await elsewhere(was.id)) throw new Error($t("The library has a newer version, but yours is open in another tab. Close that tab, then open the story here.")); await flush(); was = was && await shelf.get(was.id);
  const now = Date.now(), same = was && was.webDirty === 0, on = was && rec?.id === was.id; if (k) Object.assign(r, { web: x.id, webTitle: r.title, webFile: r.file, webSha: x.sha, webDirty: 0, by: x.author, about: { about: x.about, genre: x.genre, tags: x.tags, support: x.support }, out: now, dirty: 0, app: was?.app });
  if (same) Object.assign(r, { id: was.id, handles: was.handles });
  if (on) readOnly = true; try { await shelf.keep(r, m, was && !same ? { ...was, web: "", webTitle: "", webSha: "", aside: now } : null); } catch (e) { if (on) readOnly = false; throw e; }
  await load(await shelf.get(r.id), m); toast(was ? $t("The library's newer version is open.") : k ? $t("Opened. Publish it again to send your changes to the same link.") : $t("A copy of the story is open."));
}
// the same question for anything that can't be undone
const sure = (title, more, yes, word = $t("Delete")) => { doomed = []; $("sureYes").textContent = word; $("sureSay").textContent = title; $("sureMore").textContent = more; $("sure").showModal(); $("sureNo").focus(); surely = yes; };
const GENRE = typeof library === "undefined" ? null : library.GENRES;
const passageOf = (t) => D.rest.find((q) => q.title === t), putRest = (t, text) => { const q = passageOf(t); if (!text.trim()) D.rest = D.rest.filter((x) => x !== q); else if (q) q.text = text; else D.rest.push({ title: t, tags: [], meta: {}, text }); };
const counts = () => { if ($("tally") && counted) $("tally").textContent = $t("{passages}, {words}. {check}", counted); };
// what a story's settings say (docs/campfire/chat-format.md, "Settings"), but for those of its theme
const REMIND = "1h, 24h", SWITCHES = [["skip delays", $n("No wait over 5 seconds")], ["show countdown", $n("Show how long a wait has left")], ["show time away", $n("Show how long the reader was away")]];
const reminds = (v) => { const l = v.split(",").map((x) => (/^(?:\d+(?:\.\d+)?[smhd])+$/.test(x.trim()) ? [...x.matchAll(/([\d.]+)([smhd])/g)].reduce((n, m) => n + m[1] * { s: 1, m: 60, h: 3600, d: 86400 }[m[2]], 0) : 0)); return /^(?:on|off)$/i.test(v) || new Set(l).size <= 10 && l.every((n) => n >= 60 && n <= 30 * 86400); }; // (as the player reads them)
let thumbs = () => {};
function aboutPanel() {
  const busy = low(setting("busy")).replace(/\s+/g, " "), pick = (v, now, words) => `<option value="${esc(v)}"${now ? " selected" : ""}>${esc(words)}</option>`;
  const about = rec.about || {}, s = side($t("Info"), `<div class="stack"><div class="file" id="aThumb"></div><label>${$t("Title")}<input id="aTitle" maxlength="80" value="${esc(D.title)}"></label><label>${$t("Written by")}<input id="aBy" maxlength="40" value="${esc(passageOf("StoryAuthor")?.text || "")}"></label><label>${$t("Language")}<select id="aLang">${[...new Set([D.lang, ...WRITTEN])].map((l) => `<option value="${l}"${l === D.lang ? " selected" : ""}>${esc(tongueName(l))}</option>`).join("")}</select></label>${GENRE ? `<label>${$t("Genre")}<select id="aGenre"><option value="">${$t("Not chosen yet")}</option>${GENRE.map((k) => `<option value="${esc(k)}"${k === about.genre ? " selected" : ""}>${esc(k === "adult" ? $t("Adult (unlisted)") : $t(library.name(k)))}</option>`).join("")}</select></label>` : ""}<label>${$t("What the story is about")}<textarea id="aAbout" rows="3" maxlength="500">${esc(about.about || "")}</textarea></label>${GENRE ? `<label>${$t("Tags")}<input id="aTags" maxlength="320" autocomplete="off" value="${esc((about.tags || "").split(",").join(", "))}"><small>${$t("Up to 10 words that readers can search for, with commas between them.")}</small></label><div class="wrap" id="aTagHints" role="group" aria-label="${esc($t("Tags to add"))}" hidden></div>` : ""}
${!GENRE ? "" : rec.web ? `<p class="note" style="margin:0"><a href="../edit/#${esc(rec.web)}" target="_blank" rel="noopener">${$t("Change the co-authors")}</a></p>` : `<details><summary>${$t("Co-authors")}</summary><label><input id="aWith" aria-label="${esc($t("Co-authors"))}" maxlength="500" autocomplete="off" autocapitalize="off" spellcheck="false" value="${esc(about.with || "")}"><small>${$t("Their names on campfires, with commas or spaces between them. They are asked when you publish the story.")}</small></label></details>`}
<label>${$t("Reminders of an open question")}<input id="aRemind" maxlength="120" value="${esc(setting("reminders") || REMIND)}"><small>${$t("How long after it each one comes: up to 10 times, with commas. Write “off” for none.")}</small></label>
<label>${$t("“Alice is busy” at a wait")}<select id="aBusy">${pick("", !["every delay", "own only"].includes(busy), $t("From 30 seconds"))}${pick("every delay", busy === "every delay", $t("At every wait"))}${pick("own only", busy === "own only", $t("Never"))}</select></label>
${SWITCHES.map(([k, words]) => `<label class="flip">${$t(words)}<input type="checkbox" role="switch" data-k="${k}"${low(setting(k)) === "on" ? " checked" : ""}></label>`).join("")}<p class="note" id="tally" style="margin:0;border-top:1px solid var(--line);padding-top:12px"></p></div>`), done = () => { titled(); draw(); replay(); };
  $("aTitle").onchange = (e) => { const v = e.target.value.trim(); if (!v) { e.target.value = D.title; return; } D.title = v; done(); }; $("aBy").onchange = (e) => { putRest("StoryAuthor", e.target.value.trim()); done(); }; $("aLang").onchange = (e) => { if (rec.tr?.[e.target.value]) { toast($t("The story has a translation into that language. Remove it first.")); e.target.value = D.lang; return; } D.lang = e.target.value; rec.file = rec.file.replace(/(?:_[a-z]{2,3})?(\.\w+)$/i, `_${D.lang}$1`); touched(); replay(); };
  // the thumbnail: icon.png among the story's files, a square one of 512 pixels. One that is only in the library is shown too
  thumbs = () => {
    const has = fileOf("icon.png"), at = $("aThumb"); if (!at) return; at.innerHTML = `${thumb(rec.id, rec.web, rec.webSha)}<button type="button" data-pick>${$t("Choose a thumbnail")}</button>${has ? ib("trash", $t("Remove"), "data-no") : ""}`; picsIn(at);
    at.querySelector("[data-pick]").onclick = async () => { const mine = rec.id, [f] = await choosing("image/*"); if (!f) return; let pic; try { pic = await shrink(f, 512, true, true); } catch { toast($t("That file isn't a picture.")); return; } if (rec.id === mine) tried(async () => { await keepFile("icon.png", pic); }); };
    if (has) at.querySelector("[data-no]").onclick = () => { const go = () => tried(async () => { await dropMedia(has); }); if (usedIn(has).length) sure($t("Delete {file}?", { file: has }), goneSays(has), go); else go(); };
  }; thumbs();
  const tell = () => { rec.about = { ...rec.about, about: $("aAbout").value.trim(), genre: $("aGenre")?.value || "", ...($("aTags") && { tags: library.tagsOf($("aTags").value).map((x) => x.trim()).filter(Boolean).join(",") }), ...($("aWith") && { with: $("aWith").value.trim() }) }; touched(); }; if ($("aTags")) library.tagHelp((id) => $({ tags: "aTags", tagHints: "aTagHints" }[id])); $("aAbout").onchange = tell; for (const k of ["aGenre", "aTags", "aWith"]) if ($(k)) $(k).onchange = tell;
  const put = (k, v) => { setTo(k, v); done(); }; $("aBusy").onchange = (e) => put("busy", e.target.value); s.querySelectorAll("[data-k]").forEach((b) => { b.onchange = () => put(b.dataset.k, b.checked ? "on" : ""); });
  $("aRemind").onchange = (e) => { const v = e.target.value.trim(); if (v && !reminds(v)) { toast($t("Reminders are times like 1h, 24h, each of a minute or more.")); e.target.value = setting("reminders") || REMIND; return; } put("reminders", v === REMIND ? "" : v); if (!v) e.target.value = REMIND; };
  counts(); return s;
}
// the four buttons a story needs, in the help; the tutorial shows them and how to write in a passage, one after another: by itself to someone new, or from the help
const LINEOF = "[ending The end]", BASICS = [
  ["plus", $n("New passage"), $n("A story is made of passages, and this button adds one. Double click or double tap a passage to write in it."), () => {}, () => [$("bNew")]],
  ["join", $n("Link"), $n("Joins two passages with a choice. Click it, then the passage the choice leads to."), () => {}, () => [win(open)?.el.querySelector(".wjoin"), $("bar").querySelector("[data-do=join]")]],
  ["play", $n("Preview"), $n("Plays the story while you write it."), () => {}, () => [$("bPlay"), $("tPlay")]],
  ...(AT ? [["up", $n("Publish"), $n("Puts the story online and gives you its link. It needs an ending first: a line like {line}."), () => { if ($("menu").hidden) $("bStory").click(); }, () => [$("menu").querySelector("[data-t=pub]")]]] : [])];
// what each button under a passage's text puts in it, as INSERT has them
const PUTS = [$n("Carries on in another chat, with one person or a group."), $n("An answer the reader can pick."), $n("A picture, video, sound, place or music."), $n("A pause before the next message."), $n("Lines shown only when a condition is met."), $n("Sets a value for 'If' to check.")];
const SAYS = "Alice: Are you awake?", TOUR = [
  ["", BASICS[0][1], $n("A story is made of passages, and this button adds one."), () => {}, BASICS[0][4]],
  ["", $n("Open a passage"), $n("Double click or double tap a passage to write in it."), (p) => { if (slim.matches) for (const w of [...wins]) lower(w.id); visit(p); }, (p) => [map.querySelector(`.card[data-id="${p.id}"]`)]],
  ["", $n("Passage name"), $n("Choices lead to the passage by this name. Readers see it only if a choice has no words of its own."), (p) => openIt(p.id), (p) => [win(p.id)?.el.querySelector(".name")]],
  ["", $n("Text"), $n("Write one message per line, after the name of who says it: {line}"), () => {}, (p) => [win(p.id)?.el.querySelector(".code")]],
  ["", $n("Add to the text"), "", () => {}, (p) => [win(p.id)?.el.querySelector(".ins")]],
  ...BASICS.slice(0x01),
  ["", $n("Help"), $n("The guides, the keyboard shortcuts and this tutorial are here, in the gear menu."), () => { $("menu").hidden = true; $("bStory").setAttribute("aria-expanded", "false"); if ($("prefs").hidden) $("bGear").click(); }, () => [$("bHelp")]]];
const basics = () => `<table class="keys says firsts"><caption>${$t("First steps")}</caption>${BASICS.map(([icon, name, what]) => `<tr><td>${svg(icon)}</td><td><b>${$t(name)}</b><br>${$t(what, { line: `<code>${LINEOF}</code>` })}</td></tr>`).join("")}</table><button id="bTour" class="edge">${$t("Show interactive tutorial")}</button>`;
// a ring around each button in turn, with a word on it. What is behind waits until it is over
function tour() {
  const d = $("tour"); let n = 0, at = null; const stood = stoodAs(), p = by(open) || by(start); noPrefs(); $("menu").hidden = true; $("side").hidden = true; tab(false); if (covers()) noPanels();
  const stand = () => { if (rec !== stood.rec) { d.close(); return; } const seen = (e) => { const r = e?.getBoundingClientRect(); return !!r && r.width > 0 && r.right > 0 && r.left < innerWidth && r.bottom > 0 && r.top < innerHeight; };
    at = TOUR[n][4](p).find(seen) || null; const r = at?.getBoundingClientRect(), t = $("tourTip"), s = $("tourRing"), say = $("tourSay"), read = say.scrollTop; t.style.maxHeight = ""; const w = t.offsetWidth; let h = t.offsetHeight; say.scrollTop = read; s.hidden = !r; t.style.left = t.style.top = ""; if (!r) { t.style.left = (innerWidth - w) / 2 + "px"; t.style.top = (innerHeight - h) / 2 + "px"; return; }
    Object.assign(s.style, { left: r.x - 6 + "px", top: r.y - 6 + "px", width: r.width + 12 + "px", height: r.height + 12 + "px" }); const under = r.bottom + 18 + h < innerHeight, over = r.y - h - 18 > 0, large = r.height > h + 90, low = !under && !over && !large && r.right + 18 + w >= innerWidth && r.x - w - 18 <= 0, side = !under && !over && !low, x = !side ? r.x + r.width / 2 - w / 2 : r.right + 18 + w < innerWidth ? r.right + 18 : r.x - w - 18, above = r.y - 30, below = innerHeight - r.bottom - 30; if (low) { h = Math.min(h, Math.max(above, below)); t.style.maxHeight = h + "px"; say.scrollTop = read; } const y = under || low && below > above ? r.bottom + 18 : over || low ? r.y - h - 18 : large ? r.bottom - h - 12 : r.y + r.height / 2 - h / 2; // (beside it on a low screen, or at the end of a big one; no room there: as high as there is room for, and its list scrolls)
    t.style.left = Math.max(12, Math.min(innerWidth - w - 12, x)) + "px"; t.style.top = Math.max(12, Math.min(innerHeight - h - 12, y)) + "px"; };
  const show = () => { if (!d.open) return; const [, name, what, before] = TOUR[n]; before(p); TOUR[n][4](p).find((e) => e?.getClientRects().length)?.scrollIntoView({ block: "nearest", inline: "nearest" }); $("tourName").textContent = $t(name); $("tourSay").innerHTML = what ? $t(what, { line: `<code>${n === 3 ? SAYS : LINEOF}</code>` }) : INSERT.map(([word, icon], k) => `<span>${svg(icon)}<span><b>${$t(word)}</b> ${$t(PUTS[k])}</span></span>`).join(""); $("tourAt").textContent = `${n + 0x01}/${TOUR.length}`; $("tourOn").textContent = n < TOUR.length - 0x01 ? $t("Next") : $t("Done"); $("tourNo").hidden = n >= TOUR.length - 0x01; stand(); };
  const again = new ResizeObserver(stand), slow = setInterval(stand, 200); // (the map slides there)
  $("tourOn").onclick = () => { if (++n < TOUR.length) setTimeout(show); else d.close(); }; $("tourNo").onclick = () => d.close();
  d.onclose = () => { clearInterval(slow); again.disconnect(); $("menu").hidden = true; $("bStory").setAttribute("aria-expanded", "false"); noPrefs(); standAgain(stood); }; d.showModal(); show(); again.observe(document.body); $("tourOn").focus();
}
// what a first chat needs, in the colours it has in a passage
const samples = () => `<table class="keys says"><caption>${$t("Examples")}</caption>${[
  ["[chat Alice]", $t("Opens a private chat")], ["Alice: Hello!", $t("A message")], ["[[Go in|Hall]]", $t("A choice, and the passage it leads to")]].map(([l, what]) => `<tr><td><code>${paint(l).trimEnd()}</code></td><td>${what}</td></tr>`).join("")}</table>`;
const shortcuts = () => {
  const c = (k) => (MAC ? (CTRL.includes(k.toLowerCase()) ? "⌃" : "⌘") + k : ("NT".includes(k) ? "Alt" : $t("Ctrl")) + "+" + k), far = (k) => (MAC ? "⌘" : "Alt+") + k, held = (mac, pc, what = $t("click")) => (MAC ? mac + " " : pc + "+") + what, setting = $t("Passages open in new windows"), l = [
    [$t("General"), [c("O"), $t("My stories")], [c("C"), $t("Characters")], [c("V"), $t("Variables")], [c("M"), $t("Pictures, sounds and videos")], [c("F"), $t("Search")], [c("P"), $t("Live preview")], [c("E"), /* page */ $t("Export web page")],
      [MAC ? "⌘" : $t("Ctrl"), $t("Hold to invert the “new window” preference when opening a passage")]],
    [$t("Map"), [c("N"), $t("New passage")], ["Enter", $t("Open the selected passage, or both passages of a line")], [[far("↑"), $t("Home")], $t("Start of the story")], [[far("↓"), $t("End")], $t("Furthest ending")], [[far("←"), $t("Page Up")], $t("Previous common point or checkpoint")], [[far("→"), $t("Page Down")], $t("Next common point or checkpoint")], [c("Z"), $t("Undo")], [MAC ? "⇧⌘Z" : c("Y"), $t("Redo")], [c("+"), $t("Zoom in")], [c("−"), $t("Zoom out")], [c("0"), $t("Zoom to fit")],
      [held("⌘", $t("Ctrl"), $t("scroll")), $t("Zoom in or out")], [held("⇧", "Shift", $t("double-click")), $t("Zoom out, on the empty map")], [held("⇧", "Shift", "←↑↓→"), $t("Pan the canvas")], [held("⇧", "Shift", $t("drag")), $t("Pan the canvas")], [$t("Drag"), $t("Select the passages in a box")], [held("⌘", $t("Ctrl")), $t("Select several passages")]],
    [$t("Passage"), [c("S"), $t("Play from here")], [c("L"), $t("Link")], [[c("R"), c("E")], /* name */ $t("Toggle editing title or body")], [c("T"), $t("Toggle between passage and map")], [c("B"), $t("Bold")], [c("I"), $t("Italics")], [MAC ? "⇧⌘X" : $t("Ctrl") + "+Shift+X", $t("Strikethrough")], [["Home", "End"].map((k) => $t(k)), $t("Start or end of the line")], ["Esc", $t("Close")], ["Tab", $t("Next open passage")], [MAC ? "⇧Tab" : "Shift+Tab", $t("Previous open passage")],
      [held("⌘", $t("Ctrl"), $t("drag")), $t("Move the passage, panel or preview")], [held("⌘", $t("Ctrl")), $t("Open target passage")], [held("⌥", "Alt"), $t("Copy link target")], [held("⌥⌘", $t("Ctrl") + "+Alt"), $t("Open link target, inverting “{setting}”", { setting })]]];
  return `<table class="keys"><caption>${$t("Shortcut keys")}</caption>${l.map(([name, ...keys]) => `<tbody><tr><th colspan="2" scope="rowgroup">${name}</th></tr>${keys.map(([k, what]) => `<tr><td>${[k].flat().map((x) => `<kbd>${x}</kbd>`).join(" ")}</td><td>${what}</td></tr>`).join("")}</tbody>`).join("")}</table>`; };
$("bHelp").onclick = (e) => { noPrefs(); side($t("Help"), `<div class="stack"><p style="margin:0">${$t("An editor for stories in campfire, a story format for Twine.")}</p>${basics()}${samples()}<a href="${GUIDE}chat-format.md" target="_blank" rel="noopener">${$t("Every line and setting")}</a><a href="${GUIDE}looks.md#a-skin" target="_blank" rel="noopener">${$t("Themes, colours and style sheets")}</a><a href="${GUIDE}first-story.md" target="_blank" rel="noopener">${$t("The writer's guide")}</a>${shortcuts()}<p class="note" style="margin:0">${$t("Android is a trademark of Google LLC. The Android robot is reproduced or modified from work created and shared by Google and used according to terms described in the {license}.", { license: `<a href="https://creativecommons.org/licenses/by/3.0/" target="_blank" rel="noopener">${$t("Creative Commons 3.0 Attribution License")}</a>` })}</p></div>`); $("bTour").onclick = tour; if (!e.detail) $("close").focus(); };
const side = (title, html, name = "side") => {
  const s = $(name), was = !s.hidden, own = name === "side", all = `<div class="row"><h2>${title}</h2>${ib("x", $t("Close"), own ? 'id="close"' : "data-shut")}</div>${html}`, at = own || !was ? 0 : s.scrollTop;
  if (!redoing) tab(false); if (!was) order = [...order.filter((n) => n !== name), name]; 
  s.hidden = false; if (own || s.wrote !== all) s.innerHTML = s.wrote = all; s.querySelector(own ? "#close" : "[data-shut]").onclick = () => { s.hidden = true; }; s.scrollTop = at; if (own) { delete s.dataset.lang; if (run.lang) replay(); } else s.setAttribute("aria-label", title); layout();
  if (!was && broad() <= 700 && cols.some((c) => !c.live && c.has.includes(name))) { for (const c of cols) if (!c.live) for (const n of c.has) if (n !== name) $(n).hidden = true; layout(); } return s; };
// search: names and words, with the passages that don't have them faded on the map
let looked = "";
let pointed = 0; // (the result that the mouse or the keyboard is at: its card is lit)
function dim() { const q = $("pFind").hidden || !$("look") ? "" : looked.trim().toLowerCase(); $("cards").classList.toggle("look", !!q); for (const c of $("cards").children) { const p = by(+c.dataset.id); c.classList.toggle("hit", !!p && (p.title + "\n" + p.text).toLowerCase().includes(q)); c.classList.toggle("lit", !!q && !!p && p.id === pointed); c.classList.toggle("led", !!p && targets.has(p.id)); } }
new MutationObserver(dim).observe($("cards"), { childList: true }); { const o = new MutationObserver(() => { dim(); layout(); if (run.lang !== tongue()) replay(); }), again = () => requestAnimationFrame(layout), z = new ResizeObserver(again), more = new MutationObserver(again); // (what is in a panel can grow while the panel itself can't)
  for (const n of order) { o.observe($(n), { attributes: true, attributeFilter: ["hidden"] }); z.observe($(n)); more.observe($(n), { childList: true, subtree: true }); $(n).addEventListener("toggle", () => layout(), true); } z.observe($("live")); }
function search() {
  side($t("Search"), `<div class="stack"><input id="look" type="search" placeholder="${esc($t("Names, words, files …"))}" aria-label="${esc($t("Search the passages"))}" autocomplete="off" value="${esc(looked)}"><p class="note" id="lookSay" style="margin:0" role="status"></p><div class="hits" id="hits"></div></div>`, "pFind");
  const cut = (t, q) => { const i = t.toLowerCase().indexOf(q); return i < 0 ? "" : (i > 30 ? "…" : "") + esc(t.slice(Math.max(0, i - 30), i)) + `<mark>${esc(t.substr(i, q.length))}</mark>` + esc(t.slice(i + q.length, i + q.length + 50)); };
  const go = () => { pointed = 0; looked = $("look").value; const q = looked.trim().toLowerCase(), f = q ? P.filter((p) => (p.title + "\n" + p.text).toLowerCase().includes(q)).sort((a, b) => b.title.toLowerCase().includes(q) - a.title.toLowerCase().includes(q)) : []; // (those with it in their name first)
    $("lookSay").textContent = q ? f.length ? $t("Found in {n} passage.|Found in {n} passages.", { n: f.length }) : $t("Nothing found.") : "";
    $("hits").innerHTML = f.map((p) => `<div><button data-go="${p.id}"><b>${dot(p)}${cut(p.title, q) || esc(p.title)}</b>${p.text.split("\n").filter((l) => l.toLowerCase().includes(q)).slice(0, 3).map((l) => `<small>${cut(l, q)}</small>`).join("")}</button>${ib("pin", $t("Show on the tree map"), "data-show")}</div>`).join(""); dim(); };
  $("look").oninput = go; $("look").onkeydown = (e) => { if (e.key === "Escape") $("pFind").hidden = true; const all = [...$("hits").querySelectorAll("[data-go]")]; if (e.key === "ArrowDown" && all[0]) { e.preventDefault(); all[0].focus(); } if (e.key === "Enter" && !e.isComposing && all[0]) { e.preventDefault(); into(all[0], e); } };
  // (whichever moved last counts; a list that scrolls under a mouse at rest isn't a move)
  { const h = $("hits"), idOf = (e) => +e?.closest?.("#hits>div")?.querySelector("[data-go]").dataset.go || 0, light = (n) => { if (n !== pointed) { pointed = n; dim(); } }; let was = "";
    h.addEventListener("focusin", (e) => light(idOf(e.target))); h.addEventListener("focusout", (e) => light(idOf(e.relatedTarget))); h.addEventListener("pointerleave", () => { was = ""; light(idOf(document.activeElement)); });
    h.addEventListener("pointermove", (e) => { const at = e.clientX + " " + e.clientY; if (e.pointerType === "touch" || at === was) return; was = at; light(idOf(e.target) || idOf(document.activeElement)); }); }
  // up and down go through what was found, the space bar shows one on the map as a click does, and Enter opens it too
  // once on one shows it on the map, twice opens it. Where the panel lies over the map it waits for the second before it goes
  const show = (p) => { const M = $("map").getBoundingClientRect(), q = box(p); if (covers()) noPanels(); view.x = port() + room() / 2 - q.cx * view.z; view.y = M.height / 2 - q.cy * view.z; sel = new Set([p.id]); draw(); };
  let once_ = [0, 0], soon = 0; const into = (b, e) => { const p = by(+b.dataset.go); if (!p) return; clearTimeout(soon); once_ = [0, 0]; show(p); twiceOn(p, e); win(p.id).text.focus({ preventScroll: true }); };
  $("hits").onkeydown = (e) => { const b = e.target.closest("[data-go]"), at = (x) => x?.querySelector("[data-go]"), to = b && { ArrowDown: at(b.parentNode.nextElementSibling), ArrowUp: at(b.parentNode.previousElementSibling) || $("look") }; if (!b || e.altKey || (e.ctrlKey || e.metaKey) && e.key !== "Enter") return; if (spaced(e, () => { const p = by(+b.dataset.go); if (p) show(p); })) return; if (e.key in to) { e.preventDefault(); to[e.key]?.focus(); } if (e.key === "Enter") { e.preventDefault(); if (!e.repeat) into(b, e); } };
  $("hits").onclick = (e) => { const x = e.target.closest("button"), b = x?.parentNode.querySelector("[data-go]"); const p = b && by(+b.dataset.go); if (!p) return; if ("show" in x.dataset) { show(p); return; } if (e.detail && once_[0] === p.id && Date.now() - once_[1] < 400) { into(b, e); return; } once_ = [p.id, Date.now()]; clearTimeout(soon); if (covers() && e.detail) soon = setTimeout(() => { if (by(p.id)) show(p); }, 400); else show(p); };
  go(); $("look").select(); $("pFind").scrollTop = 0; // (also when it was open already, and scrolled)
}
shows("bFind", search);
/* Where the routes meet: the passages that every way from the start to the furthest passage goes through and that more than one
   way leads into, with the start and the furthest one. over(n): the passages that every way to n goes through, n first; nothing when no choices lead there. */
function meets() {
  const to = (n) => [...new Set(links(by(n).text).map((l) => named(l.to)?.id))].filter((x) => x && x !== n), out = new Map([[start, to(start)]]), into = new Map([[start, []]]), done = [], path = [[start, 0]];
  while (path.length) { const at = path.at(-1), x = out.get(at[0])[at[1]++]; if (!x) { done.push(at[0]); path.pop(); continue; } if (out.has(x)) into.get(x).push(at[0]); else { out.set(x, to(x)); into.set(x, [at[0]]); path.push([x, 0]); } }
  // (Cooper, Harvey and Kennedy's way to find each passage's last one that can't be gone round)
  const order = done.reverse(), place = new Map(order.map((n, i) => [n, i])), last = new Map([[start, start]]); let more = true;
  while (more) { more = false; for (const n of order.slice(1)) { let d = 0; for (let q of into.get(n)) if (last.has(q)) { if (d) while (d !== q) { while (place.get(q) > place.get(d)) q = last.get(q); while (place.get(d) > place.get(q)) d = last.get(d); } d = q; } if (last.get(n) !== d) { last.set(n, d); more = true; } } }
  const over = (n) => { if (!last.has(n)) return []; const l = [n]; while (l.at(-1) !== start) l.push(last.get(l.at(-1))); return l; };
  const near = new Set([start]); for (const n of near) for (const x of out.get(n)) near.add(x); // (nearest first, so the last one is the furthest)
  const far = [...near].at(-1), saves = (n) => /^\s*\[checkpoint /m.test(live(by(n).text)), later = (a, b) => place.get(a) > place.get(b);
  // the checkpoint closest to n, after it or before, unless a common point comes first
  const mark = (n, step) => {
    const seen = new Set([n]); for (const q of seen) { if (q !== n && saves(q)) return q; if (q !== n && stops.includes(q)) { if (step > 0) return q; continue; } for (const x of step > 0 ? out.get(q) : into.get(q)) if (into.has(x) && (step > 0 ? later(x, q) : later(q, x))) seen.add(x); }
    return 0;
  };
  const stops =  over(far).reverse().filter((n) => n === start || n === far || into.get(n).filter((q) => !over(q).includes(n)).length > 1); return { over, stops, mark };
}
// to the one before or after the passage selected, or after the one nearest to the view's centre
function hop(step) {
  tab(false);
  const M = $("map").getBoundingClientRect(), { over, stops, mark } = meets(), nearest = (l, x, y) => l.map((p) => [p, Math.hypot(box(p).cx - x, box(p).cy - y)]).sort((a, b) => a[1] - b[1])[0][0];
  const here = by(sel.size === 1 ? [...sel][0] : open) || nearest(P, (west() + broad() / 2 - view.x) / view.z, (M.height / 2 - view.y) / view.z), had = over(here.id).find((n) => stops.includes(n)), at = stops.indexOf(had);
  const to = !had ? nearest(stops.map(by), box(here).cx, box(here).cy) : by(mark(here.id, step) || stops[step > 0 ? at + 1 : had === here.id ? at - 1 : at]);
  if (!to) { toast(step > 0 ? $t("The story goes no further.") : $t("This is where the story starts.")); return; }
  arrive(to);
}
// shows a passage, selected. On a phone a window hides the map, so the passage opens in it, or with bare the windows make way; so they do where they leave no room
function arrive(to, bare) {
  tab(false); const small = broad() < 700; if (covers()) noPanels(); if (small && wins.length && !joining && !bare) { const b = box(to); view.x = west() + broad() / 2 - b.cx * view.z; view.y = map.clientHeight / 2 - b.cy * view.z; openIt(to.id); return; }
  gap(); const aside2 = () => wins.find((w) => !below().includes(w)); while (bare && aside2() && (small || !clear.wide)) { lower(aside2().id); settle(); gap(); } visit(to);
}
// to the ending that is the most choices away from the passage selected, or from the start
function deepest() {
  const here = picked() || by(start), near = new Set([here.id]); for (const n of near) for (const l of links(by(n).text)) { const t = named(l.to); if (t) near.add(t.id); }
  const end = [...near].filter((n) => ends(by(n))).at(-1); if (end) arrive(by(end)); else toast($t("No ending can be reached from here."));
}
$("bPrev").onclick = () => hop(-1); $("bNext").onclick = () => hop(1);
/* the theme: settings of the story's own (docs/campfire/looks.md, "A skin"), and its style sheet */
const setting = (k) => new RegExp(`^${k}[ \\t]*:[ \\t]*(.*)$`, "im").exec(passageOf("StorySettings")?.text || "")?.[1].trim() || "";
function setTo(k, v) { const t = passageOf("StorySettings")?.text || "", r = new RegExp(`^${k}[ \\t]*:.*$`, "im"), l = `${k}: ${v}`; putRest("StorySettings", v === "" ? t.replace(new RegExp(`^${k}[ \\t]*:.*(?:\\n|$)`, "gim"), "") : r.test(t) ? t.replace(r, () => l) : (t.trim() ? t.trimEnd() + "\n" : "") + l); }
const PAINT = [["background", $n("Background")], ["panel", $n("Bars and panels")], ["text", $n("Text")], ["muted", $n("Small text")], ["line", $n("Lines")], ["button", $n("Buttons")], ["bubble", $n("Their messages")], ["bubble text", $n("Words in them")], ["mine", $n("Your messages")], ["mine text", $n("Words in them")], ["accent", $n("Send button and marks")], ["accent text", $n("Words on them")], ["active", $n("Links")], ["wait", $n("Card of a wait")], ["wait text", $n("Words on it")]], ROUGH = { round: $n("Round"), soft: $n("Soft"), square: $n("Square") }, camel = (k) => k.replace(/ (\w)/g, (m, c) => c.toUpperCase());
const THEMED = () => ["skin", "lock skin", "mode", "skin name", "bubbles", "pictures", "text font", "title font", "message sound", "sent sound", "choice sound", "layout", ...PAINT.flatMap(([k]) => ["light " + k, "dark " + k])];
const SHEET = `/* Change anything here: the preview shows it at once.
   .story is the whole screen; every other name is in the docs, under Help in the gear menu. */
.message {
  border-radius: 18px;
}
.message[data-from="me"] {
  background: var(--mine);
  color: var(--mine-text);
}
.message[data-from="other"] {
  background: var(--bubble);
  color: var(--bubble-text);
}
.header {
  background: var(--panel);
  color: var(--text);
}
.choice {
  border-radius: 18px;
}
`;
const styleIn = async () => (fileOf("skin.css") ? await media.get(fileOf("skin.css")).text() : D.rest.filter((q) => q.tags.includes("stylesheet")).map((q) => q.text).join("\n"));
async function themePanel(more) {
  const w = await player, at = low(setting("skin")) || "default", base = w.looks[at] || w.looks.default, css = await styleIn(), pick = (k, l, none) => `<select data-k="${k}"><option value="">${none}</option>${l.map(([v, n]) => `<option value="${esc(v)}"${low(v) === low(setting(k)) ? " selected" : ""}>${esc(n)}</option>`).join("")}</select>`, files = (k) => [...media.keys()].filter((n) => kindIs(n) === k).map((n) => [n, n]);
  const hex = (v) => { v = v.replace("#", ""); return "#" + (v.length === 3 ? v.replace(/./g, "$&$&") : v); }, colour = (m, k) => hex(setting(`${m} ${k}`) || base[m][camel(k)] || "#000000"), rows = (l) => l.map(([k, n]) => `<span>${$t(n)}</span>${["light", "dark"].map((m) => `<input type="color" data-p="${m} ${k}" value="${colour(m, k)}" aria-label="${esc(m === "light" ? $t("{part}, day", { part: $t(n) }) : $t("{part}, night", { part: $t(n) }))}">`).join("")}`).join(""), main = ["mine", "bubble", "background", "accent"], rough = Object.entries(ROUGH).map(([k, n]) => [k, $t(n)]), sum = 'style="font-weight:600;cursor:pointer;padding:8px 0"';
  const s = side($t("Theme"), `<div class="stack"><label>${$t("Start from")}<select id="tName">${Object.entries(w.looks).map(([k, v]) => `<option value="${k}"${k === at ? " selected" : ""}>${esc(k === "default" ? $t("Default") : (v.zh && document.documentElement.lang.startsWith("zh")) ? v.zh : v.name)}</option>`).join("")}</select></label><label class="flip">${$t("Readers can choose the theme (larger files)")}<input type="checkbox" role="switch" id="tLock"${low(setting("lock skin")) === "off" ? " checked" : ""}></label><div class="cols"><b>${$t("Colours")}</b><small>${$t("Day")}</small><small>${$t("Night")}</small>${rows(PAINT.filter((p) => main.includes(p[0])))}</div><details${more ? " open" : ""}><summary ${sum}>${$t("All colours")}</summary><div class="cols">${rows(PAINT.filter((p) => !main.includes(p[0])))}</div></details><label>${$t("Messages' corners")}${pick("bubbles", rough, $t("The theme's own"))}</label><label>${$t("Faces")}${pick("pictures", rough, $t("The theme's own"))}</label><label>${$t("Font")}${pick("text font", files("font"), $t("The theme's own"))}</label><label>${$t("Font of titles")}${pick("title font", files("font"), $t("The theme's own"))}</label><label>${$t("Message sound")}${pick("message sound", files("sound"), $t("Silent"))}</label><small>${$t("Fonts (WOFF2, TTF) and sounds (MP3) you add under Pictures and sounds can be picked here.")}</small><label>${$t("Day or night")}${pick("mode", [["light", $t("Always day")], ["dark", $t("Always night")]], $t("As the reader has it"))}</label><details id="tMore"${css.trim() ? " open" : ""}><summary ${sum}>${$t("Advanced: CSS")}</summary><textarea class="css" id="css" spellcheck="false" aria-label="CSS">${esc(css.trim() ? css : SHEET)}</textarea></details><div class="wrap"><button class="edge" id="tOut">${$t("Export theme …")}</button><button class="edge" id="tIn">${$t("Import theme …")}</button><button id="tReset">${$t("Reset")}</button></div></div>`);
  const done = () => { draw(); replay(); }, anew = async () => { done(); const y = s.scrollTop, o = s.querySelector("details").open; await themePanel(o); s.scrollTop = y; };
  $("tName").onchange = (e) => { setTo("skin", e.target.value === "default" ? "" : e.target.value); anew(); }; $("tLock").onchange = (e) => { setTo("lock skin", e.target.checked ? "off" : ""); done(); }; s.querySelectorAll("[data-k]").forEach((box) => { box.onchange = () => { setTo(box.dataset.k, box.value); done(); }; });
  s.querySelectorAll("[data-p]").forEach((box) => { box.oninput = () => { const [m, ...k] = box.dataset.p.split(" "); setTo(box.dataset.p, box.value === hex(base[m][camel(k.join(" "))] || "") ? "" : box.value.slice(1)); done(); if (run.night !== (m === "dark")) $("lamp").click(); }; });
  let t = 0; $("css").oninput = (e) => { clearTimeout(t); t = setTimeout(async () => { await keepFile("skin.css", new Blob([e.target.value], { type: "text/css" })); show(true); }, 500); };
  $("tReset").onclick = () => sure($t("Reset the theme?"), $t("The colours, fonts and sounds go back to the Default theme, and the CSS is deleted. This can't be undone."), async () => { await clearTheme(); anew(); });
  $("tOut").onclick = () => tried(async () => { const text = THEMED().map((k) => [k, setting(k)]).filter((x) => x[1]).map((x) => x.join(": ")).join("\n") + "\n", names = [...new Set(["text font", "title font", "message sound", "sent sound", "choice sound"].map(setting).map(fileOf2).filter(Boolean)), ...[...media.keys()].filter((n) => css && css.includes(n))], list = [{ name: "theme.txt", blob: new Blob([text]) }, ...(css.trim() ? [{ name: "skin.css", blob: new Blob([css]) }] : []), ...[...new Set(names)].map((n) => ({ name: n, blob: media.get(n) }))]; await saveAs("theme", plainName(D.title) + "-theme.zip", () => packed(list)); });
  $("tIn").onclick = () => tried(async () => { const [f] = await choosing(".zip"); if (!f) return; const all = await shelf.unzip(f), base = (n) => n.split("/").pop(), set = all.find((e) => base(e.name) === "theme.txt"), sheet = all.find((e) => base(e.name) === "skin.css"); if (!set && !sheet) throw new Error($t("This isn't a theme: there is no theme.txt or skin.css in it.")); const text = set ? await (await set.blob()).text() : ""; await clearTheme(); for (const k of THEMED()) { const m = new RegExp(`^${k}[ \\t]*:[ \\t]*(.+)$`, "im").exec(text); if (m) setTo(k, m[1].trim()); } for (const e of all) if (e !== set && kindIs(e.name)) await keepFile(base(e.name), await e.blob()); anew(); toast($t("The theme is in. The story is as it was.")); });
}
const fileOf2 = (n) => n && fileOf(n);
async function clearTheme() { for (const k of THEMED()) setTo(k, ""); D.rest = D.rest.filter((q) => !q.tags.includes("stylesheet")); const n = fileOf("skin.css"); if (n) await dropMedia(n); }
// the slips in the whole story, before it goes out; each leads to its passage
const worth = () => { const all = P.flatMap((p) => Object.entries(slips(p)).map(([n, why]) => [p, p.text.split("\n")[n].trim(), why])), left = Object.keys(rec.tr || {}).map((c) => [c, tally(rec.tr[c])]).filter(([, t]) => t.done < t.n || t.old).map(([c, t]) => `<button type="button" data-tongue="${c}"><b>${esc(tongueName(c))}</b><span>${[t.done < t.n ? $t("{n} line not translated yet. Readers see {language} there.|{n} lines not translated yet. Readers see {language} there.", { n: t.n - t.done, language: esc(tongueName(D.lang)) }) : "", t.old ? $t("{n} line changed in the story since.|{n} lines changed in the story since.", { n: t.old }) : ""].filter(Boolean).join(" ")}</span></button>`).join(""); return (left ? `<div class="worth"><b>${$t("Translations")}</b>${left}</div>` : "") + (all.length ? `<div class="worth"><b>${$t("Worth a look first")}</b>${all.map(([p, l, why]) => `<button type="button" data-slip="${p.id}"><b>${esc(p.title)}</b><code>${esc(l)}</code><span>${esc(why)}</span></button>`).join("")}${all.length > 8 ? `<small>${$t("… and {n} more", { n: all.length - 8 })}</small>` : ""}</div>` : ""); };
$("side").addEventListener("click", (e) => { const b = e.target.closest("[data-slip]"); if (b) { $("side").hidden = true; const p = by(+b.dataset.slip); if (p) twiceOn(p, e); } const l = e.target.closest("[data-tongue]"); if (l) langPanel(l.dataset.tongue); });
/* the story in other languages (translate.js): rec.tr, by language. Each goes out as a story file of its own, made anew from the story and the words kept here */
const TONGUES = "en de fr es it pt nl pl sv tr ru uk ja ko zh".split(" "), OF = "translation-of", tongueName = languageName;
let toldWas = "", onlyLeft = false; const tongue = () => { const l = $("side").hidden ? "" : $("side").dataset.lang || ""; return rec?.tr?.[l] ? l : ""; };
const restIn = (tr) => [...D.rest.filter((q) => !tr.rest.some((x) => x.title === q.title)), ...tr.rest], stem = (n) => n.replace(/(?:_[a-z]{2,3})?\.\w+$/i, "");
// (a passage translated as a whole can still have a choice that leads to one deleted since: it goes out without it, and an undo has it back)
function toldText(c) { const tr = rec.tr[c], more = new Set(tr.more.map((q) => low(q.title))), kept = (p, text) => { if (!tr.whole[p.title]) return text; const own = new Set(links(p.text).map((l) => low(l.to))); return unlink(text, (to) => !named(to) && !more.has(low(to)) && !own.has(low(to))); }, pool = translate.poolOf(tr), s = twee.read(whole()), passages = s.passages.map((p) => ({ ...p, text: kept(p, translate.text(p, tr, pool)) })), data = { ...s.data, [OF]: D.lang, editor: translate.marks(s, passages, tr) }; return twee.write({ ...s, title: tr.title || s.title, data, rest: restIn(tr), passages: [...passages, ...tr.more] }); }
// the files beside the story's own: what came with it, and its translations, never written over one that came with it
function othersOf(file) { const o = { ...rec.others }; for (const n of rec.told || []) delete o[n]; rec.told = Object.keys(rec.tr || {}).map((c) => { let n = `${stem(file)}_${c}.twee`; for (let k = 2; Object.hasOwn(o, n); k++) n = `${stem(file)}-${k}_${c}.twee`; o[n] = toldText(c); return n; }); return (rec.others = o); }
// a fix file's lines in the story: each in its place, counted as the player does, or where the line it was made from (its fingerprint, en) is now
const print = async (t) => [...new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(t)))].slice(0, 8).map((x) => x.toString(16).padStart(2, "0")).join("");
async function fixed(mine, fixes) {
  const used = new Set(), good = fixes.filter((f) => typeof f?.text === "string" && f.text.trim() && !/[\r\n]/.test(f.text.trim())), en = (f) => low(String(f.en || "")); let all = 0;
  const lay = async (title, text) => { const own = good.filter((f) => String(f.id).startsWith(`T:${title}#`)), out = []; all += own.length; let n = 0; if (own.length) for (const l of text.split("\n")) { if (!l.trim() || /^\s*\/\//.test(l)) { out.push(l); continue; } const id = `T:${title}#${n++}`, was = await print(l.trim()), f = own.find((x) => x.id === id && (!en(x) || en(x) === was)) || own.find((x) => en(x) === was); if (f) used.add(f); out.push(f ? f.text.trim() : l); } return own.length ? out.join("\n") : text; };
  const title = await lay("StoryTitle", mine.title), passages = []; for (const p of mine.passages) passages.push({ ...p, text: await lay(p.title, p.text) });
  if (all && !used.size) throw new Error($t("None of its lines is made from a line this story has now.")); if (used.size < all) toast($t("{n} line of the translation left out: the story's own changed since.|{n} lines of the translation left out: the story's own changed since.", { n: all - used.size })); return { ...mine, data: {}, title, passages };
}
// a story file, or a fix file of its lines, in another language, as the words of a translation
async function adopted(name, text) {
  const mine = twee.read(whole()); let other; if (/\.json$/i.test(name)) other = await fixed(mine, JSON.parse(text).fixes); else other = twee.read(text);
  const { tr, known } = translate.adopt(mine, other); return known * 2 >= mine.passages.length ? tr : null;
}
const codeOf = (n) => { const c = (/\.fix\.([a-z]{2,3})\.json$/i.exec(n) || /[_.]([a-z]{2,3})\.\w+$/i.exec(n))?.[1].toLowerCase(); return c === "cn" ? "zh" : c; };
// the files of others in language c for this very story that no translation here is made of
const beside = (c) => Object.keys(rec.others || {}).filter((n) => codeOf(n) === c && !(rec.told || []).includes(n) && low(stem(n.replace(/(?:_[a-z]{2,3})?\.\w+\.fix\.\w+\.json$/i, ".x"))) === low(stem(rec.file)));
async function readTold() { Object.values(rec.tr || {}).forEach(translate.plain); for (const c of TONGUES) if (c !== D.lang && !rec.tr?.[c]) for (const n of beside(c)) { try { const tr = await adopted(n, rec.others[n]); if (tr) { rec.tr = { ...rec.tr, [c]: tr }; delete rec.others[n]; break; } } catch { /* it goes along as it is */ } if (!/\.json$/i.test(n)) break; } }
// language c gets a translation written here. A file of it that couldn't be taken in is deleted only when the writer says so
const instead = (c, put, no = () => {}) => { const l = beside(c), go = () => { for (const n of l) delete rec.others[n]; put(); }; if (!l.length) { go(); return; } no(); sure($t("Replace {file}?", { file: new Intl.ListFormat(LANG).format(l) }), $t("The editor can't change it line by line, so it goes out with the story as it is. A {language} translation made here takes its place, and the file is deleted. To keep it, export the project first.", { language: tongueName(c) }), go, $t("Replace")); };
// a change of the story that its translations take part in: a variable's name in their words, a passage's name in what is kept for it
const varIn = (old, now) => (t) => t.replace(new RegExp(`\\$${old}(?!\\w)`, "g"), () => "$" + now);
function told(old, now) { const f = varIn(old, now), all = varLines(old, now); for (const t of Object.values(rec?.tr || {})) { for (const l of [...Object.values(t.passages), t.spare || []]) for (const p of l) { p[1] = f(p[1]); p[2] = f(p[2]); } for (const w of Object.values(t.whole)) { w[0] = all(w[0]); w[1] = all(w[1]); } for (const q of t.more) q.text = all(q.text); } }
// the words of a deleted passage are set aside while another has its name, and are there again when that one gives the name back, as undo does
const aside = new WeakMap();
function moveTold(moved) { if (!moved.length) return; for (const t of Object.values(rec?.tr || {})) { const off = aside.get(t) || new Map(), at = (k) => [t.passages[k], t.whole[k]], put = (k, l) => [t.passages, t.whole].forEach((o, n) => { if (l[n]) o[k] = l[n]; else delete o[k]; }), had = moved.map(([a]) => at(a)); aside.set(t, off);
  for (const [a] of moved) put(a, off.get(a)?.pop() || []); moved.forEach(([, b], n) => { off.set(b, [...(off.get(b) || []), at(b)]); put(b, had[n]); });
  for (const [a, b] of moved) { for (const w of Object.values(t.whole)) { w[0] = relink(w[0], a, b); w[1] = relink(w[1], a, b); } for (const q of t.more) q.text = relink(q.text, a, b); } } }
const tally = (tr) => { const pool = translate.poolOf(tr); return P.reduce((s, p) => { const c = translate.count(p, tr, pool); return { n: s.n + c.n, done: s.done + c.done, old: s.old + c.old }; }, { n: 0, done: 0, old: 0 }); };
const howFar = ({ n, done, old }) => !n ? $t("Nothing to translate") : old ? $t("{done} of {n} line, {old} to look at|{done} of {n} lines, {old} to look at", { done, n, old }) : $t("{done} of {n} line|{done} of {n} lines", { done, n });
/* Test mode: the author gives links to their test readers, and what those write on messages in the player (web/player.html, csNote) comes into
   the author's account (library/worker.js, tests). Here are the links, and the notes with their passages. Nothing of it is kept with the story */
const jotAt = (n) => named(n.passage) || named(n.passage.replace(/ ~\d+$/, "")) || (n.text.length > 11 && P.find((p) => p.text.includes(n.text))) || null; // (a passage named anew is found by the message; "Name ~1" is what older players call the part of Name after a pause)
let tests = null; const jots = () => (tests && tests.web === rec?.web && tests.notes) || []; // what the account had when it was last asked: {web, links, notes, last}
const testing = (m) => library.call(AT, "author", account.me, { id: rec.web, ...m });
async function testsGet() { await account.ready; const web = rec?.web; if (!web || !account.me) { tests = null; draw(); return; } const nth = ++asks, x = await testing({ do: "testers" }); if (rec?.web === web && account.me && nth > answered) { answered = nth; tests = { web, ...x, notes: x.notes.filter((n) => !gone.has(jotIs(n))) }; draw(); } }
let asks = 0, answered = 0; const gone = new Set(), jotIs = (n) => [n.tester, n.id, n.changed].join(); // answered: the last question answered; gone: the notes done with here, which an answer on its way can still have
if (AT) account.on(() => { if (rec) testsGet().then(jotsAgain, () => {}); });
let jotsAgain = () => {}, jotsNext = 0; // draws the panel once more, while it is open
function jotsPanel() {
  const s = side($t("Test notes"), `<div class="stack" id="jots"></div>`), at = $("jots"), shown = () => at.isConnected && !s.hidden, link = (l) => `${AT}/${rec.web}/play/?test=${l.id}`; let bad = "", loaded = "";
  const copy = async (l) => { try { await navigator.clipboard.writeText(link(l)); toast($t("Copied")); } catch { /* shown, to copy by hand */ const e = at.querySelector(`[data-link="${l.id}"]`); if (e) { e.hidden = false; getSelection().selectAllChildren(e); } } };
  const act = (m, then) => tried(async () => { await testing(m); await testsGet(); paint(); then?.(); });
  const one = (n, nth) => `<div class="jotted"><p>${esc(n.note)}</p><small><b>${esc(n.name)}</b></small><small>${n.who ? `${n.who === "Me" ? $t("Reader") : esc(n.who)}: ` : ""}${esc(n.text || n.file)}</small>${n.variables.length ? `<small>${n.variables.map(([k, v]) => `${esc(k)}: ${esc(v)}`).join(" · ")}</small>` : ""}<div class="row">${jotAt(n) ? `<button data-jot="${nth}">${$t("Go to it")}</button>` : ""}<button data-done="${nth}">${$t("Done")}</button></div></div>`;
  const paint = () => {
    if (!shown()) return; const say = (x) => `<p class="note" style="margin:0">${x}</p>`;
    if (!account.me) { loaded = ""; at.innerHTML = say($t("Log in to see what your test readers wrote.")) + `<button class="go" id="jIn" style="min-height:44px">${$t("Log in")}</button>`; $("jIn").onclick = () => tried(async () => { if (await account.need()) { await testsGet(); paint(); } }); return; }
    if (!rec.web) { loaded = ""; at.innerHTML = say($t("Publish the story first, unlisted if you like. Links for your test readers are made here after that.")); return; }
    if (loaded !== rec.web) { loaded = rec.web; at.innerHTML = say($t("Give each test reader a link of their own. It opens the story with {mode} on: they tap a message to write a note, and the note shows up here.", { mode: `<b>${$t("Test mode")}</b>` })) + `<div id="jLinks" class="stack"></div><form class="stack" id="jNew"><label>${$t("Who is the link for?")}<input id="jName" maxlength="60" autocomplete="off" required></label><button class="edge" style="min-height:44px">${$t("Make a tester link")}</button></form><div id="jList" class="stack"></div>`;
      $("jNew").onsubmit = (e) => { e.preventDefault(); const name = $("jName").value.trim(), b = e.submitter || $("jNew").querySelector("button"); if (!name || b.disabled) return; b.disabled = true; tried(async () => { try { const { id } = await testing({ do: "tester", name }); if ($("jName")) $("jName").value = ""; await testsGet(); paint(); if (shown()) await copy({ id }); } finally { b.disabled = false; } }); }; }
    const x = tests?.web === rec.web ? tests : null, by = new Map(); if (!x) { $("jList").innerHTML = say(bad ? esc(bad) : $t("Loading the notes …")); return; }
    x.notes.forEach((n, nth) => { const p = jotAt(n); by.set(p, [...(by.get(p) || []), one(n, nth)]); }); const order = [...P.filter((p) => by.has(p)), ...(by.has(null) ? [null] : [])];
    $("jLinks").innerHTML = x.links.map((l, i) => `<div class="jlink"><span><b>${esc(l.name)}</b> <small>${$t("{n} note|{n} notes", { n: l.notes })}</small></span><small data-link="${l.id}" hidden>${esc(link(l))}</small><div class="row"><button data-copy="${i}">${$t("Copy the link")}</button><button data-end="${i}">${$t("Turn off")}</button></div></div>`).join("");
    $("jList").innerHTML = (bad ? say(esc(bad)) : "") + (x.notes.length ? "" : say($t("No notes yet."))) + order.map((p) => `<h3>${p ? esc(p.title) : $t("No longer in the story")}</h3>${by.get(p).join("")}`).join("") + (x.last ? `<button class="edge" id="jBack" style="min-height:44px">${$t("Bring back the last one done")}</button>` : "");
    if (x.last) $("jBack").onclick = () => { gone.delete(jotIs(x.last)); act({ do: "done", tester: x.last.tester, jot: x.last.id, changed: x.last.changed, back: true }); };
  };
  s.onclick = (e) => { const d = e.target.closest("button")?.dataset, x = tests; if (!d || !x || !shown()) return;
    if (d.copy) copy(x.links[+d.copy]); else if (d.end) { const l = x.links[+d.end]; sure($t("Turn off the link for \"{name}\"?", { name: l.name }), $t("No more notes can be sent with it. Those that came are kept."), () => act({ do: "untest", tester: l.id }), $t("Turn off")); }
    else if (d.done) { const n = x.notes[+d.done], top = s.scrollTop; gone.add(jotIs(n)); x.notes = x.notes.filter((o) => o !== n); x.last = n; draw(); paint(); s.scrollTop = top; tried(async () => { try { await testing({ do: "done", tester: n.tester, jot: n.id, changed: n.changed }); } catch (e) { gone.delete(jotIs(n)); testsGet().then(paint, () => {}); throw e; } }); }
    else if (d.jot) { const n = x.notes[+d.jot], p = jotAt(n); twiceOn(p, e); const w = win(p.id), from = n.text ? w.text.value.indexOf(n.text) : -1; if (from >= 0) { w.text.focus(); w.text.setSelectionRange(from, from + n.text.length); } } };
  const look = async () => { if (!shown()) return; if (!document.hidden) { try { await testsGet(); bad = ""; } catch (e) { bad = e.message || String(e); } paint(); } if (shown() && jotsAgain === paint) { clearTimeout(jotsNext); jotsNext = setTimeout(look, 120000); } };
  jotsAgain = paint; paint(); look(); return s;
}
function langsPanel() {
  const all = Object.keys(rec.tr || {}), s = side($t("Translations"), `<div class="stack"><p class="note" style="margin:0">${$t("The story is in {language}. A translation follows it: change the story, and only what changed needs a look.", { language: esc(tongueName(D.lang)) })}</p>${all.map((c) => `<div class="shelf"><button data-tongue="${c}"><b>${esc(tongueName(c))}</b><small>${howFar(tally(rec.tr[c]))}</small></button></div>`).join("")}<label>${$t("Add a language")}<select id="lNew"><option value="">${$t("Pick one")}</option>${TONGUES.filter((c) => c !== D.lang && !all.includes(c)).map((c) => `<option value="${c}">${esc(tongueName(c))}</option>`).join("")}</select></label><button class="edge" id="lIn" style="min-height:44px">${$t("Import a translation …")}</button><p class="note" style="margin:0">${$t("A Twee file of this story whose name ends in its language, like {file}.", { file: `${esc(stem(naming()))}_${D.lang === "de" ? "fr" : "de"}.twee` })}</p></div>`);
  $("lNew").onchange = (e) => { const c = e.target.value; if (!c) return; instead(c, () => { rec.tr = { ...rec.tr, [c]: translate.fresh() }; if (!codeOf(rec.file)) rec.file = `${stem(rec.file)}_${D.lang}.twee`; later(); langPanel(c); }, () => { e.target.value = ""; }); };
  $("lIn").onclick = () => bringTold(); return s;
}
const bringTold = (at) => tried(async () => {
  const [f] = await choosing(".twee,.tw,.json"); if (!f) return; const c = at || codeOf(f.name); if (!TONGUES.includes(c)) throw new Error($t("The file's name doesn't end in its language, like {end}.", { end: "_de.twee" })); if (c === D.lang) throw new Error($t("The story itself is in {language}.", { language: tongueName(c) }));
  const tr = await adopted(f.name, await f.text()); if (!tr) throw new Error($t("Its passages have other names than this story's, so its lines have no place here.")); const put = () => { rec.tr = { ...rec.tr, [c]: tr }; if (!codeOf(rec.file)) rec.file = `${stem(rec.file)}_${D.lang}.twee`; later(); langPanel(c); };
  if (rec.tr?.[c] && tally(rec.tr[c]).done) sure($t("Replace the {language} translation?", { language: tongueName(c) }), $t("What is here is deleted, and the file's put in its place. This can't be undone."), put); else instead(c, put);
});
const PART = { choice: $n("Choice"), caption: $n("Caption"), place: $n("Place"), checkpoint: $n("Checkpoint"), ending: $n("Ending"), last: $n("Its last words"), ask: $n("Question"), profile: $n("Profile"), system: $n("System message"), text: $n("Text") };
const namesOf = () => [...cast().map((x) => x.name), ...groupsOf().keys()].map((n) => chats().find((x) => low(x) === n) || n), listed = () => JSON.stringify([start, P.map((p) => [p.id, p.title, p.text]), namesOf()]);
let list = "";
// the story changed with the panel open, in a passage's window beside it or by undo: its lines are listed anew, so that each box is on the line it shows
function follow() { const c = tongue(); if (!c || list === listed()) return; const s = $("side"), top = s.scrollTop; langPanel(c, new Set([...s.querySelectorAll("details[open]")].map((d) => +d.dataset.of || 0))); s.scrollTop = top; }
function langPanel(c, again) {
  const tr = rec.tr[c], name = tongueName(c), at = new Set([start]), order = [by(start)]; for (const p of order) for (const l of links(p.text)) { const t = named(l.to); if (t && !at.has(t.id)) { at.add(t.id); order.push(t); } } for (const p of P) if (!at.has(p.id)) order.push(p);
  const is = (n) => (again?.has(n) ? " open" : ""), html = `<div class="stack"><div class="row"><button class="edge" id="lBack">${$t("All languages")}</button><small id="lFar" style="flex:1;text-align:right"></small></div><label class="c"><input type="checkbox" id="lLeft"${onlyLeft ? " checked" : ""}> ${$t("Only what is left to do")}</label><details${is(0)}><summary><span>${$t("Names")}</span></summary><div class="stack told"><label>${$t("Story title")}<input data-title value="${esc(tr.title || "")}" placeholder="${esc(D.title)}" autocomplete="off"></label>${namesOf().map((n) => `<label>${esc(n)}<input data-person="${esc(low(n))}" value="${esc(tr.names[low(n)] || "")}" placeholder="${esc(n)}" maxlength="30" autocomplete="off"></label>`).join("")}</div></details>${order.map((p) => `<details data-of="${p.id}"${is(p.id)}><summary><span>${esc(p.title)}</span><small></small></summary><div class="told"></div></details>`).join("")}<div class="wrap"><button class="edge" id="lOut">${$t("Export Twee …")}</button><button class="edge" id="lIn">${$t("Import …")}</button><button id="lGone">${$t("Remove")}</button></div></div>`;
  const s = again ? $("side") : side(esc(name), html); if (again) s.querySelector(".stack").outerHTML = html; list = listed(); s.dataset.lang = c; if (run.lang !== c) replay(); const box = (n) => s.querySelector(`[data-of="${n}"]`);
  const far = () => { const pool = translate.poolOf(tr), sum = { n: 0, done: 0, old: 0 }; for (const p of order) { const k = translate.count(p, tr, pool), d = box(p.id), ok = k.done === k.n && !k.old; for (const x in sum) sum[x] += k[x]; d.querySelector("small").textContent = !k.n ? "" : ok ? $t("Done") : k.old ? $t("{done} of {all}, {old} to look at", { done: k.done, all: k.n, old: k.old }) : $t("{done} of {all}", { done: k.done, all: k.n }); d.hidden = !k.n || (onlyLeft && ok && !d.open); } $("lFar").textContent = howFar(sum); };
  const show = (p) => { const d = box(p.id).querySelector(".told"), w = tr.whole[p.title]; if (w) { const old = translate.count(p, tr).old; d.innerHTML = `<p class="note">${old ? $t("The story's passage has changed since. Its lines aren't the story's one by one, so it is written as a whole.") : $t("Its lines aren't the story's one by one, so it is written as a whole.")}</p><pre>${esc(p.text)}</pre><textarea data-all rows="${Math.min(16, w[1].split("\n").length + 1)}" lang="${c}" aria-label="${esc($t("{title} in {language}", { title: p.title, language: name }))}">${esc(w[1])}</textarea><div class="wrap">${old ? `<button class="edge" data-same>${$t("Still right")}</button>` : ""}<button class="edge" data-lines>${$t("Line by line instead")}</button><button class="edge" data-play>${$t("Play from here")}</button></div>`; return; }
    const l = translate.segs(p.text), m = translate.match(l, tr.passages[p.title], translate.poolOf(tr)); d.innerHTML = l.map((x, i) => { const now = m[i]?.now || "", old = now && m[i].was !== x.text; return x.still || (onlyLeft && now && !old) ? "" : `<div data-n="${i}"${old ? ' class="old"' : ""}><div class="row"><small>${esc(x.who && x.kind === "text" ? x.who : $t(PART[x.kind]))}</small>${now ? "" : `<button data-same>${$t("Leave as it is")}</button>`}</div><p>${esc(x.text)}</p>${old ? `<p class="note">${$t("It was: {text}", { text: esc(m[i].was) })}</p>` : ""}<textarea rows="1" lang="${c}" aria-label="${esc($t("In {language}", { language: name }))}">${esc(now)}</textarea>${old ? `<button class="edge" data-same>${$t("Still right")}</button>` : ""}</div>`; }).join("") + `<div class="wrap"><button class="edge" data-play>${$t("Play from here")}</button></div>`; };
  // the words of one line, kept with those around it as they were: only a line's own, as words it shares with another line are still being typed
  const write = (p, n, now) => { const l = translate.segs(p.text), was = tr.passages[p.title] || [], m = translate.match(l, was), is = tr.passages[p.title] = l.map((x, k) => (k === n ? [x.kind, x.text, now] : [x.kind, m[k]?.was ?? x.text, m[k]?.now || ""])); for (const q of was) if (q[2] && !is.some((x) => x[0] === q[0] && x[1] === q[1])) (tr.spare ||= []).push(q); };
  const even = (but) => { const pool = translate.poolOf(tr); s.querySelectorAll("[data-of][open]").forEach((d) => { const p = by(+d.dataset.of), m = translate.match(translate.segs(p.text), tr.passages[p.title], pool); d.querySelectorAll("[data-n]").forEach((r) => { const t = r.querySelector("textarea"); if (t !== but) t.value = m[r.dataset.n]?.now || ""; }); }); }; // (and those that share them show them)
  const passage = (e) => by(+e.target.closest("[data-of]")?.dataset.of), done = () => { far(); later(); replay(); };
  s.oninput = (e) => { if (s.dataset.lang !== c) return; const t = e.target, p = passage(e); if (t.dataset.title !== undefined) { const v = t.value.trim(); if (v && v !== D.title) tr.title = v; else delete tr.title; done(); } else if (t.dataset.person !== undefined) { const v = clean(t.value); if (v && v !== who(t.dataset.person).name) tr.names[t.dataset.person] = v; else delete tr.names[t.dataset.person]; done(); } else if (t.dataset.all !== undefined && p) { tr.whole[p.title] = [p.text, t.value]; done(); } else if (p) { write(p, +t.closest("[data-n]").dataset.n, t.value.trim()); even(t); done(); } };
  s.querySelectorAll("[data-of]").forEach((d) => { const l = d.querySelector(".told"); if (d.open) show(by(+d.dataset.of)); d.ontoggle = () => { if (!d.open) l.innerHTML = ""; else if (!l.firstChild) show(by(+d.dataset.of)); }; });
  s.querySelector(".stack").onclick = (e) => { const p = passage(e), b = e.target.closest("button"), row = e.target.closest("[data-n]"); if (!p || !b) return; if (b.dataset.play !== undefined) from(p); if (b.dataset.lines !== undefined) sure($t("Translate it line by line?"), $t("The text it has now is deleted. This can't be undone."), () => { delete tr.whole[p.title]; show(p); done(); });
    if (b.dataset.same !== undefined) { if (row) { const x = translate.segs(p.text)[row.dataset.n]; write(p, +row.dataset.n, row.querySelector("textarea").value.trim() || x.text); } else tr.whole[p.title][0] = p.text; show(p); done(); } };
  $("lLeft").onchange = (e) => { onlyLeft = e.target.checked; s.querySelectorAll("[data-of][open]").forEach((d) => { show(by(+d.dataset.of)); }); far(); }; $("lBack").onclick = langsPanel; $("lIn").onclick = () => bringTold(c); $("lOut").onclick = () => tried(() => saveAs("twee_" + c, `${stem(naming())}_${c}.twee`, () => new Blob([toldText(c)], { type: "text/plain" })));
  $("lGone").onclick = () => sure($t("Remove the {language} translation?", { language: name }), $t("Its words are deleted. This can't be undone."), () => { delete rec.tr[c]; later(); langsPanel(); }); far(); return s;
}
/* the story's pictures, sounds and videos */
// a picture no larger than it needs to be: a JPEG (or a PNG) at most so many pixels wide or high; square: cut to one
async function shrink(blob, most, square, png) {
  const b = await createImageBitmap(blob), k = document.createElement("canvas"), m = Math.min(b.width, b.height), z = square ? Math.min(1, most / m) : Math.min(1, most / Math.max(b.width, b.height)); k.width = round((square ? m : b.width) * z); k.height = round((square ? m : b.height) * z); const c = k.getContext("2d"); if (!png) { c.fillStyle = "#fff"; c.fillRect(0, 0, k.width, k.height); }
  c.drawImage(b, square ? (b.width - m) / 2 : 0, square ? (b.height - m) / 2 : 0, square ? m : b.width, square ? m : b.height, 0, 0, k.width, k.height); return new Promise((done) => { k.toBlob(done, png ? "image/png" : "image/jpeg", .85); });
}
const forget = (n) => { if (urls.has(n)) { URL.revokeObjectURL(urls.get(n)); urls.delete(n); } }, weight = () => [...media.values()].reduce((n, b) => n + b.size, 0), big = (n) => (n < 1e5 ? $t("{n} KB", { n: Math.max(1, round(n / 1e3)) }) : $t("{n} MB", { n: (n / 1e6).toLocaleString(LANG, { minimumFractionDigits: 1, maximumFractionDigits: 1, useGrouping: false }) }));
async function keepFile(name, blob) { await putBy(); const old = fileOf(name); if (old) { media.delete(old); forget(old); } media.set(name, blob); if (low(name) === "icon.png") thumbs(); if (low(name) === "skin.css") sheet = await blob.text(); run.last = ""; if (readOnly) return name; if (stored) { if (old && old !== name) await shelf.dropFile(rec.id, old); await shelf.putFile(rec.id, name, blob); } await touched(); return name; }
const goneSays = (n) => { const u = usedIn(n).length; return u ? $t("{n} passage has a line for it, which then shows no file. This can't be undone.|{n} passages have a line for it, which then shows no file. This can't be undone.", { n: u }) : $t("This can't be undone."); };
async function dropMedia(n) { await putBy(); media.delete(n); if (low(n) === "icon.png") thumbs(); if (low(n) === "skin.css") sheet = ""; forget(n); run.last = ""; if (stored && !readOnly) await shelf.dropFile(rec.id, n); await touched(); }
const MOST = { sound: 2e7, video: 2e7, font: 2097152, style: 262144 };
// takes files in: the names they have in the story, those that can't be told. A picture called icon is the thumbnail, as one chosen in Info is, whatever its kind and size;
// one for a line of a passage isn't, and has a name of its own
async function addFiles(list, line = false) {
  const out = [];
  for (const f of list) try {
    let kind = Object.keys(KIND).find((k) => KIND[k].test(f.name)), name = plainName(f.name), blob = f; if (!kind && !/^image\//.test(f.type)) throw new Error($t("{file} can't be used: pictures, MP3 sounds and MP4 videos can.", { file: f.name }));
    if (line && /^icon\.\w+$/.test(name)) { let n = 2; const other = () => name.replace(/^icon/, `icon-${n}`), had = () => [...media.keys()].some((k) => k.startsWith(`icon-${n}.`)); while (had()) n++; name = other(); }
    if ((!kind || kind === "picture") && /^icon\.\w+$/.test(name)) { let pic; try { pic = await shrink(f, 512, true, true); } catch { throw new Error($t("{file} isn't a picture this browser can read.", { file: f.name })); } await keepFile("icon.png", pic); if (name === "icon.png" || !usedIn(name).length) { out.push("icon.png"); continue; } }
    if (!kind || (kind === "picture" && f.size > 1500000)) { try { blob = await shrink(f, 1600); } catch { throw new Error($t("{file} isn't a picture this browser can read.", { file: f.name })); } name = name.replace(/\.\w+$/, "") + ".jpg"; kind = "picture"; }
    if (blob.size > (MOST[kind] || 2097152)) throw new Error($t("{file} is too large: {size}. {most} is the most.", { file: f.name, size: big(blob.size), most: kind === "style" ? $t("{n} KB", { n: 256 }) : big(MOST[kind] || 2e6) }));
    if (weight() + blob.size > FULL) toast($t("The story is over {size}, the most the library takes.", { size: big(FULL) })); await keepFile(name, blob); out.push(name);
  } catch (e) { toast(e.message); }
  if (out.length) { draw(); show(true); } return out;
}
const kindIs = (n) => Object.keys(KIND).find((k) => KIND[k].test(n)), idle = () => shelf.idle([whole(), JSON.stringify(rec.tr || ""), ...Object.values(rec.others || {})].join("\n"), [...media.keys()], sheet), spare = () => [...idle()].reduce((n, k) => n + media.get(k).size, 0), usedIn = (n) => P.filter((p) => low(live(p.text)).includes(low(n)));
const LINES = { picture: [[$n("Add as picture"), "picture", "@: [picture FILE]"]], video: [[$n("Add as video"), "film", "@: [video FILE]"]], sound: [[$n("Add as voice memo"), "mic", "@: [voice FILE]"], [$n("Add as sound effect"), "sound", "[sound FILE]"], [$n("Add as music"), "music", "[music FILE]"]] };
// writes a line from a panel into the passage in use, after the line the cursor is in; how "within": at the cursor itself. A panel that covers the passage goes
function writeLine(line, at = win(open) || wins.at(-1), how = "put") { if (at) { if (covers()) noPanels(); at[how](line); return; } if (sel.size === 1) { openIt([...sel][0]); win(open)[how](line); return; } toast($t("Open the passage it goes into first.")); }
function filesPanel() {
  const names = [...media.keys()].sort((a, b) => a.localeCompare(b)), no = idle(), s = side($t("Pictures and sounds"), `<div class="stack"><button class="edge" id="fAdd" style="min-height:44px">${$t("Add files …")}</button><p class="note" style="margin:0">${$t("Or drop them anywhere on this page. On an open passage, the line for it is written too. Large photos are made smaller.")}</p>${no.size ? `<button class="edge" id="fIdle" style="min-height:44px">${$t("Delete unused media")}</button>` : ""}${names.map((n, i) => { const k = kindIs(n); return `<div class="file" data-f="${i}">${k === "picture" ? `<img class="thumb" src="${url(n)}" alt="">` : `<span class="thumb">${svg({ sound: "sound", video: "film", font: "type", style: "palette" }[k] || "note")}</span>`}<b>${esc(n)}</b>${(LINES[k] || []).map((l, j) => ib(l[1], $t(l[0]), `data-l="${j}"`)).join("")}${ib("copy", $t("Copy filename"), "data-copy")}${ib("trash", $t("Delete"), "data-gone")}<small>${!no.has(n) ? big(media.get(n).size) : $t("{size}. Not used", { size: big(media.get(n).size) })}</small></div>`; }).join("")}<p class="note" style="margin:0">${names.length ? $t("{used} of {most}.", { used: big(weight()), most: big(FULL) }) : ""}</p></div>`, "pFiles");
  $("fAdd").onclick = async () => { await addFiles(await choosing("image/*,audio/mpeg,video/mp4,.mp3,.mp4,.woff2,.woff,.ttf,.otf,.css", true)); filesPanel(); };
  if (no.size) $("fIdle").onclick = () => { const l = names.filter((n) => no.has(n)), few = l.slice(0, 12).join(", ") + (l.length > 12 ? " …" : ""); sure($t("Delete {n} unused file ({size})?|Delete {n} unused files ({size})?", { n: l.length, size: big(spare()) }), `${few}\n${$t("This can't be undone.")}`, () => tried(async () => { for (const n of l) await dropMedia(n); show(true); filesPanel(); })); };
  s.querySelectorAll("[data-f]").forEach((d) => { const n = names[d.dataset.f], k = kindIs(n); d.querySelectorAll("[data-l]").forEach((b) => { b.onclick = () => writeLine(LINES[k][b.dataset.l][2].replace("FILE", () => n)); }); d.querySelector("[data-copy]").onclick = () => copied(n); d.querySelector("[data-gone]").onclick = () => { sure($t("Delete {file}?", { file: n }), goneSays(n), () => tried(async () => { await dropMedia(n); draw(); show(true); filesPanel(); })); }; });
}
shows("bFiles", filesPanel);
for (const v of ["dragenter", "dragover"]) addEventListener(v, (e) => { if ([...(e.dataTransfer?.types || [])].includes("Files")) { e.preventDefault(); document.body.classList.add("over"); } });
addEventListener("dragleave", (e) => { if (!e.relatedTarget) document.body.classList.remove("over"); });
addEventListener("drop", (e) => { const l = [...(e.dataTransfer?.files || [])]; document.body.classList.remove("over"); if (!l.length) return; e.preventDefault(); const w = win(+e.target.closest?.("[data-win]")?.dataset.win);
  tried(async () => { const by = (re) => l.find((f) => re.test(f.name)), story = by(/\.(?:zip|twee|tw)$/i) || by(/\.apk$/i) || (l.length < 2 ? by(/\.html?$/i) : null); if (story) return bring(story); const got = await addFiles(l, !!w); if (w) for (const n of got) { const k = kindIs(n), line = LINES[k]?.[k === "sound" && media.get(n).size > 2097152 ? 2 : k === "sound" ? 1 : 0]; if (line) writeLine(line[2].replace("FILE", () => n), w); } else if (got.length) filesPanel(); }); });

/* on to the pages that publish it or make an app of it, which read it from the shelf and write the address and the keys back */
async function handOver(to, sureOf) {
  if (to === "publish" && halted()) return;
  const slip = worth(); if (slip && !sureOf) { const s = side(to === "app" ? $t("Make an Android app") : $t("Publish"), `<div class="stack">${slip}<button class="go" id="goOn" style="min-height:44px">${$t("Continue anyway")}</button></div>`); $("goOn").onclick = () => handOver(to, true); return s; }
  await tried(async () => { if (!stored) await touched(); await save(); if (readOnly) throw new Error($t("This story is open in another tab. Go on from there.")); if (trouble) throw new Error(trouble); location.href = `../${to}/#story=${rec.id}`; });
}
// what keeps the story from being published is said instead, with the passages to mend
function halted() { const l = halts(); if (l.length) side($t("Publish"), `<div class="stack"><p style="margin:0">${$t("The story can't be published yet:")}</p>${l.map(([why, at]) => `<div class="worth"><b>${esc(why)}</b>${at.map((p) => `<button type="button" data-to="${p.id}"><b>${esc(p.title)}</b></button>`).join("")}</div>`).join("")}</div>`); return l.length > 0; }
const publishing = async () => { await player; if (!halted() && await account.need()) await handOver("publish"); };

// a keyboard on the screen takes its room from the page, so that what is typed stays in sight (Safari lays it over the page)
// a keyboard on the screen covers the page's end in some browsers, others make the page shorter: either way the page ends above it. With
// little height left (short, tiny) a passage's window gives up what isn't needed to write, so its buttons at the bottom stay in view
// While it is there, what stands along the bottom of the map is hidden, and the windows have its room (typed). Where the page is made shorter,
// only the lost height tells, and that something is being typed in
let highest = [0, 0], was = false, still = 0; const fits = () => { const v = window.visualViewport, h = v ? v.height * v.scale : innerHeight, over = h < innerHeight - 80, touch = matchMedia("(pointer:coarse)").matches; document.body.style.height = over ? h + "px" : "";
  document.body.classList.toggle("short", touch && h <= 520); document.body.classList.toggle("tiny", touch && h <= 300);
  highest = [innerWidth, Math.max(innerHeight, highest[0] === innerWidth ? highest[1] : 0)]; const types = document.activeElement?.matches("textarea,input:not([type=checkbox],[type=color],[type=range]),iframe"), typed = touch && (over || (types && innerHeight < highest[1] - 120));
  clearTimeout(still); if (!types) still = setTimeout(() => { highest = [innerWidth, innerHeight]; }, 1000); // (a window made lower by hand has no more than that)
  if (document.body.classList.toggle("typed", typed) !== was) { was = typed; layout(); } if (over && v.scale < 1.01) scrollTo(0, 0); };
if (window.visualViewport) for (const v of ["resize", "scroll"]) visualViewport.addEventListener(v, fits); addEventListener("resize", fits); for (const k of ["focusin", "focusout"]) addEventListener(k, () => setTimeout(fits)); fits();

(async () => {
  let first = false; document.body.classList.remove("fold"); try {
    const last = localStorage.getItem("campfires-editor"), r = (last && await shelf.get(last)) || (await shelf.list())[0]; if (r) await load(r, await shelf.files(r.id)); else { await load(...await starter(), true); first = !(AT && sessionStorage.getItem("campfires-out")); }
  } catch (e) { try { await load(...blank(), true); } catch (x) { /* told below */ } toast(e.message || String(e)); }
  await tried(async () => { const out = AT && sessionStorage.getItem("campfires-out"); if (out) { sessionStorage.removeItem("campfires-out"); await go(...JSON.parse(out)); } }); // (from the publish page)
  if (first) { let told = "1"; try { told = localStorage.getItem("campfires-tour"); localStorage.setItem("campfires-tour", "1"); } catch (e) { /* no storage: it would come each time */ } if (!told) tour(); }
  // (on a touch screen the keyboard and the tabs change the height alone: the view stays)
  cloud?.start({ open: () => (readOnly ? null : rec?.id), flush,
    // another version of the open story: from another device, or the one its author chose. (Nothing is typed between the last look and this)
    place: async (r, m, still) => { await loading; await flush(); const s = rec?.changed + rec?.sum; if (rec?.id !== r.id || !await still() || rec?.id !== r.id || rec.changed + rec.sum !== s || whole() !== rec.text) return false; readOnly = true; try { await shelf.keep(r, m); } catch (e) { readOnly = false; throw e; } await load(await shelf.get(r.id), m); toast($t("The version from your other device is open.")); return true; },
    removed: async (id, still) => { await loading; if (rec?.id !== id) return true; if (still) { await flush(); const s = rec?.changed + rec?.sum; if (rec?.id !== id || !await still() || rec?.id !== id || rec.changed + rec.sum !== s || whole() !== rec.text) return false; } await dropHere(id); return true; } });
  cloud?.on(() => { tell(); warned(); if ($("mine")?.isConnected && !$("side").hidden) shelved(); if (rec && cloud.asked(rec.id) && askedOf !== rec.id + cloud.asked(rec.id).row.rev) which(rec.id); });
  let wide = 0; new ResizeObserver(() => { const w = map.clientWidth, same = w === wide && matchMedia("(pointer:coarse)").matches; wide = w; sync(); layout(); if (!wins.length && !same) fit(); else if (P.length) place(); }).observe(map);
  // the bar at the top lets the map be moved through its gap, unless there's none: then it scrolls
  const head = document.querySelector("header"), overflow = new ResizeObserver(() => head.classList.toggle("full", head.scrollWidth > head.clientWidth) || playing() && LIVE.usual !== barWide() && layout()); for (const e of [head, ...head.children]) overflow.observe(e);
})();
