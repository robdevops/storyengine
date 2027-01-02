/* The author who is logged in, on every page that has <span id="account"></span> in its top bar: a button with a menu, and the
   small windows to sign up, to log in and to add a device. A passkey logs them in, and they stay so until they log out.
   What is kept in the browser for that (IndexedDB) can sign for them, but the key itself can't be read out of it: for a file of it,
   or to bring it to another device, the passkey is asked for once more (again). The library's address stands in this script's
   data-at. Needs apk.js, library.js and passkey.js; qr.js for the window that adds a device. */
"use strict";
const account = (() => {
  const AT = document.currentScript.dataset.at, ROOT = new URL(LANG === "en" ? "./" : LANG + "/", HOME).href; // (the pages in this language)
  const heard = [], tell = () => { draw(); for (const f of heard) f(me); };
  let me = null; // as passkey.js gives an author, with their {name, at (its place in the address of their page)}

  /* kept in the browser. Without IndexedDB it lasts as long as the page */
  let opened = null, stored = false; // stored: there is something to take away at the log out
  const db = () => (opened ||= new Promise((done, no) => { const r = indexedDB.open("campfires-account", 1); r.onupgradeneeded = () => r.result.createObjectStore("me"); r.onsuccess = () => { r.result.onversionchange = () => { opened = null; r.result.close(); }; r.result.onclose = () => { opened = null; }; done(r.result); }; r.onerror = () => { opened = null; no(r.error); }; }));
  const once = async (mode, f) => { const t = (await db()).transaction("me", mode), r = f(t.objectStore("me")); return new Promise((done, no) => { t.oncomplete = () => done(r.result); t.onerror = t.onabort = () => no(t.error); }); };
  const run = (mode, f) => once(mode, f).catch(() => { opened = null; return once(mode, f); }); // (a browser closes what a page has open here when the page sleeps)
  const others = window.BroadcastChannel ? new BroadcastChannel("campfires-account") : null;
  const read = async () => { const x = await run("readonly", (s) => s.get("me")).catch(() => null); me = x ? passkey.author(x) : null; if (x) stored = true; };
  const ready = read().then(tell);
  const forget = () => { try { localStorage.removeItem("campfires-page"); } catch (e) { /* (nothing is kept there) */ } }; // (author.html: their list, as they last saw it)
  if (others) others.onmessage = () => read().then(() => { if (!me) forget(); tell(); });
  async function keep(x) {
    me = x; const { sign, ...kept } = x || {}; if (!x) forget();
    const done = await run("readwrite", (s) => (x ? s.put(kept, "me") : s.delete("me"))).then(() => true, () => false); if (x && done) stored = true;
    if (!x && !done && stored) dialog($t("Log out"), (d) => d.append(el("p", "bad", $t("This browser still keeps your account. Close its other tabs and log out once more, or clear this site's data in its settings.")))); if (others) others.postMessage(""); tell();
  }
  // what the library says of an author (name, at), who has perhaps logged out since: it can have been changed on another device
  const know = async (who, x) => { if (me && me.by === who.by && x.name && (x.name !== me.name || x.at !== me.at)) { passkey.call(who, x.name); await keep({ ...me, name: x.name, at: x.at }); } };
  // who has just used their passkey: they are logged in, or get the window that asks for the name they don't have yet
  let waiting = null; // (one without a name, until they choose it)
  const nameless = (who) => { try { localStorage.setItem("campfires-author", "1"); } catch (e) { /* (then sign up is offered first) */ } waiting = who; return () => naming(who); };
  const settle = async (who, x) => { nameless(who); waiting = null; why = ""; await keep({ ...who, name: x.name, at: x.at }); if (lone && !asking) ask(async () => {}); return me; }; // (they closed the window before the library had answered: the question still comes)
  const come = async ({ who }) => { const x = await library.call(AT, "author", who, { do: "me" }); lone = !!x.lone; return x.name ? settle(who, x) : nameless(who); };
  let lone = false, risked = ""; // lone: the passkey they have just logged in with is their only one, and on one device; risked: who went on without a second one, until they have published
  const enter = async (it) => { const next = await come(it); return typeof next === "function" ? ask(next) : next; };
  let why = ""; // the reason they were logged out, if they didn't do it themselves
  const out = () => { why = ""; return keep(null); }, lost = (who, words) => { if (me && who && who.by === me.by) { why = words; keep(null); } }; // (the library doesn't know this passkey any more)
  // the passkey once more, right after a press: {text, who}, the key itself
  const again = async () => { const was = me, x = await passkey.use(AT, was); if (x.who.spki.join() !== was.spki.join()) throw new Error($t("This passkey is another author's.")); return x; };

  /* the windows */
  const el = (tag, name, ...kids) => { const e = document.createElement(tag); if (name) e.className = name; e.append(...kids.filter(Boolean)); return e; };
  const press = (words, go, name = "") => { const b = el("button", name, words); b.type = "button"; b.addEventListener("click", go); return b; };
  // fill(box, close) puts in what the window shows. Gives what it was closed with
  function dialog(title, fill) {
    return new Promise((done) => {
      const d = el("dialog", "acc"), h = el("h2", "", title); let got = null; h.id = "accTitle"; d.setAttribute("aria-labelledby", h.id); const x = press("×", () => d.close(), "x"); x.setAttribute("aria-label", $t("Close"));
      d.append(h); fill(d, (v) => { got = v; d.close(); }); d.append(x); d.addEventListener("close", () => { d.remove(); done(got); }); document.body.append(d); d.showModal();
    });
  }
  // an error is said in the window it belongs to
  const speaker = () => { const p = el("p", "bad"); p.setAttribute("role", "status"); return p; };
  const doing = (d, said, go) => async () => { const all = [...d.querySelectorAll("button:not(.x)")]; for (const b of all) b.disabled = true; said.textContent = ""; try { await go(); } catch (e) { said.textContent = e.message || String(e); } for (const b of all) b.disabled = false; };
  const signUp = () => (waiting ? naming(waiting) : dialog($t("Sign up"), (d, close) => {
    const said = speaker(); d.append(el("p", "", $t("No email and no password: a passkey stands in for them. That is your fingerprint, face or screen lock.")),
      ...(passkey.can ? [press($t("Make a passkey"), doing(d, said, async () => close(nameless((await passkey.make(AT)).who))), "main"), said] : [el("p", "bad", $t("This browser can't make passkeys. Open this page in a newer one."))]),
      el("p", "", $t("Signed up already?") + " ", press($t("Log in"), () => close(logIn), "words")));
  }));
  // the name of a new author, once their passkey is made. While they type, it says when a name is taken
  const naming = (who) => dialog($t("Choose your name"), (d, close) => {
    const said = speaker(), input = el("input"); let turn = 0, wait = 0; input.type = "text"; input.maxLength = 40; input.autocomplete = "off";
    input.addEventListener("input", () => {
      const mine = ++turn, name = input.value.trim(); clearTimeout(wait); said.textContent = ""; if (!name) return;
      wait = setTimeout(() => library.send(AT + "/api/name", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ name }) }).catch((e) => { if (mine === turn && [400, 409].includes(e.status)) said.textContent = e.message; }), 400);
    });
    const go = press($t("Save"), async () => {
      clearTimeout(wait); turn++; await doing(d, said, async () => { const name = input.value.trim(); if (!name) throw new Error($t("Type a name first.")); let x = await library.call(AT, "author", who, { do: "me" }); if (!x.name) x = await library.call(AT, "author", who, { do: "profile", name }); passkey.call(who, x.name); close(await settle(who, x)); /* (chosen on another device meanwhile: that one stays) */ })(); if (d.isConnected) input.focus();
    }, "main"); input.addEventListener("keydown", (e) => { if (e.key === "Enter" && !e.isComposing) go.click(); });
    d.append(el("label", "", $t("Your name or alias (publicly visible)"), input), said, go);
  });
  const logIn = () => dialog($t("Log in"), (d, close) => {
    const said = speaker(); d.append(el("p", "", $t("Your fingerprint, face or screen lock opens your account, on every device that shares your passkeys.")));
    d.append(...(passkey.can ? [press($t("Use my passkey"), doing(d, said, async () => close(await come(await passkey.use(AT)))), "main"), said] : [el("p", "bad", $t("This browser can't make passkeys. Open this page in a newer one."))]),
      el("p", "", $t("Is your passkey on a different device? Log in to campfires there, open Settings in the account menu, and press “{add}”.", { add: $t("Add another device") })), el("p", "", $t("New here?") + " ", press($t("Sign up"), () => close(signUp), "words")));
  });
  let asking = null; // (a second press while a window is open)
  const ask = (first) => (asking ||= (async () => { for (let next = first; typeof next === "function";) next = await next(); if (me && lone) { lone = false; await second(); } return me; })().finally(() => { asking = null; }));
  heard.push((x) => { if (x) waiting = null; if (x && asking) for (const d of document.querySelectorAll("dialog.acc:not(.second)")) d.close(); }); // (logged in, here or in another tab)
  // the author, once they are logged in; nothing if they close the window
  const need = async () => { await ready; let had = false; try { had = !!localStorage.getItem("campfires-author"); } catch (e) { /* (not known) */ } return me || ask(had && !waiting ? logIn : signUp); };

  // They go on with one device. They are asked again at the next log in, and at each publish (go)
  const risk = async () => { const { by } = me; await library.call(AT, "author", me, { do: "alone" }); risked = by; tell(); };
  // Asks for a second device. Gives true when there is one, or they go on without it
  const second = async () => {
    const next = await dialog($t("Add a second device"), (d, close) => {
      const said = speaker(); d.classList.add("second"); d.append(el("p", "", $t("Your passkey is on one device alone, and without it you could never change your stories again. A passkey that iCloud or your Google account keeps for you is enough by itself.")),
        press($t("Add another device"), () => close(device), "main"), el("p", "", press($t("I accept the risks, proceed without it"), doing(d, said, async () => { await risk(); close(true); }), "words")), said);
    }); return next === device ? !!await device() : !!next;
  };
  // before each publish: whether it goes on. published: the next one asks again
  const go = async () => risked === me.by || !(await library.call(AT, "author", me, { do: "me" })).lone || second(), published = () => { risked = ""; };

  // Brings the key to another device, by a link that works once. The passkey is asked for as the window opens. Gives true when that device is seen to be added
  const device = () => dialog($t("Add another device"), (d, close) => {
    const code = typeof qr === "undefined" ? fetch_("qr.js").catch(() => {}) : null; // (the editor has no other use for it)
    const said = speaker(), run = doing(d, said, async () => {
      try {
        const key = await again(), before = (await library.call(AT, "author", me, { do: "me" })).passkeys, link = `${HOME}settings/#device=${await passkey.lend(AT, key)}`, a = el("a", "", link.replace(/^https?:\/\//, "")), shown = el("p", "link", a); a.href = link; await code;
        const copy = press($t("Copy the link"), async () => { try { await navigator.clipboard.writeText(link); copy.textContent = $t("Copied"); } catch (e) { shown.hidden = false; getSelection().selectAllChildren(a); } });
        const look = async () => { if ((await library.call(AT, "author", me, { do: "me" })).passkeys > before) close(true); };
        const drawn = typeof qr === "undefined" ? "" : qr.draw(link, $t("QR code of the link")) || ""; shown.hidden = !!drawn; // (the link itself says nothing to a person)
        box.replaceChildren(drawn, el("p", "", $t("Scan this with your other device, or open the link there.")), el("p", "", $t("Only for devices of your own: it opens your account.")),
          shown, el("div", "both", copy, press($t("Done"), doing(d, said, async () => { await look(); if (d.isConnected && d.open) said.textContent = $t("Your other device isn't added yet."); }), "main")));
        for (const s of [8, 15, 25, 40, 60, 90, 120, 180, 300, 600]) setTimeout(() => { if (d.isConnected) look().catch(() => {}); }, s * 1000);
      } catch (e) { start.hidden = false; throw e; }
    }), start = press($t("Show the code"), run, "main"), box = el("div", "stack", el("p", "", $t("Confirm with your fingerprint, face or screen lock.")), start); start.hidden = true; d.append(box, said); run();
  });

  // logs out. When their stories are in this browser too (shelf.js), it asks first whether to take them out of it, and says which
  // of them aren't in their account
  const fetch_ = (file) => new Promise((done, no) => { const s = el("script"); s.src = HOME + file; s.onload = done; s.onerror = () => no(new Error(file)); document.head.append(s); });
  let busy = false;
  async function goodbye() {
    if (busy) return; busy = true; let mine = [], older = false;
    try { if (typeof shelf === "undefined") await fetch_("shelf.js"); if (typeof drafts === "undefined") await fetch_("drafts.js"); mine = await drafts.mine(); const had = await shelf.past.ids(); older = mine.some((r) => had.has(r.id)); } catch (e) { /* (nothing can be said of them, and they stay) */ }
    if (!mine.length) { busy = false; return out(); }
    await dialog($t("Log out"), (d, close) => {
      const said = speaker(), told = el("p", "", $t("Checking which of them are in your account …")), go = async (gone) => { await (gone ? drafts.clear() : drafts.claim().catch(() => {})); await out(); close(true); };
      const both = el("div", "both", press($t("Keep local copies"), doing(d, said, () => go(false)), "main"), press($t("Delete local copies"), doing(d, said, () => go(true)))); told.setAttribute("role", "status"); both.lastChild.disabled = true;
      d.append(el("p", "", $t("Also remove your stories from this browser? Kept, they can be opened by anyone who uses it.")), told, ...(older ? [el("p", "bad", $t("Their older versions are stored only in this browser. If you choose the delete option, the older versions are gone for good."))] : []), both, said);
      Promise.race([drafts.sync(), new Promise((r) => setTimeout(r, 20000))]).catch(() => {}).then(async () => {
        const l = (await drafts.mine().catch(() => mine)).filter((r) => drafts.of(r.id) !== "ok").map((r) => r.title || "?"); if (!d.isConnected) return;
        told.className = l.length ? "bad" : ""; told.textContent = l.length ? $t("Not in your account as they are here: {titles}. Removed, they are gone for good.", { titles: new Intl.ListFormat(LANG, { style: "narrow", type: "conjunction" }).format(l) }) : $t("They are all in your account, and there when you log in again."); both.lastChild.disabled = false;
      });
    });
    busy = false;
  }

  /* the button at the top, and its menu */
  const svg = (d) => `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${d}"/></svg>`, HEAD = "M12 4.500a4 4 0 1 0 0 8a4 4 0 1 0 0-8M4.500 20.500c.8-4 3.700-6 7.500-6s6.700 2 7.500 6", PERSON = svg(HEAD);
  const ICONS = { person: HEAD, plus: "M10 4.500a4 4 0 1 0 0 8a4 4 0 1 0 0-8M2.500 20.500c.8-4 3.700-6 7.500-6s6.700 2 7.500 6M19 6v6M16 9h6", tongue: "M3 6h10M8 4v2M11 6c-1 4-4 7-7.500 8.500M5.500 9c1 2.500 3 4.500 5.500 5.500M12.500 20.500l4.200-10 4.200 10M14 17.500h5.500", dials: "M4 7h8M18 7h2M15 4a3 3 0 1 0 0 6a3 3 0 1 0 0-6M4 17h2M12 17h8M9 14a3 3 0 1 0 0 6a3 3 0 1 0 0-6", enter: "M14 4h5v16h-5M4 12h10M10 8l4 4-4 4", leave: "M10 4H5v16h5M10 12h10M16 8l4 4-4 4" };
  const initial = () => [...(me.name || "?")][0].toLocaleUpperCase(LANG);
  const button = press("", () => (menu.hidden ? show() : shut())), menu = el("div", "acc accMenu"), pageOf = (at) => `${ROOT}by/?${at}`; button.id = "account"; button.setAttribute("aria-expanded", "false"); menu.hidden = true; menu.id = "accountMenu"; button.setAttribute("aria-controls", menu.id);
  function draw() { button.classList.toggle("in", !!me); if (me) button.textContent = initial(); else button.innerHTML = PERSON; button.setAttribute("aria-label", me ? $t("Your account: {name}", { name: me.name }) : $t("Your account")); shut(); }
  const shut = () => { menu.hidden = true; button.setAttribute("aria-expanded", "false"); };
  function show() {
    const link = (words, to) => { const a = el("a", "", words); a.href = to; return a; }, then = (go) => () => { shut(); button.focus(); go(); };
    const icon = (name, e) => { e.insertAdjacentHTML("afterbegin", svg(ICONS[name])); return e; }, face = () => { const b = el("b"), i = el("i", "", initial()); i.setAttribute("aria-hidden", "true"); b.append(i, el("span", "", me.name)); return b; };
    // the language of the site: its list takes the menu's place
    const tongues = () => { menu.replaceChildren(...languageButtons((to) => { shut(); button.focus(); chooseLanguage(to); })); put(menu.querySelector("[aria-current]")); }, tongue = icon("tongue", press($t("Language"), tongues)); tongue.append(el("small", "", LETTERS)); tongue.setAttribute("aria-label", `${$t("Language")}: ${LANGS[LANG]}`);
    const put = (at) => { const r = button.getBoundingClientRect(); menu.style.top = `${r.bottom + scrollY + 6}px`; menu.style.left = `${Math.max(8, Math.min(r.right - menu.offsetWidth, document.documentElement.clientWidth - menu.offsetWidth - 8))}px`; at.focus({ focusVisible: false }); };
    menu.replaceChildren(...(me ? [face(), icon("person", link($t("Profile"), pageOf(me.at))), icon("dials", link($t("Settings"), ROOT + "settings/")), tongue, icon("leave", press($t("Log out"), then(goodbye)))] : [icon("plus", press($t("Sign up"), then(() => ask(signUp)))), icon("enter", press($t("Log in"), then(() => ask(logIn)))), icon("dials", link($t("Settings"), ROOT + "settings/")), tongue]));
    menu.hidden = false; button.setAttribute("aria-expanded", "true"); put(menu.querySelector("a,button"));
  }
  addEventListener("pointerdown", (e) => { if (!menu.hidden && !menu.contains(e.target) && !button.contains(e.target)) shut(); }); addEventListener("resize", shut);
  menu.addEventListener("keydown", (e) => { const all = [...menu.querySelectorAll("a,button")], to = { ArrowDown: 1, ArrowUp: -1 }[e.key]; if (e.key === "Escape") { shut(); button.focus(); } else if (to) { e.preventDefault(); all[(all.indexOf(document.activeElement) + to + all.length) % all.length].focus(); } });
  // the pages that need an author ask for them first
  document.addEventListener("click", async (e) => {
    const a = e.target.closest && e.target.closest("a[href]"); if (!a || me || a.target || a.href !== ROOT + "publish/" || e.defaultPrevented || e.button || e.ctrlKey || e.metaKey || e.shiftKey) return;
    e.preventDefault(); if (await need()) location.href = a.href;
  });
  const css = el("style"); css.textContent = `
#account{flex:none;width:40px;height:40px;min-height:0;padding:0;border-radius:50%;display:grid;place-items:center;background:none;color:inherit;border:0;box-shadow:inset 0 0 0 2px currentColor;font:800 18px/1 Fig,system-ui,sans-serif;cursor:pointer}#account.in{background:#f08a3c;color:#26120a;box-shadow:none}#account svg{width:24px;height:24px;margin:0;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round}
.acc{color:light-dark(#17203a,#e7ecf8);background:light-dark(#fffaf2,#17213b);font:500 16px/1.5 Fig,system-ui,sans-serif;text-align:left}.acc :is(button,input){font:600 16px/1.3 Fig,system-ui,sans-serif}.acc :focus-visible{outline:3px solid #f08a3c;outline-offset:2px}
.accMenu{position:absolute;z-index:50;min-width:190px;max-width:min(300px,90vw);padding:8px;border-radius:14px;box-shadow:0 0 0 1px light-dark(#e6d3b8,#2f3d62),0 10px 30px #0006;display:grid}.accMenu[hidden]{display:none}.accMenu b{display:flex;align-items:center;gap:12px;padding:8px 12px 8px 8px;overflow-wrap:anywhere}.accMenu i{flex:none;width:32px;height:32px;border-radius:50%;display:grid;place-items:center;background:#f08a3c;color:#26120a;font:800 15px/1 Fig,system-ui,sans-serif}.accMenu svg{flex:none;width:24px;height:24px;margin:0;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}.accMenu :is(a,button){display:flex;align-items:center;gap:16px;min-height:44px;padding:0 12px;border:0;border-radius:9px;background:none;color:inherit;text-decoration:none;font-weight:600;cursor:pointer;text-align:left;width:100%}.accMenu small{margin-left:auto;font-size:15px;font-weight:700;opacity:.75}.accMenu .flag{width:24px;height:16px;stroke:none;stroke-width:1;stroke-linecap:butt}.accMenu :is(a,button):hover,.accMenu [aria-current]{background:light-dark(#f8ecda,#24315a)}
dialog.acc{border:0;border-radius:18px;padding:24px;width:min(440px,calc(100vw - 24px));max-height:calc(100dvh - 24px);overflow-y:auto}dialog.acc::backdrop{background:#0a1022b3}.acc h2{margin:0 40px 0 0;font-size:26px;line-height:1.2}.acc p{margin:12px 0 0}.acc .bad:not(:empty){border-left:4px solid light-dark(#c02c2c,#ff8080);padding-left:12px}.acc .bad:empty{display:none}
.acc label{display:block;margin-top:14px;font-weight:700}.acc input{display:block;width:100%;max-width:none;margin-top:6px;min-height:48px;padding:0 14px;border-radius:10px;border:1px solid light-dark(#505a76,#a7b4d1);background:light-dark(#fff,#0b1122);color:inherit;font-size:17px}
dialog.acc button{min-height:46px;padding:0 18px;border:0;border-radius:10px;background:light-dark(#17203a,#e7ecf8);color:light-dark(#fff,#17203a);cursor:pointer}dialog.acc button.main{margin-top:16px;background:#f08a3c;color:#26120a}dialog.acc .both button.main{margin:0}dialog.acc button:disabled{opacity:.5}dialog.acc button.words{min-height:0;padding:0;background:none;color:inherit;text-decoration:underline}
dialog.acc button.x{position:absolute;top:14px;right:14px;width:44px;min-height:44px;padding:0;background:none;color:inherit;font-size:26px}.acc .both{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}.acc .link{font-size:15px;overflow-wrap:anywhere}.acc .link a{color:inherit}.acc .qr{display:block;width:min(236px,100%);background:#fff;fill:#000;border-radius:10px;margin-top:14px}`; document.head.append(css);
  const place = document.getElementById("account"); if (place) place.replaceWith(button); document.body.append(menu); draw();
  return { AT, ROOT, get me() { return me; }, get why() { return why; }, ready, need, again, out, lost, know, device, risk, go, published, enter, pageOf, on: (f) => { heard.push(f); return ready.then(() => f(me)); } };
})();
