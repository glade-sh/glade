// The logo's outline as a polar radius, and the arc lengths along it. Both become textures.

export const logo = (() => {
  const d = [[29.8,4.2],[36.8,6.9,39.6,16.7,43.6,24.6],[47.5,32.3,49.8,39.1,44.9,43.6],[40.1,48,31.9,43.9,25.1,43.3],[17.8,42.6,8.6,48.6,5.4,42.3],[2.3,36.1,8.1,27,11.7,19.3],[15.2,11.8,23.2,1.5,29.8,4.2]];
  const pts = []; let a = d[0];
  for (const c of d.slice(1)) { for (let i = 0; i < 80; i++) { const u = i / 80, v = 1 - u;
      const f = k => v*v*v*a[k] + 3*v*v*u*c[k] + 3*v*u*u*c[2+k] + u*u*u*c[4+k];
      const x = f(0) - 26, y = 28 - f(1); pts.push([Math.atan2(y, x), Math.hypot(x, y)]); }
    a = [c[4], c[5]]; }
  pts.sort((p, q) => p[0] - q[0]);
  const at = th => { let i = pts.findIndex(p => p[0] > th); if (i < 0) i = 0; const q = pts[i], p = pts[(i + pts.length - 1) % pts.length];
    const span = (q[0] - p[0] + 7 * Math.PI) % (2 * Math.PI) - Math.PI || 1e-6, off = (th - p[0] + 7 * Math.PI) % (2 * Math.PI) - Math.PI;
    return p[1] + (q[1] - p[1]) * Math.max(0, Math.min(1, off / span)); };
  // the exact outline, only lightly rounded so ridges keep no kink
  const n = 1024, raw = Array.from({ length: n }, (_, i) => at(i / n * 2 * Math.PI - (i / n > .5 ? 2 * Math.PI : 0)));
  const mean = raw.reduce((a, b) => a + b, 0) / n, out = new Float32Array(n);
  for (let i = 0; i < n; i++) { let v = 0, sw = 0; for (let j = -18; j <= 18; j++) { const w = Math.exp(-j * j / 90); v += raw[(i + j + n) % n] * w; sw += w; } out[i] = v / sw / mean; }
  return out; })();
// the exact outline in one channel, a much rounder one in the next
export const logoData = (() => { const n = logo.length, soft = new Float32Array(n), d = new Float32Array(n * 4);
  for (let i = 0; i < n; i++) { let v = 0, sw = 0; for (let j = -300; j <= 300; j++) { const w = Math.exp(-j * j / 24000); v += logo[(i + j + n) % n] * w; sw += w; } soft[i] = v / sw; }
  for (let i = 0; i < n; i++) { d[i * 4] = logo[i]; d[i * 4 + 1] = soft[i]; }
  return d; })();

export const idx = n => ((n % 1024) + 1024) % 1024

export const arc = (() => { // arc length (from the near middle), normal distance and slant, by angle
  const n = 1024, step = 2 * Math.PI / n, data = new Float32Array(n * 4), len = new Float64Array(n);
  const at = i => logo[(i + 2 * n) % n];
  const mid = -n / 4;
  for (let i = 0; i < n; i++) { const r = at(i), dr = (at(i + 1) - at(i - 1)) / (2 * step), l = Math.hypot(r, dr);
    data[i * 4 + 1] = r * r / l; data[i * 4 + 2] = r * dr / l; len[i] = l * step; }
  for (let dirn of [1, -1]) { let sum = 0; for (let k = 1; k <= n / 2; k++) { const i = (mid + dirn * k + n) % n, p = (mid + dirn * (k - 1) + n) % n; sum += dirn * (len[i] + len[p]) / 2; data[i * 4] = sum; } }
  return data; })();
