import { markPoints, sampleRelief } from './points.mjs'

// The flat and raised images use the same points. Each hover changes
// the distance between two adjacent contours, continuously across the slope.
const vertexShader = `precision highp float;
attribute vec4 xyra,level;
attribute vec2 flatXY;
uniform vec4 times,dy;
uniform vec3 focus;
uniform vec2 result;
varying vec4 ink;
varying float radius;
void main(){
  float s=level.x,t=level.y,heat=level.z,rand=level.w;
  float clock=times.x,mag=times.y,growth=times.w;
  float angle=t*1.047198;
  float crest=sin(17.0*s-clock*1.53+1.1*sin(angle*2.0+clock*.38)+.42*cos(angle*3.0+clock*.35));
  float thread=.5+.5*cos(14.3*s-clock*1.28+sin(angle*2.0-clock*.46)*1.38);
  float sweep=thread*thread*thread*thread;
  float seed=sin(rand*33.+clock*.87+s*22.);
  float flicker=pow(.5+.5*seed,7.0);
  float travel=mag*(1.-smoothstep(.88,1.035,s)*.89)*(1.-min(heat,1.)*.65);
  vec2 offset=vec2(.54*sin(clock*.78+angle*2.0+s*14.)+.27*seed,-1.62*crest-.82*seed-.55*sin(angle*4.0+clock*1.15));
  float a=smoothstep(.31,.54,s),b=smoothstep(.54,.77,s),c=smoothstep(.77,1.,s);
  float shift=dy.x+(dy.y-dy.x)*a+(dy.z-dy.y)*b+(dy.w-dy.z)*c;
  vec2 p=mix(flatXY,xyra.xy,growth)+offset*travel+vec2(0.,shift);
  vec3 weights=vec3(1.-a,a-b,b);
  float lit=dot(weights,focus);
  // Carry the source colors into their corresponding lower contours.
  float actual=1.-smoothstep(.0,.105,abs(s-.31));
  float expected=1.-smoothstep(.0,.105,abs(s-.54));
  float active=focus.x+focus.y+focus.z;
  float glow=exp(-pow(abs(s-result.x)*13.,2.));
  float front=smoothstep(.06,.9,cos(angle-2.95));
  float tint=front*smoothstep(.56,1.,s)*min(1.,heat*1.4);
  float blend=.5+.5*sin(t*1.045+s*1.8);
  vec3 color=vec3(67.+72.*blend+heat*46.,199.-101.*blend+heat*50.,255.)/255.;
  color=mix(color,vec3(.52,.89,1.),actual*min(heat,1.)*(.26+.24*focus.x));
  color=mix(color,vec3(.75,.66,1.),expected*min(heat,1.)*(.44+.3*focus.y));
  if(heat>1.5)color=vec3(.85,.98,1.);
  vec3 tone=result.y<0.?mix(vec3(1.,.41,.53),vec3(.65,.88,1.),c):vec3(.42,1.,.81);
  color=mix(color,tone,abs(result.y)*tint*(.56+.21*lit));
  float highlight=(.14*sweep+.085*flicker)*mag+.61*glow+.145*lit;
  color=mix(color,vec3(.82,.97,1.),min(1.,highlight));
  float brightness=1.+mag*(.4*sweep+.19*seed+.09*flicker-.1)+glow*2.4+lit*.50-active*.055;
  brightness*=mix(.18+heat*1.6,1.,growth);
  float size=xyra.z*(1.+mag*(.086*sweep+.055*flicker-.02)+glow*.29+lit*.07);
  radius=size*times.z;
  gl_PointSize=ceil(2.*radius+1.);
  ink=vec4(color,min(1.,xyra.w*brightness));
  gl_Position=vec4(p/vec2(380.,-225.)+vec2(-1.,1.),0.,1.);
}`
const fragmentShader = `precision highp float;
varying vec4 ink;
varying float radius;
void main(){
 float d=distance(gl_PointCoord,vec2(.5))*ceil(2.*radius+1.);
 float alpha=ink.a*(1.0-smoothstep(radius-.55,radius+.55,d));
 gl_FragColor=vec4(ink.rgb*alpha,alpha);
}`
const saturate = (n) => Math.min(1, Math.max(0, n))
function smooth(n) {
  const v = saturate(n)
  return v * v * (3 - 2 * v)
}
// With no WebGL, draw a smaller subset of the same samples. The same
// program controls elevation, timing and labels for both renderers.
function software(canvas, points) {
  const ctx = canvas.getContext('2d')
  if (!ctx) return null
  let i = 0
  const buckets = Array.from({ length: 15 }, () => [])
  sampleRelief(points, (x, y, r, heat, alpha, s, t, rim, fx, fy) => {
    if ((!rim && ++i % 4) || alpha < 0.12 || r > 1.4) return
    const mix = 0.5 + 0.5 * Math.sin(t * 1.045 + s * 1.8)
    const q = rim ? 1.04 : r * 1.48
    const a = smooth((s - 0.31) / 0.23),
      b = smooth((s - 0.54) / 0.23),
      c = smooth((s - 0.77) / 0.23)
    buckets[Math.floor(mix * 4.99) + 5 * Math.min(2, Math.round(heat * 2))].push({
      x,
      y,
      w: q * 2,
      alpha: alpha * 0.87,
      s,
      t,
      fx,
      fy,
      a,
      b,
      c,
      heat
    })
  })
  postMessage('software')
  return {
    render({ seconds, growth, spread, focus, signal }) {
      const scale = canvas.width / 760
      ctx.setTransform(scale, 0, 0, scale, 0, 0)
      ctx.clearRect(0, 0, 760, 450)
      const [d0, d1, d2, d3] = spread
      buckets.forEach((dots, i) => {
        const u = (i % 5) / 4,
          h = Math.floor(i / 5)
        ctx.fillStyle = 'rgb(' + (67 + 72 * u + h * 23) + ',' + (199 - 101 * u + h * 25) + ',255)'
        for (const { x, y, w, alpha, s, t, fx, fy, a, b, c, heat } of dots) {
          const dy = d0 + (d1 - d0) * a + (d2 - d1) * b + (d3 - d2) * c
          const lift = Math.sin(17 * s - seconds * 1.53 + Math.sin(2 * t + seconds * 0.38))
          const shine = Math.max(0, 1 - Math.abs(signal - s) * 10)
          const lit = (1 - a) * focus[0] + (a - b) * focus[1] + b * focus[2]
          ctx.globalAlpha = saturate(
            alpha * (1 + 0.14 * lift + 1.5 * shine + 0.38 * lit) * (0.17 + 1.7 * heat + growth * (0.83 - 1.7 * heat))
          )
          ctx.fillRect(
            fx + (x - fx) * growth - w * 0.5,
            fy + (y - fy) * growth + dy - w * 0.5 - growth * (1.65 - 0.97 * heat) * lift,
            w,
            w
          )
        }
      })
    },
    dispose() {}
  }
}
function makePoints(canvas, controlPoints, compact) {
  const gl = canvas.getContext('webgl', { alpha: true, depth: false, antialias: false, premultipliedAlpha: true })
  if (!gl) return software(canvas, controlPoints)
  const program = gl.createProgram()
  for (const [kind, source] of [
    [gl.VERTEX_SHADER, vertexShader],
    [gl.FRAGMENT_SHADER, fragmentShader]
  ]) {
    const shader = gl.createShader(kind)
    gl.shaderSource(shader, source)
    gl.compileShader(shader)
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
      gl.deleteShader(shader)
      gl.deleteProgram(program)
      return null
    }
    gl.attachShader(program, shader)
    gl.deleteShader(shader)
  }
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    gl.deleteProgram(program)
    return null
  }
  gl.useProgram(program)
  const samples = new Float32Array(68000 * 10)

  let j = 0,
    seed = 152,
    sample = 0
  sampleRelief(controlPoints, (x, y, r, h, a, s, t, rim, fx, fy) => {
    seed = (seed * 16807) % 2147483647
    // Retain each outline on small screens. Thin the dense interior.
    if (compact && !rim && ++sample % 2) return
    samples[j++] = x
    samples[j++] = y
    samples[j++] = compact && !rim ? r * 1.23 : r
    samples[j++] = compact && !rim ? a * 1.25 : a
    samples[j++] = s
    samples[j++] = t
    samples[j++] = h
    samples[j++] = seed / 2147483647
    samples[j++] = fx
    samples[j++] = fy
  })
  const buffer = gl.createBuffer()
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
  gl.bufferData(gl.ARRAY_BUFFER, samples.subarray(0, j), gl.STATIC_DRAW)
  for (const [name, offset, count] of [
    ['xyra', 0, 4],
    ['level', 16, 4],
    ['flatXY', 32, 2]
  ]) {
    const a = gl.getAttribLocation(program, name)
    gl.vertexAttribPointer(a, count, gl.FLOAT, false, 40, offset)
    gl.enableVertexAttribArray(a)
  }
  const [times, dy, focusValues, result] = ['times', 'dy', 'focus', 'result'].map((name) =>
    gl.getUniformLocation(program, name)
  )
  gl.enable(gl.BLEND)
  gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
  return {
    render({ seconds, growth, spread, focus, signal, verdict }) {
      gl.viewport(0, 0, canvas.width, canvas.height)
      gl.clear(gl.COLOR_BUFFER_BIT)
      gl.uniform4f(times, seconds, growth, canvas.width / 760, growth)
      gl.uniform4fv(dy, spread)
      gl.uniform3fv(focusValues, focus)
      gl.uniform2f(result, signal, verdict)
      gl.drawArrays(gl.POINTS, 0, j / 10)
    },
    dispose() {
      gl.deleteBuffer(buffer)
      gl.useProgram(null)
      gl.deleteProgram(program)
    }
  }
}

// Keep point generation, shader compilation and animation off the UI thread.
// The controller sends at most one unpainted frame, even on a software GPU.
let surface, engine, compact
function prepare() {
  engine = makePoints(surface, markPoints, compact)
  postMessage(engine ? 'ready' : 'lost')
}
self.onmessage = ({ data }) => {
  if (data.canvas) {
    surface = data.canvas
    compact = data.compact
    surface.addEventListener('webglcontextlost', (e) => {
      e.preventDefault()
      engine = null
      postMessage('lost')
    })
    surface.addEventListener('webglcontextrestored', prepare)
    prepare()
  } else if (engine) {
    if (surface.width !== data.width || surface.height !== data.height) {
      surface.width = data.width
      surface.height = data.height
    }
    engine.render(data.pose)
    postMessage('painted')
  }
}
