// What the player has in the app, put before its own script: saves that last, notifications while the app is
// closed, the phone's back button, and the default story.
(() => {
  const C = window.Capacitor, call = (plugin, method, o) => C.nativePromise(plugin, method, o || {}), store = window.localStorage;

  // Saves: what the page stores is kept in the app's own storage (Preferences), too, as Android can close the app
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

  // Notifications: the app shows one at a time, of a list {at, title, body, chat} it goes through even when closed. The
  // player gives it the list when the page is hidden; back on the screen, the list is dropped and the one shown goes. (keep: one shown while the app was in use stays.)
  let state = "prompt";
  const show = (list, keep) => call("Notes", "set", { list, keep: !!keep }), ask = async (method) => { state = (await call("Notes", method)).display; return Notification.permission; };
  window.Notification = class {
    constructor(title, o) { show([{ at: Date.now(), title, body: (o && o.body) || "", chat: (o && o.data) || "" }]); }
    close() { show([]); }
    static get permission() { return state === "granted" || state === "denied" ? state : "default"; }
    static requestPermission() { return ask("requestPermissions"); }
  };
  const seen = () => { if (document.hidden) return; show([]); ask("checkPermissions"); };
  document.addEventListener("visibilitychange", seen); seen();
  addEventListener("click", () => { if (state === "prompt") ask("requestPermissions"); }, { once: true });

  // The back button goes back a step in the player, and at its first screen leaves the app, still open.
  C.addListener("App", "backButton", ({ canGoBack }) => { if (canGoBack && history.state) history.back(); else call("App", "minimizeApp"); });

  window.STORY_APP = {
    ready, ahead: show, opened: (f) => C.addListener("Notes", "opened", ({ chat }) => f(chat)), // (a notification tapped)
    story: async () => { const r = await fetch("default.zip"); return r.ok ? new File([await r.blob()], "default.zip") : null; },
  };
})();
