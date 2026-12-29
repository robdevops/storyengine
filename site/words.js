/* The language of the page. scripts/words.js says how the texts are translated, and scripts/site.js fills in the three below
   for each language. Load it first, in the page's head. */
"use strict";
const LANG = "en", LANGS = {}, WORDS = {};
// the top of the site, where the files are that every language shares
const HOME = new URL(LANG === "en" ? "./" : "../", document.currentScript.src).href;
const COUNT = new Intl.PluralRules(LANG), FORMS = ["zero", "one", "two", "few", "many", "other"].filter((k) => COUNT.resolvedOptions().pluralCategories.includes(k));
// a text of the page's own in its language, given as "{n} line|{n} lines" and { n: 2 }, for example. What is filled in is put in as it is: escape it for HTML
const $t = (text, fill = {}) => {
  let s = Object.hasOwn(WORDS, text) ? WORDS[text] : text;
  if ("n" in fill && s.includes("|")) { const l = s.split("|"); s = l[FORMS.indexOf(COUNT.select(Math.abs(fill.n)))] ?? l.at(-1); }
  return s.replace(/\{(\w+)\}/g, (x, k) => (k in fill ? fill[k] : x));
};
// the guides, which are on GitHub in every language too
const GUIDE = "https://github.com/robdevops/storyengine/blob/main/docs/campfire/" + (LANG === "en" ? "" : LANG + "/");
const $n = (text) => text; // one that is given to $t later, in a table for example: this only marks it

// The same page in another language. What was chosen is kept; until then it is the browser's, for one that comes to the English page
const inLanguage = (lang) => { const at = location.href.slice(new URL(LANG === "en" ? "./" : `${LANG}/`, HOME).href.length); return `${HOME}${lang === "en" ? "" : lang + "/"}${at}`; };
const chooseLanguage = (lang) => { try { localStorage.setItem("campfires-language", lang); } catch (e) { /* (then for this page only) */ } if (lang !== LANG) location.href = inLanguage(lang); };
// a select with every language, for a menu or the top of a page
function languagePicker() {
  const s = document.createElement("select"); s.id = "language"; s.setAttribute("aria-label", $t("Language")); s.lang = "";
  for (const [k, v] of Object.entries(LANGS)) { const o = new Option(v, k, k === LANG, k === LANG); o.lang = k; s.append(o); }
  s.addEventListener("change", () => chooseLanguage(s.value)); return s;
}
if (LANG === "en" && window === top) {
  let to = null; try { to = localStorage.getItem("campfires-language"); } catch (e) { /* (none kept) */ }
  to ||= navigator.languages.map((l) => l.toLowerCase().split("-")[0]).find((l) => l in LANGS); if (to && to !== "en" && to in LANGS) location.replace(inLanguage(to));
}
document.addEventListener("DOMContentLoaded", () => { const at = document.getElementById("languages"); if (at) at.replaceWith(languagePicker()); });
