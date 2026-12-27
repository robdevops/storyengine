#!/usr/bin/env node
/* Makes the story format for Twine from web/player.html: a file that Twine adds
   by its address, so that its Play, Test and Publish show a story in campfire
   engine, and its passage editor colours the chat format's lines.

     node scripts/twineformat.js web/player.html > campfire.js

   The page in it is the one scripts/storyonly.js cuts, with Twine's data of the
   story in its body; twineBoot in the player reads that. */
"use strict";

const NAME = "Campfire Engine", VERSION = "1.0.0"; // (the same version is read again from its address each time Twine opens)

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
  const LOGIC = /^(?:if|else|end|set)\b/, WORDS = /^(?:chat|group|wait|skip|time|day|question|checkpoint|ask|ending|music|sound|profile|picture|voice|video|location)\s/;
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
  const SVG = {
    chat: "<path d='M4 5h16v11H11l-5 4v-4H4z'/>", picture: "<path d='M4 5h16v14H4z M4 16l5-5 4 4 3-3 4 4'/><circle cx='15' cy='9' r='1.3'/>", choice: "<path d='M4 12h6 M10 12l5-6h5 M10 12l5 6h5'/>",
    wait: "<circle cx='12' cy='12' r='8'/><path d='M12 7v5l3 2'/>", logic: "<path d='M12 3l8 9-8 9-8-9z M10 10Q12 7 14 10L12 13 M12 16v.2'/>", ending: "<path d='M6 21V4h12l-3 4 3 4H6'/>", more: "<path d='M12 5v14 M5 12h14'/>",
  };
  const PUT = {
    chat: ["Open a chat", "[chat {Alice}]"], picture: ["Picture", "Alice: [picture {photo.png}: Look!]"], choice: ["Choice", "[[{What they answer}]]"],
    wait: ["Wait", "[wait {10s}]"], logic: ["If", "[if {has_key}]\nAlice: You have it!\n[else]\nAlice: Where is it?\n[end if]"], ending: ["Ending", "[ending {The hedgehog}: You let it stay.]"],
  };
  const MORE = {
    set: ["Remember something", "[set {has_key}]"], ask: ["Ask for a typed answer", "[ask name {What's your name?}]"], group: ["Open a group", "[group {Neighbours}: Alice, Bob]"],
    voice: ["Voice message", "Alice: [voice {hello.mp3}]"], video: ["Video", "Alice: [video {garden.mp4}]"], sound: ["Sound effect", "[sound {door.mp3}]"], music: ["Music", "[music {rain.mp3}]"],
    time: ["Time of day", "[time {08:30}]"], day: ["Name of the day", "[day {Monday}]"], profile: ["Someone's profile", "[profile Alice {alice.png}: Keeps the garden.]"], checkpoint: ["Checkpoint", "[checkpoint {The greenhouse}]"],
  };
  const commands = {};
  for (const [id, [, text]] of Object.entries({ ...PUT, ...MORE })) commands[id] = (cm) => {
    const doc = cm.getDoc(), to = doc.getCursor("to"), line = doc.getLine(to.line), own = !line.trim();
    if (own) doc.setSelection({ line: to.line, ch: 0 }, { line: to.line, ch: line.length }); else doc.setCursor({ line: to.line, ch: line.length });
    const at = to.line + (own ? 0 : 1), [first] = text.split("\n"), a = first.indexOf("{"), b = first.indexOf("}") - 1;
    doc.replaceSelection((own ? "" : "\n") + text.replace(/[{}]/g, "") + (to.line === doc.lastLine() ? "\n" : ""));
    setTimeout(() => { if (doc.getLine(at) === first.replace(/[{}]/g, "")) doc.setSelection({ line: at, ch: a }, { line: at, ch: b }); cm.focus(); }, 60); // (Twine puts the text in only after this)
  };
  const toolbar = (cm, env) => {
    const icon = (id) => "data:image/svg+xml," + encodeURIComponent(`<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='${env.foregroundColor}' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'>${SVG[id]}</svg>`);
    return [...Object.entries(PUT).map(([id, [label]]) => ({ type: "button", command: id, icon: icon(id), label })),
      { type: "menu", icon: icon("more"), label: "More", items: Object.entries(MORE).map(([id, [label]]) => ({ type: "button", command: id, label })) }];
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
