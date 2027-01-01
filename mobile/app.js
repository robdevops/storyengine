// What the player has in the app, put before its own script: saves that last, notifications while the app is
// closed, the phone's back button, and the default story.
(() => {
  const C = window.Capacitor, call = (plugin, method, o) => C.nativePromise(plugin, method, o || {}), store = window.localStorage;
  const IOS = !!C.getPlatform && C.getPlatform() === "ios"; // (else Android)

  // The config turns Capacitor's requests by the phone on for `net` below alone: the page's own go as in any browser.
  if (window.CapacitorWebFetch) window.fetch = window.CapacitorWebFetch;
  const X = window.CapacitorWebXMLHttpRequest;
  if (X) { window.XMLHttpRequest = X.fullObject; for (const k of ["abort", "open", "send", "setRequestHeader", "getAllResponseHeaders", "getResponseHeader"]) X.prototype[k] = X[k]; }

  // Saves: what the page stores is kept in the app's own storage (Preferences), too, as the phone can close the app
  // before the page's is on disk. At the start what the app kept goes back in, before the player reads any.
  const set = Storage.prototype.setItem, remove = Storage.prototype.removeItem; let open = false;
  Storage.prototype.setItem = function (k, v) { set.call(this, k, v); if (open && this === store) call("Preferences", "set", { key: k, value: String(v) }); };
  Storage.prototype.removeItem = function (k) { remove.call(this, k); if (open && this === store) call("Preferences", "remove", { key: k }); };
  const ready = (async () => {
    const { keys } = await call("Preferences", "keys"), kept = new Map(); let changed = false;
    for (const key of keys) kept.set(key, (await call("Preferences", "get", { key })).value);
    if (kept.size) for (const k of Object.keys(store)) if (!kept.has(k)) { remove.call(store, k); changed = true; }
    for (const [k, v] of kept) if (store.getItem(k) !== v) { set.call(store, k, v); changed = true; }
    if (changed) { location.reload(); await new Promise(() => {}); }
    open = true;
  })();

  // Notifications: the app shows one at a time, of a list {at, title, body, chat, loud} it goes through even when closed. The
  // player gives it the list when the page is hidden; back on the screen, the list is dropped and the one shown goes. (keep: one shown while the app was in use stays.)
  // They have the picture of their story beside them, which the player tells beforehand, as a data address.
  let state = "prompt", pic = "";
  const show = (list, keep) => call("Notes", "set", { list, keep: !!keep, pic: (list.length && pic) || undefined }), ask = async (method) => { state = (await call("Notes", method)).display; return Notification.permission; };
  window.Notification = class {
    constructor(title, o) { show([{ at: Date.now(), title, body: (o && o.body) || "", chat: (o && o.data) || "", loud: !(o && o.silent) }]); }
    close() { show([]); }
    static get permission() { return state === "granted" || state === "denied" ? state : "default"; }
    static requestPermission() { return ask("requestPermissions"); }
  };
  const seen = () => { if (document.hidden) return; show([]); ask("checkPermissions"); };
  document.addEventListener("visibilitychange", seen); seen();
  addEventListener("click", () => { if (state === "prompt") ask("requestPermissions"); }, { once: true });

  // The back button closes what is on top in the player or goes back a step, and with nothing open leaves the app, still open.
  // (An iPhone has no such button, and lets no app do that.)
  const leave = () => { if (!IOS) call("App", "minimizeApp"); };
  C.addListener("App", "backButton", () => { if (!STORY_APP.back || !STORY_APP.back()) leave(); });

  // The icons of the phone's bars are dark over a chat in light colours, where the page is drawn under the bars, and light over all else.
  let icons = ""; const bars = () => {
    const el = (id) => document.getElementById(id), css = getComputedStyle(document.documentElement);
    const light = !el("cs").hidden && el("start").hidden && !el("csView").open && (IOS || parseFloat(css.getPropertyValue("--safe-area-inset-top")) > 0) && getComputedStyle(el("cs")).colorScheme === "light", style = light ? "LIGHT" : "DARK";
    if (style !== icons) call("SystemBars", "setStyle", { style: icons = style });
  };
  addEventListener("DOMContentLoaded", () => {
    const watch = new MutationObserver(bars); watch.observe(document.documentElement, { attributes: true, attributeFilter: ["style"] });
    for (const id of ["cs", "start", "csView"]) watch.observe(document.getElementById(id), { attributes: true, attributeFilter: ["style", "hidden", "open"] });
    bars();
  });

  // Links to stories published at campfires.ink (library/worker.js): campfires.ink/stories/ID, stories.campfires.ink/ID,
  // and campfire://story/ID, from the button on a story's page.
  const LIBRARY = "https://stories.campfires.ink";
  const idOf = (url) => (/^(?:https:\/\/campfires\.ink\/stories|https:\/\/stories\.campfires\.ink|campfire:\/\/story)\/([A-Za-z0-9-]{1,80})\/?(?:[?#]|$)/.exec(url || "") || [])[1] || "";

  // Whether a newer build of this app is out: the address of its .apk, or "". GitHub's release of the nightly app says its
  // number, "Build 1018" (.github/workflows/nightly.yml), and ours is the app's version. An app with an id of its own has no builds there.
  const BUILDS = "robdevops/storyengine/releases";
  const newer = async () => {
    if (IOS) return ""; const mine = await call("App", "getInfo"); if (!mine || mine.id !== "org.robstevens.campfire") return "";
    const r = await fetch(`https://api.github.com/repos/${BUILDS}/tags/nightly-android`); if (!r.ok) throw new Error("GitHub: " + r.status);
    const build = +(/\bBuild (\d+)\b/.exec((await r.json()).body || "") || [])[1]; if (!(build > +mine.build)) return "";
    return `https://github.com/${BUILDS}/download/nightly-android/campfire-engine${(await fetch("default.zip")).ok ? "-example" : ""}.apk`; // (the one with the example story stays so)
  };
  let asked = 0, told = null; // (GitHub answers 60 times an hour)

  // iOS copies such a file into the app's own folder, which the page reads by way of Capacitor. (SceneDelegate.swift empties the folder.)
  const fileOf = async (url) => { const r = await fetch(C.convertFileSrc(url)); if (!r.ok) throw new Error(r.status); return new File([await r.blob()], decodeURIComponent(url.split("/").pop())); };
  let first = ""; // the link that link() gave: Android tells of it once more, as soon as linked() listens
  // Whether links to published stories open in this app by themselves: undefined where there is no such choice (another app, or before Android 12).
  let opens; const links = async (o) => { try { opens = ((await call("Notes", "links", o)) || {}).on; } catch (e) { /* as it was */ } }; if (!IOS) links();

  window.STORY_APP = {
    library: LIBRARY, id: async () => ((await call("App", "getInfo")) || {}).id || "", // (the app's own)
    get opens() { return opens; }, setOpens(on) { opens = on; links({ on }); },
    // the link the app was started with: once, as the page can be loaded again
    link: async () => { const url = ((await call("App", "getLaunchUrl")) || {}).url || ""; if (sessionStorage.getItem("link") === url) return ""; sessionStorage.setItem("link", url); const id = idOf(url); if (id) first = url; return id; },
    // (and a story's file, sent here from another app on an iPhone: file() is given what reads it)
    linked: (f, file) => C.addListener("App", "appUrlOpen", ({ url }) => { if (first && url === first) { first = ""; return; } if (IOS && /^file:/.test(url)) { if (file) file(() => fileOf(url)); return; } const id = idOf(url); if (id) f(id); }),
    full: (on) => call("SystemBars", on ? "hide" : "show", { bar: "StatusBar" }), // the phone's status bar
    update: () => { if (!told || Date.now() - asked > 600000) { asked = Date.now(); told = newer().catch(() => { told = null; return ""; }); } return told; },
    ready, leave, ahead: show, picture(url) { pic = url; }, opened: (f) => C.addListener("Notes", "opened", ({ chat }) => f(chat)), // (a notification tapped)
    // a request by the phone itself, as a page can read another site only where that allows it
    net: (url, o) => fetch("/_capacitor_http_interceptor_?u=" + encodeURIComponent(url), o),
    story: async () => { const r = await fetch("default.zip").catch((e) => { if (IOS) return {}; throw e; }); return r.ok ? new File([await r.blob()], "default.zip") : null; },
  };
})();
