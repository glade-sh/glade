// The GL side of the picture: one triangle, one fragment shader that marches the hill, and a second
// program for when the hand is on it. Raw WebGL2, no dependencies.
import head from './head.glsl'
import land from './land.glsl'
import summit from './summit.glsl'
import { LN, TOUCH, lines, markOn, warp } from './baselines.js'
import { camera, frame, height, projector, smoothstep } from './framing.js'
import { arc, logo, logoData } from './outline.js'
import { FACE, setRows } from './rows.js'

const VERTEX = `#version 300 es
void main(){vec2 p=vec2((gl_VertexID<<1)&2,gl_VertexID&2);gl_Position=vec4(p*2.-1.,0,1);}`
const hex = s => [1, 3, 5].map(i => parseInt(s.slice(i, i + 2), 16) / 255)
// each colour in the dark theme, then in the light one
const PALETTE = {
  BASE: ['#070b16', '#f7f9fe'], CY: ['#99e9ff', '#10657d'], BL: ['#88b4ff', '#2b55c4'], VI: ['#ac99ff', '#7a3fc0'],
  DEEP: ['#111d40', '#e4e9fa'], MID: ['#20366d', '#cfd9f6']
}
const UNIFORMS = ['R', 'P', 'T', 'O', 'K', 'N', 'TH', 'A', 'WD', 'GAP', 'TPAD', 'TROW', 'DPR', 'TS', 'ROW', 'LAB', 'MARK', 'FR', 'ARC', 'TXT', 'LOGO', ...Object.keys(PALETTE)]
const SOFTWARE = /swiftshader|llvmpipe|softpipe|software|basic render/i
const HOME = [.21, .425, .655, .885]
const DEFINES = '#define TOUCH\n' + Object.entries(TOUCH).map(([k, v]) => `#define ${k} ${v.toFixed(4)}\n`).join('')

// Firefox gives the name itself and warns when the debug extension is asked for; the others give a
// stock name and need the extension
function rendererName(gl) {
  const name = gl.getParameter(gl.RENDERER)
  if (name && name !== 'WebKit WebGL') return name
  const info = gl.getExtension('WEBGL_debug_renderer_info')
  return info ? gl.getParameter(info.UNMASKED_RENDERER_WEBGL) : ''
}

// stack: the rows of code, summit first. result: the closing hill's rows. onFont: repaint once the
// code font is in. Returns null where WebGL2 is missing,
// lost, or only in software.
export function createRenderer(canvas, { stack, result, onFont }) {
  // a software renderer would draw the hill on the main thread and stall the page: the logo mark instead
  const gl = canvas.getContext('webgl2', { antialias: false, alpha: false, preserveDrawingBuffer: false, failIfMajorPerformanceCaveat: true })
  if (!gl || gl.isContextLost()) return null
  // some browsers hand out a software context all the same; its name gives it away
  if (SOFTWARE.test(rendererName(gl))) return null

  const shader = (type, source) => { const s = gl.createShader(type); gl.shaderSource(s, source); gl.compileShader(s); return s }
  const program = (body, more = []) => {
    const p = gl.createProgram(), vs = shader(gl.VERTEX_SHADER, VERTEX), fs = shader(gl.FRAGMENT_SHADER, head + body)
    gl.attachShader(p, vs); gl.attachShader(p, fs); gl.linkProgram(p)
    if (!gl.getProgramParameter(p, gl.LINK_STATUS)) console.warn(gl.getShaderInfoLog(fs) || gl.getProgramInfoLog(p))
    gl.deleteShader(vs); gl.deleteShader(fs)
    const u = {}
    for (const k of [...UNIFORMS, ...more]) u[k] = gl.getUniformLocation(p, k)
    return { p, u }
  }
  const main = program(land + summit), vao = gl.createVertexArray()
  if (!gl.getProgramParameter(main.p, gl.LINK_STATUS)) return null
  let hand = null
  const handProgram = () => hand || (hand = program(DEFINES + land + summit, ['SW', 'PC', 'RIP', 'SPAN', 'LINE']))

  const texture = (unit, filter) => {
    const t = gl.createTexture()
    gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, t)
    for (const [k, v] of [[gl.TEXTURE_MIN_FILTER, filter], [gl.TEXTURE_MAG_FILTER, filter], [gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE], [gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE]]) gl.texParameteri(gl.TEXTURE_2D, k, v)
    return t
  }
  const floats = (w, h, data) => gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA32F, w, h, 0, gl.RGBA, gl.FLOAT, data)
  const logoTexture = texture(1, gl.NEAREST); floats(logo.length, 1, logoData)
  const arcTexture = texture(2, gl.NEAREST); floats(1024, 1, arc)
  const textTexture = texture(3, gl.LINEAR); gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, 1, 1, 0, gl.RGBA, gl.UNSIGNED_BYTE, new Uint8Array(4))
  const lineTexture = texture(4, gl.NEAREST)
  const lineData = new Float32Array(LN * 8 * 4), spans = new Float32Array(16)

  // the rows are set again whenever the canvas or its layout changes, once the font is in
  let fontReady = false, gone = false, made = '', set = null
  document.fonts.load(`400 32px ${FACE}`).then(() => { fontReady = true; if (!gone) onFont() })
  const bare = new Float32Array(16)
  HOME.forEach((v, i) => { bare[i * 4 + 3] = v })
  const upload = atlas => {
    gl.activeTexture(gl.TEXTURE3); gl.bindTexture(gl.TEXTURE_2D, textTexture)
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, atlas)
    gl.generateMipmap(gl.TEXTURE_2D)
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR)
    const an = gl.getExtension('EXT_texture_filter_anisotropic')
    if (an) gl.texParameterf(gl.TEXTURE_2D, an.TEXTURE_MAX_ANISOTROPY_EXT, Math.min(8, gl.getParameter(an.MAX_TEXTURE_MAX_ANISOTROPY_EXT)))
  }
  const current = s => set && set.acts[s.act ? 1 : 0]

  const rows = (s, u) => {
    const key = [s.w, s.h, s.wide, s.dpr, s.end, s.roof, s.floor, s.act].join()
    if (fontReady && key !== made) { made = key; set = setRows(s, stack, result); upload(set.atlas) }
    const a = current(s)
    gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, arcTexture)
    gl.activeTexture(gl.TEXTURE3); gl.bindTexture(gl.TEXTURE_2D, textTexture)
    gl.uniform1f(u.DPR, s.dpr || 1)
    gl.uniform4f(u.TS, ...(set ? set.ts : [1, 1, 1, 0]))
    gl.uniform4fv(u.ROW, a ? a.rows : bare)
    const hot = s.hot || [0, 0, 0, 0], lab = new Float32Array(16)
    for (let i = 0; i < 4; i++) { lab[i * 4] = a ? a.lab[i] : 0; lab[i * 4 + 1] = hot[i] }
    gl.uniform4fv(u.LAB, lab)
    gl.uniform4f(u.MARK, ...(a ? a.mark : [0, 0, 0, 0]))
    if (set) { gl.uniform1f(u.TPAD, set.pad); gl.uniform1f(u.TROW, set.rowH); gl.uniform1f(u.GAP, set.gap) }
  }
  const uniforms = (q, s) => {
    gl.useProgram(q.p)
    const u = q.u, A = s.w / s.h, th = s.theme || 0, f = frame(s)
    gl.uniform2f(u.R, s.w, s.h); gl.uniform2f(u.P, s.px, s.py)
    gl.uniform1f(u.T, s.t); gl.uniform1f(u.O, s.open); gl.uniform1f(u.K, s.touch || 0); gl.uniform1f(u.N, s.night || 0); gl.uniform1f(u.TH, th)
    gl.uniform4f(u.FR, f.k, f.cx, f.yp, f.pitch)
    rows(s, u)
    gl.uniform1f(u.A, A)
    gl.uniform1f(u.WD, s.wide === undefined ? +(A >= 1.2) : s.wide)
    for (const k in PALETTE) { const a = hex(PALETTE[k][0]), b = hex(PALETTE[k][1]); gl.uniform3f(u[k], ...a.map((v, i) => v + (b[i] - v) * th)) }
    gl.uniform1i(u.LOGO, 1); gl.uniform1i(u.ARC, 2); gl.uniform1i(u.TXT, 3)
  }
  const useLines = (a, s, u) => {
    const L = lines(set, a, s)
    L.forEach((l, i) => {
      l.row.forEach((v, j) => { lineData.set([v[0], v[1], v[2], v[3]], (i * 2 * LN + j) * 4); lineData.set([v[4], v[5]], ((i * 2 + 1) * LN + j) * 4) })
      spans.set([l.x0, 1 / l.step, 0, 0], i * 4)
    })
    gl.activeTexture(gl.TEXTURE4); gl.bindTexture(gl.TEXTURE_2D, lineTexture)
    floats(LN, 8, lineData)
    gl.uniform4fv(u.SPAN, spans); gl.uniform1i(u.LINE, 4)
    return L
  }

  return {
    // the pointer's place on the ground, and its ring number
    ground(px, py) { if (!set) return null; const g = set.cam.ground(px, py); return g && { x: g[0], z: g[1], q: set.cam.ringOf(g[0], g[1]) } },
    // the ring number seen at a ground point once the ground has moved
    seen(x, z, s) { const p = warp(x, z, s); return set.cam.ringOf(p[0], p[1]) },
    // continuous weights of the rows, summit first, for a ring number on the hill
    shares(q, s) {
      const a = current(s), w = [0, 0, 0, 0]
      if (!a) return w
      const c = [0, 1, 2, 3].map(i => a.rows[i * 4 + 3])
      let i = 0
      while (i < 3 && q > c[i + 1]) i++
      if (q <= c[0]) w[0] = 1
      else if (i === 3) w[3] = 1
      else { const t = smoothstep(c[i] + .035, c[i + 1] - .035, q); w[i] = 1 - t; w[i + 1] = t }
      return w
    },
    // compile the hand's program before it is first needed
    warm() { handProgram() },
    // ring 1 as it lands on the canvas, to set the closing words beside it
    ring(s) { const p = projector(s, frame({ ...s, act: 1 })), v = []; for (let n = 0; n < 1024; n += 4) v.push(p(1, n)); return v },
    draw(s) {
      gl.bindVertexArray(vao)
      gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, logoTexture)
      const rip = (s.rip || []).filter(o => o.age > 0)
      const q = s.bump > 0 || s.press > 0 || rip.length ? handProgram() : main
      gl.viewport(0, 0, s.w, s.h); uniforms(q, s)
      if (q !== main) {
        const r = new Float32Array(16)
        rip.slice(0, 4).forEach((o, i) => r.set([o.x, o.y, o.age, o.k], i * 4))
        gl.uniform4f(q.u.SW, s.bx || 0, s.by || 0, s.bump || 0, s.press || 0); gl.uniform4f(q.u.PC, s.prx || 0, s.pry || 0, 0, 0); gl.uniform4fv(q.u.RIP, r)
      }
      // the breakpoint dot is drawn on the screen: move it whole, as its row's baseline moves under it
      const a = current(s)
      if (q !== main && a) {
        const L = useLines(a, s, q.u), m = a.mark
        if (m[3]) gl.uniform4f(q.u.MARK, ...markOn(m, L[0], s), m[2], m[3])
      }
      gl.drawArrays(gl.TRIANGLES, 0, 3)
    },
    destroy() {
      gone = true
      if (hand) gl.deleteProgram(hand.p)
      gl.deleteProgram(main.p); gl.deleteVertexArray(vao)
      for (const t of [logoTexture, arcTexture, textTexture, lineTexture]) gl.deleteTexture(t)
    }
  }
}
