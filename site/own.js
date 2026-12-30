/* What an author can do with a published story: on their own page (author.html) and on the story's (edit.html). */
"use strict";
let owned = async (gone) => {}; // set by the page: it shows all of it anew. gone: the story that was deleted just now
const ICONS = { pen: "M4 20l1-4L16 5l3 3L8 19zM14 7l3 3", map: "M9 4L3 6v14l6-2 6 2 6-2V4l-6 2zM9 4v14M15 6v14", up: "M12 16V4M7 9l5-5 5 5M4 15v5h16v-5", clock: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M12 7v5l3 2", share: "M18 8.500a3 3 0 1 0 0-6a3 3 0 1 0 0 6M6 15a3 3 0 1 0 0-6a3 3 0 1 0 0 6M18 21.500a3 3 0 1 0 0-6a3 3 0 1 0 0 6M8.600 10.500l6.800-3.500M8.600 13.500l6.800 3.500", done: "M5 12.500l4.500 4.500L19 7.500", trash: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5" };
// an icon: words are its tooltip, and whole says which story it is for
const iconOn = (e, icon, words, whole) => { e.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${ICONS[icon]}"/></svg>`; e.dataset.tip = words; e.setAttribute("aria-label", whole); return e; };
const press = (icon, words, whole, go) => { const b = el("button", "", "plain"); b.type = "button"; b.addEventListener("click", go); return iconOn(b, icon, words, whole); };
// (the editor fetches it, as it does those in its My stories)
function reopen(s, li) { try { sessionStorage.setItem("campfires-out", JSON.stringify([s, true])); location.href = account.ROOT + "write/"; } catch (e) { note(li, e.message); } }
async function remove(s, li) {
  if (await choose($t("Delete {title}? Its link stops working for everyone. For 90 days it can be brought back, under Deleted stories.", { title: s.title }), [{ label: $t("Cancel"), value: false }, { label: $t("Delete"), value: true, bad: true }]) !== true) return;
  try { note(li, ""); await account.again(); await library.call(AT, "author", account.me, { do: "delete", id: s.id }); await owned(s); } catch (e) { note(li, e.message); }
}
function olderButton(s, row) {
  const b = document.createElement("button"); b.type = "button"; b.className = "plain"; iconOn(b, "clock", $t("Older versions"), $t("Older versions of {title}", { title: s.title })); b.setAttribute("aria-expanded", "false");
  b.addEventListener("click", async () => {
    const had = row.querySelector(".older"); if (had) { had.remove(); b.setAttribute("aria-expanded", "false"); return; }
    b.disabled = true; note(row, ""); try { await olderList(s, row); b.setAttribute("aria-expanded", "true"); } catch (e) { note(row, e.message); } b.disabled = false;
  });
  return b;
}
// what came of a press, said where it was, as the page's own line is far above on a phone
function note(row, words) {
  let p = row.querySelector(":scope > .noted"); if (!words) { if (p) p.remove(); return; }
  if (!p) { p = document.createElement("p"); p.className = "noted"; p.setAttribute("role", "status"); row.append(p); } p.textContent = words;
}
async function olderList(s, row) {
  const all = (await library.call(AT, "author", account.me, { do: "versions", id: s.id })).versions, box = document.createElement("div"); box.className = "older";
  const act = (words, whole, sure, yes, go, bad) => {
    const b = document.createElement("button"); b.type = "button"; b.className = "plain"; b.textContent = words; b.setAttribute("aria-label", whole);
    b.addEventListener("click", async () => {
      if (sure && await choose(sure, [{ label: $t("Cancel"), value: false }, { label: yes, value: true, bad }]) !== true) return;
      b.disabled = true; note(row, "");
      try {
        const words = await go(), here = document.querySelector(`[data-story="${s.id}"]`); if (here) { note(here, words); here.querySelector("button,.btn2").focus(); here.scrollIntoView({ block: "nearest" }); } else say("said", words);
      } catch (e) { b.disabled = false; note(row, e.message); b.focus(); }
    });
    return b;
  };
  for (const v of all) {
    const line = document.createElement("div"), text = document.createElement("span"), dates = when.formatRange(v.since, v.until); line.className = "mine"; text.textContent = v.title === s.title ? dates : `${dates}: ${v.title}`;
    line.append(text, act($t("Bring it back"), $t("Bring back the version of {date}", { date: dates }), s.gone ? "" : $t("Bring this version back? The one readers have now is kept under Older versions."), $t("Bring it back"), async () => { await library.call(AT, "author", account.me, { do: "restore", id: s.id, until: v.until }); await owned(); return $t("{title} is back.", { title: v.title }); })); box.append(line);
  }
  if (all.length) box.append(act($t("Delete them for good"), $t("Delete the older versions of {title} for good", { title: s.title }), $t("Delete the older versions of {title} for good? This can't be undone.", { title: s.title }), $t("Delete them for good"), async () => { await account.again(); await library.call(AT, "author", account.me, { do: "clear", id: s.id }); await owned(); return $t("The older versions of {title} are gone for good.", { title: s.title }); }, true));
  else box.textContent = $t("There are no older versions."); row.append(box);
}
