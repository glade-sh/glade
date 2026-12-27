// The windows below the fold are whole in the server's HTML and need no script until they are near.
// An async component keeps the server's drawing until its loader answers, so the loader waits.
// Where nothing was drawn (the page was reached by navigation) it answers at once.
import type { Component } from 'vue'

type Loader = () => Promise<Component>

// Load when the server's drawing comes near the screen. A slow connection can leave the reader there
// first: a button pressed too soon is remembered, and pressed again once it answers.
export function whenNear(selector: string, load: Loader, signal: AbortSignal): Loader {
  return () => {
    const drawn = typeof document !== 'undefined' && document.querySelector(selector)
    if (!drawn) return load()
    return new Promise((resolve, reject) => {
      let early: HTMLElement | null = null
      const press = (event: Event) => { early = (event.target as Element).closest('button') ?? early }
      const near = new IntersectionObserver(entries => {
        if (!entries.some(entry => entry.isIntersecting)) return
        near.disconnect()
        load().then(component => {
          resolve(component)
          // the section takes over the server's own elements, so the button is still the one pressed
          setTimeout(() => {
            drawn.removeEventListener('click', press)
            if (early?.isConnected && !signal.aborted) early.click()
          })
        }, reject)
      }, { rootMargin: '900px' })
      drawn.addEventListener('click', press)
      near.observe(drawn)
      signal.addEventListener('abort', () => near.disconnect())
    })
  }
}

// a window with nothing to do: the server's drawing is the whole of it, and it is never loaded
export function onlyIfNotDrawn(selector: string, load: Loader): Loader {
  return () => typeof document !== 'undefined' && document.querySelector(selector) ? new Promise(() => {}) : load()
}
