/* Lets the player open without a connection once it has been installed or visited, and shows its notifications where
   a page can't (Chrome on Android). It stands beside the player, which registers it and puts itself in the cache
   (keepPage in player.html). It keeps no story and no progress: those are in the browser's own storage. */
"use strict";
const CACHE = "campfire-page", WAIT = 4000; // the time a slow network has before the kept page opens

globalThis.addEventListener("install", () => globalThis.skipWaiting());
globalThis.addEventListener("activate", (e) => e.waitUntil(globalThis.clients.claim()));

// The newest page when there is a network, else the kept one. Only addresses the player has kept are answered so.
async function page(req, url, event) {
  const cache = await caches.open(CACHE), kept = await cache.match(url), net = fetch(req);
  if (!kept) return net;
  const fresh = net.then(async (r) => { if (r.ok && /^text\/html/.test(r.headers.get("content-type") || "")) await cache.put(url, r.clone()); return r; });
  event.waitUntil(fresh.catch(() => {}));
  const late = new Promise((done) => setTimeout(done, WAIT));
  try { const r = await Promise.race([fresh, late]); return r && r.status < 500 ? r : kept; } catch (e) { return kept; }
}

globalThis.addEventListener("fetch", (event) => {
  const url = new URL(event.request.url);
  if (event.request.mode !== "navigate" || event.request.method !== "GET" || url.origin !== location.origin) return;
  event.respondWith(page(event.request, url.origin + url.pathname, event));
});

// A tap on a notification: the page it came from, and what the tap opens there.
globalThis.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil((async () => {
    const from = (event.notification.data || {}).page, all = await globalThis.clients.matchAll({ type: "window", includeUncontrolled: true });
    const c = all.find((x) => x.url === from) || all[0];
    if (!c) return globalThis.clients.openWindow(from || "./");
    c.postMessage("campfire tap");
    return c.focus();
  })());
});
