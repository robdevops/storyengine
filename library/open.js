/* A published story's page (landing in library/worker.js): makes the Android app its author made, here in the reader's
   browser, from the ready-made app, the story's zip and the author's signature. It also copies the addresses of an author's wallets. After site/apk.js and site/oneskin.js. */
"use strict";
(() => {
  for (const copy of document.querySelectorAll(".copy")) { const wallet = copy.previousElementSibling.querySelector("code"); copy.addEventListener("click", async () => { try { await navigator.clipboard.writeText(wallet.textContent); copy.textContent = $t("Copied"); } catch (e) { getSelection().selectAllChildren(wallet); } }); }
})();
// Share: the phone's own list of apps, or else the link is copied. Install, in Safari: how to do it, as no page can there
(() => {
  const share = document.getElementById("share"), said = document.getElementById("shared"), install = document.getElementById("install"), how = document.getElementById("how");
  if (share) share.addEventListener("click", async () => {
    const { title, link } = share.dataset;
    if (navigator.share && /Android|iPhone|iPad|iPod|Macintosh/.test(navigator.userAgent)) { try { await navigator.share({ title, url: link }); return; } catch (e) { if (e.name === "AbortError") return; } }
    try { await navigator.clipboard.writeText(link); said.textContent = $t("The link is copied."); } catch (e) { said.textContent = link; getSelection().selectAllChildren(said); }
  });
  if (how) {
    if (/Macintosh/.test(navigator.userAgent) && !(navigator.maxTouchPoints > 1)) { how.querySelector(".ios").hidden = true; how.querySelector(".mac").hidden = false; how.querySelector("h2").textContent = $t("Put this story in your Dock"); }
    install.addEventListener("click", (e) => { e.preventDefault(); how.showModal(); }); document.getElementById("howDone").addEventListener("click", () => how.close());
  }
})();
(() => {
  const at = document.getElementById("app"); if (!at) return;
  const get = document.getElementById("get"), said = document.getElementById("said"), app = JSON.parse(at.dataset.app);
  const fetched = async (url) => { const r = await fetch(url).catch(() => null); if (!r || !r.ok) throw new Error($t("It couldn't be downloaded. Check your connection, then press the button once more.")); return new Uint8Array(await r.arrayBuffer()); };
  let made = ""; // the app's address, once it is made
  get.addEventListener("click", async () => {
    get.disabled = true;
    try {
      if (!made) {
        said.textContent = $t("Getting the app ready …");
        const [base, story] = await Promise.all([fetched(`/app/${app.base}.apk`), fetched("story.zip")]);
        const apk = await apkbuild.remake({ base, story, app, page: app.skin ? (p) => oneSkin(p, app.skin) : null });
        made = URL.createObjectURL(new Blob([apk], { type: "application/vnd.android.package-archive" }));
      }
      const a = document.createElement("a"); a.href = made; a.download = at.dataset.file + ".apk"; document.body.append(a); a.click(); a.remove();
      said.textContent = /Android/.test(navigator.userAgent) ? $t("Open the downloaded file to install it. Android asks once whether to allow apps from this browser. Nothing downloaded? Open this page in your usual browser, not inside another app.")
        : $t("It is with your downloads. Send the file to an Android phone and open it there.");
      get.textContent = $t("Download the app again");
    } catch (e) { said.textContent = e.message || String(e); }
    get.disabled = false;
  });
})();
