// What the hand does to the ground, mirrored from the shader, and each row's baseline on the screen
// as the ground stands now. The letters ride that line rigidly: their width and height hold.
import { FOC0, HT, frame, height, smoothstep } from './framing.js'
import { arc, idx, logo } from './outline.js'

// ---- the hand, in world units (ring 1 is about 1; about 320 css px to the unit at 1440x900)
export const TOUCH = { SW_R: .60, SW_SHIFT: .057, SW_LENS: .027, PR_R: .34, PR_A: .011, RP_C: 1.45, RP_L: .27, RP_A: .021, RP_T: 1.15, RP_LL: .23, RP_R: .66, RP_G: 1.75 };
export const warp = (x, z, s) => { // the shader's warp, for the pointer's row and the rows' baselines
  let qx = x, qz = z;
  let vx = x - (s.bx || 0), vz = z - (s.by || 0), x2 = (vx * vx + vz * vz) / (TOUCH.SW_R ** 2);
  if (s.bump > 0 && x2 < 1) { const w = 1 - x2, n = Math.sqrt(x * x + z * z + .08), a = s.bump * TOUCH.SW_SHIFT * w ** 3 / n, b = s.bump * TOUCH.SW_LENS / .238 * w ** 3 / TOUCH.SW_R; qx -= x * a + vx * b; qz -= z * a + vz * b; }
  vx = x - (s.prx || 0); vz = z - (s.pry || 0); x2 = (vx * vx + vz * vz) / (TOUCH.PR_R ** 2);
  if (s.press > 0 && x2 < 1) { const a = s.press * TOUCH.PR_A / .238 * (1 - x2) ** 3 / TOUCH.PR_R; qx += vx * a; qz += vz * a; }
  const room = .35 + .65 * smoothstep(.2, .85, Math.hypot(x, z));
  for (const o of s.rip || []) { const vx = x - o.x, vz = z - o.y, r = Math.hypot(vx, vz), u = (TOUCH.RP_C * o.age - r) / TOUCH.RP_L;
    if (o.age <= 0 || u <= 0 || u >= 2.6) continue;
    const env = o.k * Math.max(0, 1 - o.age / TOUCH.RP_T) ** 1.5 / (1 + .45 * r) * smoothstep(0, .8 * TOUCH.RP_L, r) * (1 - smoothstep(.5 * TOUCH.RP_R, TOUCH.RP_R, r));
    const a = TOUCH.RP_A * room * env * Math.sin(2 * Math.PI * u) * smoothstep(0, .8, u) * (1 - smoothstep(1, 2.6, u)) / Math.max(r, 1e-4);
    qx -= vx * a; qz -= vz * a; }
  return [qx, qz];
};

// ---- each row's baseline on the screen as the ground stands now. The letters ride it rigidly: place along
// the row advances by screen length, so their width holds, and they stand square to it, so their height does
export const LN = 256
const logoAt = n => { const j = Math.floor(n), t = n - j; return logo[idx(j)] * (1 - t) + logo[idx(j + 1)] * t; };
export const lines = (set, a, s) => {
  const f = frame(s), A = s.w / s.h, cs = Math.cos(f.pitch), sn = Math.sin(f.pitch), D = FOC0 / f.k, ringOf = set.cam.ringOf;
  const proj = (x, z) => { const vy = height(ringOf(x, z)) - (HT + sn * D), vz = z + cs * D, zc = -sn * vy + cs * vz;
    return [(f.cx + FOC0 * x / zc / A) * s.w, s.h - (f.yp - FOC0 * (cs * vy + sn * vz) / zc) * s.h]; };   // y up
  return [0, 1, 2, 3].map(i => {
    const rs = a.rows[i * 4 + 3], [n0, n1] = a.ends[i];
    const flat = n => { const p = n => { const th = n / 1024 * 2 * Math.PI, r = logoAt(n); return proj(rs * r * Math.cos(th), rs * r * Math.sin(th)); }, a = p(n - 3), b = p(n + 3); return b[0] > a[0] && Math.abs(b[1] - a[1]) < 1.2 * (b[0] - a[0]); };
    let from = n0, to = n1; while (from > n0 - 40 && flat(from - 3)) from -= 3; while (to < n1 + 40 && flat(to + 3)) to += 3;
    const count = Math.floor((to - from) / 3) + 1;
    const rest = [], now = [], u0 = [], rho = [], slant = [], tall = [];
    for (let k = 0; k < count; k++) {
      const n = from + k * 3, th = n / 1024 * 2 * Math.PI, r = logoAt(n), x = rs * r * Math.cos(th), z = rs * r * Math.sin(th);
      const P = proj(x, z); rest.push(P); u0.push(arc[idx(n) * 4] * rs);
      // where the line is now: the ground point the movement brings onto this ring, found across the line
      const e = .002; let gx = ringOf(x + e, z) - ringOf(x - e, z), gz = ringOf(x, z + e) - ringOf(x, z - e);
      const l = Math.hypot(gx, gz) || 1, steep = l / (2 * e); gx /= l; gz /= l;
      const miss = t => { const w = warp(x + gx * t, z + gz * t, s); return ringOf(w[0], w[1]) - rs; };
      let t0 = 0, f0 = miss(0), t = -f0 / steep;
      for (let it = 0; it < 7 && Math.abs(f0) > 2e-4; it++) { const f1 = miss(t), d = (f1 - f0) / (t - t0); if (!isFinite(d)) break; t0 = t; f0 = f1; t -= f1 / Math.max(steep * .35, d); }
      now.push(proj(x + gx * t, z + gz * t));
    }
    for (let k = 0; k < count; k++) {
      const p = rest[Math.max(0, k - 1)], q = rest[Math.min(count - 1, k + 1)], m = Math.min(count - 1, k + 1) - Math.max(0, k - 1);
      const tx = q[0] - p[0], ty = q[1] - p[1], len = Math.hypot(tx, ty), du = (u0[Math.min(count - 1, k + 1)] - u0[Math.max(0, k - 1)]);
      rho.push(len / du);
      // the rest slant: how the place along the row changes going square off the line
      const n = from + k * 3, th = n / 1024 * 2 * Math.PI, r = logoAt(n), d = .01, V = proj((rs + d) * r * Math.cos(th), (rs + d) * r * Math.sin(th));
      const vx = V[0] - rest[k][0], vy = V[1] - rest[k][1], along = (vx * tx + vy * ty) / len, off = (vy * tx - vx * ty) / len;
      slant.push((d * arc[idx(n) * 4 + 2] - along / rho[k]) / off);
      // letter height as the rest picture draws it: the same ratio of the two screen gradients, clamped alike
      const across = Math.abs(off) / (d * arc[idx(n) * 4 + 1]), q_ = across * Math.hypot(1 / rho[k], slant[k]);
      tall.push(across / Math.max(.7, Math.min(1.9, q_)));
    }
    // place along the row by screen length, held at the middle
    // every measure of a letter goes with its place in the text, not with where on the screen it has got to
    const at = (v, w) => { let k = 0, hi = count - 1; while (hi - k > 1) { const m = (k + hi) >> 1; if (u0[m] <= w) k = m; else hi = m; }
      const t = Math.max(0, Math.min(1, (w - u0[k]) / (u0[hi] - u0[k] || 1))); return v[k] + (v[hi] - v[k]) * t; };
    const mid = count >> 1, u = new Array(count); u[mid] = u0[mid];
    for (let k = mid + 1; k < count; k++) u[k] = u[k - 1] + Math.hypot(now[k][0] - now[k - 1][0], now[k][1] - now[k - 1][1]) / at(rho, u[k - 1]);
    for (let k = mid - 1; k >= 0; k--) u[k] = u[k + 1] - Math.hypot(now[k + 1][0] - now[k][0], now[k + 1][1] - now[k][1]) / at(rho, u[k + 1]);
    const ang = now.map((_, k) => { const p = now[Math.max(0, k - 1)], q = now[Math.min(count - 1, k + 1)]; return Math.atan2(q[1] - p[1], q[0] - p[0]); });
    // one sample to an even step of screen x
    const x0 = now[0][0], step = (now[count - 1][0] - x0) / (LN - 1), row = [];
    for (let j = 0, k = 0; j < LN; j++) { const x = x0 + j * step; while (k < count - 2 && now[k + 1][0] < x) k++;
      const t = Math.max(0, Math.min(1, (x - now[k][0]) / (now[k + 1][0] - now[k][0] || 1))), mix = v => v[k] + (v[k + 1] - v[k]) * t;
      const w = mix(u); row.push([w, now[k][1] + (now[k + 1][1] - now[k][1]) * t, mix(ang), at(rho, w), at(slant, w), at(tall, w)]); }
    return { x0, step, row, rest, u0, rho };
  });
};
// the breakpoint dot keeps its place beside its letter: the same distance along the summit row and off it
export const markOn = (m, l, s) => {
  const mx = m[0], my = s.h - m[1];
  let k = 0, best = 1e9; l.rest.forEach((p, i) => { const d = Math.abs(p[0] - mx); if (d < best) { best = d; k = i; } });
  const p = l.rest[Math.max(0, k - 1)], q = l.rest[Math.min(l.rest.length - 1, k + 1)], a = Math.atan2(q[1] - p[1], q[0] - p[0]);
  const dx = mx - l.rest[k][0], dy = my - l.rest[k][1], along = dx * Math.cos(a) + dy * Math.sin(a), up = dy * Math.cos(a) - dx * Math.sin(a), want = l.u0[k] + along / l.rho[k];
  let j = 0; while (j < LN - 2 && l.row[j + 1][0] < want) j++;
  const r = l.row[j], r2 = l.row[j + 1], t = (want - r[0]) / (r2[0] - r[0] || 1), x = l.x0 + (j + t) * l.step, y = r[1] + (r2[1] - r[1]) * t, b = r[2] + (r2[2] - r[2]) * t;
  return [x - up * Math.sin(b), s.h - (y + up * Math.cos(b))];
};
