package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

// webTake is the script that takes functions out of the page's code by
// their first words, for the tests here.
const webTake = `
const src = require("fs").readFileSync(process.argv[2], "utf8"), take = (...heads) => heads.map((h) => { const at = src.indexOf("\n" + h); if (at < 0) throw new Error("not there: " + h); const line = src.indexOf("\n", at + 1), one = src.slice(at + 1, line); return /\}\s*$/.test(one) ? one : src.slice(at + 1, src.indexOf("\n}", at) + 2); }).join("\n");
`

// TestWebPhoneMusic reads the music tables of made-up iPhone programs: one
// a dictionary the code builds on its stack, one laid out in the data.
func TestWebPhoneMusic(t *testing.T) {
	const script = webTake + `
const MUSIC_MIN_BYTES = 1000; eval("globalThis.machMusic = " + take("async function machMusic("));
const base = 0x100000000, sizes = [["calm.mp3", 5000], ["storm.mp3", 5000], ["dawn.mp3", 5000], ["tap.mp3", 10]];
// a program of these sections: {name: bytes}, each at a place of its own; made from what at(name) says of the others
function program(make, fat) {
  const names = ["__text", "__cfstring", "__cstring", "__const"], va = (n) => base + 0x1000 * (1 + names.indexOf(n)), b = Buffer.alloc(0x5000), secs = make(va), pad = (s) => Buffer.concat([Buffer.from(s), Buffer.alloc(16)]).subarray(0, 16);
  b.writeUInt32LE(0xfeedfacf, 0); b.writeUInt32LE(0x100000c, 4); b.writeUInt32LE(1, 16);
  b.writeUInt32LE(0x19, 32); b.writeUInt32LE(72 + 80 * 4, 36); b.writeBigUInt64LE(BigInt(base), 56); b.writeBigUInt64LE(0x5000n, 64); b.writeBigUInt64LE(0n, 72); b.writeBigUInt64LE(0x5000n, 80); b.writeUInt32LE(4, 96);
  names.forEach((n, i) => { const o = 104 + 80 * i, d = secs[n] || Buffer.alloc(0); pad(n).copy(b, o); b.writeBigUInt64LE(BigInt(va(n)), o + 32); b.writeBigUInt64LE(BigInt(d.length), o + 40); b.writeUInt32LE(va(n) - base, o + 48); d.copy(b, va(n) - base); });
  if (!fat) return new Blob([b]);
  const h = Buffer.alloc(0x1000); h.writeUInt32BE(0xcafebabe, 0); h.writeUInt32BE(2, 4); h.writeUInt32BE(12, 8); h.writeUInt32BE(0x100000c, 28); h.writeUInt32BE(0x1000, 36); h.writeUInt32BE(b.length, 40); return new Blob([h, b]);
}
const words = (list) => { const at = new Map(); let s = ""; for (const w of list) { at.set(w, s.length); s += w + "\0"; } return [at, Buffer.from(s)]; };
function built(pairs, drop) {
  return (va) => {
    const [at, text] = words([...new Set(pairs.flat())]), keys = [...at.keys()], cf = Buffer.alloc(32 * keys.length); keys.forEach((w, i) => { cf.writeBigUInt64LE(BigInt(va("__cstring") + at.get(w)), 32 * i + 16); cf.writeBigUInt64LE(BigInt(w.length), 32 * i + 24); });
    const code = [], put = (w) => code.push(w >>> 0), adr = (r, w) => { const d = va("__cfstring") + 32 * keys.indexOf(w) - (va("__text") + 4 * code.length); put(0x10000000 | (d & 3) << 29 | ((d >> 2) & 0x7ffff) << 5 | r); }, O = 0x80, K = 0x10;
    put(0xd10803ff); // sub sp, sp, #0x200
    pairs.forEach(([k, v], i) => {
      adr(8, k); if (i % 2) put(0xf80003e8 | (K + 8 * i) << 12); else put(0xf90003e8 | (K / 8 + i) << 10); // stur, str
      const after = pairs[i + 1], before = pairs[i - 1], even = !(i % 2);
      if (even && after && after[1] === v) { adr(9, v); put(0x4e080d20); put(0x3d8003e0 | (O + 8 * i) / 16 << 10); } // dup, str q (a pair of equal values)
      else if (even || before[1] !== v) { adr(9, v); put(0xa9000000 | (O / 8 + i) << 15 | 31 << 10 | 31 << 5 | 9); } // stp x9, xzr (xzr's slot gets overwritten)
    });
    put(0x91000000 | O << 10 | 31 << 5 | 2); put(0x91000000 | K << 10 | 31 << 5 | 3); if (drop) put(0xd65f03c0); put(0x94000000); put(0xd65f03c0);
    const b = Buffer.alloc(4 * code.length); code.forEach((w, i) => b.writeUInt32LE(w, 4 * i)); return { __text: b, __cfstring: cf, __cstring: text };
  };
}
function laid(entries) {
  return (va) => {
    const long = "a much longer name of a place", [at, text] = words(["hello", "calm", "storm", "dawn", "bye", long]), d = Buffer.alloc(32 + 24 * entries.length); d.writeUInt32LE(entries.length, 16);
    entries.forEach(([k, v], i) => { const o = 32 + 24 * i; if (k.length < 16) { d.write(k, o); d[o + 15] = 0xe0 | k.length; } else { d.writeUInt32LE(k.length, o); d[o + 7] = 0xd0; d.writeBigUInt64LE(BigInt(va("__cstring") + at.get(k) - 32), o + 8); d[o + 15] = 0x80; } d[o + 16] = v; });
    return { __cstring: text, __const: d };
  };
}
const pairs = [["Mill", "storm"], ["Pond", "storm"], ["Gate", "dawn"], ["Alice", "calm"], ["default", "calm"]], show = (l) => l.map((x) => x.map((p) => p.key + "=" + p.file).join()).join(" | ");
(async () => console.log(JSON.stringify({
  built: show(await machMusic(program(built(pairs)), sizes)), fat: show(await machMusic(program(built(pairs), true), sizes)), gone: show(await machMusic(program(built(pairs, true)), sizes)), other: show(await machMusic(program(built([["Mill", "tap"], ["Pond", "tap"]])), sizes)),
  laid: show(await machMusic(program(laid([["Mill", 1], ["a much longer name of a place", 2], ["Pond", 1], ["Gate", 0]])), sizes)), few: show(await machMusic(program(laid([["Mill", 1], ["Pond", 9]])), sizes)), none: show(await machMusic(new Blob(["Alice and Bob"]), sizes)),
})))();`
	var got map[string]string
	webUni(t, script, &got, filepath.Join("web", "player.html"))
	const table = "default=calm.mp3,Mill=storm.mp3,Pond=storm.mp3,Gate=dawn.mp3,Alice=calm.mp3"
	want := map[string]string{
		"built": table, "fat": table, "gone": "", "other": "",
		"laid": "default=calm.mp3,Mill=storm.mp3,a much longer name of a place=dawn.mp3,Pond=storm.mp3,Gate=calm.mp3",
		"few":  "", "none": "",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestWebCafWav unpacks a tone packed as Apple's IMA 4:1, and plain
// samples, from Apple's container.
func TestWebCafWav(t *testing.T) {
	const script = webTake + `
eval("globalThis.cafWav = " + take("function cafWav(")); const steps = eval(src.match(/const steps = (\[16, 17.*?\]), turn/)[1]), turn = (q) => (q < 4 ? -1 : 2 * q - 6);
for (let low = 14; low > 6; low--) steps.unshift(low);
const tone = Array.from({ length: 640 }, (_, i) => Math.round(8000 * Math.sin(i / 9)));
function pack(l) {
  const out = []; let v = 0, i = 0;
  for (let p = 0; p < l.length; p += 64) {
    const h = (v & ~127) | i; out.push((h >> 8) & 255, h & 255); let low = 0;
    for (let k = 0; k < 64; k++) { const s = steps[i], d = l[p + k] - v; let q = d < 0 ? 8 : 0, a = Math.abs(d); if (a >= s) { q |= 4; a -= s; } if (a >= s >> 1) { q |= 2; a -= s >> 1; } if (a >= s >> 2) q |= 1; const e = (s >> 3) + (q & 1 ? s >> 2 : 0) + (q & 2 ? s >> 1 : 0) + (q & 4 ? s : 0); v += q & 8 ? -e : e; i = Math.max(0, Math.min(88, i + turn(q & 7))); if (k & 1) out.push(low | q << 4); else low = q; }
  }
  return Buffer.from(out);
}
function caf(form, bits, packet, frames, data, count, flags = 0) {
  const chunk = (id, b) => { const h = Buffer.alloc(12); h.write(id, 0); h.writeBigInt64BE(BigInt(b.length), 4); return Buffer.concat([h, b]); }, d = Buffer.alloc(32), p = Buffer.alloc(24); d.writeDoubleBE(8000, 0); d.write(form, 8); [flags, packet, frames, 1, bits].forEach((x, i) => d.writeUInt32BE(x, 12 + 4 * i)); p.writeBigInt64BE(BigInt(count), 8);
  const b = Buffer.concat([Buffer.from([99, 97, 102, 102, 0, 1, 0, 0]), chunk("desc", d), chunk("pakt", p), chunk("data", Buffer.concat([Buffer.alloc(4), data]))]); return b.buffer.slice(b.byteOffset, b.byteOffset + b.length);
}
(async () => {
  const raw = Buffer.alloc(8); [1, -2, 300, -400].forEach((x, i) => raw.writeInt16BE(x, 2 * i));
  const wav = async (b) => { const w = cafWav(b); if (!w) return null; const v = Buffer.from(await w.arrayBuffer()); return { rate: v.readUInt32LE(24), s: Array.from({ length: v.readUInt32LE(40) / 2 }, (_, i) => v.readInt16LE(44 + 2 * i)) }; };
  const a = await wav(caf("ima4", 0, 34, 64, pack(tone), 600)), b = await wav(caf("lpcm", 16, 2, 1, raw, 4));
  const other = cafWav(caf("aac ", 0, 0, 1024, raw, 4)), cut = cafWav(caf("lpcm", 16, 2, 1, raw, 4).slice(0, 90));
  const far = a.s.some((got, at) => at > 39 && Math.abs(got - tone[at]) > 700);
  console.log(JSON.stringify({ rate: a.rate, n: a.s.length, near: !far, plain: b.s.join(), other, cut }));
})();`
	var got map[string]any
	webUni(t, script, &got, filepath.Join("web", "player.html"))
	want := map[string]any{"rate": 8000., "n": 600., "near": true, "plain": "1,-2,300,-400", "other": nil, "cut": nil}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// TestWebUniMusic checks which of a chat game's music and cues sound, and
// when: the music of its start till a chat is seen, the cue of a chapter's
// end with the music, a disturbance once its chat is seen, and the sound
// that goes on after a call.
func TestWebUniMusic(t *testing.T) {
	const script = webTake + `
const pre = "assets", clip = (id) => [{ name: "f" }, { id }], list = (...l) => ({ m_PersistentCalls: { m_Calls: l.map(([m, a, target]) => ({ m_MethodName: m, m_Target: target || { f: 0, id: 0 }, m_Arguments: { m_StringArgument: "", m_ObjectArgument: { f: 0, id: 0 }, ...a } })) } });
// what the reader keeps of two contacts
const R = Object.create(NODES.Reader.prototype); R.at = (f, p) => (p.id ? { cls: "GenericOnEnable", f, id: p.id } : null); R.decode = () => ({ onDisable: list(["Play", {}, { f: 0, id: 9 }]) });
const f = { name: "scene", ext: [pre] }, one = { cls: "ContactableGlitchHandler" }, two = { cls: "PhoneCallState" }, no = { cls: "ContactableGlitchHandler" };
R.sounds(f, { useableEventOne: list(["PrepareTriggerPath", { m_StringArgument: "alice" }]), useableEventTwo: list(["PlayOneShotEffect", { m_ObjectArgument: { f: 1, id: 5 } }]) }, one);
R.sounds(f, { useableEventOne: list(["SetTempVideoStartAndEndEvent", { m_ObjectArgument: { f: 0, id: 3 } }]) }, two); R.sounds(f, {}, no);
// the player
globalThis.prefs = { sound: true, music: true }; globalThis.document = { hidden: false }; const start = { hidden: true }; globalThis.$ = () => start; let log = []; const say = () => { const l = log.join(); log = []; return l; };
const snd = { play: async (x, o = {}) => { const n = x[1].id; log.push("play " + n + (o.loop ? " round" : "")); return { go: () => log.push("go " + n), pause: () => log.push("pause " + n), stop: () => log.push("stop " + n), fade: (s) => log.push("fade " + n + " " + s) }; } };
globalThis.UC = { on: true, snd, view: { at: "list" }, S: { cues: { alice: [pre, 0, 5] } }, b: { at: (q, p) => clip(p.id) }, V: { game: { f: { name: "scene" } }, sound: { f: {}, tune: { clip: clip(7), o: { loop: true }, out: 1 }, v: { ambient: { f: 0, id: 1 }, soundeffects: [{ name: "EpisodeComplete", clip: { id: 2 }, targetSourceReferenece: { f: 0, id: 1 } }, { name: "MSGSend", clip: { id: 3 }, targetSourceReferenece: { f: 0, id: 4 } }] } } } };
globalThis.uniKeep = () => {}; globalThis.uniDraw = () => {}; globalThis.uniHangUp = () => { log.push("hung up"); UC.call = null; }; globalThis.uniSource = (id) => ({ clip: clip(id), o: { loop: true } });
eval(take("function uniPic(", "function uniSound(", "function uniTheTune(", "function uniTune(", "function uniCue(", "function uniCallOver(").replace(/^function (\w+)/gm, "globalThis.$1 = function $1")); const rest = () => new Promise((r) => setTimeout(r)), out = {};
(async () => {
  out.read = [one.glitch, two.after, no.glitch || null, no.after || null];
  prefs.music = false; uniTune(); await rest(); out.off = say(); prefs.music = true; uniTune(); uniTune(); await rest(); out.on = say(); uniTune(); out.again = say();
  document.hidden = true; uniTune(); uniCue("alice"); out.hidden = say(); document.hidden = false; uniTune(); say(); UC.view = { at: "chat", k: "alice" }; uniTune(); uniCue("alice"); uniCue("alice"); out.chat = say(); UC.view = { at: "list" }; uniTune(); await rest(); out.after = say();
  uniSound("EpisodeComplete"); uniSound("MSGSend"); out.both = say(); prefs.sound = false; uniSound("EpisodeComplete"); uniSound("MSGSend"); out.music = say(); prefs.sound = true; prefs.music = false; uniSound("EpisodeComplete"); uniSound("MSGSend"); out.sound = say(); prefs.music = true;
  const c = (UC.call = { after: two.after }); uniCallOver(c); uniCallOver(c); await rest(); out.left = say(); document.hidden = true; uniTune(); document.hidden = false; uniTune(); out.away = say(); const d = (UC.call = {}); uniCallOver(d); out.call = say();
  console.log(JSON.stringify(out));
})();`
	var got map[string]any
	webUni(t, script, &got, filepath.Join("web", "player.html"))
	want := map[string]any{
		"read": []any{map[string]any{"k": "alice", "sound": []any{"assets", 0., 5.}}, []any{"scene", 0., 9.}, nil, nil},
		"off":  "", "on": "play 7 round,go 7", "again": "go 7", "hidden": "pause 7", "chat": "fade 7 1,play 5", "after": "",
		"both": "play 2,play 3", "music": "play 2", "sound": "play 3",
		"left": "play 9 round,go 9", "away": "pause 9,go 9", "call": "hung up",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}
