/* What the editor's live preview (scripts/site.js) and the page that Twine's Play and
   Test open (scripts/twineformat.js) add to the player, in its script: a play can begin
   at any passage, with what was remembered there, and heard({at, vars, chat, came, through}) is
   called after each step (through: the names of the passages come through by then). */
"use strict";
module.exports = { WATCH: `// "Vars survive restarts": last, the variables the play of the story whose was last seen with; held, those this play began with
// been: how the passage the play begins at was come to, when that passage alone was restarted
// hand: [[a variable, its value]], set by hand: the answers that such a one was given before give way to it
const answered = (hand) => {
  if (!CS.on || !hand.length) return; const names = [], st = CS.st; let name = "";
  CS.S.replay(CS.K.seed, CS.K.start, st.path, true, (t, step) => { if (step && "a" in step) names.push(name); name = t.input ? t.input.name : ""; });
  const by = new Map(hand); for (const p of st.path) if ("a" in p) { const k = names.shift(); if (by.has(k)) p.a = String(by.get(k)); }
};
let hold = false, whose = 0, last = null, held = null, been = null; const again = () => { held = hold && last || been && been.vars; };
const begins = csBegin; csBegin = () => { CS.S.been = been; begins(held); }; const restores = csRestore; csRestore = (K) => { CS.S.been = been; return restores(K); }; const agains = csAgain; csAgain = (path) => { if (!path) again(); agains(path); };
const redo = doRestart; doRestart = async (ask) => { const [first] = E.getSequence(), was = held; again(); G.story.hold = held; await redo(ask); if (E.getSequence()[0] === first) G.story.hold = held = was; }; // (not restarted after all)
// a plain Twee story, with no chat in it, plays in the player's own look. plain: what the last one was at
let plain = null, origin = {}; loadSave = async () => (plain ? { player: plain } : null);
const boots = bootTwee; bootTwee = async (d) => { G.story = d.w; d.w.hold = held; d.w.been = been; d.w.came = {}; await boots(d); if (plain) E.changeLanguage(d.w.lang, d.w); origin = d.w.origin || {}; };
const tellPlain = () => {
  const st = E.getPlayerData(), now = Date.now(), shown = st.seq.filter((n) => n.availableTime <= now), place = shown.length === st.seq.length ? st.cur : (shown.filter((n) => n.src).pop() || {}).src || "";
  last = { ...st.vars }; const at = origin[place] || place; heard({ at, vars: { ...st.vars }, chat: "", came: G.story.came[at], through: Object.keys(st.seen || {}).map((n) => origin[n] || n) });
};
const draws = refresh; refresh = (o) => { draws(o); if (!CS.on && E && E.twee) tellPlain(); };
const tell = () => { if (!CS.on) return; let vars = {}, at = "", came, through = []; try { const { visits, c } = CS.st.at; through = Object.keys(visits).map((n) => c.s.origin[n] || n); at = CS.st.at.origin().passage; came = CS.st.at.came; vars = { ...CS.st.at.show().vars }; last = vars; } catch (e) { /* the play has stopped */ } heard({ at, vars, chat: CHATLOOK.at, came, through }); };
const ran = csRun; csRun = () => { ran(); tell(); };
` };
