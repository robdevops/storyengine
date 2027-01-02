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
// (chooseLanguage.first: what a page does before it is left for that, the editor's saving for example; false: it stays)
const chooseLanguage = async (lang) => { if (lang !== LANG && chooseLanguage.first && !await chooseLanguage.first()) return; try { localStorage.setItem("campfires-language", lang); } catch (e) { /* (then for this page only) */ } if (lang !== LANG) location.href = inLanguage(lang); };
// (Spanish is Latin America's here, so its flag is Mexico's, where most of its readers are)
const FLAGS = {
  en: '<path fill="#012169" d="M0 0h30v20H0z"/><path stroke="#fff" stroke-width="4" d="M0 0L30 20M30 0L0 20"/><path stroke="#c8102e" stroke-width="1.4" d="M0 0L30 20M30 0L0 20"/><path stroke="#fff" stroke-width="6.6" d="M15 0v20M0 10h30"/><path stroke="#c8102e" stroke-width="4" d="M15 0v20M0 10h30"/>',
  de: '<path fill="#000" d="M0 0h30v20H0z"/><path fill="#d00" d="M0 6.67h30v13.33H0z"/><path fill="#ffce00" d="M0 13.33h30V20H0z"/>',
  es: '<path fill="#fff" d="M0 0h30v20H0z"/><path fill="#006847" d="M0 0h10v20H0z"/><path fill="#ce1126" d="M20 0h10v20H20z"/><path fill="none" stroke="#4f7a3a" d="M12.400 9.500a2.700 2.700 0 0 0 5.200 0"/><path fill="#8c5a2b" d="M13.400 8.200l1.400-1.200 1.700.5-.4 1.500.6 1.200-1.500.9-1.500-.6z"/>',
  fr: '<path fill="#fff" d="M0 0h30v20H0z"/><path fill="#002654" d="M0 0h10v20H0z"/><path fill="#ce1126" d="M20 0h10v20H20z"/>',
  ja: '<path fill="#fff" d="M0 0h30v20H0z"/><circle cx="15" cy="10" r="6" fill="#bc002d"/>',
  ko: '<path fill="#fff" d="M0 0h30v20H0z"/><g transform="rotate(33.7 15 10)"><circle cx="15" cy="10" r="5" fill="#cd2e3a"/><path fill="#0047a0" d="M10 10a5 5 0 0 0 10 0a2.500 2.500 0 0 0-5 0a2.500 2.500 0 0 1-5 0z"/><path stroke="#000" stroke-width="0.9" d="M4.800 7.500v5M6.200 7.500v5M7.600 7.500v5M22.400 7.500v2.200M22.400 10.300v2.200M23.800 7.500v2.200M23.800 10.300v2.200M25.200 7.500v2.200M25.200 10.300v2.200"/></g><g transform="rotate(-33.7 15 10)"><path stroke="#000" stroke-width="0.9" d="M4.800 7.500v5M6.200 7.500v2.200M6.200 10.300v2.200M7.600 7.500v5M22.400 7.500v2.200M22.400 10.300v2.200M23.800 7.500v5M25.200 7.500v2.200M25.200 10.300v2.200"/></g>',
  ru: '<path fill="#fff" d="M0 0h30v20H0z"/><path fill="#0039a6" d="M0 6.67h30v13.33H0z"/><path fill="#d52b1e" d="M0 13.33h30V20H0z"/>',
  zh: '<path fill="#ee1c25" d="M0 0h30v20H0z"/><path fill="#ff0" d="M5 2L6.760 7.430L2.150 4.070L7.850 4.070L3.240 7.430zM9.140 2.510L10.390 1.080L10.220 2.970L9.250 1.340L11 2.090zM11.010 4.140L12.720 3.300L11.830 4.990L11.560 3.100L12.880 4.470zM11.040 6.730L12.940 6.660L11.440 7.830L11.960 6L12.620 7.790zM9.220 8.380L11 9.050L9.160 9.550L10.350 8.060L10.260 9.960z"/>',
};
// the languages a story can be said to be in, and what one is called on this page
const WRITTEN = "en de es fr it pt nl pl sv da nb fi cs hu ro tr ru uk el ar he hi id vi th ja ko zh".split(" "), languageName = (l) => { try { return new Intl.DisplayNames([LANG], { type: "language" }).of(l); } catch (e) { return l; } };
const flagOf = (lang) => `<svg class="flag" viewBox="0 0 30 20" aria-hidden="true">${FLAGS[lang]}</svg>`;
// a button for each language, with its flag and its own name for itself. pick(lang): what a press does
const languageButtons = (pick) => Object.entries(LANGS).map(([k, v]) => {
  const b = document.createElement("button"), name = document.createElement("span"); b.type = "button"; b.lang = k; b.innerHTML = flagOf(k); name.textContent = v; b.append(name); if (k === LANG) b.setAttribute("aria-current", "true"); b.addEventListener("click", () => pick(k)); return b;
});
// the letters of this page's language, and for the top of a page on a site without accounts, a button with them that opens a menu with the others (with accounts it is in the account's menu: account.js)
const LETTERS = LANG[0].toUpperCase() + LANG.slice(1);
function languagePicker() {
  const at = document.createElement("div"), b = document.createElement("button"), menu = document.createElement("div"), open = (on) => { menu.hidden = !on; b.setAttribute("aria-expanded", on); if (on) { const r = b.getBoundingClientRect(); menu.style.top = `${r.bottom + scrollY + 6}px`; menu.style.left = `${Math.max(8, r.right - menu.offsetWidth)}px`; } };
  at.id = "language"; menu.id = "languageMenu"; b.type = "button"; b.textContent = LETTERS; b.title = $t("Language"); b.setAttribute("aria-label", `${$t("Language")}: ${LANGS[LANG]}`); b.setAttribute("aria-controls", menu.id); open(false);
  const all = languageButtons((lang) => { open(false); b.focus(); chooseLanguage(lang); }); menu.append(...all); at.append(b); document.body.append(menu);
  b.addEventListener("click", () => { open(menu.hidden); if (!menu.hidden) (all.find((x) => x.lang === LANG) || all[0]).focus({ focusVisible: false }); });
  menu.addEventListener("keydown", (e) => { const to = { ArrowDown: 1, ArrowUp: -1 }[e.key]; if (e.key === "Escape") { open(false); b.focus(); } else if (to) { e.preventDefault(); all[(all.indexOf(document.activeElement) + to + all.length) % all.length].focus(); } });
  addEventListener("pointerdown", (e) => { if (!at.contains(e.target) && !menu.contains(e.target)) open(false); }); addEventListener("resize", () => open(false)); return at;
}
if (LANG === "en" && window === top) {
  let to = null; try { to = localStorage.getItem("campfires-language"); } catch (e) { /* (none kept) */ }
  to ||= navigator.languages.map((l) => l.toLowerCase().split("-")[0]).find((l) => l in LANGS); if (to && to !== "en" && to in LANGS) location.replace(inLanguage(to));
}
document.addEventListener("DOMContentLoaded", () => { const at = document.getElementById("languages"); if (at) at.replaceWith(languagePicker()); });
