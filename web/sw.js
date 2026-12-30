/* Lets the player open without a connection once it has been visited, and shows its notifications where
   a page can't (Chrome on Android). It stands beside the player, which registers it and puts itself in the cache
   (keepPage in player.html). It keeps no progress: that is in the browser's own storage, and of stories only a
   published one that is a web app of its own.

   With PUSH, notifications come while the player is closed, too. The page hands over what is to come when it is hidden;
   that stays here, and the server is told only in how long to push, with nothing in the push (library/worker.js). */
"use strict";
const PUSH = ""; // the server's address, which the site's build puts here (scripts/site.js)
const CACHE = "campfire-page", WAIT = 4000; // the time a slow network has before the kept page opens

globalThis.addEventListener("install", () => globalThis.skipWaiting());
globalThis.addEventListener("activate", (e) => e.waitUntil(globalThis.clients.claim()));

// The newest page when there is a network, else the kept one. Only addresses the player has kept are answered so.
async function page(req, url, event) {
  const cache = await caches.open(CACHE), kept = await cache.match(url), net = fetch(req);
  if (!kept) return net;
  let put; // (kept beside, so that a big story or a full disk never brings back the old one)
  const fresh = net.then((r) => { if (r.ok && /^(?:text\/html|application\/zip)/.test(r.headers.get("content-type") || "")) put = cache.put(url, r.clone()); return r; });
  event.waitUntil(fresh.then(() => put).catch(() => {}));
  const late = new Promise((done) => setTimeout(done, WAIT));
  try { const r = await Promise.race([fresh, late]); return r && r.status < 500 ? r : kept; } catch (e) { return kept; }
}

globalThis.addEventListener("fetch", (event) => {
  const url = new URL(event.request.url);
  if ((event.request.mode !== "navigate" && !url.pathname.endsWith("/play/story.zip")) || event.request.method !== "GET" || url.origin !== location.origin) return;
  event.respondWith(page(event.request, url.origin + url.pathname, event));
});

// What is to come, by story: {tag: {page, icon, list: [{at, title, body, chat, loud, shown}]}}.
const AHEAD = "campfire-ahead " + globalThis.registration.scope, SOON = 30000; // (a push can come a little early; stories published at one address have a worker each)
const ahead = async () => { const r = await (await caches.open(AHEAD)).match("ahead"); return r ? r.json() : {}; };
const keep = async (all) => (await caches.open(AHEAD)).put("ahead", new Response(JSON.stringify(all)));
let turn = Promise.resolve(); // one thing after another, as the page can be hidden and back at once
const next = (event, f) => event.waitUntil(turn = turn.then(f).catch((e) => console.warn("notifications:", e)));

// Tells the server when to push, or that nothing is to come.
async function ask(all) {
  const now = Date.now(), wait = [...new Set(Object.values(all).flatMap((s) => s.list.filter((x) => !x.shown && x.at > now && x.at < now + 40 * 864e5).map((x) => x.at - now)))].sort((a, b) => a - b).slice(0, 20);
  const push = globalThis.registration.pushManager; let sub = await push.getSubscription();
  if (!sub && !wait.length) return;
  if (!sub) { const { key } = await (await fetch(PUSH)).json(); sub = await push.subscribe({ userVisibleOnly: true, applicationServerKey: key }); }
  await fetch(PUSH, { method: "POST", body: JSON.stringify({ to: sub.endpoint, wait }) });
}
const notify = (tag, s, x, again) => globalThis.registration.showNotification(x.title, { body: x.body, icon: s.icon, tag, renotify: !again, silent: again || !x.loud, data: { page: s.page, chat: x.chat } });
// Shows what is due, the last of each story. A push must show something: with nothing new, what is there already, unheard.
async function due(tag, soon, pushed) {
  const all = await ahead(), now = Date.now(); let some = false, last = null;
  for (const [k, s] of Object.entries(all)) {
    if (tag !== null && k !== tag) continue;
    const l = s.list.filter((x) => !x.shown && x.at <= now + soon), x = l[l.length - 1], was = s.list.filter((y) => y.shown).pop();
    if (was && (!last || was.at > last[2].at)) last = [k, s, was];
    if (x) { some = true; for (const y of l) y.shown = true; await notify(k, s, x); }
  }
  if (some) await keep(all); else if (pushed && last) await notify(...last, true);
}
const clear = async (tag) => { for (const n of await globalThis.registration.getNotifications({ tag })) n.close(); };

globalThis.addEventListener("push", (event) => next(event, () => due(null, SOON, true)));
globalThis.addEventListener("message", (event) => {
  const m = event.data || {}, { tag } = m;
  if (m.campfire === "push") event.ports[0].postMessage(!!PUSH && !!globalThis.registration.pushManager);
  if (m.campfire === "ahead") next(event, async () => { const all = await ahead(); all[tag] = { page: m.page, icon: m.icon, list: m.list }; await keep(all); await ask(all); });
  if (m.campfire === "due") next(event, () => due(tag, 1000, false)); // (a page still running in the background)
  if (m.campfire === "here") next(event, async () => { await clear(tag); const all = await ahead(); if (!all[tag]) return; delete all[tag]; await keep(all); await ask(all); });
});

// A tap on a notification: the page it came from, and what the tap opens there.
globalThis.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil((async () => {
    const { page: from, chat } = event.notification.data || {}, all = await globalThis.clients.matchAll({ type: "window", includeUncontrolled: true });
    const c = all.find((x) => x.url === from) || all.find((x) => x.url.startsWith(globalThis.registration.scope));
    if (!c) return globalThis.clients.openWindow(from || "./");
    c.postMessage({ campfire: "tap", chat });
    return c.focus();
  })());
});
