function smooth(n) {
  const v = Math.min(1, Math.max(0, n))
  return v * v * (3 - 2 * v)
}

// Move the small arcs with their terrain. The text and the gate stay still.
function anchors(figure) {
  const wires = figure.querySelector('.wires')
  const node = (selector) => wires.querySelector(selector)
  const ridges = Array.from(wires.querySelectorAll('.streak'))
  const pins = [node('.edit-arc > g:last-child'), node('.run-arc > g:last-child')]
  const leads = [
    node('.source-lead'),
    node('.run-lead'),
    node('.expected-end'),
    node('.actual-end'),
    node('.match-end'),
    node('.join-end'),
    node('.hold-end'),
    node('.other-end')
  ]
  let prior = ''
  return (spread) => {
    const key = spread.join()
    if (key === prior) return
    prior = key
    const [a, b, c, d] = spread
    ridges.forEach((ridge, i) =>
      ridge.setAttribute('transform', 'translate(0 ' + spread[[0, 1, 2, 3, 2, 3][i]] + ')')
    )
    pins[0].setAttribute('transform', 'translate(248 ' + (179 + a) + ')')
    pins[1].setAttribute('transform', 'translate(205 ' + (263 + b) + ')')
    const paths = [
      'M12 126H144C188 126 201 ' + (179 + a) + ' 248 ' + (179 + a),
      'M12 247H119C157 247 166 ' + (263 + b) + ' 205 ' + (263 + b),
      'M411 ' + (347 + c) + 'C488 ' + (332 + c) + ' 495 263 556 263H564',
      'M443 ' + (394 + d) + 'C517 ' + (368 + d) + ' 508 277 562 277H564',
      'M411 ' + (347 + c) + 'C488 ' + (332 + c) + ' 495 263 556 263H564',
      'M443 ' + (394 + d) + 'C517 ' + (368 + d) + ' 508 277 562 277H564',
      'M443 ' + (394 + d) + 'C519 ' + (368 + d) + ' 505 270 550 270H594'
    ]
    leads.forEach((lead, i) => lead.setAttribute('d', paths[i] ?? paths[6]))
  }
}
export function initRelief(figure) {
  if (!figure) return
  if (
    !window.IntersectionObserver ||
    !window.ResizeObserver ||
    !window.Worker ||
    !HTMLCanvasElement.prototype.transferControlToOffscreen
  ) {
    figure.dataset.fallback = 'true'
    return
  }
  const canvas = figure.querySelector('canvas')
  const motion = matchMedia('(prefers-reduced-motion: reduce)')
  // Read the preference at setup and on change, outside the animation loop.
  let reduced = motion.matches
  const controller = new AbortController()
  const listener = { signal: controller.signal }
  const moveAnchors = anchors(figure)
  const zero = [0, 0, 0, 0]
  const easeIn = [0, 0, 0]
  const pose = { seconds: 0, growth: 0, spread: zero, focus: [0, 0, 0], signal: -1, verdict: 0 }
  let worker,
    ready = false,
    width = canvas.width,
    height = canvas.height,
    visible = false,
    raf = 0,
    last = 0,
    opening = 0,
    runAt = -1,
    mode = '',
    finish = 0
  const playing = () => visible && !document.hidden && !reduced && !figure.classList.contains('is-paused')
  function restore() {
    opening = 2
    // Keep a raised frame during pause, resume and context recovery.
    figure.dataset.raised = ''
    easeIn.fill(0)
    pose.focus = [0, 0, 0]
    pose.spread = zero
    pose.growth = 1
    pose.signal = -1
    moveAnchors(zero)
    figure.style.removeProperty('--annotations')
    if (figure.classList.contains('rising')) figure.classList.remove('rising')
  }
  function step(when) {
    raf = 0
    if (!playing() || !ready) return
    const elapsed = last ? when - last : 17,
      state = figure.dataset.state
    const layer = Number(figure.dataset.focus ?? -1)
    // Limit software repaints once the relief is settled. Only use full speed
    // during a transition, even if the pointer is resting on a contour.
    const lifting = pose.focus.some((x, i) => x !== (layer === i ? 1 : 0))
    const moving = opening < 2 || lifting || state === 'busy' || mode !== state
    const interval = moving ? 16 : canvas.classList.contains('software') ? 150 : 47
    if (elapsed >= interval) {
      last = when
      const dt = Math.min(0.1, Math.max(0, elapsed * 0.001))
      pose.seconds += dt
      const rate = 1 - Math.exp(-dt * 9)
      // A short ease-in followed by a slower settle. Slide between the two
      // elevations continuously if the pointer crosses a ridge mid-transition.
      const drift = 1 - Math.exp(-Math.min(dt, 0.05) * 7.6)
      if (opening < 2) {
        opening += dt
        const growth = smooth((opening - 0.15) / 1.38)
        pose.growth = growth
        if (opening > 1.62 || state === 'busy' || (state !== mode && mode)) {
          restore()
        } else {
          if (!figure.classList.contains('rising')) figure.classList.add('rising')
          figure.style.setProperty('--annotations', String(smooth((growth - 0.71) / 0.29)))
        }
      }
      if (mode !== state) {
        mode = state
        runAt = state === 'busy' ? when : -1
        finish = state === 'fail' ? -1 : state === 'pass' || state === 'done' ? 1 : 0
      }
      pose.verdict += (finish - pose.verdict) * rate
      pose.signal = runAt >= 0 ? 0.19 + Math.min(1, (when - runAt) / 713) * 0.89 : -1
      for (let i = 0; i < 3; i++) {
        const target = opening >= 1.62 && i === layer ? 1 : 0
        easeIn[i] += (target - easeIn[i]) * (1 - Math.exp(-Math.min(dt, 0.05) * 13))
        const value = pose.focus[i] + (easeIn[i] - pose.focus[i]) * drift
        pose.focus[i] = Math.abs(target - value) < 0.002 ? target : value
      }
      const [a, b, c] = pose.focus
      pose.spread = [
        -17 * a - 15 * b - 12 * c,
        -2 * a - 11 * b - 9 * c,
        2 * a + 5 * b - 7 * c,
        3 * a + 5 * b + 7 * c
      ].map((x) => Math.round(x * 100) / 100)
      moveAnchors(pose.spread)
      ready = false
      worker.postMessage({ pose, width, height })
    } else {
      raf = requestAnimationFrame(step)
    }
  }
  function stop() {
    cancelAnimationFrame(raf)
    raf = 0
  }
  function update() {
    if (reduced || figure.classList.contains('is-paused')) {
      stop()
      restore()
      canvas.classList.remove('lit')
      return
    }
    if (!playing()) {
      stop()
      return
    }
    if (!worker) {
      if (figure.dataset.fallback) return
      try {
        const surface = canvas.transferControlToOffscreen()
        worker = new Worker(new URL('./relief.worker.js', import.meta.url), { type: 'module' })
        worker.onerror = unavailable
        worker.onmessage = ({ data }) => {
          if (data === 'lost') {
            unavailable()
            return
          }
          if (data === 'software') {
            canvas.classList.add('software')
            return
          }
          ready = true
          delete figure.dataset.fallback
          if (data === 'painted' && !reduced && !figure.classList.contains('is-paused')) {
            canvas.classList.add('lit')
          }
          if (playing() && !raf) raf = requestAnimationFrame(step)
        }
        worker.postMessage({ canvas: surface, compact: canvas.clientWidth < 420 }, [surface])
      } catch {
        unavailable()
      }
    }
    if (ready && !raf) {
      last = performance.now() - 18
      raf = requestAnimationFrame(step)
    }
  }
  function unavailable() {
    stop()
    restore()
    ready = false
    canvas.classList.remove('lit')
    figure.dataset.fallback = 'true'
  }
  function replay() {
    if (!reduced) {
      restore()
      opening = 0
      delete figure.dataset.raised
      mode = figure.dataset.state
      update()
    }
  }
  const state = new MutationObserver(update)
  state.observe(figure, { attributes: true, attributeFilter: ['class'] })
  const observer = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting
    update()
  })
  observer.observe(canvas)
  const sizes = new ResizeObserver(() => {
    const factor = Math.max(7, Math.min(20, Math.round((canvas.clientWidth * Math.max(devicePixelRatio, 2)) / 76)))
    width = factor * 76
    height = factor * 45
  })
  sizes.observe(canvas)
  figure.addEventListener('lift', replay, listener)
  document.addEventListener('visibilitychange', update, listener)
  motion.addEventListener(
    'change',
    (e) => {
      reduced = e.matches
      update()
    },
    listener
  )
  return () => {
    stop()
    controller.abort()
    state.disconnect()
    observer.disconnect()
    sizes.disconnect()
    worker?.terminate()
  }
}
