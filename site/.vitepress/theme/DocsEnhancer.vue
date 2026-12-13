<script setup lang="ts">
import { onContentUpdated, useRoute, withBase } from 'vitepress'
import { nextTick, onMounted, onUnmounted, watch } from 'vue'

const route = useRoute()
const loadedScripts = new Map<string, Promise<void>>()

declare global {
  interface Window {
    gladeHighlightAllCodeBlocks?: () => void
    gladeInitHomeDemos?: () => void
  }
}

function updateSidebarCurrent() {
  document
    .querySelectorAll('.VPSidebar a[aria-current="page"]')
    .forEach((link) => link.removeAttribute('aria-current'))

  document
    .querySelectorAll('.VPSidebarItem.is-active[data-glade-active="true"]')
    .forEach((item) => {
      item.classList.remove('is-active')
      item.removeAttribute('data-glade-active')
    })

  const currentPath = window.location.pathname.replace(/\/$/, '')

  document.querySelectorAll('.VPSidebarItem.is-link > .item > a.link').forEach((link) => {
    const href = link.getAttribute('href')?.split('#', 1)[0].replace(/\/$/, '')
    if (href && href === currentPath) {
      const item = link.closest('.VPSidebarItem')
      item?.classList.add('is-active')
      item?.setAttribute('data-glade-active', 'true')
    }
  })

  document
    .querySelectorAll('.VPSidebarItem.is-active > .item > a.link')
    .forEach((link) => link.setAttribute('aria-current', 'page'))
}

function repairSidebarDisclosureControls() {
  document.querySelectorAll<HTMLElement>('.VPSidebar .item[role="button"] .caret[role="button"]').forEach((caret) => {
    caret.removeAttribute('role')
    caret.removeAttribute('tabindex')
    caret.removeAttribute('aria-label')
  })
}

// The article footer holds the edit link and previous/next links. Outside <main> a
// <footer> is a second contentinfo landmark beside the site footer, so drop the role.
function demoteArticleFooter() {
  document.querySelectorAll('footer.VPDocFooter').forEach((footer) => footer.setAttribute('role', 'presentation'))
}

function closeMobileNavigationOnEscape(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  const button = document.querySelector<HTMLButtonElement>('.VPNavBarHamburger[aria-expanded="true"]')
  if (!button) return
  button.click()
  button.focus({ preventScroll: true })
}

async function loadRouteAssets() {
  await loadScript(withBase('/js/highlight.js'))
  if (route.path === withBase('/guide/workbench') || route.path === withBase('/guide/workbench.html')) {
    await loadScript(withBase('/js/home.js'))
  }
}

function loadScript(src: string) {
  const existing = loadedScripts.get(src)
  if (existing) return existing

  // This component is recreated when the custom home swaps with VitePress's
  // default layout. Keep route assets process-wide so revisiting Workbench
  // cannot evaluate their global event handlers again.
  const assetURL = new URL(src, document.baseURI).href
  const prior = Array.from(document.querySelectorAll<HTMLScriptElement>('script[data-glade-route-asset]'))
    .find((script) => script.src === assetURL)
  if (prior) {
    const loaded = prior.dataset.gladeAssetState === 'loaded'
      ? Promise.resolve()
      : new Promise<void>((resolve, reject) => {
          prior.addEventListener('load', () => resolve(), { once: true })
          prior.addEventListener('error', () => reject(new Error(`could not load ${src}`)), { once: true })
        })
    loadedScripts.set(src, loaded)
    return loaded
  }

  const loaded = new Promise<void>((resolve, reject) => {
    const script = document.createElement('script')
    script.src = src
    script.async = true
    script.dataset.gladeRouteAsset = src
    script.dataset.gladeAssetState = 'loading'
    script.onload = () => { script.dataset.gladeAssetState = 'loaded'; resolve() }
    script.onerror = () => { loadedScripts.delete(src); script.remove(); reject(new Error(`could not load ${src}`)) }
    document.head.appendChild(script)
  })
  loadedScripts.set(src, loaded)
  return loaded
}

// VitePress's local-search dialog is teleported to body and does not restore
// its opener on dismissal. Observe only body children, not the article subtree.
let searchObserver: MutationObserver | undefined
let searchOpener: HTMLElement | undefined
let searchLocation = ''
function rememberSearchOpener(event: MouseEvent | KeyboardEvent) {
  if (!(event.target instanceof Element) || event.target.closest('.VPLocalSearchBox')) return
  const trigger = event.target.closest<HTMLElement>('.VPNavBarSearchButton')
  const shortcut = event instanceof KeyboardEvent && ((event.key === 'k' && (event.metaKey || event.ctrlKey)) || event.key === '/')
  if (!trigger && !shortcut) return
  searchOpener = trigger || document.activeElement as HTMLElement
  searchLocation = window.location.href
}
function observeSearchDismissal() {
  searchObserver = new MutationObserver((records) => {
    for (const record of records) for (const node of record.removedNodes) {
      if (!(node instanceof HTMLElement) || !node.classList.contains('VPLocalSearchBox')) continue
      const opener = searchOpener
      if (opener?.isConnected && searchLocation === window.location.href) opener.focus()
      searchOpener = undefined
    }
  })
  searchObserver.observe(document.body, { childList: true })
}

// Only tables that actually scroll need a keyboard stop and a scroll cue.
let tableObserver: ResizeObserver | undefined
function observeTables() {
  tableObserver?.disconnect()
  tableObserver = undefined
  const tables = document.querySelectorAll<HTMLTableElement>('.vp-doc table:not(.glade-step-table table, .glade-limits-table)')
  if (!tables.length) return

  const observer = new ResizeObserver(entries => {
    // The scroll cue changes the table's height. Apply it after resize delivery.
    requestAnimationFrame(() => {
      if (observer !== tableObserver) return
      for (const { target } of entries) {
        const table = target as HTMLTableElement
        const wide = table.scrollWidth > table.clientWidth + 1
        const label = table.rows[0]?.cells[0]
        table.toggleAttribute('data-overflow', wide)
        table.toggleAttribute('data-sticky-column', wide && !!label && label.offsetWidth <= table.clientWidth * 0.55)
        if (wide) table.tabIndex = 0
        else table.removeAttribute('tabindex')
      }
    })
  })
  tableObserver = observer
  tables.forEach(table => observer.observe(table))
}

// VitePress uses pushState for same-page navigation, so :target alone is not enough.
function updateInstallReturn() {
  const links = document.querySelector<HTMLElement>('.quickstart-install-return')
  if (links) links.dataset.route = location.hash.replace('#install-for-', '')
}

let enhancementRevision = 0
async function enhanceDocs() {
  if (typeof document === 'undefined') return

  const revision = ++enhancementRevision
  try { await loadRouteAssets() } catch (error) { console.error(error) }

  nextTick(() => {
    if (revision !== enhancementRevision) return
    document.querySelector('.VPNavBarHamburger')?.setAttribute('aria-label', 'Site navigation')
    repairSidebarDisclosureControls()
    updateInstallReturn()
    observeTables()
    demoteArticleFooter()
    updateSidebarCurrent()
    window.gladeHighlightAllCodeBlocks?.()
    window.gladeInitHomeDemos?.()
    window.dispatchEvent(new CustomEvent('glade:content-updated'))
  })
}

onMounted(() => {
  document.addEventListener('keydown', closeMobileNavigationOnEscape)
  document.addEventListener('click', rememberSearchOpener, true)
  document.addEventListener('keydown', rememberSearchOpener, true)
  window.addEventListener('hashchange', updateInstallReturn)
  observeSearchDismissal()
  enhanceDocs()
})
onUnmounted(() => {
  enhancementRevision++
  window.removeEventListener('hashchange', updateInstallReturn)
  tableObserver?.disconnect()
  tableObserver = undefined
  document.removeEventListener('keydown', closeMobileNavigationOnEscape)
  document.removeEventListener('click', rememberSearchOpener, true)
  document.removeEventListener('keydown', rememberSearchOpener, true)
  searchObserver?.disconnect()
})
onContentUpdated(enhanceDocs)
watch(() => route.path, enhanceDocs)
</script>

<template>
  <span class="docs-enhancer-root" hidden aria-hidden="true"></span>
</template>
