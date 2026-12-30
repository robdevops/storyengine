// The site in other languages. The pages, their scripts and the library are written in English, and site/words/LANG.json has
// what each English text is in that language. site.js makes the pages of a language with it, in a folder of their own.
//
//   node scripts/words.js          checks every language, and says what is missing, left over or doesn't fit
//   node scripts/words.js list     prints every English text, as JSON: {text: [the files it is in]}
//
// A text is what stands between two tags of a page, its inline tags as <x1>…</x1> (their order can change, not their number);
// what a script gives to $t("…") or $n("…"); or what the library refuses with. {name} is filled in when it is shown, and
// "{n} line|{n} lines" has a form for each number, in Intl.PluralRules' order: one, few, many, other, those the language has.
"use strict";
const fs = require("fs"), path = require("path"), ROOT = path.join(__dirname, "..");

const LANGS = { de: "Deutsch", es: "Español", fr: "Français", ja: "日本語", ko: "한국어", ru: "Русский", zh: "中文" };
const GUIDES = "https://github.com/robdevops/storyengine/blob/main/docs/campfire/"; // (in another language: a folder of that name in there)
const PAGES = { index: "", write: "write/", publish: "publish/", stories: "stories/", author: "by/", settings: "settings/", edit: "edit/", app: "app/" }; // file: address
const SCRIPTS = ["write", "library", "passkey", "account", "drafts", "cards", "own", "shelf", "story", "translate", "apk", "oneskin", "twee", "words"];

/* a page as a tree */
const VOID = new Set("area base br col embed hr img input link meta source track wbr".split(" ")), OPAQUE = new Set(["script", "style", "svg", "iframe"]);
const INLINE = new Set("a abbr b br button code em i kbd small span strong u svg".split(" ")), SAID = ["placeholder", "aria-label", "title", "alt", "label"];
function parse(html) {
  const root = { kids: [] }, open = [root], at = /<!--[^]*?-->|<!DOCTYPE[^>]*>|<\/([a-zA-Z][\w-]*)\s*>|<([a-zA-Z][\w-]*)((?:\s+[^\s=>/]+(?:=(?:"[^"]*"|[^\s">]+))?)*)\s*\/?>/g; let last = 0, m;
  const text = (to) => { if (to > last) open.at(-1).kids.push({ text: html.slice(last, to) }); };
  while ((m = at.exec(html))) {
    text(m.index); last = at.lastIndex;
    if (m[1]) { const n = open.findLastIndex((x) => x.tag === m[1].toLowerCase()); if (n > 0) { open[n].end = m[0]; open.length = n; } else open.at(-1).kids.push({ raw: m[0] }); continue; }
    if (!m[2]) { open.at(-1).kids.push({ raw: m[0] }); continue; }
    const tag = m[2].toLowerCase(), e = { tag, start: m[0], end: "", kids: [] }; open.at(-1).kids.push(e);
    if (OPAQUE.has(tag)) { const to = html.indexOf(`</${tag}>`, last); if (to < 0) throw new Error(`a <${tag}> has no end`); const end = to + tag.length + 3; e.kids.push({ raw: html.slice(last, to) }); e.end = `</${tag}>`; last = at.lastIndex = end; } else if (!VOID.has(tag) && !m[0].endsWith("/>")) open.push(e);
  }
  text(html.length); return root;
}
const letters = (s) => /\p{L}{2}/u.test(s.replace(/&\w+;|<\/?x\d+\/?>/g, " "));

// a page with each of its texts as say(text) gives it. attr: for the start of a tag
function through(html, say, attr = (s) => s) {
  const start = (e) => attr(e.start.replace(/ ([\w-]+)="([^"]*)"/g, (x, k, v) => ((SAID.includes(k) || k === "content" && /name="description"|property="og:(title|description)"/.test(e.start)) && letters(v) ? ` ${k}="${say(v)}"` : x)), e);
  const whole = (n) => n.text ?? n.raw ?? start(n) + n.kids.map(whole).join("") + n.end;
  // a run of text and inline tags is one text; where only tags stand side by side, each has its own
  function run(nodes, keep) {
    if (!nodes.some((n) => n.text?.trim())) return nodes.map((n) => (n.tag ? one(n, keep) : whole(n))).join("");
    if (!keep && nodes.filter((n) => n.text?.trim()).every((n) => !letters(n.text))) return nodes.map((n) => (n.tag ? one(n) : whole(n))).join("");
    const tags = [], flat = (l) => l.map((n) => { if (n.text != null) return n.text; if (n.raw != null) { tags.push([n.raw, ""]); return `<x${tags.length}/>`; }
      if (OPAQUE.has(n.tag) || VOID.has(n.tag)) { tags.push([whole(n), ""]); return `<x${tags.length}/>`; } tags.push([start(n), n.end]); const at = tags.length; return `<x${at}>${flat(n.kids)}</x${at}>`; }).join("");
    const all = flat(nodes), lead = /^\s*/.exec(all)[0], tail = /\s*$/.exec(all)[0], text = keep ? all.trim() : all.trim().replace(/\s+/g, " "); if (!letters(text)) return nodes.map(whole).join("");
    return lead + say(text).replace(/<(\/?)x(\d+)(\/?)>/g, (x, end, n) => tags[n - 1].at(end ? 1 : 0)) + tail;
  }
  function one(e, keep) { return OPAQUE.has(e.tag) || /\stranslate="no"/.test(e.start) ? whole(e) : start(e) + kids(e, keep || e.tag === "pre") + e.end; }
  function kids(e, keep) {
    let out = "", some = []; const done = () => { if (some.length) out += run(some, keep); some = []; };
    for (const n of e.kids) if (n.text != null || INLINE.has(n.tag)) some.push(n); else { done(); out += n.raw ?? one(n, keep); }
    done(); return out;
  }
  return kids(parse(html));
}

/* every text there is */
const string = (s) => JSON.parse(`"${s}"`);
function texts(pages = true) {
  const all = {}, add = (t, f) => { (all[t] ||= []).includes(f) || all[t].push(f); }, read = (f) => fs.readFileSync(path.join(ROOT, f), "utf8");
  const code = (s, f) => { for (const m of s.matchAll(/\$[tn]\("((?:[^"\\]|\\.)*)"/g)) add(string(m[1]), f); };
  for (const p of Object.keys(PAGES)) { const f = `site/${p}.html`, s = read(f); if (pages) through(s, (t) => { add(t, f); return t; }); code(s, f); }
  for (const p of SCRIPTS) code(read(`site/${p}.js`), `site/${p}.js`);
  for (const f of ["site/404.html", "scripts/site.js", "library/open.js", "web/player.html"]) code(read(f), f); // (site.js and player.html: what the reader of stories says)
  const w = read("library/worker.js"); code(w, "library/worker.js"); for (const m of w.matchAll(/refuse\(\d+, "((?:[^"\\]|\\.)*)"/g)) add(string(m[1]), "library/worker.js");
  return all;
}

/* a page in a language */
const words = (lang) => { const f = path.join(ROOT, "site/words", lang + ".json"); return fs.existsSync(f) ? JSON.parse(fs.readFileSync(f, "utf8")) : {}; };
// name: its key in PAGES. English stays at the top; the rest of the site (styles, scripts, the player) is there once, for all
function pageIn(html, name, lang) {
  const at = PAGES[name], home = "https://campfires.ink/", w = lang === "en" ? {} : words(lang);
  const other = ["en", ...Object.keys(LANGS)].map((l) => `<link rel="alternate" hreflang="${l}" href="${home}${l === "en" ? "" : l + "/"}${at}">`).join("\n");
  html = html.replace(/<link rel="canonical"[^>]*>/, (x) => `${x}\n${other}\n<link rel="alternate" hreflang="x-default" href="${home}${at}">`);
  if (lang === "en") return html;
  const mine = new Set(Object.values(PAGES)), up = at ? "../" : "";
  const link = (v) => {
    if (v.startsWith(GUIDES)) return `${GUIDES}${lang}/${v.slice(GUIDES.length)}`;
    if (/^(?:[a-z]+:|#|\/|$)/.test(v)) return v === home + at ? `${home}${lang}/${at}` : v;
    const [, file, rest] = /^([^#?]*)(.*)$/.exec(v), to = path.posix.normalize(path.posix.join(at || ".", file)).replace(/^\.\/?$/, "");
    return mine.has(to) || to === "words.js" ? v : `${up}../${to}${rest}`;
  };
  return through(html, (t) => w[t] ?? t, (s) => s.replace(/^<html lang="en"/, `<html lang="${lang === "es" ? "es-419" : lang}"`).replace(/ (href|src)="([^"]*)"/g, (x, k, v) => ` ${k}="${link(v)}"`));
}
// words.js of a language
const script = (source, lang) => source.replace('LANG = "en"', `LANG = "${lang}"`).replace("WORDS = {}", () => `WORDS = ${JSON.stringify(lang === "en" ? {} : Object.fromEntries(Object.entries(words(lang)).filter(([k]) => coded().has(k))))}`).replace("LANGS = {}", () => `LANGS = ${JSON.stringify({ en: "English", ...LANGS })}`);
let kept; const coded = () => (kept ||= new Set(Object.keys(texts(false)))); // (what the scripts and the library say)

/* the check */
const marks = (t) => [...t.matchAll(/<\/?x\d+\/?>|\{\w+\}/g)].map((m) => m[0]).sort().join(" ");
function faults(lang) {
  const all = texts(), w = words(lang), out = [], kinds = new Intl.PluralRules(lang).resolvedOptions().pluralCategories.length;
  for (const t of Object.keys(all)) {
    if (!(t in w) || !w[t].trim()) { out.push(`missing: ${t}`); continue; }
    const many = t.includes("|") && /\{n\}/.test(t), a = many ? t.split("|") : [t], b = many ? w[t].split("|") : [w[t]];
    if (many && b.length !== kinds) out.push(`${b.length} forms, not ${kinds}: ${t}`);
    if (b.some((x) => !a.some((y) => marks(y) === marks(x)))) out.push(`other tags or {names}: ${t}`);
  }
  for (const t of Object.keys(w)) if (!(t in all)) out.push(`left over: ${t}`);
  return out;
}

if (require.main === module) {
  if (process.argv[2] === "list") console.log(JSON.stringify(texts(), null, 1));
  else { let n = 0; for (const l of Object.keys(LANGS)) { const f = faults(l); n += f.length; console.log(`${l}: ${f.length ? f.length + " faults" : "good"}`); for (const x of f.slice(0, 20)) console.log("  " + x.slice(0, 160)); } process.exit(n ? 1 : 0); }
}
module.exports = { LANGS, PAGES, through, texts, pageIn, script, faults, words };
