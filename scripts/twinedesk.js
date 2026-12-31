/* Under a story on trial (Twine opened it with Play or Test): the passage it is in,
   and the tools of our own editor's preview. scripts/twineformat.js puts this text in
   the player's script, in twineDesk(story), after that of scripts/watch.js and
   WORDS and ICONS; the player's page then ends where this bar begins. */
const pages = [...story.querySelectorAll("tw-passagedata")], name = (p) => p.getAttribute("name"), start = pages.find((p) => p.getAttribute("pid") === story.getAttribute("startnode")) || pages[0];
const mine = WORDS[(navigator.language || "").toLowerCase().split("-")[0]] || {}, say = (w) => mine[w] || w, has = (o, k) => Object.prototype.hasOwnProperty.call(o, k);
// at: the passage the play is in; came: how it was come to; now: what the story remembers there;
// from: the passage it was begun at; busy: until the story is loaded again
// pending: what is set by hand, until it is played with; forced: what was, and within: the passages come through by then
const none = () => Object.create(null);
let at = null, came = null, now = none(), from = start, forced = none(), pending = none(), within = {}, through = [], busy = Promise.resolve();
const host = document.createElement("div"), root = host.attachShadow({ mode: "open" }), part = (id) => root.getElementById(id);
root.innerHTML = `<style>
:host{position:fixed;z-index:99;left:0;right:0;bottom:0;display:block;background:#121b35;color:#e8ecf8;font:500 14px/1.3 system-ui,sans-serif;border-top:1px solid #33406b;padding-bottom:env(safe-area-inset-bottom)}
#row{display:flex;align-items:center;gap:4px;height:44px;padding:0 8px}
#at{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-align:center;padding:0 6px}
button{flex:none;width:36px;height:36px;padding:7px;border:0;border-radius:9px;background:none;color:inherit;cursor:pointer}
button:hover{background:#ffffff1c}button[aria-pressed=true]{background:#ffb45c;color:#121b35}button:disabled{opacity:.4;cursor:default}
button:focus-visible,input:focus-visible{outline:2px solid #ffb45c;outline-offset:1px}
svg{display:block;width:22px;height:22px;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
#vars{display:flex;flex-wrap:wrap;gap:8px 18px;max-height:32vh;overflow:auto;padding:10px 14px 4px}#vars[hidden],button[hidden]{display:none}
label{display:flex;align-items:center;gap:7px;min-width:0;overflow-wrap:anywhere}input{font:inherit;font-size:16px;accent-color:#ffb45c}
input[type=text]{width:8em;padding:4px 8px;border:1px solid #33406b;border-radius:8px;background:#0b1226;color:inherit}input[type=checkbox]{width:18px;height:18px;margin:0}
</style><div id="vars" role="group" hidden></div><div id="row"><button id="anew" disabled></button><button id="over"></button><span id="at"></span><button id="skip"></button><button id="show"></button></div>`;
for (const [id, icon, words] of [["anew", "anew", "Restart this passage"], ["over", "again", "Start over"], ["skip", "ahead", "Skip waits"], ["show", "sets", "Variables"]]) {
  const b = part(id); b.title = say(words); b.setAttribute("aria-label", say(words)); b.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${ICONS[icon]}"/></svg>`;
}
part("vars").setAttribute("aria-label", say("Variables"));
host.inert = true; document.documentElement.append(host); // (until the story plays: its mistakes are told first)
// (what is fixed to the window in the page is then fixed to its body)
Object.assign(document.body.style, { position: "fixed", inset: "0", height: "auto", minHeight: "0", contain: "layout paint" });
new ResizeObserver(() => { document.body.style.bottom = host.offsetHeight + "px"; dispatchEvent(new Event("resize")); }).observe(host);

const skips = () => (CS.on ? !csDelays() : !!G.tw && G.tw.quick);
// the variables that the story names, each with the kind that its [set] lines give it
const named = new Map(), text = pages.filter((p) => !/^Story(?:Title|Data|Settings)$/.test(name(p))).map((p) => p.textContent).join("\n").replace(/^\s*\/\/.*$/gm, "");
for (const [, a, b, op, v] of text.matchAll(/(?:\[set\s+\$?(\w+)|<<\s*set\s+\$(\w+))\s*(to\b|==?|[-+*/]=?)?\s*([^\]>]*)/g)) {
  const k = a || b; if (!named.has(k) || named.get(k) === "flag") named.set(k, !op || /^(?:true|false)\s*$/.test(v) ? "flag" : /^[-+*/]/.test(op) || /^-?[\d.]/.test(v) ? "number" : "words");
}
for (const [, a, b] of text.matchAll(/\[ask\s+\$?(\w+)|\$([A-Za-z_]\w*)/g)) if (!named.has(a || b)) named.set(a || b, "words");
const kindOf = (k) => (named.get(k) === "flag" ? "flag" : { boolean: "flag", number: "number" }[typeof now[k]] || named.get(k) || "words");
function draw() {
  const title = at ? name(at) : "", all = [...new Set([...named.keys(), ...Object.keys(now)])], open = !!all.length && lsGet("twine-vars") === "open", box = part("vars"), used = root.activeElement;
  part("at").textContent = title; part("at").title = title && say("Passage") + ": " + title; part("anew").disabled = !at; part("skip").setAttribute("aria-pressed", skips());
  part("show").hidden = !all.length; part("show").setAttribute("aria-pressed", open); box.hidden = !open;
  if (!open || (used && used.type === "text")) return; // (not while it is written in)
  const last = used && used.dataset.v; box.textContent = "";
  for (const k of all) {
    const v = pending[k] ?? now[k], kind = kindOf(k), i = document.createElement("input"), l = document.createElement("label"); i.dataset.v = k; i.dataset.kind = kind;
    if (kind === "flag") { i.type = "checkbox"; i.checked = !!v; l.append(i, k); } else { i.type = "text"; if (kind === "number") i.inputMode = "decimal"; i.value = v ?? ""; l.append(k, i); }
    box.append(l); if (k === last) i.focus();
  }
}
const DISPLAY = /<<\s*display\s+(["\x27])(.+?)\1/g; // (a passage shown within another is come through, too)
function heard(is) { at = pages.find((p) => name(p) === is.at) || null; now = Object.assign(none(), is.vars); came = is.came || null; through = is.through; for (const n of through) { const p = pages.find((x) => name(x) === n); for (const [, , to] of p ? p.textContent.matchAll(DISPLAY) : []) if (!through.includes(to)) through.push(to); } host.inert = false; draw(); }
// the story as it is to be played: begun at from, in the chat that was open there, and with what was set by hand
// (in the passages come through by then, so that a later [set] counts on from it; one played again keeps it)
function written() {
  const d = story.cloneNode(true), here = [...d.querySelectorAll("tw-passagedata")], first = here[pages.indexOf(from)], hand = Object.entries(forced), body = (p, f) => { p.textContent = f(p.textContent); };
  const val = (v) => (typeof v === "string" ? `"${v.replace(/["[\]<>]/g, "")}"` : String(v)), macro = (k) => `<<set $${k} = ${val(forced[k])}>>`, line = (k) => `[set ${k} to ${val(forced[k])}]`;
  d.setAttribute("startnode", from.getAttribute("pid"));
  if (hand.length) here.forEach((p, n) => body(p, (t) => t.split("\n").map((l) => {
    const m = /^\s*\[set\s+\$?(\w+)/.exec(l); const hold = (k) => has(forced, k) && within[k].has(name(pages[n])); return m && hold(m[1]) ? line(m[1]) : l.replace(/<<\s*set\s+\$(\w+)[^>]*>>/g, (s, k) => (hold(k) ? macro(k) : s));
  }).join("\n")));
  const lines = hand.map(([k]) => line(k)), own = first.textContent.split("\n").find((l) => l.trim() && !/^\s*\[(?:set|if)|^\s*\/\//.test(l)) || "";
  if (been && been.chat && !/^\s*\[(?:chat|group)\s/.test(own)) lines.push(been.people ? `[group ${been.chat}: ${been.people.join(", ")}]` : `[chat ${been.chat}]`);
  body(first, (t) => [...lines, t].join("\n")); return twineTwee(d);
}
// fresh: from its beginning; else it goes on where it was
const play = (fresh) => (busy = busy.then(async () => {
  const hand = Object.entries(pending); if (!fresh && !hand.length) return;
  try {
    if (!fresh) {
      for (const [k, v] of hand) forced[k] = v;
      answered(hand);
    }
    const open = CHATLOOK.at, files = new Map(CS.files || []), at = "cst/story.twee"; files.set(at, { name: at, path: at, blob: new Blob([written()]) });
    if (CS.on) { csSave(); chatStop(); }
    if (fresh) lsDel("play:" + G.tw.id);
    $("#drop").hidden = false; await startChat(files, true); if (open != null && CHATLOOK.at == null && CS.chats.length) CHATLOOK.jump(csChat(open) ? open : CS.chats[0].id);
    for (const [k, v] of hand) if (pending[k] === v) delete pending[k];
    tell();
  } catch (e) { $("#drop").hidden = true; showStart(e && e.message ? e.message : String(e), true); }
}));
const begin = (page, how) => { const old = from; from = page || start; been = how && { ...how, page, vars: { ...how.vars, ...(page === old ? forced : {}), ...pending } }; forced = none(); pending = none(); last = null; again(); return play(true); };
const steps = csAgain; csAgain = (path) => { if (path) steps(path); else begin(null, null); };
part("over").onclick = () => begin(null, null);
part("anew").onclick = () => { if (at) begin(at, came && !came.chat && been && been.page === at ? { ...came, chat: been.chat, people: been.people } : came); };
part("skip").onclick = () => { if (!CS.on) return; const skip = !skips(); prefs.delays = prefs.delays || {}; prefs.delays[CS.id] = !skip; savePrefs(); CS.S.skip = skip; csRun(); draw(); };
part("show").onclick = () => { lsSet("twine-vars", lsGet("twine-vars") === "open" ? "shut" : "open"); draw(); };
part("vars").onchange = (e) => {
  const i = e.target, k = i.dataset.v; let v = i.type === "checkbox" ? i.checked : i.value; if (i.dataset.kind === "number") { v = parseFloat(v); if (!Number.isFinite(v)) return; }
  within[k] = new Set(through); pending[k] = v; if (!down) play(false);
};
// a press elsewhere ends the typing: what it is on stays until it is let go
let down = false;
addEventListener("pointerdown", () => { down = true; }, true);
for (const e of ["pointerup", "pointercancel"]) addEventListener(e, () => setTimeout(() => { down = false; play(false); }), true);
draw();
