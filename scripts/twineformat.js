#!/usr/bin/env node
/* Makes the story format for Twine from web/player.html: a file that Twine adds
   by its address, so that its Play, Test and Publish show a story in campfire
   engine, and its passage editor colours the chat format's lines.

     node scripts/twineformat.js web/player.html > campfire.js

   The page in it is the one scripts/storyonly.js cuts, with Twine's data of the
   story in its body; twineBoot in the player reads that. */
"use strict";

const NAME = "campfire", VERSION = "1.0.0"; // (the same version is read again from its address each time Twine opens)

// The page Twine fills in: the story's name, and its data.
function source(page) {
  const { cut } = require("./storyonly.js");
  let s = cut(page);
  if (/\{\{STORY_(?:NAME|DATA)\}\}/.test(s)) throw new Error("the player has a name that Twine would replace");
  const swap = (from, to) => { if (s.split(from).length !== 2) throw new Error("the player has not one " + from); s = s.replace(from, () => to); };
  swap("\n<body>\n", "\n<body>\n<div hidden>{{STORY_DATA}}</div>\n");
  swap("<title>campfire engine</title>", "<title>{{STORY_NAME}}</title>");
  const og = (title) => `<meta property="og:title" content="${title}">`;
  swap(og("campfire engine"), og("{{STORY_NAME}}"));
  return s.replace(/\n<meta (?:property="og:image|name="twitter:card|name="robots)[^\n]*/g, ""); // (the picture isn't beside a published page)
}

// What Twine's passage editor gets of the format. Twine runs the text of this function, so it stands alone.
function editor() {
  const LOGIC = /^(?:if|else|end|set)\b/, WORDS = /^(?:chat|group|wait|skip|time|day|checkpoint|ask|ending|music|sound|profile|picture|voice|video|location)\s/;
  const mode = () => ({
    startState: () => ({ in: "" }),
    token(stream, state) {
      if (stream.sol()) {
        state.in = "";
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
      const line = stream.string.slice(stream.pos), start = !stream.string.slice(0, stream.pos).trim() || /^\s*[^:[\]]{1,40}:\s*$/.test(stream.string.slice(0, stream.pos));
      if (start && /^\[(?!\[)[^[\]]*\]\s*$/.test(line)) {
        const inside = line.slice(1);
        if (LOGIC.test(inside)) { state.in = "logic"; stream.match(/^\[(?:else\s*if|end\s*if|\w+)/); return "keyword"; }
        if (WORDS.test(inside)) { state.in = "word"; stream.match(/^\[\w+/); return "builtin"; }
        state.in = "note"; stream.next(); return "comment";
      }
      if (start && !stream.string.slice(0, stream.pos).trim() && stream.match(/^[^:[\]]{1,40}:(?=\s|$)/)) return "strong";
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
    ["wait", "Wait", [["waitFor", "Wait", "[wait {10s}]"], ["status", "Asleep, busy, away for a while", "[@ is {asleep} 8h]"], ["offline", "Offline, with no wait", "[@ is {offline}]"], 0,
      ["day", "New day", "[day {Day 2, evening}]"], ["time", "Set the story's clock", "[time {21:14}]"], ["skip", "Skip ahead, with no wait", "[skip {3h}]"]]],
    ["logic", "If", [["if", "If", "[if {has_key}]\n@: You have it!\n[end if]"], ["ifElse", "If, or else", "[if {has_key}]\n@: You have it!\n[else]\n@: Where is it?\n[end if]"], ["ifMore", "If a number is more than", "[if {trust} > 2]\n@: I knew it.\n[end if]"], ["ifWords", "If words are", "[if {pet} is \"Rose\"]\n@: What a name.\n[end if]"], 0,
      ["set", "Remember something", "[set {has_key}]"], ["setNumber", "Remember a number", "[set {trust} to 3]"], ["setWords", "Remember words", "[set {pet} to \"Rose\"]"], ["add", "Add to a number", "[set {trust} + 1]"], ["take", "Take from a number", "[set {trust} - 1]"]]],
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
    // drawn to the left of its box: Twine leaves no space between a format's icon and its label
    const icon = (id) => "data:image/svg+xml," + encodeURIComponent(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='2.5 -1.5 27 27' fill='none' stroke='${env.foregroundColor}' stroke-width='2.1' stroke-linecap='round' stroke-linejoin='round'><path d='${SVG[id]}'/></svg>`);
    return MENU.map(([id, label, what]) => (Array.isArray(what) ? { type: "menu", icon: icon(id), label, items: what.map((x) => (x ? { type: "button", command: x[0], label: x[1] } : { type: "separator" })) } : { type: "button", command: id, icon: icon(id), label }));
  };
  this.editorExtensions = { twine: { "^2.4.0-alpha1": { codeMirror: { mode, commands, toolbar } } } };
}

function format(page) {
  const icon = /<link rel="icon" href="data:image\/svg\+xml,([^"]*)"/.exec(page);
  const f = {
    name: NAME, version: VERSION, author: "robdevops", url: "https://github.com/robdevops/storyengine", license: "MIT", proofing: false,
    description: "Plays the story as a chat: messages, choices, pictures, sounds and waits. Every story starts with a line like [chat Alice].",
    ...(icon && { image: "data:image/svg+xml," + icon[1] }), source: source(page), hydrate: "(" + editor + ").call(this)",
  };
  return "window.storyFormat(" + JSON.stringify(f) + ");\n";
}

if (require.main === module) {
  if (process.argv.length !== 3) { console.error("usage: twineformat.js player.html > campfire.js"); process.exit(2); }
  try { process.stdout.write(format(require("fs").readFileSync(process.argv[2], "utf8"))); }
  catch (e) { console.error("twineformat: " + e.message); process.exit(1); }
}
module.exports = { format, editor };
