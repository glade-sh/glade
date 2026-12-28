// Where the summit stands and how large the hill is for each layout, and the same camera as the
// shader's, so the rows can be set by what the eye sees and the pointer can find its ring.
import { idx, logo } from './outline.js'

export const HT = .27, FOC0 = 3.2;
export const smoothstep = (a, b, x) => { x = Math.max(0, Math.min(1, (x - a) / (b - a))); return x * x * (3 - 2 * x); };
const ledge = q => { const u = (((q - .31) / .23) % 1 + 1) % 1; return smoothstep(0, .4, u) * (1 - smoothstep(.4, 1, u)) * smoothstep(.22, .31, q) * (1 - smoothstep(1.1, 1.22, q)); };
export const height = q => HT * Math.exp(-q * q / .46) - .016 * ledge(q);
// canvas pixels of the point at ring number q, angle index n
export function projector(s, f) {
  const A = s.w / s.h, cs = Math.cos(f.pitch), sn = Math.sin(f.pitch), D = FOC0 / f.k;
  return (q, n) => { const a = n / 1024 * 2 * Math.PI, r = logo[idx(n)], x = q * r * Math.cos(a), z = q * r * Math.sin(a);
    const vy = height(q) - (HT + sn * D), vz = z + cs * D, zc = -sn * vy + cs * vz;
    return [(f.cx + FOC0 * x / zc / A) * s.w, (f.yp - FOC0 * (cs * vy + sn * vz) / zc) * s.h]; };
}
export function frame(s) {
  const A = s.w / s.h, dpr = s.dpr || 1, cssW = s.w / dpr, cssH = s.h / dpr;
  const wd = s.wide === undefined ? +(A >= 1.2) : s.wide;
  // the first screen ends where the debugger window begins: s.floor. The closing hill has no window
  const floor = !s.act && s.floor ? s.floor * s.h : 0;
  const ys = (f, q) => { const p = projector(s, f), v = []; for (let n = 0; n < 1024; n += 8) v.push(p(q, n)[1]); return [Math.min(...v), Math.max(...v)]; };
  if (wd) { const t = smoothstep(1.33, 1.6, A);
    const f = { wd, phone: false, k: Math.max(Math.min((.455 + .05 * t) * A, .86) / 2.26, 300 / cssH), cx: .775 - .045 * t, yp: .495, pitch: .82 };
    if (floor) fit(f);
    return f; }
  if (cssW < 640) { const f = { wd, phone: true, k: A < .8 ? A / 1.70 : Math.min(.585 * A, .95) / 2.26, cx: .5, yp: 0, pitch: .625 };
    const end = s.end === undefined ? .45 : s.end;
    // under the buttons; above the window stay the summit's row and the next one a phone has room to set
    // (ring .7: the row under the summit's is too long for a phone), the hill shrinking a little if it must
    for (let i = 0; ; i++) {
      const under = (end * s.h + 25 * dpr - ys(f, 1)[0]) / s.h;
      const above = floor ? (floor - 16 * dpr - ys(f, .7)[1]) / s.h : Infinity;
      f.yp = Math.max(under, Math.min(.78, above));
      if (under <= above || i === 4) return f;
      f.yp = 0; f.k *= .95;
    } }
  // stacked: the hill takes the width, under the words; the summit and two upper terraces stay above the window
  const top = (s.end === undefined ? .45 : s.end) * s.h, fold = floor || s.h, f = { wd, phone: false, cx: .5, yp: 0, pitch: .66, k: 0 };
  // keep the width first: a short window flattens the view before it shrinks the hill
  for (let diam = Math.min(Math.max(.92 * cssW, 676), 1000); ; diam -= .02 * cssW) for (const pitch of [.66, .6, .54, .49]) {
    f.pitch = pitch; f.k = diam / 2.26 / cssH; f.yp = 0;
    const outer = ys(f, 1), next = ys(f, .54), free = fold - top, size = outer[1] - outer[0];
    // at least 41 px between the buttons and the far tip; the window may take the lower terraces
    const least = top + 41 * dpr - outer[0];
    let y = size < free - 32 * dpr ? Math.max(least, top + (free - size) * .45 - outer[0]) : least;
    const fits = y + next[1] <= fold - 8 * dpr;
    f.yp = y / s.h;
    if (fits || (diam <= .7 * cssW && pitch === .49)) return f;
  }

  // Side by side, above the window: ring 1 whole, its top clear of the navigation (s.roof), its middle
  // level with the words, and air between it and the window; shorter screens shrink it a little
  function fit(f) {
    const top = s.roof * s.h, gap = Math.max(40, Math.min(56, 40 + (cssH - 720) * 16 / 180)), bottom = floor - gap * dpr;
    for (let i = 0; i < 2; i++) { const [a, b] = ys(f, 1); if (b - a > bottom - top) f.k *= (bottom - top) / (b - a); }
    const [a, b] = ys(f, 1), half = (b - a) / 2;
    const middle = Math.min(bottom - half, Math.max(top + half, floor / 2));
    f.yp += (middle - (a + b) / 2) / s.h;
  }
}

// the same camera as the shader's, to set the rows by what the eye sees and to find the pointer's ring
export function camera(s) {
  const A = s.w / s.h, f = frame(s), { k, cx, yp, pitch, wd } = f, cs = Math.cos(pitch), sn = Math.sin(pitch), D = FOC0 / k;
  const project = projector(s, f);
  // the ring number under a point of the canvas (0..1, y down)
  const ringOf = (x, z) => { let i = Math.atan2(z, x) / (2 * Math.PI) * 1024; const j = Math.floor(i), t = i - j; return Math.hypot(x, z) / (logo[idx(j)] * (1 - t) + logo[idx(j + 1)] * t); };
  const ground = (px, py) => { const sx = (px - cx) * A, sy = yp - py;
    const dx = sx, dy = -sn * FOC0 + cs * sy, dz = cs * FOC0 + sn * sy, oy = HT + sn * D, oz = -cs * D;
    if (dy >= -1e-3) return null;
    const under = t => oy + dy * t < height(ringOf(dx * t, oz + dz * t));
    const t0 = (oy - HT - .02) / -dy, t1 = (oy + .05) / -dy; let a = t0, b = t1;
    for (let i = 1; i <= 24; i++) { const t = t0 + (t1 - t0) * i / 24; if (under(t)) { b = t; break; } a = t; }
    for (let i = 0; i < 12; i++) { const m = (a + b) / 2; if (under(m)) b = m; else a = m; }
    return [dx * a, oz + dz * a]; };
  const ringAt = (px, py) => { const g = ground(px, py); return g ? ringOf(g[0], g[1]) : 9; };
  return { wd, phone: f.phone, A, k, project, idx, ringAt, ringOf, ground, f };
}
