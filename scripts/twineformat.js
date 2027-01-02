#!/usr/bin/env node
/* Makes the story format for Twine from web/player.html: a file that Twine adds
   by its address, so that its Play, Test and Publish show a story in campfire
   engine, and its passage editor colours the chat format's lines.

     node scripts/twineformat.js web/player.html > campfire.js

   The page in it is the one scripts/storyonly.js cuts, with Twine's data of the
   story in its body; twineBoot in the player reads that. */
"use strict";

const { wordsOf } = require("./twinewords.js"), { WATCH } = require("./watch.js");
const NAME = "campfire", VERSION = "1.0.0"; // (the same version is read again from its address each time Twine opens)

// The page Twine fills in: the story's name, and its data.
function source(page) {
  const { cut } = require("./storyonly.js"), { noInk } = require("../site/oneskin.js");
  let s = noInk(cut(page));
  if (/\{\{STORY_(?:NAME|DATA)\}\}/.test(s)) throw new Error("the player has a name that Twine would replace");
  const swap = (from, to) => { if (s.split(from).length !== 2) throw new Error("the player has not one " + from); s = s.replace(from, () => to); };
  const end = "\nboot();\n})();\n</script>";
  swap(end, "\n" + desk() + end);
  swap("\n<body>\n", "\n<body>\n<div hidden>{{STORY_DATA}}</div>\n");
  swap("<title>campfires</title>", "<title>{{STORY_NAME}}</title>");
  const og = (title) => `<meta property="og:title" content="${title}">`;
  swap(og("campfires"), og("{{STORY_NAME}}"));
  return s.replace(/\n<meta (?:property="og:image|name="twitter:card|name="robots)[^\n]*/g, ""); // (the picture isn't beside a published page)
}

// What a story on trial has under it: scripts/twinedesk.js, with its words, and icons of the editor's (site/write.js).
function desk() {
  const read = (f) => require("fs").readFileSync(require("path").join(__dirname, f), "utf8"), { js } = require("./strip.js");
  const all = read("../site/write.js"), icons = Object.fromEntries(["anew", "again", "ahead", "sets"].map((k) => { const m = new RegExp(`[ ,]${k}: "([^"]+)"`).exec(all); if (!m) throw new Error("the editor has no icon " + k); return [k, m[1]]; }));
  const words = wordsOf(["Restart this passage", "Start over", "Skip waits", "Variables", "Passage"]);
  return js(`const twineOpens = twineBoot; twineBoot = (d) => { if (twineTrial()) twineDesk(d); return twineOpens(d); };
function twineDesk(story) {
const WORDS = ${JSON.stringify(words)}, ICONS = ${JSON.stringify(icons)};
${WATCH}${read("twinedesk.js")}}`);
}

// What Twine's passage editor gets of the format. Twine runs the text of this function, so it stands alone.
// words: its labels in other languages than English (scripts/twinewords.js)
function editor(words = {}) {
  const LOGIC = /^(?:if|else|end|set)\b/, NAMED = /^\s*([^:[\]]{1,40}):(?=\s|$)/;
  // the commands, each with what follows its word
  const SAID = { picture: /\S/, voice: /\S/, video: /\S/, location: /\S/ }, FORMS = {
    ...SAID, chat: /\S/, group: /\S/, wait: /\S/, checkpoint: /\S/, ending: /\S/, ask: /^\$?[A-Za-z_]\w*(?:\s|$)/, music: /\.[Mm][Pp]3(?: once)?$|^off$/, sound: /\.mp3$/i, profile: /:|\S\s+\S+\.(?:png|jpe?g)$/i,
    if: /\S/, else: /^(?:if\s+\S.*)?$/, elseif: /\S/, end: /^if$/, endif: /^$/, set: /^\$?[A-Za-z_]\w*\s*(?:$|(?:to\b|==?|[-+*/]=?)\s*\S)/,
  };
  // Mistakes, as the player and "storyengine check" find them (faults and near in web/player.html): any words in brackets are a
  // message of the system, so only those that look like a command are one.
  const KEYS = ["picture", "voice", "video", "location", "chat", "group", "wait", "ask", "checkpoint", "ending", "music", "sound", "profile"];
  const OTHER = { delay: "wait", pause: "wait", image: "picture", img: "picture", photo: "picture", pic: "picture", audio: "voice", sfx: "sound", effect: "sound", end: "ending" }, has = (o, k) => Object.prototype.hasOwnProperty.call(o, k);
  const near = (a, b) => {
    const x = Array.from(a.toLowerCase()), y = Array.from(b), most = y.length > 5 ? 2 : y.length < 4 ? 0 : 1, d = [[...y.keys(), y.length]];
    if (Math.abs(x.length - y.length) > most) return false;
    for (let i = 1; i <= x.length; i++) {
      d.push([i]);
      for (let j = 1; j <= y.length; j++) {
        d[i][j] = Math.min(1 + d[i - 1][j], 1 + d[i][j - 1], d[i - 1][j - 1] + Number(x[i - 1] !== y[j - 1]));
        if (i > 1 && j > 1 && x[i - 1] === y[j - 2] && x[i - 2] === y[j - 1]) d[i][j] = Math.min(d[i][j], d[i - 2][j - 2] + 1);
      }
    }
    return d[x.length][y.length] <= most;
  };
  const meant = (w, keys) => { const o = w.toLowerCase(); return keys.includes(has(OTHER, o) ? OTHER[o] : "") || keys.some((k) => near(w, k) && !(k === "sound" && o.endsWith("ound"))); };
  // "command", "note" or "wrong", of the words in brackets; said: the name before them (You sends only pictures and places); cast: first names in the passage so far
  const kindOf = (inside, said, cast) => {
    const [, w, rest] = /^(\S*)\s*(.*)$/.exec(inside.trim()), forms = said ? SAID : FORMS;
    if (said === "You" && (w === "picture" ? !/^[^:[\]]+\.(?:png|jpe?g)\s*(?::.*)?$/i.test(rest) && !rest.includes("$") : w === "location" ? !rest : has(FORMS, w))) return "wrong";
    if (!said && (LOGIC.test(w) || w === "ending") && /^\s/.test(inside)) return "wrong";
    if (has(forms, w) && forms[w].test(rest)) return "command";
    if (cast.includes(` ${w} `) || /^(?:is|joined|left)\b|\s(?:joined|left)$/.test(rest)) return "note";
    if (has(FORMS, w)) return said && w !== "sound" ? "note" : "wrong";
    if (/\s(?:[\d.]+[smhd])+$/.test(inside)) return meant(w, ["wait"]) ? "wrong" : "note";
    return meant(w, rest ? KEYS : ["else"]) ? "wrong" : "note";
  };
  // what a line does to the ifs that are open: 1 opens one, -1 ends one
  const steps = (line) => {
    const l = line.trim(); if (/^\/\//.test(l)) return [];
    if (/^\[if\s+\S.*\]$/.test(l)) return [1]; if (/^\[end\s*if\s*\]$/.test(l)) return [-1];
    return (l.match(/<<\s*(?:if|endif|\/if)\b/g) || []).map((m) => (/<<\s*if/.test(m) ? 0x01 : -1));
  };
  const ended = (stream) => {
    if (!stream.lookAhead) return true;
    for (let n = 1, open = 1; n < 2000; n++) { const l = stream.lookAhead(n); if (l === undefined || l === null) return false; for (const s of steps(l)) if (!(open += s)) return true; }
    return true;
  };
  const mode = () => ({
    startState: () => ({ in: "", open: 0, stray: false, cast: " " }),
    token(stream, state) {
      if (stream.sol()) {
        state.in = ""; state.stray = state.open < 1; const l = stream.string.trim();
        for (const s of steps(l)) state.open = Math.max(0, state.open + s);
        const who = /^\[(?:chat|group)\s+([^\]]*)\]$/.exec(l), by = who ? who[1].split(/[:,]/) : [(NAMED.exec(l) || [])[1]];
        for (const n of by) { const [first] = (n || "").trim().split(" "); if (first && !/^(?:Me|you|YOU)$/.test(who ? "" : first) && !state.cast.includes(` ${first} `)) state.cast += first + " "; }
        if (stream.match(/^\s*\/\/.*/)) return "comment";
        if (stream.match(/^\s+/)) return null;
      }
      const ends = (style) => { stream.next(); state.in = ""; return style; };
      if (state.in) { // in a line in brackets: its word is read, and what is after it is not
        if (stream.peek() === "]" && /^\]\s*$/.test(stream.string.slice(stream.pos))) return ends(state.in === "logic" ? "keyword" : state.in === "word" ? "builtin" : "comment");
        if (state.in === "note") { stream.next(); stream.eatWhile(/[^\]]/); return "comment"; }
        if (stream.match(/^\$?\w+/)) return state.in === "logic" ? "variable-2" : "string";
        stream.next();
        return state.in === "logic" ? null : "string";
      }
      if (stream.match(/^\[\[[^\n]*?\]\]/)) return "link";
      const line = stream.string.slice(stream.pos), before = stream.string.slice(0, stream.pos), said = !!before.trim(), start = !said || /^\s*[^:[\]]{1,40}:\s*$/.test(before);
      if (start && /^\[(?!\[)[^[\]]*\]\s*$/.test(line)) {
        const inside = line.trim().slice(0x01, -1), kind = kindOf(inside, before.trim().slice(0, -1), state.cast), logic = kind === "command" && LOGIC.test(inside);
        if (kind === "wrong" || (logic && (/^if\b/.test(inside) ? !ended(stream) : /^e/.test(inside) && state.stray))) { stream.match(/^\[[^\]]*\]/); return "error"; }
        if (logic) { state.in = "logic"; stream.match(/^\[\s*(?:else\s*if|end\s*if|\w+)/); return "keyword"; }
        if (kind === "command") { state.in = "word"; stream.match(/^\[\s*\w+/); return "builtin"; }
        state.in = "note"; stream.next(); return "comment";
      }
      if (start && !said) { const who = stream.match(/^(?:(?:Me|you|YOU):|[^:[\]]{1,40}:(?=\s|$))/); if (who) return /^(?:Me|you|YOU):/.test(who[0]) && !state.cast.includes(` ${who[0].slice(0, -1)} `) ? "error" : "strong"; }
      if (stream.match(/^<<[^>]*>>/)) return "meta";
      if (stream.match(/^\$[A-Za-z_]\w*/)) return "variable-2";
      stream.next();
      stream.eatWhile(/[^[<$]/);
      return null;
    },
  });
  // Buttons: each puts lines at the cursor, on lines of their own, and selects the part to write over, between { and }.
  // @ is whoever spoke last before the cursor.
  const SVG = {
    message: "M4 5h16v11H10l-5 4v-4H4z", choice: "M4 5h16v5H4zM4 14h16v5H4z", media: "M4 5h16v14H4zM4 16l5-5 5 5 2-1.900 4 3.900M15 9v.01", wait: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M12 7v5l3 2", logic: "M12 21v-7L6 8V3M12 14l6-6V3",
    chats: "M3 4h12v8H9l-3 3v-3H3zM18 9h3v8h-2v3l-3-3h-6v-2", ending: "M6 21V4h12l-3 4 3 4H6", style: "M7 20l5-16 5 16M8.700 15h6.600", more: "M12 5v14M5 12h14",
  };
  const MENU = [
    ["message", "Message", "@: {Are you awake?}"],
    ["choice", "Choice", [["link", "Choice", "[[{What they answer}]]"], ["linkTo", "Choice, to a passage of another name", "[[{What they answer}|Next passage]]"], ["you", "One reply, then the next line", "You: {I'm here.}"], ["linkPicture", "Picture to choose", "[[picture {gate.png}: Our gate|Next passage]]"], ["ask", "Typed answer", "[ask name {What's your name?}]"]]],
    ["media", "Media", [["picture", "Picture", "@: [picture {photo.png}: Look!]"], ["video", "Video", "@: [video {garden.mp4}]"], ["voice", "Voice message", "@: [voice {hello.mp3}]"], ["location", "Location", "@: [location {North gate}]"], 0,
      ["sound", "Sound effect", "[sound {door.mp3}]"], ["music", "Music", "[music {rain.mp3}]"], ["musicOnce", "Music, once", "[music {rain.mp3} once]"], ["musicOff", "Music off", "[music off]"]]],
    ["wait", "Wait", [["waitFor", "Wait", "[wait {10s}]"], ["status", "Asleep, busy, away for a while", "[@ is {asleep} 8h]"], ["offline", "Offline, with no wait", "[@ is {offline}]"]]],
    ["logic", "If", [["if", "If", "[if {has_key}]\n@: You have it!\n[end if]"], ["ifElse", "If, or else", "[if {has_key}]\n@: You have it!\n[else]\n@: Where is it?\n[end if]"], ["ifMore", "If a number is more than", "[if {trust} > 2]\n@: I knew it.\n[end if]"], ["ifWords", "If words are", "[if {pet} is \"Rose\"]\n@: What a name.\n[end if]"], 0,
      ["set", "Set a variable", "[set {has_key}]"], ["setNumber", "Set a number", "[set {trust} to 3]"], ["setWords", "Set words", "[set {pet} to \"Rose\"]"], ["add", "Add to a number", "[set {trust} + 1]"], ["take", "Take from a number", "[set {trust} - 1]"]]],
    ["chats", "Chats", [["chat", "Open a private chat", "[chat {Alice}]"], ["group", "Open a group", "[group {Neighbours}: Alice, Bob]"], ["joined", "Someone joins the group", "[{Bob} joined]"], ["left", "Someone leaves the group", "[{Bob} left]"], 0,
      ["profile", "Someone's profile", "[profile @ {alice.png}: Keeps the garden.]"], ["system", "System message", "[{signal lost}]"]]],
    ["ending", "Ending", "[ending {The hedgehog}: You let it stay.]"],
    ["style", "Style", [["bold", "Bold", "**"], ["italics", "Italics", "*"], ["strike", "Strike", "~~"]]],
    ["more", "More", [["checkpoint", "Checkpoint", "[checkpoint {The greenhouse}]"], ["note", "Comment, not shown to readers", "// {reminder}"], 0, ["theme", "Theme (in a passage named StorySettings)", "skin: {bubblegum}"]]],
  ];
  const speaker = (doc, to) => {
    for (let n = to; n >= 0; n--) { const m = /^\s*(?:\[chat ([^\]]+)\]\s*$|([^:[\]/]{1,40}):(?=\s|$))/.exec(doc.getLine(n)); if (m && (m[2] || "").trim() !== "You") return (m[1] || m[2]).trim(); }
    return "Alice";
  };
  // the part of a line to write over is selected a little later, as Twine puts the text in only after this
  const select = (cm, line, text, a, b) => setTimeout(() => { const doc = cm.getDoc(); if (doc.getLine(line) === text) doc.setSelection({ line, ch: a }, { line, ch: b }); cm.focus(); }, 60);
  const put = (raw) => (cm) => {
    const doc = cm.getDoc(), to = doc.getCursor("to"), line = doc.getLine(to.line), own = !line.trim(), text = raw.replace(/@/g, () => speaker(doc, to.line));
    if (own) doc.setSelection({ line: to.line, ch: 0 }, { line: to.line, ch: line.length }); else doc.setCursor({ line: to.line, ch: line.length });
    const at = to.line + (own ? 0 : 1), [first] = text.split("\n"), bare = first.replace(/[{}]/g, ""), a = first.indexOf("{"), b = first.indexOf("}") - 1;
    doc.replaceSelection((own ? "" : "\n") + text.replace(/[{}]/g, "") + (to.line === doc.lastLine() ? "\n" : ""));
    select(cm, at, bare, a < 0 ? bare.length : a, a < 0 ? bare.length : b);
  };
  // marks around the words selected, on each of their lines, or around a word to write over
  const wrap = (mark) => (cm) => {
    const doc = cm.getDoc(), from = doc.getCursor("from"), had = doc.getSelection(), many = had.includes("\n"), words = had.trim() || "words", before = doc.getLine(from.line).slice(0, from.ch), after = doc.getLine(from.line).slice(from.ch + had.length);
    const text = had.trim() ? had.replace(/[^\n]+/g, (l) => l.replace(/^(\s*(?:[^:[\]\n]{1,40}:\s+)?)(.*\S)(\s*)$/, (all, a, b, c) => (many || !before.trim() ? a + mark + b + mark : mark + a + b + mark) + c)) : had + mark + words + mark;
    doc.replaceSelection(text);
    if (many) return cm.focus();
    const line = before + text + after, a = line.indexOf(mark, from.ch) + mark.length; select(cm, from.line, line, a, line.indexOf(mark, a));
  };
  const commands = {}, all = MENU.flatMap(([id, label, what]) => (Array.isArray(what) ? what.filter(Boolean) : [[id, label, what]]));
  for (const [id, , text] of all) commands[id] = /^[*~]+$/.test(text) ? wrap(text) : put(text);
  const toolbar = (cm, env) => {
    const mine = words[String(env.locale || "").toLowerCase().split(/[-_]/)[0]] || {}, say = (label) => mine[label] || label;
    // drawn to the left of its box: Twine leaves no space between a format's icon and its label
    const icon = (id) => "data:image/svg+xml," + encodeURIComponent(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='2.5 -1.5 27 27' fill='none' stroke='${env.foregroundColor}' stroke-width='2.1' stroke-linecap='round' stroke-linejoin='round'><path d='${SVG[id]}'/></svg>`);
    return MENU.map(([id, label, what]) => (Array.isArray(what) ? { type: "menu", icon: icon(id), label: say(label), items: what.map((x) => (x ? { type: "button", command: x[0], label: say(x[1]) } : { type: "separator" })) } : { type: "button", command: id, icon: icon(id), label: say(label) }));
  };
  this.editorExtensions = { twine: { "^2.4.0-alpha1": { codeMirror: { mode, commands, toolbar } } } };
}

// every label of the toolbar
function labels() {
  const f = {}; editor.call(f); const [ext] = Object.values(f.editorExtensions.twine);
  return [...new Set(ext.codeMirror.toolbar(null, {}).flatMap((b) => [b, ...(b.items || [])]).map((b) => b.label).filter(Boolean))];
}

function format(page) {
  const icon = /<link rel="icon" href="data:image\/svg\+xml,([^"]*)"/.exec(page);
  const f = {
    name: NAME, version: VERSION, author: "robdevops", url: "https://github.com/robdevops/storyengine", license: "MIT", proofing: false,
    description: "Plays the story as a chat: messages, choices, pictures, sounds and waits. Every story starts with a line like [chat Alice].",
    ...(icon && { image: "data:image/svg+xml," + icon[1] }), source: source(page), hydrate: `(${editor}).call(this, ${JSON.stringify(wordsOf(labels()))})`,
  };
  return "window.storyFormat(" + JSON.stringify(f) + ");\n";
}

if (require.main === module) {
  if (process.argv.length !== 3) { console.error("usage: twineformat.js player.html > campfire.js"); process.exit(2); }
  try { process.stdout.write(format(require("fs").readFileSync(process.argv[2], "utf8"))); }
  catch (e) { console.error("twineformat: " + e.message); process.exit(1); }
}
module.exports = { format, editor };
