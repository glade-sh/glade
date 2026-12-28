// The picture behind the page. This chunk loads after the page is usable; it owns one canvas inside
// the sky element, moves it with the scroll, and runs the frames. startHill returns its undo.
import { createHand } from '../hand.js'
import { data } from '../hill.data'
import { createRenderer } from './renderer.js'

const clamp = v => v < 0 ? 0 : v > 1 ? 1 : v
const smooth = v => { v = clamp(v); return v * v * (3 - 2 * v) }
// pixel budget for the canvas; steps down on a machine that cannot keep up, never back up
const CAPS = [4.1e6, 2.2e6, 1.2e6]
// the class that shows the logo mark in place of the picture
const FALLBACK = 'no-picture'

// root: .glade-home
export function startHill({ root }) {
  const part = selector => root.querySelector(selector)
  const sky = part('.sky'), closing = part('.closing'), closingWords = part('.close-in'), scopes = part('.scopes'), footer = part('footer'), cta = part('.hero .cta'), logo = part('.home-header .logo'), firstWindow = part('.stage .win')
  const html = document.documentElement
  const still = matchMedia('(prefers-reduced-motion: reduce)').matches
  const wide = matchMedia('(min-width: 1180px) and (min-aspect-ratio: 6/5)')
  const listeners = new AbortController(), { signal } = listeners
  const themeNow = () => html.classList.contains('dark') ? 0 : 1
  const S = { t: 0, open: still ? 1 : 0, px: .5, py: .5, touch: 0, night: 0, theme: themeNow(), dpr: 1, w: 0, h: 0, act: 0, wide: 0 }
  const target = { px: .5, py: .5, touch: 0 }
  const canvas = document.createElement('canvas')
  const options = { stack: data.stack.slice().reverse(), result: data.result, onFont: () => paint() }
  let renderer = null, hand = null, frameRequest = 0, warmTimer = 0, themeTimer = 0
  let theme = S.theme, hidden = false, skyTop = 0
  let cap = 0, gaps = [], measured = false, busyAt = 0, paintedAt = 0, last = null, start = null

  const busy = () => { busyAt = performance.now() }

  const pageY = el => { let y = 0; while (el) { y += el.offsetTop; el = el.offsetParent } return y }

  // ---- size and paint
  function size() {
    const width = sky.offsetWidth, height = sky.offsetHeight
    const k = Math.min(devicePixelRatio || 1, 2, Math.sqrt(CAPS[cap] / Math.max(1, width * height)))
    const w = Math.round(width * k), h = Math.round(height * k)
    if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h }
    S.w = w; S.h = h; S.dpr = w / Math.max(1, width)
    // where the hero's words end and the window under them begins, as parts of the canvas's height
    const part = px => Math.round(px / Math.max(1, height) * 1000) / 1000
    S.end = part(pageY(cta) + cta.offsetHeight)
    S.floor = part(pageY(firstWindow))
    // ring 1 stays 24px under the navigation's baseline
    S.roof = part(pageY(logo) + logo.offsetHeight / 2 + 5 + 24)
  }
  function paint() { if (renderer) { size(); renderer.draw(S) } }

  // ---- scroll: the hill leaves with the words, and comes back for the closing
  function scrolled() {
    const y = scrollY, h = sky.offsetHeight, vh = innerHeight
    const close = pageY(closing) - y
    let night = 0, ty, hole = 0, top = 0, end = h, fade = h * (wide.matches ? .18 : .035)
    if (close < vh) {
      // the canvas comes in with the closing screen, a little high so the whole hill clears the footer,
      // and nothing of it shows above that screen
      ty = close - (wide.matches ? h * (vh < 760 ? .18 : .12) : 0)
      hole = close - ty
      top = hole + h * (wide.matches ? .1 : .2)
      end = Math.min(h, pageY(footer) - y - ty); fade = h * .11
    } else {
      // it scrolls with the words; it dims only once its bottom edge is above 35% of the screen
      ty = -y
      const from = h * (wide.matches ? .82 : 1) - vh * .35
      night = smooth((y - from) / (h - from))
    }
    hand?.look()
    S.night = night; S.wide = wide.matches ? 1 : 0
    S.act = close < vh ? 1 : 0 // the hill is off screen when this turns
    skyTop = ty
    sky.style.transform = ty ? `translateY(${ty}px)` : ''
    hidden = ty <= -h || night >= 1 && close >= vh
    sky.style.visibility = hidden ? 'hidden' : ''
    sky.style.setProperty('--hole', hole + 'px')
    sky.style.setProperty('--a', top + 'px')
    sky.style.setProperty('--b0', end - fade + 'px')
    sky.style.setProperty('--b1', end + 'px')
  }

  // side by side, the closing words sit level with ring 1's middle, and the section above ends where its
  // tip comes 188px under the last line. Only section spacing moves; the hill stays put in its canvas
  function unalign() { closing.style.alignItems = closingWords.style.marginTop = scopes.style.paddingBottom = '' }
  function align() {
    unalign()
    if (!wide.matches || !renderer) return
    S.wide = 1
    const k = sky.offsetWidth / canvas.width, lift = sky.offsetHeight * (innerHeight < 760 ? .18 : .12)
    const ys = renderer.ring(S).map(p => p[1] * k - lift), tip = Math.min(...ys), mid = (tip + Math.max(...ys)) / 2
    closing.style.alignItems = 'flex-start'
    closingWords.style.marginTop = Math.max(0, mid - closingWords.offsetHeight / 2) + 'px'
    scopes.style.paddingBottom = Math.max(48, 188 - tip) + 'px'
  }

  // ---- frames
  function loop(now) {
    if (start === null) start = now
    const gap = last === null ? 0 : now - last
    const dt = Math.min(.05, gap / 1000)
    last = now
    if (hand.step(dt)) busy()
    S.t += dt
    S.open = clamp((now - start) / 700)
    // the light takes about 1.2 s to catch up
    const a = 1 - Math.exp(-dt * 2.5)
    S.px += (target.px - S.px) * a; S.py += (target.py - S.py) * a; S.touch += (target.touch - S.touch) * a
    S.theme += Math.sign(theme - S.theme) * Math.min(Math.abs(theme - S.theme), dt * 2)
    const seen = !document.hidden && !hidden
    // full rate while something is happening, the lamp's slow catching up included; about 30 frames
    // a second when only the lamp drifts
    if (Math.abs(target.px - S.px) + Math.abs(target.py - S.py) + Math.abs(target.touch - S.touch) > .004) busy()
    const idle = S.open >= 1 && now - busyAt > 250
    if (seen && !measured && !idle && gap > 0 && gap < 250) {
      gaps.push(gap)
      if (gaps.length === 40) {
        if (gaps.reduce((a, b) => a + b, 0) / 40 > 22 && cap < CAPS.length - 1) cap++
        else measured = true
        gaps = []
      }
    }
    if (seen && (!idle || now - paintedAt >= 30)) { paintedAt = now; paint() }
    frameRequest = requestAnimationFrame(loop)
  }

  // the ground under a point of the screen, if the sky is there to be seen
  function under(x, y) {
    if (hidden || !renderer) return null
    const px = x / sky.offsetWidth, py = (y - skyTop) / sky.offsetHeight
    return py < 0 || py > 1 ? null : renderer.ground(px, py)
  }

  // ---- start and stop
  function stopFrames() { cancelAnimationFrame(frameRequest); clearTimeout(warmTimer); last = null }
  function showMark() {
    sky.classList.add(FALLBACK)
    sky.removeAttribute('style')
    unalign()
  }
  function run() {
    renderer = createRenderer(canvas, options)
    if (!renderer) return showMark()
    sky.classList.remove(FALLBACK)
    S.wide = wide.matches ? 1 : 0
    if (!canvas.isConnected) sky.appendChild(canvas)
    paint()
    align()
    scrolled()
    if (still) paint()
    else {
      frameRequest = requestAnimationFrame(loop)
      warmTimer = setTimeout(() => renderer.warm(), 600)
    }
  }

  hand = createHand({ S, under, surface: () => renderer, still, wake: busy, paint: () => paint(), signal })
  addEventListener('pointermove', e => {
    if (e.pointerType === 'touch' || still) return
    busy(); target.px = e.clientX / innerWidth; target.py = (e.clientY - skyTop) / sky.offsetHeight; target.touch = 1
  }, { passive: true, signal })
  html.addEventListener('pointerleave', () => { target.touch = 0 }, { signal })
  addEventListener('scroll', () => { if (!renderer) return; busy(); scrolled(); if (still) paint() }, { passive: true, signal })
  document.fonts.ready.then(() => { if (!signal.aborted && renderer) { align(); scrolled() } })

  // the theme may change while the page is open: ease the page and the picture over together
  const themes = new MutationObserver(() => {
    if (themeNow() === theme) return
    theme = themeNow(); busy()
    if (still) { S.theme = theme; paint(); return }
    root.classList.add('theming'); clearTimeout(themeTimer)
    themeTimer = setTimeout(() => root.classList.remove('theming'), 550)
  })
  themes.observe(html, { attributes: true, attributeFilter: ['class'] })

  canvas.addEventListener('webglcontextlost', e => {
    e.preventDefault() // ask for it back
    stopFrames(); renderer = null; canvas.hidden = true; showMark()
  }, { signal })
  canvas.addEventListener('webglcontextrestored', () => { canvas.hidden = false; start = null; run() }, { signal })

  run()

  const resized = () => { if (!renderer) return; busy(); paint(); align(); scrolled(); paint() }
  const stop = () => {
    listeners.abort()
    themes.disconnect()
    clearTimeout(themeTimer)
    stopFrames()
    renderer?.destroy()
    renderer = null
    canvas.getContext('webgl2')?.getExtension('WEBGL_lose_context')?.loseContext()
    canvas.remove()
  }
  return { resized, stop }
}
