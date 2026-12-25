// The hand on the hill: the swell under the pointer, the dip of a press, a ripple on release, and
// the handover from one row of code to the next. All of it answers the pointer; nothing moves alone.

const clamp = v => v < 0 ? 0 : v > 1 ? 1 : v
const smooth = v => { v = clamp(v); return v * v * (3 - 2 * v) }
// critically damped springs, solved exactly, so they run alike at 30, 60 and 120 Hz
const spring = w => ({
  x: 0,
  v: 0,
  step(t, dt, k = w, rest = .002) {
    const d = this.x - t, j = (this.v + k * d) * dt, e = Math.exp(-k * dt)
    this.x = t + (d + j) * e; this.v = (this.v - k * j) * e
    if (Math.abs(this.x - t) < rest && Math.abs(this.v) < rest * 20) this.set(t)
  },
  set(t) { this.x = t; this.v = 0 },
  at(t) { return this.x === t && !this.v }
})
const SPEED = 1.9 // the swell's top speed, world units a second: a flick leaves no smear
// words and controls: the hill does not answer a pointer that is on one of them
const WORDS = 'a,button,summary,h1,h2,h3,p,code,li,dt,dd,input,textarea,.win,.bar,.pill,.cmd,nav,.logo'
const onWords = el => !el || !el.closest || !!el.closest(WORDS)

// S: the picture's state, which this fills in. under(x, y): the ground below a point of the screen.
// surface(): the renderer. still: reduced motion. wake(): something is happening. paint(): redraw.
export function createHand({ S, under, surface, still, wake, paint, signal }) {
  Object.assign(S, { bx: 0, by: 0, bump: 0, press: 0, prx: 0, pry: 0, rip: [], hot: [0, 0, 0, 0] })
  const sx = spring(17), sy = spring(17), bump = spring(13.5), press = spring(53), presence = spring(30), share = [0, 1, 2, 3].map(() => spring(22))
  const aim = { x: 0, z: 0, bump: 0, presence: 0, share: [0, 0, 0, 1] }
  let at = null, dirty = false, held = null // the pointer on the screen; what is pressed

  function sight() {
    dirty = false
    const g = at && !onWords(document.elementFromPoint(at.x, at.y)) ? under(at.x, at.y) : null
    if (!g) { aim.bump = 0; aim.presence = 0; return }
    aim.bump = 1 - smooth((g.q - 1) / .35)
    if (aim.bump > 0) { aim.x = g.x; aim.z = g.z }
    // a row answers where it lay and where the swell has carried it: halfway between the two
    const q = still ? g.q : (g.q + surface().seen(g.x, g.z, { bx: g.x, by: g.z, bump: aim.bump })) / 2
    aim.presence = 1 - smooth((q - 1.04) / .06)
    if (aim.presence > 0) aim.share = surface().shares(q, S)
  }

  addEventListener('pointerdown', e => {
    if (still || !e.isPrimary || e.button !== 0 || onWords(e.target) || !e.target.closest('.hero,.closing')) return
    const g = under(e.clientX, e.clientY)
    if (!g) return
    wake()
    held = { x: e.clientX, y: e.clientY, id: e.pointerId, scroll: scrollY, g, dip: e.pointerType !== 'touch' }
    if (held.dip) { S.prx = g.x; S.pry = g.z }
  }, { passive: true, signal })
  const moved = e => Math.hypot(e.clientX - held.x, e.clientY - held.y) >= 10 || Math.abs(scrollY - held.scroll) >= 10
  addEventListener('pointerup', e => {
    if (!held || e.pointerId !== held.id) return
    const h = held, drag = moved(e)
    held = null; wake()
    if (drag || !getSelection().isCollapsed) return
    // four at most; a new one takes the place of the oldest only once that one has all but died away
    if (S.rip.length === 4) { if (S.rip[0].age < .75) return; S.rip.shift() }
    S.rip.push({ x: h.g.x, y: h.g.z, age: 1e-4, k: 1 })
  }, { passive: true, signal })
  addEventListener('pointercancel', () => { held = null; wake() }, { passive: true, signal })

  addEventListener('pointermove', e => {
    if (e.pointerType === 'touch') return
    at = { x: e.clientX, y: e.clientY }; dirty = true
    // a drag sends nothing: the ground comes back up
    if (held && held.dip && moved(e)) held.dip = false
    // reduced motion: the rows and their colours change in one step, and nothing else
    if (still) {
      sight()
      const hot = aim.share.map(v => v * aim.presence)
      if (hot.some((v, i) => Math.abs(v - S.hot[i]) > .01)) { S.hot = hot; paint() }
      return
    }
    wake()
  }, { passive: true, signal })
  document.documentElement.addEventListener('pointerleave', () => {
    wake(); at = null; dirty = true
    if (still) { S.hot = [0, 0, 0, 0]; paint() }
  }, { signal })

  return {
    // the page has moved under the pointer: look again on the next step
    look() { dirty = true },
    // one step of every spring; true while anything has still to arrive
    step(dt) {
      if (dirty) sight()
      if (bump.x < .02 && aim.bump > 0) { sx.set(aim.x); sy.set(aim.z) } // from rest it rises where the hand is
      const x0 = sx.x, y0 = sy.x
      sx.step(aim.x, dt, 17, 2e-4); sy.step(aim.z, dt, 17, 2e-4)
      const far = Math.hypot(sx.x - x0, sy.x - y0), most = SPEED * dt
      if (far > most) { const k = most / far; sx.x = x0 + (sx.x - x0) * k; sy.x = y0 + (sy.x - y0) * k; sx.v *= k; sy.v *= k }
      bump.step(aim.bump, dt, aim.bump > bump.x ? 13.5 : 6)
      if (presence.x < .02) share.forEach((s, i) => s.set(aim.share[i]))
      else share.forEach((s, i) => s.step(aim.share[i], dt))
      presence.step(aim.presence, dt, aim.presence > presence.x ? 30 : 16)
      const down = held && held.dip ? 1 : 0
      press.step(down, dt, down ? 53 : 30)
      for (const r of S.rip) r.age += dt
      S.rip = S.rip.filter(r => r.age < 1.2)
      S.bx = sx.x; S.by = sy.x; S.bump = clamp(bump.x); S.press = clamp(press.x)
      S.hot = share.map(s => clamp(s.x * presence.x))
      return S.rip.length > 0 || !bump.at(aim.bump) || bump.x > 0 && !(sx.at(aim.x) && sy.at(aim.z))
        || !presence.at(aim.presence) || !press.at(down) || presence.x > 0 && share.some((s, i) => !s.at(aim.share[i]))
    }
  }
}
