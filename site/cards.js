/* The stories as the list and an author's page show them. Needs library.js and account.js. */
"use strict";
const names = new Intl.DisplayNames([LANG], { type: "language" }), language = (l) => { try { return names.of(l); } catch (e) { return l; } };
const el = (tag, text, name) => { const e = document.createElement(tag); if (text) e.textContent = text; if (name) e.className = name; return e; };
const linkTo = (text, href, name) => { const a = el("a", text, name); a.href = href; return a; };
// s: a story as the library lists it. by: the author's place in the address of their page, to link to it; without it, the page is theirs
function card(s, by = "") {
  const li = el("li"), row = el("div", "", "row"), title = el("h2"), words = el("div"); title.append(linkTo(s.title, `${account.AT}/${s.id}/`)); let pic;
  if (s.cover) { pic = el("img"); pic.src = `${account.AT}/${s.id}/cover?${s.changed}`; pic.alt = ""; pic.loading = "lazy"; } else { pic = el("i"); pic.append(document.querySelector("nav svg").cloneNode(true)); }
  const line = el("p", "", "soft"), author = by && linkTo(s.author, account.pageOf(by), "by"), parts = [library.name(s.genre), author, s.langs && s.langs.split(" ").map(language).join(", ")].filter(Boolean);
  if (author) author.setAttribute("aria-label", $t("Stories by {author}", { author: s.author }));
  parts.forEach((x, n) => line.append(n ? " · " : "", x)); words.append(title, line); if (s.about) words.append(el("p", s.about, "about")); row.append(pic, words); li.append(row);
  if (s.tags) { const all = el("div", "", "tags"); for (const t of s.tags.split(",")) { const a = linkTo(library.tag(t), `${account.ROOT}stories/?q=${encodeURIComponent(t)}`); a.setAttribute("aria-label", $t("Stories tagged {tag}", { tag: library.tag(t) })); all.append(a); } li.append(all); }
  return li;
}
