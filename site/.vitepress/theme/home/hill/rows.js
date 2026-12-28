// The hill carries one real call stack, base to summit, set as contour labels: the text is drawn
// once into a canvas, which the shader reads along each row's line.
import { camera } from './framing.js'
import { arc, idx } from './outline.js'

export const FACE = '"IBM Plex Mono"'
// what each letter of a row is, by the channels of its ink: string, keyword, type, anything else
const TOKENS = /('[^']*'|"[^"]*")|\b(insert|return|await|async|this|new|action|value|lightning-button|apex:commandButton)\b|\b(CaseService|label(?==)|onclick(?==))\b|([\s\S])/g
const OFF = [0, .35, -.3, .1]                                               // a little off centre, each its own way

// rows summit first; 'result' holds the closing hill's rows; s is the canvas size
export function setRows(s, stackRows, result) {
  const cam = camera(s), { wd, k, project, idx } = cam;
  const dpr = s.dpr || 1, unit = k * s.h, css = unit / dpr;                  // device and css px per world unit
  const floor = cam.phone ? 9 : 11, most = cam.phone ? 9.2 : Math.max(floor, Math.min(14, 11.8 * css / 337));
  const BOTTOM = -256;
  // each row along the middle of its terrace's near side, as the eye measures it
  const middle = (s0, s1) => { const want = (project(s0, BOTTOM)[1] + project(s1, BOTTOM)[1]) / 2; let lo = s0, hi = s1;
    for (let j = 0; j < 30; j++) { const m = (lo + hi) / 2; if (project(m, BOTTOM)[1] < want) lo = m; else hi = m; } return lo; };
  const BASES = [[.10, .31], [.31, .54], [.54, .77], [.77, 1]];
  // the stretch of a row where the baseline slopes under 35 degrees and stays on the canvas
  const flat = q => { const end = dir => { let n = BOTTOM;
      while (Math.abs(n - BOTTOM) < 250) { const p = project(q, n + dir * 2), a = project(q, n + dir * 2 - 4), b = project(q, n + dir * 2 + 4);
        if (Math.abs(Math.atan2(b[1] - a[1], b[0] - a[0])) > 34.5 * Math.PI / 180 || p[0] < 8 * dpr || p[0] > s.w - 8 * dpr) break; n += dir * 2; }
      return n; };
    const a = end(-1), b = end(1);
    return { rs: q, a, b, lo: arc[idx(a) * 4] * q, hi: arc[idx(b) * 4] * q }; };
  const span = (r, text, f) => text.length * .6 * f * dpr / unit <= r.hi - r.lo;
  const want = (i, labelled) => { const c = stack[i]; return (i === 0 ? '  ' : '') + (labelled ? c.label + '  ' : '') + c.code; };
  const mids = BASES.map(([a, b]) => flat(middle(a, b)));
  // a row whose line is too long for the middle moves outward, to a longer arc, but keeps off the lip
  const seat = (i, f) => { let r = mids[i]; const max = BASES[i][1] - (i ? .04 : .055);
    while (!span(r, want(i, false), f) && r.rs < max) r = flat(Math.min(max, r.rs + .008));
    return r; };
  // one size for every letter, never under the floor; a base line too long for its arc gives way to
  // its stand-in before any letter shrinks
  const stack = stackRows.slice(), long = stack[3] && stack[3].alt ? stack[3] : null;
  if (long) stack[3] = long.alt;
  let f = most, flats = mids.map((r, i) => seat(i, f));
  while (f > floor && !flats.every((r, i) => span(r, want(i, false), f))) { f = Math.max(floor, f - .1); flats = mids.map((r, i) => seat(i, f)); }
  const closing = flats.slice();            // the closing hill's rows do not move for the opening hill's words
  if (long) { stack[3] = long; const r = seat(3, f); if (span(r, want(3, false), f)) flats[3] = r; else stack[3] = long.alt; }
  // the file and line, where there is room for them; on a phone all of them or none
  let labels = flats.map((r, i) => i > 0 && span(r, want(i, true), f));
  if (cam.phone && !(labels[1] && labels[2] && labels[3])) labels = [false, false, false, false];
  const F = Math.min(64, Math.round(f * dpr * 2)), ppw = F * unit / (f * dpr);
  const c = document.createElement('canvas'), g = c.getContext('2d');
  const pad = Math.round(F * .6), rowH = Math.round(F * 1.7);
  c.width = Math.ceil(100 * .6 * F) + 2 * pad; c.height = rowH * 8;
  g.fillStyle = '#000'; g.fillRect(0, 0, c.width, c.height);
  g.font = `400 ${F}px ${FACE}`; g.textBaseline = 'alphabetic';
  const acts = [0, 1].map(act => {
    const rows = new Float32Array(16), lab = new Float32Array(4);
    let mark = null;
    (act ? closing : flats).forEach((r, i) => {
      const labelled = !act && labels[i];
      const text = act ? (i ? result[i] : ' ') : want(i, labelled);
      // a row the first screen's window would cut through is left unset: it could never be read whole
      const under = !act && s.floor && project(r.rs, BOTTOM)[1] > s.floor * s.h - 10 * dpr;
      const length = text.length * .6 * F / ppw, ok = !under && length <= r.hi - r.lo + 1e-3;
      const slack = Math.max(0, r.hi - r.lo - length) / 2;
      // the summit's mark stands where the breakpoint does in both pictures: before "insert ticket;"
      let start = r.lo + slack * (1 + OFF[i]);
      if (i === 0) { const full = want(0, false).length * .6 * F / ppw; start = r.lo + Math.max(0, r.hi - r.lo - full) / 2; }
      const at = u => { let best = r.a; for (let n = r.a; n <= r.b; n++) if (arc[idx(n) * 4] * r.rs <= u) best = n; return project(r.rs, best); };
      rows[i * 4 + 3] = r.rs;
      if (!ok) return;
      const y = (act * 4 + i) * rowH + rowH / 2;
      const code = act ? text : text.slice(text.length - stack[i].code.length);
      let x = pad + (text.length - code.length) * .6 * F;
      if (labelled) { g.fillStyle = '#f00'; g.fillText(stack[i].label, pad, y + F * .29); }
      if (act) { g.fillStyle = '#f00'; g.fillText(code, pad, y + F * .29); }
      else { let t; TOKENS.lastIndex = 0;
        while ((t = TOKENS.exec(code))) { g.fillStyle = t[1] ? '#f0f' : t[2] ? '#ff0' : t[3] ? '#fff' : '#f00'; g.fillText(t[0], x, y + F * .29); x += g.measureText(t[0]).width; } }
      rows.set([start, length, y], i * 4);
      lab[i] = labelled ? (stack[i].label.length + 1) * .6 * F / ppw : 0;
      if (i === 0) { const p = at(start + .5 * .6 * F / ppw); mark = [p[0], p[1], 3 * dpr, act + 1]; }
    });
    return { rows, lab, mark: mark || [0, 0, 0, 0], ends: (act ? closing : flats).map(r => [r.a, r.b]) };
  });
  return { cam, atlas: c, ts: [ppw, c.width, c.height, 1], acts, pad, rowH, gap: .6 * f * dpr / unit };
}
