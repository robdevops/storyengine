/* What a button with only an icon does, beside it: its data-tip, or else its aria-label. */
"use strict";
{ // after a moment under the mouse, at once with the keyboard, or held down on a touch screen (which then doesn't press it)
  const t = document.createElement("div"), css = document.createElement("style"), of = (e) => e.target.closest?.("button[data-i],[data-tip]"); let wait = 0, at = null, held = false;
  t.id = "hint"; t.setAttribute("role", "tooltip"); t.hidden = true; css.textContent = "#hint{position:fixed;z-index:30;left:0;top:0;padding:5px 10px;border-radius:8px;background:var(--ink);color:var(--bg);font-size:14px;font-weight:600;pointer-events:none;max-width:260px}"; document.head.append(css); document.body.append(t);
  const hide = () => { clearTimeout(wait); t.hidden = true; at = null; }, show = (b) => { if (!b.isConnected || b.closest(".pulling")) return; t.textContent = b.dataset.tip || b.getAttribute("aria-label"); t.hidden = false; const r = b.getBoundingClientRect(), w = t.offsetWidth, h = t.offsetHeight; t.style.left = Math.max(6, Math.min(innerWidth - w - 6, r.left + r.width / 2 - w / 2)) + "px"; t.style.top = (r.bottom + h + 12 > innerHeight ? r.top - h - 7 : r.bottom + 7) + "px"; };
  document.addEventListener("pointerover", (e) => { if (e.pointerType === "touch") return; const b = of(e); if (b === at) return; const was = !t.hidden; hide(); at = b; if (b) wait = setTimeout(show, was ? 0 : 350, b); });
  document.addEventListener("pointerdown", (e) => { const b = of(e); hide(); held = false; if (b && e.pointerType === "touch") wait = setTimeout(() => { held = true; show(b); }, 450); }, true);
  for (const k of ["pointerup", "pointercancel"]) document.addEventListener(k, (e) => { if (e.pointerType === "touch") { clearTimeout(wait); if (held) setTimeout(hide, 1200); } }, true);
  document.addEventListener("click", (e) => { if (held) { held = false; e.preventDefault(); e.stopPropagation(); } else hide(); }, true); document.addEventListener("focusin", (e) => { const b = of(e); hide(); if (b && b.matches(":focus-visible")) show(b); }); document.addEventListener("scroll", hide, true);
}
