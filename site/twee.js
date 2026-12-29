/* A story's Twee 3 file as the editor (write.html) has it, and back again.

     const s = twee.read(text)   // {title, data, passages: [{title, tags, meta, text}], rest: [the same], start}
     twee.write(s)               // the text; what the editor doesn't show is in it as it was

   data is StoryData's JSON, and rest the passages that aren't the story's own: its settings, style sheets and scripts. */
"use strict";
const twee = (() => {
  const OTHER = /^Story(?:Author|Subtitle|Includes|Init|Menu|Settings|Busy|Waiting|Checkpoints|Endings|Speakers|EndMarker|BusyLong|Extras|Status|AfterEnd)$/;
  const plain = (s) => s.replace(/\\(.)/g, "$1"), safe = (s) => s.replace(/[\\[\]{}]/g, "\\$&");
  function head(line) {
    const m = /^::\s*((?:\\.|[^\\[{])*)(?:\[((?:\\.|[^\\\]])*)\])?\s*(\{.*\})?\s*$/.exec(line); if (!m) return { title: line.slice(2).trim(), tags: [], meta: {} };
    let meta = {}; try { meta = JSON.parse(m[3] || "{}"); } catch (e) { /* none that can be read */ }
    return { title: plain(m[1].trim()), tags: plain(m[2] || "").split(/\s+/).filter(Boolean), meta: meta && typeof meta === "object" ? meta : {} };
  }
  function read(text) {
    const all = []; let p = null;
    for (const line of text.replace(/^\ufeff/, "").replace(/\r\n?/g, "\n").split("\n")) if (line.startsWith("::")) all.push(p = { ...head(line), text: [] }); else if (p) p.text.push(line);
    const out = { title: "", data: {}, passages: [], rest: [], start: "" };
    for (const q of all) {
      q.text = q.text.join("\n").replace(/\s+$/, "");
      if (q.title === "StoryTitle") out.title = q.text.trim();
      else if (q.title === "StoryData") { try { out.data = JSON.parse(q.text) || {}; } catch (e) { throw new Error($t("Its StoryData can't be read: {reason}", { reason: e.message })); } }
      else if (OTHER.test(q.title) || q.tags.some((t) => /^(?:script|stylesheet|Twine\.)/.test(t))) out.rest.push(q); else out.passages.push(q);
    }
    if (!out.passages.length) throw new Error($t("There is no passage in it."));
    const named = (n) => out.passages.find((q) => q.title === n);
    out.start = (named(out.data.start) || named("Start") || out.passages[0]).title; return out;
  }
  const passage = (q) => `:: ${safe(q.title)}${q.tags && q.tags.length ? ` [${q.tags.map(safe).join(" ")}]` : ""}${q.meta && Object.keys(q.meta).length ? " " + JSON.stringify(q.meta) : ""}\n${q.text.replace(/^::/gm, " ::").trimEnd()}\n`;
  const write = (s) => [{ title: "StoryTitle", text: s.title }, { title: "StoryData", text: JSON.stringify({ ...s.data, start: s.start }, null, 2) }, ...s.rest, ...s.passages].map(passage).join("\n");
  return { read, write };
})();
