/* A QR code of a link, drawn here, so that no other site or library sees the link. Always version 6 (41 modules a side)
   with level M's correction, which holds 106 bytes, and mask 0. After ISO/IEC 18004. */
"use strict";
const qr = (() => {
  const N = 41, BLOCKS = 4, DATA = 27, FIX = 16, QUIET = 4;
  // the field of 256 that the correction is counted in
  const EXP = [], LOG = []; for (let i = 0, x = 1; i < 255; i++) { EXP[i] = x; LOG[x] = i; x = x << 1 ^ (x & 128 ? 0x11d : 0); }
  const times = (a, b) => (a && b ? EXP[(LOG[a] + LOG[b]) % 255] : 0);
  let gen = [1]; for (let i = 0; i < FIX; i++) { const next = [...gen, 0]; gen.forEach((g, at) => { next[at + 1] ^= times(g, EXP[i]); }); gen = next; }
  function fix(data) {
    const rest = [...data, ...Array(FIX).fill(0)];
    for (let i = 0; i < data.length; i++) { const lead = rest[i]; gen.forEach((g, at) => { rest[i + at] ^= times(g, lead); }); }
    return rest.slice(data.length);
  }
  // the modules, dark ones true, or null for a text that is too long
  function modules(text) {
    const b = [...new TextEncoder().encode(text)]; if (b.length > BLOCKS * DATA - 2) return null;
    const half = [4, b.length >> 4, b.length & 15, ...b.flatMap((x) => [x >> 4, x & 15]), 0], words = []; for (let i = 0; i < half.length; i += 2) words.push(half[i] << 4 | half[i + 1]);
    for (let pad = 0xec; words.length < BLOCKS * DATA; pad ^= 0xec ^ 0x11) words.push(pad);
    const blocks = Array.from({ length: BLOCKS }, (x, i) => words.slice(i * DATA, (i + 1) * DATA)), fixes = blocks.map(fix), all = [];
    for (const [l, n] of [[blocks, DATA], [fixes, FIX]]) for (let i = 0; i < n; i++) for (const x of l) all.push(x[i]);
    const m = Array.from({ length: N }, () => Array(N).fill(null)), ring = (y, x, dy, dx) => Math.max(Math.abs(y - dy), Math.abs(x - dx));
    // the three corners with their white edges, the small square, the dotted lines, and how it is written: level M, mask 0
    for (const [cy, cx] of [[3, 3], [3, N - 4], [N - 4, 3]]) for (let y = cy - 4; y <= cy + 4; y++) for (let x = cx - 4; x <= cx + 4; x++) if (m[y] && x >= 0 && x < N) m[y][x] = ![2, 4].includes(ring(y, x, cy, cx));
    for (let y = N - 9; y < N - 4; y++) for (let x = N - 9; x < N - 4; x++) m[y][x] = ring(y, x, N - 7, N - 7) !== 1;
    for (let i = 8; i < N - 8; i++) m[6][i] = m[i][6] = i % 2 === 0;
    const how = 0b101010000010010, bit = (i) => !!(how >> i & 1);
    for (let n = 0; n < 15; n++) { const near = (k) => k + (k > 5), far = n < 8; m[far ? near(n) : N - 15 + n][8] = bit(n); m[8][far ? N - 1 - n : near(14 - n)] = bit(n); } // (near: past the dotted line)
    m[N - 8][8] = true;
    // the bits, two columns at a time, from the right, up and down
    let at = 0; for (let right = N - 1, up = true; right > 0; right -= 2, up = !up) {
      if (right === 6) right = 5;
      for (let row = 0; row < N; row++) { const y = up ? N - 1 - row : row; for (const x of [right, right - 1]) if (m[y][x] === null) { m[y][x] = !!((all[at >> 3] ?? 0) >> (7 - (at & 7)) & 1) !== ((y + x) % 2 === 0); at++; } }
    }
    return m;
  }
  // as a picture for a page, named for those who can't see it. null: the text is too long
  function draw(text, name) {
    const m = modules(text); if (!m) return null;
    const NS = "http://www.w3.org/2000/svg", svg = document.createElementNS(NS, "svg"), path = document.createElementNS(NS, "path"), all = N + 2 * QUIET;
    svg.setAttribute("viewBox", `0 0 ${all} ${all}`); svg.setAttribute("role", "img"); svg.setAttribute("aria-label", name); svg.setAttribute("class", "qr"); svg.setAttribute("shape-rendering", "crispEdges");
    path.setAttribute("d", m.flatMap((row, y) => row.map((on, x) => (on ? `M${x + QUIET} ${y + QUIET}h1v1h-1z` : ""))).join("")); svg.append(path); return svg;
  }
  return { modules, draw };
})();
if (typeof module !== "undefined") module.exports = qr;
