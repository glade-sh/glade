<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import { withBase, useRouter } from 'vitepress'
import VPNavBarSearch from 'vitepress/dist/client/theme-default/components/VPNavBarSearch.vue'
import releaseManifest from '../../../release-manifest.json'
import { INSTALL_COMMAND, commands, tokenize } from './home-demo'
import { crests, elevation, markPoints } from './points.mjs'

// The checked classes supply the two source views. The assertion is the only test edit.
import caseSource from '../../../examples/case-status/force-app/main/default/classes/CaseService.cls?raw'
import testSource from '../../../examples/case-status/force-app/main/default/classes/CaseServiceTest.cls?raw'

type Scenario = 'tests' | 'debug' | 'check'
const scenario = ref<Scenario>('tests')
const tool = ref('vscode')
const state = reactive({
  failing: false,
  fixed: false,
  debugCompleted: false,
  testsPending: false,
  checkPending: false
})
const busy = ref(false)
const hydrated = ref(false)
const reducedMotion = ref(false)
let preference: MediaQueryList | undefined
function trackMotion() {
  reducedMotion.value = preference?.matches ?? true
}
const menuOpen = ref(false)
const scrolled = ref(false)
const header = ref<HTMLElement>()
const menuToggle = ref<HTMLButtonElement>()
const installCommand = ref<HTMLElement>()
const hero = ref<HTMLElement>()
const contourPath = 'M' + markPoints[0] + 'C' + markPoints.slice(1).join(' ')

const copied = ref(false)
const toast = ref('')
let runTimer: ReturnType<typeof setTimeout> | undefined
let copyTimer: ReturnType<typeof setTimeout> | undefined
let toastTimer: ReturnType<typeof setTimeout> | undefined
let alive = false
const caseService = caseSource.trimEnd().split(/\r?\n/)
const caseTest = testSource.trimEnd().split(/\r?\n/)
const expected = computed(() => (state.failing ? 'Closed' : 'New'))
const code = computed(() => {
  if (scenario.value === 'debug') return caseService
  if (scenario.value === 'check')
    return caseService.map((line, i) =>
      !state.fixed && i === 2 ? line.replace('Status = status', 'Status = stats') : line
    )
  return caseTest.map((line, i) => (i === 6 ? line.replace("'New'", "'" + expected.value + "'") : line))
})
const demoOutcome = computed(() =>
  busy.value && scenario.value === 'tests'
    ? 'Running'
    : state.testsPending
      ? 'Pending'
      : state.failing
        ? '1 failed'
        : '1 passed'
)
function lineClass(index: number) {
  if (scenario.value === 'tests') return index === 6 && state.failing ? 'line-error' : ''
  if (scenario.value === 'debug') return index === 3 && !state.debugCompleted ? 'highlighted' : ''
  return index === 2 ? (state.fixed ? 'highlighted' : 'line-error') : ''
}
const output = computed(() => {
  const result = (kind: string, message: string, note: string, pill = '') => ({ kind, message, note, pill })
  if (busy.value) return result('neutral', 'Running…', '')
  if (scenario.value === 'tests') {
    if (state.testsPending) return result('neutral', 'Expectation updated', 'Run the demo to refresh the result.')
    return state.failing
      ? result('failure', 'CaseServiceTest.savesCaseStatus', 'Expected: Closed, Actual: New · L7')
      : result('success', 'CaseServiceTest.savesCaseStatus', '1 selected, 1 passed, 0 failed', 'Passed')
  }
  if (scenario.value === 'debug')
    return state.debugCompleted
      ? result('success', 'Local debug session completed', 'CaseService.createCase · returned Case with Status = New')
      : result('warning', 'Paused at breakpoint · CaseService.cls:4', 'ticket.Status = "New"')
  if (state.checkPending)
    return result(
      'neutral',
      state.fixed ? 'Source updated: Status = status.' : 'Sample source error restored.',
      'Run the check to see the updated diagnostic.'
    )
  return state.fixed
    ? result('success', 'No diagnostics found', 'CaseService.cls · 0 diagnostics')
    : result('failure', 'Variable does not exist: stats', 'CaseService.cls:3:61 · GLADESEMA013')
})
const runLabel = computed(() =>
  scenario.value === 'tests'
    ? 'Run demo'
    : scenario.value === 'debug'
      ? state.debugCompleted
        ? 'Restart'
        : 'Continue'
      : 'Run check'
)
const editLabel = computed(() =>
  scenario.value === 'tests'
    ? state.failing
      ? "Expect 'New'"
      : "Expect 'Closed'"
    : state.fixed
      ? 'Restore typo'
      : 'Fix typo'
)
function selectScenario(value: Scenario) {
  clearTimeout(runTimer)
  busy.value = false
  scenario.value = value
  clearSelection()
}
function run() {
  if (busy.value) return
  clearSelection()
  if (scenario.value === 'debug' && state.debugCompleted) {
    state.debugCompleted = false
    return
  }
  busy.value = true
  const selected = scenario.value
  const startY = window.scrollY
  const startFocus = document.activeElement
  runTimer = setTimeout(
    () => {
      if (!alive || scenario.value !== selected) return
      busy.value = false
      if (selected === 'debug') state.debugCompleted = true
      if (selected === 'tests') state.testsPending = false
      if (selected === 'check') state.checkPending = false
      // Respect anyone who scrolled or moved focus while the preview ran.
      nextTick(() => {
        if (window.scrollY === startY && document.activeElement === startFocus) reveal('demo-output')
      })
    },
    reducedMotion.value ? 0 : 750
  )
}
function edit() {
  clearSelection()
  if (busy.value) return
  if (scenario.value === 'tests') {
    state.failing = !state.failing
    state.testsPending = true
  } else if (scenario.value === 'check') {
    state.fixed = !state.fixed
    state.checkPending = true
  }
}
function tabKey(event: KeyboardEvent) {
  const tabs = Array.from((event.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>('[role="tab"]'))
  const index = tabs.indexOf(event.target as HTMLButtonElement)
  if (index < 0) return
  const next =
    event.key === 'ArrowRight'
      ? (index + 1) % tabs.length
      : event.key === 'ArrowLeft'
        ? (index - 1 + tabs.length) % tabs.length
        : event.key === 'Home'
          ? 0
          : event.key === 'End'
            ? tabs.length - 1
            : -1
  if (next < 0) return
  event.preventDefault()
  tabs[next].focus()
  tabs[next].click()
}
function closeMenu(restore = false) {
  menuOpen.value = false
  if (restore) menuToggle.value?.focus()
}
function closeForNavigation(event: MouseEvent) {
  if ((event.target as Element).closest('a')) closeMenu()
}
function focusHash(event: MouseEvent) {
  const link = (event.target as Element).closest('a')
  const hash = link?.getAttribute('href')
  if (!hash?.startsWith('#')) return
  const destination = document.getElementById(hash.slice(1))
  if (destination) {
    destination.setAttribute('tabindex', '-1')
    destination.focus({ preventScroll: true })
  }
}
function onScroll() {
  scrolled.value = window.scrollY > 8
}
function onKey(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  if (menuOpen.value) closeMenu(true)
  else clearSelection()
}
function outside(event: MouseEvent) {
  if (menuOpen.value && !header.value?.contains(event.target as Node)) closeMenu()
}
function announce(message: string) {
  clearTimeout(toastTimer)
  toast.value = message
  toastTimer = setTimeout(() => {
    toast.value = ''
  }, 3200)
}
async function copyInstall() {
  let success = false
  try {
    await navigator.clipboard.writeText(INSTALL_COMMAND)
    success = true
  } catch {
    /* Select the visible command below; never claim success after denial. */
  }
  if (!alive) return
  clearTimeout(copyTimer)
  if (success) {
    copied.value = true
    announce('Install command copied. Nothing has been installed.')
    copyTimer = setTimeout(() => {
      copied.value = false
    }, 2400)
  } else {
    copied.value = false
    if (installCommand.value) {
      const range = document.createRange()
      range.selectNodeContents(installCommand.value)
      const selection = window.getSelection()
      selection?.removeAllRanges()
      selection?.addRange(range)
    }
    announce('Command selected. Use Copy, or press ⌘C / Ctrl+C to copy.')
  }
}
let wide: MediaQueryList | undefined
function onWide() {
  if (wide?.matches && menuOpen.value) closeMenu(header.value?.contains(document.activeElement) ?? false)
}
onMounted(() => {
  alive = true
  hydrated.value = true
  preference = window.matchMedia('(prefers-reduced-motion: reduce)')
  trackMotion()
  preference.addEventListener('change', trackMotion)
  wide = window.matchMedia('(min-width:1001px)')
  wide.addEventListener('change', onWide)
  window.addEventListener('scroll', onScroll, { passive: true })
  onScroll()
  document.addEventListener('keydown', onKey)
  document.addEventListener('click', outside)
})
onUnmounted(() => {
  alive = false
  preference?.removeEventListener('change', trackMotion)
  clearTimeout(runTimer)
  clearTimeout(copyTimer)
  clearTimeout(toastTimer)
  wide?.removeEventListener('change', onWide)
  window.removeEventListener('scroll', onScroll)
  document.removeEventListener('keydown', onKey)
  document.removeEventListener('click', outside)
})

const router = useRouter()
const supportSearch = ref('')
function findSupport() {
  const q = supportSearch.value.trim()
  router.go(withBase('/guide/support-map') + (q ? '?q=' + encodeURIComponent(q) + '#support-explorer-heading' : ''))
}
const expanded = ref(false)
const layerLabels = computed(() =>
  scenario.value === 'tests'
    ? [
        'Line 5. Create a support case with status New.',
        'Line 7. The test expects ' + (state.failing ? 'Closed' : 'New') + '.',
        busy.value
          ? 'Local comparison in progress.'
          : state.testsPending
            ? 'Local comparison pending.'
            : state.failing
              ? 'Local test failed. Expected Closed, returned New.'
              : 'Local test passed. Expected and returned New.'
      ]
    : ['Highlight the source line', 'Highlight the local command', 'Highlight the local result']
)
const layerTargets = computed(() =>
  scenario.value === 'tests'
    ? ['sample-line-5', 'sample-line-7', 'trace-result']
    : [scenario.value === 'debug' ? 'sample-line-4' : 'sample-line-3', 'demo-command', 'demo-output']
)
function sourceLayer(index: number) {
  if (scenario.value === 'tests') return index === 4 ? 0 : index === 6 ? 1 : null
  return index === (scenario.value === 'debug' ? 3 : 2) ? 0 : null
}
function hoverLine(e: PointerEvent, index: number) {
  const k = sourceLayer(index)
  if (k !== null) hoverLayer(e, k)
}
const pinned = ref<number | null>(null),
  over = ref<number | null>(null),
  focused = ref<number | null>(null)
const focusLayer = computed(() => focused.value ?? pinned.value ?? over.value)
let leaveTimer: ReturnType<typeof setTimeout> | undefined
function clearSelection() {
  clearTimeout(leaveTimer)
  pinned.value = null
  focused.value = null
  over.value = null
}
function reveal(id: string, followFocus = false) {
  const target = document.getElementById(id)
  if (!target) return
  const { bottom, top } = target.getBoundingClientRect()
  if (bottom > window.innerHeight || top < (header.value?.offsetHeight ?? 0)) {
    if (followFocus) target.focus({ preventScroll: true })
    target.scrollIntoView({ block: 'nearest', behavior: reducedMotion.value ? 'instant' : 'smooth' })
  }
}
function pin(k: number, event: MouseEvent) {
  pinned.value = pinned.value === k ? null : k
  if (pinned.value !== null) reveal(layerTargets.value[k], event.detail === 0)
}
function hoverLayer(e: PointerEvent, k: number) {
  if (e.pointerType === 'touch') return
  clearTimeout(leaveTimer)
  over.value = k
}
function exitLayer() {
  clearTimeout(leaveTimer)
  leaveTimer = setTimeout(() => {
    over.value = null
  }, 80)
}
function onFocus(e: FocusEvent, k: number) {
  if ((e.target as HTMLElement).matches(':focus-visible')) focused.value = k
}
async function replay() {
  paused.value = false
  clearSelection()
  await nextTick()
  hero.value?.querySelector('.atlas')?.dispatchEvent(new Event('lift'))
}
const paused = ref(false)
let release: (() => void) | undefined
onMounted(async () => {
  const map = hero.value?.querySelector<HTMLElement>('.atlas')
  if (!map) return
  try {
    const { initRelief } = await import('./relief')
    if (alive) release = initRelief(map)
  } catch {
    // The server renders the full comparison even when the animation cannot load.
    map.dataset.fallback = 'true'
  }
})
onUnmounted(() => {
  clearTimeout(leaveTimer)
  release?.()
})
const traceState = computed(() =>
  busy.value
    ? 'busy'
    : scenario.value === 'tests'
      ? state.testsPending
        ? 'pending'
        : state.failing
          ? 'fail'
          : 'pass'
      : output.value.kind === 'neutral'
        ? 'pending'
        : output.value.kind === 'success'
          ? 'done'
          : 'inspect'
)
const traceLabel = computed(() =>
  busy.value
    ? 'Running'
    : traceState.value === 'pending'
      ? 'Pending'
      : scenario.value === 'tests'
        ? state.failing
          ? '1 failed'
          : '1 passed'
        : scenario.value === 'debug'
          ? state.debugCompleted
            ? 'Finished'
            : 'Paused'
          : state.fixed
            ? 'No issues'
            : '1 error'
)
</script>
<template>
  <div class="glade-home" id="top" @click="focusHash">
    <svg
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      style="position: absolute; width: 0; height: 0; overflow: hidden"
    >
      <defs>
        <linearGradient id="topo-color" x1="11" y1="6" x2="33" y2="47" gradientUnits="userSpaceOnUse">
          <stop stop-color="#78ddea" />
          <stop offset=".46" stop-color="#829eff" />
          <stop offset="1" stop-color="#a080ff" />
        </linearGradient>
      </defs>
      <symbol id="i-arrow" viewBox="0 0 24 24"><path d="M4 12h15m-6-6 6 6-6 6" /></symbol>
      <symbol id="i-arrow-up" viewBox="0 0 24 24"><path d="M6 18 18 6M6 6h12v12" /></symbol>
      <symbol id="i-chevron" viewBox="0 0 24 24"><path d="m9 5 7 7-7 7" /></symbol>
      <symbol id="i-github" viewBox="0 0 24 24">
        <path
          d="M9 19c-4.5 1.4-4.5-2.2-6.3-2.6M15.5 22v-3.5a3 3 0 0 0-.9-2.3c3-.3 6.2-1.5 6.2-6.7a5.2 5.2 0 0 0-1.4-3.7 4.9 4.9 0 0 0-.1-3.6s-1.1-.4-3.8 1.4a13 13 0 0 0-6.9 0C5.9 1.8 4.8 2.2 4.8 2.2a4.9 4.9 0 0 0-.1 3.6 5.2 5.2 0 0 0-1.4 3.7c0 5.2 3.1 6.4 6.1 6.7a3 3 0 0 0-.9 2.3V22"
        />
      </symbol>
      <symbol id="i-play" viewBox="0 0 24 24"><path d="m8 5 11 7-11 7z" /></symbol>
      <symbol id="i-check" viewBox="0 0 24 24"><path d="m5 12 4 4L19 6" /></symbol>
      <symbol id="i-check-circle" viewBox="0 0 24 24">
        <circle cx="12" cy="12" r="9" />
        <path d="m8 12 3 3 5-6" />
      </symbol>
      <symbol id="i-close" viewBox="0 0 24 24"><path d="m6 6 12 12M6 18 18 6" /></symbol>
      <symbol id="i-code" viewBox="0 0 24 24"><path d="m7 6-6 6 6 6m10-12 6 6-6 6M14 3l-4 18" /></symbol>
      <symbol id="i-file" viewBox="0 0 24 24"><path d="M14 2H5v20h14V7zM14 2v6h5M8 12h8m-8 4h6" /></symbol>
      <symbol id="i-folder" viewBox="0 0 24 24"><path d="M3 6h6l2 2h10v12H3zM3 6V4h6l2 2" /></symbol>
      <symbol id="i-branch" viewBox="0 0 24 24">
        <circle cx="6" cy="4" r="2" />
        <circle cx="6" cy="20" r="2" />
        <circle cx="18" cy="6" r="2" />
        <path d="M6 6v12m0-3c0-5 12-1 12-7" />
      </symbol>
      <symbol id="i-copy" viewBox="0 0 24 24">
        <rect x="8" y="8" width="12" height="13" rx="2" />
        <path d="M15 8V3H3v13h5" />
      </symbol>
      <symbol id="i-spark" viewBox="0 0 24 24">
        <path d="m12 3 2.3 6.7L21 12l-6.7 2.3L12 21l-2.3-6.7L3 12l6.7-2.3zM20 2v4m-2-2h4" />
      </symbol>
      <symbol id="i-bug" viewBox="0 0 24 24">
        <rect x="7" y="7" width="10" height="14" rx="5" />
        <path d="m8 3 2 4m6-4-2 4M7 11H3m18 0h-4M7 16H2m20 0h-5M12 7v13M3 4l4 4m14-4-4 4" />
      </symbol>
      <symbol id="i-breakpoint" viewBox="0 0 24 24">
        <circle cx="12" cy="12" r="8" />
        <circle cx="12" cy="12" r="3" />
      </symbol>
      <symbol id="i-bolt" viewBox="0 0 24 24"><path d="m13 2-9 12h7l-1 8 10-13h-8z" /></symbol>
      <symbol id="i-editor" viewBox="0 0 24 24">
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <path d="M3 9h18M9 9v11m4-7 2 2-2 2m4 0h2" />
      </symbol>
      <symbol id="i-monitor" viewBox="0 0 24 24">
        <rect x="2" y="3" width="20" height="14" rx="2" />
        <path d="M8 21h8m-4-4v4" />
      </symbol>
      <symbol id="i-box" viewBox="0 0 24 24">
        <path d="m12 2 9 5v10l-9 5-9-5V7zM3 7l9 5 9-5m-9 5v10M7.5 4.5l9 5" />
      </symbol>
      <symbol id="i-sliders" viewBox="0 0 24 24">
        <path d="M4 21v-7m0-4V3m8 18v-4m0-4V3m8 18V10m0-4V3M1 10h6m2 7h6m2-11h6" />
      </symbol>
      <symbol id="i-plug" viewBox="0 0 24 24"><path d="M8 3v5m8-5v5M6 8h12v4a6 6 0 0 1-12 0zM12 18v4" /></symbol>
      <symbol id="i-cloud" viewBox="0 0 24 24">
        <path d="M7 18H6a4 4 0 0 1-1-7.9A7 7 0 0 1 18.5 9 4.5 4.5 0 0 1-.5 9H7" />
      </symbol>
      <symbol id="i-lock" viewBox="0 0 24 24">
        <rect x="5" y="10" width="14" height="11" rx="2" />
        <path d="M8 10V6a4 4 0 0 1 8 0v4m-4 5v2" />
      </symbol>
      <symbol id="i-shield" viewBox="0 0 24 24">
        <path d="m12 2 9 4v6c0 6-9 10-9 10S3 18 3 12V6z" />
        <path d="m8 12 3 3 5-6" />
      </symbol>
      <symbol id="i-menu" viewBox="0 0 24 24"><path d="M4 6h16M4 12h16M4 18h16" /></symbol>
      <symbol id="i-loader" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-9-9" /></symbol>
      <symbol id="i-pause" viewBox="0 0 24 24"><path d="M9 5v14M15 5v14" /></symbol>
      <symbol id="i-cursor" viewBox="0 0 24 24"><path d="m4 2 6 18 3-7 7-3z" /></symbol>
      <symbol id="i-braces" viewBox="0 0 24 24"><path d="M8 3H6v6l-3 3 3 3v6h2m8-18h2v6l3 3-3 3v6h-2" /></symbol>
      <symbol id="i-git-pull" viewBox="0 0 24 24">
        <circle cx="6" cy="5" r="2" />
        <circle cx="6" cy="19" r="2" />
        <circle cx="18" cy="19" r="2" />
        <path d="M6 7v10m12 0V8a3 3 0 0 0-3-3h-3m2-3-3 3 3 3" />
      </symbol>
      <symbol id="i-cube" viewBox="0 0 24 24">
        <path d="m12 3 8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9" />
      </symbol>
      <symbol id="i-performance" viewBox="0 0 24 24">
        <path d="M4 19a9 9 0 1 1 16 0M12 13l5-5M7 18h10" />
        <circle cx="12" cy="13" r="1.5" />
      </symbol>
      <symbol id="i-download" viewBox="0 0 24 24"><path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4" /></symbol>
      <symbol id="i-external" viewBox="0 0 24 24"><path d="M14 3h7v7m0-7L10 14M10 3H3v18h18v-7" /></symbol>
    </svg>
    <a class="skip-link" href="#main">Skip to content</a>
    <header class="site-header" :class="{ scrolled }" id="site-header" ref="header">
      <div class="container header-inner">
        <a class="brand" href="#top" aria-label="Glade home"
          ><img class="brand-mark" :src="withBase('/logo-mark-topo.svg')" alt="" /><span
            >glade<span class="brand-domain">.sh</span></span
          ></a
        >
        <VPNavBarSearch @click="closeMenu()" />
        <nav class="nav-links" aria-label="Main navigation">
          <a :href="withBase('/guide/')">Docs</a><a :href="withBase('/guide/workflows')">Workflows</a
          ><a :href="withBase('/reference/cli')">CLI reference</a
          ><a :href="withBase('/guide/support-map')">Support Map</a><a :href="withBase('/help/')">Help</a>
        </nav>
        <div class="nav-actions">
          <a class="github-icon" href="https://github.com/glade-sh/glade" aria-label="Glade on GitHub"
            ><svg class="icon" aria-hidden="true"><use href="#i-github" /></svg
          ></a>
          <a class="button button-primary button-small" href="#get-started"
            >Install Glade <svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg
          ></a>
          <button
            class="menu-toggle"
            id="menu-toggle"
            ref="menuToggle"
            :disabled="!hydrated"
            :aria-label="menuOpen ? 'Close site navigation' : 'Open site navigation'"
            aria-controls="mobile-nav"
            :aria-expanded="menuOpen"
            @click="menuOpen = !menuOpen"
          >
            <svg class="icon" aria-hidden="true"><use :href="menuOpen ? '#i-close' : '#i-menu'" /></svg>
          </button>
        </div>
      </div>
      <nav
        class="mobile-nav"
        id="mobile-nav"
        aria-label="Mobile navigation"
        :hidden="!menuOpen"
        @click="closeForNavigation"
      >
        <a :href="withBase('/guide/')">Docs</a><a :href="withBase('/guide/workflows')">Workflows</a
        ><a :href="withBase('/reference/cli')">CLI reference</a
        ><a :href="withBase('/guide/support-map')">Support Map</a><a :href="withBase('/help/')">Help</a
        ><a href="https://github.com/glade-sh/glade">GitHub ↗</a>
        <hr />
        <h2>On this page</h2>
        <a href="#hero-demo">Interactive demo</a><a href="#workflow">Editor and terminal</a
        ><a href="#extend">CI reports</a><a href="#boundaries">API lookup</a>
      </nav>
    </header>
    <main id="main" tabindex="-1">
      <section ref="hero" class="intro" aria-labelledby="hero-title">
        <div class="container">
          <div class="lead">
            <div class="pitch">
              <p class="unit kicker">
                <span class="kicker-mark" aria-hidden="true"
                  ><svg
                    viewBox="0 0 36 16"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.25"
                    stroke-linecap="round"
                  >
                    <path d="M1 13C12 13 9 2 18 2S24 13 35 13" />
                    <path d="M8 13C14 13 13 6 18 6S22 13 28 13" opacity=".8" />
                    <path d="M14 13Q18 7 22 13" opacity=".6" /></svg></span
                >The local trace
                <span class="sim compact">Simulated preview<span class="sr-only">. No Apex runs here.</span></span>
              </p>
              <h1 id="hero-title">Test Apex <span>locally.</span></h1>
              <p class="introtext">
                Run and debug supported Apex tests without deploying or signing in to an org.
              </p>
              <div class="act hero-cta">
                <a class="button button-primary" :href="withBase('/guide/quickstart#sample-project')"
                  >Run sample locally <svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg></a
                ><a class="project" :href="withBase('/guide/quickstart#existing-project')"
                  >Use my project <svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg
                ></a>
              </div>
            </div>
            <div class="platemount">
              <figure
                class="atlas"
                :data-scenario="scenario"
                :data-state="traceState"
                data-treatment="points"
                :data-focus="focusLayer"
                :class="{ 'is-paused': paused }"
                :aria-label="
                  scenario === 'tests'
                    ? 'Local case status test, simulated. No Apex runs here.'
                    : 'Developer tools, simulated'
                "
              >
                <div class="scape" @keydown.esc="clearSelection">
                  <div class="ambient" aria-hidden="true"></div>
                  <div class="survey" aria-hidden="true"></div>
                  <!-- Paint with the HTML. These curves fit both the first animation frame
                       and the raised, annotated map when motion is unavailable. -->
                  <svg class="relief" viewBox="0 0 760 450" preserveAspectRatio="none" aria-hidden="true">
                    <defs>
                      <linearGradient id="crest-ink" x2="0" y2="1">
                        <stop stop-color="#c49aff" />
                        <stop offset=".54" stop-color="#a3bcff" />
                        <stop offset="1" stop-color="#62edff" />
                      </linearGradient>
                      <pattern id="crest-points" width="3.4" height="3.9" patternUnits="userSpaceOnUse">
                        <path
                          d="M.3 .2h.01M1.1 1h.01M2.4 .6h.01M.6 1.3h.01M3 1.8h.01M1.8 2.1h.01M2.6 2.9h.01M.2 3.4h.01M1.6 3.2h.01"
                          stroke="#d3edff" stroke-width=".16" stroke-linecap="round"
                        />
                      </pattern>
                      <path id="crest" :d="contourPath" />
                    </defs>
                    <g
                      v-for="level in crests"
                      :key="level"
                      class="contour"
                      :transform="'matrix(10.2 .96 -3.5 5.9 305 ' + (292 - elevation(level)) + ')'"
                      stroke="url(#crest-ink)"
                      stroke-linecap="round"
                    >
                      <g :transform="'scale(' + level + ')'" fill="none">
                        <use href="#crest" :stroke-width="1 / level" stroke-dasharray=".01 .38" opacity=".1" />
                        <use
                          href="#crest"
                          :stroke-width="0.24 / level"
                          :stroke-dasharray="'.01 ' + 0.28 / level"
                          :fill="level === 1 || level === 0.54 ? 'url(#crest-points)' : 'none'"
                        />
                      </g>
                    </g>
                    <path
                      class="flat-leads"
                      display="none"
                      d="M12 126H128C192 126 204 227 267 227M12 247H118C167 247 170 316 210 316M439 263H604M481 277H604"
                      fill="none"
                      stroke="#b7daff"
                      stroke-width="1.8"
                      stroke-dasharray="1 4"
                      stroke-linecap="round"
                      opacity=".68"
                    />
                  </svg>
                  <img
                    :src="withBase('/local-trace.png')"
                    loading="lazy"
                    class="relief"
                    width="760"
                    height="450"
                    alt=""
                  />
                  <canvas width="1520" height="900" class="relief terrain-dots" aria-hidden="true"></canvas>
                  <div class="map-tools" v-if="hydrated">
                    <button
                      type="button"
                      class="replay"
                      title="Replay map rise"
                      aria-label="Replay map rise"
                      @click="replay"
                    >
                      <svg viewBox="0 0 20 20" aria-hidden="true"><path d="M3 8a7 7 0 1 1 1 6M3 3v5h5" /></svg>
                    </button>
                    <button
                      class="motion"
                      type="button"
                      :title="paused ? 'Resume motion' : 'Pause motion'"
                      :aria-label="paused ? 'Resume motion' : 'Pause motion'"
                      @click="paused = !paused"
                    >
                      <svg viewBox="0 0 20 20" aria-hidden="true">
                        <path d="M7 5V15 M13 5V15" />
                        <path d="M6 4L16 10 6 16Z" />
                      </svg>
                    </button>
                  </div>
                  <svg
                    aria-hidden="true"
                    class="wires"
                    preserveAspectRatio="none"
                    viewBox="0 0 760 450"
                    fill="none"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  >
                    <defs>
                      <linearGradient id="level-0">
                        <stop offset="0" stop-color="#8cdbff" stop-opacity="0.43" />
                        <stop offset="0.33" stop-color="#8cdbff" stop-opacity="0.85" />
                        <stop offset="0.62" stop-color="#daefff" stop-opacity="1" />
                        <stop offset="1" stop-color="#8cdbff" stop-opacity="0" />
                      </linearGradient>
                      <linearGradient id="level-1">
                        <stop offset="0" stop-color="#c0b6ff" stop-opacity="0.43" />
                        <stop offset="0.33" stop-color="#c0b6ff" stop-opacity="0.85" />
                        <stop offset="0.62" stop-color="#daefff" stop-opacity="1" />
                        <stop offset="1" stop-color="#c0b6ff" stop-opacity="0" />
                      </linearGradient>
                      <linearGradient id="level-2">
                        <stop offset="0" stop-color="#ffa8b0" stop-opacity="0" />
                        <stop offset="0.36" stop-color="#ffa8b0" stop-opacity="0.97" />
                        <stop offset="1" stop-color="#ffa8b0" stop-opacity="1" />
                      </linearGradient>
                      <linearGradient id="level-3">
                        <stop offset="0" stop-color="#bbcfff" stop-opacity="0" />
                        <stop offset="0.36" stop-color="#bbcfff" stop-opacity="0.97" />
                        <stop offset="1" stop-color="#bbcfff" stop-opacity="1" />
                      </linearGradient>
                      <linearGradient id="level-4">
                        <stop offset="0" stop-color="#8aeace" stop-opacity="0" />
                        <stop offset="0.36" stop-color="#8aeace" stop-opacity="0.97" />
                        <stop offset="1" stop-color="#8aeace" stop-opacity="1" />
                      </linearGradient>
                      <linearGradient id="level-5">
                        <stop offset="0" stop-color="#8aeace" stop-opacity="0" />
                        <stop offset="0.36" stop-color="#8aeace" stop-opacity="0.97" />
                        <stop offset="1" stop-color="#8aeace" stop-opacity="1" />
                      </linearGradient>
                    </defs>
                    <g class="edit-arc">
                      <g class="streak arc-0">
                        <path
                          id="ridge-0"
                          d="M247.81,178.54C259.91,178.47 274.39,177.28 285.55,179 306.4,182.13 327.88,192.06 347.84,185.45"
                          class="thread"
                          stroke="url(#level-0)"
                          pathLength="100"
                        />
                        <use
                          href="#ridge-0"
                          stroke="url(#level-0)"
                          stroke-width="4.45"
                          stroke-dasharray=".01 1.82"
                          opacity=".13"
                        />
                      </g>
                      <path class="in source-lead" d="M12 126H144C188 126 201 179 248 179" stroke="#9cdcff" />
                      <g transform="translate(248 179)">
                        <circle r="10.4" fill="#e3faff" opacity=".07" />
                        <circle r="6.0125" fill="#e3faff" opacity=".16" />
                        <circle r="3.25" fill="#e3faff" />
                      </g>
                    </g>
                    <g class="run-arc">
                      <g class="streak arc-1">
                        <path
                          id="ridge-1"
                          d="M205.38,263.09C226.46,262.97 251.68,260.89 271.13,263.9 307.45,269.33 344.86,286.65 379.62,275.12"
                          class="thread"
                          stroke="url(#level-1)"
                          pathLength="100"
                        />
                        <use
                          href="#ridge-1"
                          stroke="url(#level-1)"
                          stroke-width="4.45"
                          stroke-dasharray=".01 1.82"
                          opacity=".13"
                        />
                      </g>
                      <path class="in run-lead" d="M12 247H119C157 247 166 263 205 263" stroke="#c0b6ff" />
                      <g transform="translate(205 263)">
                        <circle r="10.4" fill="#e2d8ff" opacity=".07" />
                        <circle r="6.0125" fill="#e2d8ff" opacity=".16" />
                        <circle r="3.25" fill="#e2d8ff" />
                      </g>
                    </g>
                    <g class="result-arc">
                      <g class="pair">
                        <g class="streak arc-2">
                          <path
                            id="ridge-2"
                            d="M162.95,329.9C193.01,329.73 228.97,326.76 256.7,331.05 308.49,338.8 361.84,363.49 411.4,347.05"
                            class="thread"
                            stroke="url(#level-2)"
                            pathLength="100"
                          />
                          <use
                            href="#ridge-2"
                            stroke="url(#level-2)"
                            stroke-width="4.45"
                            stroke-dasharray=".01 1.82"
                            opacity=".13"
                          />
                        </g>
                        <g class="streak arc-3">
                          <path
                            id="ridge-3"
                            d="M120.52,371.57C159.55,371.35 206.27,367.49 242.27,373.06 309.53,383.13 378.82,415.19 443.18,393.84"
                            class="thread"
                            stroke="url(#level-3)"
                            pathLength="100"
                          />
                          <use
                            href="#ridge-3"
                            stroke="url(#level-3)"
                            stroke-width="4.45"
                            stroke-dasharray=".01 1.82"
                            opacity=".13"
                          />
                        </g>
                        <path d="M411 347C488 332 495 263 556 263H564" class="thread expected-end" stroke="#ffa0ac" />
                        <path d="M443 394C517 368 508 277 562 277H564" class="thread actual-end" stroke="#92deff" />
                        <path class="operator neq" d="M573 263H604 M573 277H604 M578 287L598 253" stroke="#ffa1ae" />
                      </g>
                      <g class="same">
                        <g class="streak arc-4">
                          <path
                            id="ridge-4"
                            d="M162.95,329.9C193.01,329.73 228.97,326.76 256.7,331.05 308.49,338.8 361.84,363.49 411.4,347.05"
                            class="thread"
                            stroke="url(#level-4)"
                            pathLength="100"
                          />
                          <use
                            href="#ridge-4"
                            stroke="url(#level-4)"
                            stroke-width="4.45"
                            stroke-dasharray=".01 1.82"
                            opacity=".13"
                          />
                        </g>
                        <g class="streak arc-5">
                          <path
                            id="ridge-5"
                            d="M120.52,371.57C159.55,371.35 206.27,367.49 242.27,373.06 309.53,383.13 378.82,415.19 443.18,393.84"
                            class="thread"
                            stroke="url(#level-5)"
                            pathLength="100"
                          />
                          <use
                            href="#ridge-5"
                            stroke="url(#level-5)"
                            stroke-width="4.45"
                            stroke-dasharray=".01 1.82"
                            opacity=".13"
                          />
                        </g>
                        <path d="M411 347C488 332 495 263 556 263H564" class="thread match-end" stroke="#94eecd" />
                        <path d="M443 394C517 368 508 277 562 277H564" class="thread join-end" stroke="#94eecd" />
                        <path class="operator eq" d="M573 263H604 M573 277H604" stroke="#89e6c4" />
                      </g>
                      <g class="other">
                        <path
                          class="other-end"
                          d="M443 394C519 368 505 270 550 270H594"
                          stroke="#94eecd"
                          stroke-width="1.9"
                        />
                        <g transform="translate(594 270)">
                          <circle r="12.16" fill="#9dfcdc" opacity=".07" />
                          <circle r="7.03" fill="#9dfcdc" opacity=".16" />
                          <circle r="3.8" fill="#9dfcdc" />
                        </g>
                      </g>
                      <g class="wait">
                        <path
                          class="hold-end"
                          d="M443 394C519 368 505 270 550 270H594"
                          stroke="#bccbea"
                          stroke-width="1.75"
                          stroke-dasharray="1 5"
                        />
                        <g transform="translate(594 270)">
                          <circle r="12.16" fill="#b7c9ef" opacity=".07" />
                          <circle r="7.03" fill="#b7c9ef" opacity=".16" />
                          <circle r="3.8" fill="#b7c9ef" />
                        </g>
                      </g>
                    </g>
                  </svg>
                  <button
                    v-for="(label, k) in layerLabels"
                    :key="k"
                    type="button"
                    :id="'ridge-button-' + k"
                    :aria-controls="layerTargets[k]"
                    aria-describedby="trace-explanation"
                    class="layer"
                    :class="'layer-' + k"
                    :aria-label="label"
                    :aria-pressed="pinned === k"
                    :disabled="!hydrated"
                    @pointerenter="hoverLayer($event, k)"
                    @pointerleave="exitLayer"
                    @focus="onFocus($event, k)"
                    @blur="focused = null"
                    @click="pin(k, $event)"
                  ></button>
                  <label
                    for="ridge-button-0"
                    class="call start"
                    @pointerenter="hoverLayer($event, 0)"
                    @pointerleave="exitLayer"
                  >
                    <template v-if="scenario === 'tests'"
                      ><span class="unit">Actual</span><b>New <small>L5</small></b></template
                    >
                    <template v-else
                      ><span class="unit">{{ scenario === 'debug' ? 'Insert · L4' : 'Source · L3' }}</span
                      ><b>{{ scenario === 'debug' ? 'New' : state.fixed ? 'status' : 'stats' }}</b></template
                    >
                  </label>
                  <label
                    for="ridge-button-1"
                    class="call run"
                    @pointerenter="hoverLayer($event, 1)"
                    @pointerleave="exitLayer"
                  >
                    <template v-if="scenario === 'tests'"
                      ><span class="unit">Expected</span
                      ><b>{{ expected }} <small>L7</small></b></template
                    >
                    <template v-else
                      ><span class="unit">Local run</span
                      ><b>{{ scenario === 'debug' ? 'glade dap' : 'glade check' }}</b></template
                    >
                  </label>
                  <label
                    for="ridge-button-2"
                    class="call verdict"
                    @pointerenter="hoverLayer($event, 2)"
                    @pointerleave="exitLayer"
                  >
                    <span v-if="scenario === 'tests'" class="cmd">glade test</span>
                    <span
                      class="finding"
                      :class="{ lost: output.kind === 'failure', won: output.kind === 'success' }"
                      >{{ traceLabel }}</span
                    >
                    <span v-if="scenario === 'tests' && traceState === 'fail'" class="cmd">Actual New</span>
                  </label>
                  <label
                    for="ridge-button-2"
                    v-if="scenario !== 'tests'"
                    class="call single"
                    @pointerenter="hoverLayer($event, 2)"
                    @pointerleave="exitLayer"
                  >
                    <template v-if="traceState === 'pending' || traceState === 'busy'"
                      ><span class="unit">Result</span><b>{{ busy ? 'Running' : 'Pending' }}</b></template
                    >
                    <template v-else-if="scenario === 'debug'"
                      ><span class="unit">Debug</span><b>{{ state.debugCompleted ? 'Done' : 'Line 4' }}</b></template
                    >
                    <template v-else
                      ><span class="unit">{{ state.fixed ? 'Source' : 'Unknown' }}</span><b>{{ state.fixed ? 'Clean' : 'stats' }}</b></template
                    >
                  </label>
                </div>
                <figcaption class="meaning" id="trace-explanation">
                  <template v-if="scenario === 'tests'"
                    >CaseServiceTest.savesCaseStatus. Case status New. Expected {{ expected }}.
                    {{ demoOutcome }}.</template
                  >
                  <template v-else>CaseService.cls. {{ traceLabel }}.</template>
                </figcaption>
                <div class="barrier">
                  <span class="portal" aria-hidden="true"></span
                  ><a class="gate-link" :href="withBase('/guide/support-map#project-fit')"
                    ><strong>Salesforce validation</strong> ↗</a
                  ><span class="gate-detail">Separate check</span><span class="unit statusnote">Not run</span>
                </div>
              </figure>
            </div>
          </div>
          <div class="terminal" id="hero-demo">
            <div class="track-head">
              <div class="demo-tabs" @keydown="tabKey($event)" role="tablist" aria-label="Developer tools preview">
                <button
                  class="demo-tab"
                  id="demo-tab-tests"
                  role="tab"
                  :aria-selected="scenario === 'tests'"
                  aria-controls="demo-panel"
                  :tabindex="scenario === 'tests' ? 0 : -1"
                  data-demo="tests"
                  :disabled="!hydrated"
                  @click="selectScenario('tests')"
                >
                  <svg class="icon" aria-hidden="true"><use href="#i-check-circle" /></svg> Run tests
                </button>
                <button
                  class="demo-tab"
                  id="demo-tab-debug"
                  role="tab"
                  :aria-selected="scenario === 'debug'"
                  aria-controls="demo-panel"
                  :tabindex="scenario === 'debug' ? 0 : -1"
                  data-demo="debug"
                  :disabled="!hydrated"
                  @click="selectScenario('debug')"
                >
                  <svg class="icon" aria-hidden="true"><use href="#i-bug" /></svg> Debug Apex
                </button>
                <button
                  class="demo-tab"
                  id="demo-tab-check"
                  role="tab"
                  :aria-selected="scenario === 'check'"
                  aria-controls="demo-panel"
                  :tabindex="scenario === 'check' ? 0 : -1"
                  data-demo="check"
                  :disabled="!hydrated"
                  @click="selectScenario('check')"
                >
                  <svg class="icon" aria-hidden="true"><use href="#i-code" /></svg> Check source
                </button>
              </div>
              <span class="sim" title="Scripted website preview · simulated output. No Apex runs here."
                >Simulated preview<span class="sr-only">. No Apex runs here.</span></span
              >
              <div class="actionline">
                <span v-if="scenario === 'debug'" class="debug-position">
                  {{ busy ? 'Resuming…' : state.debugCompleted ? 'Finished' : 'Paused · L4' }}
                </span>
                <button
                  v-else
                  id="demo-change"
                  @pointerenter="hoverLayer($event, scenario === 'tests' ? 1 : 0)"
                  @pointerleave="exitLayer"
                  class="demo-change"
                  :disabled="!hydrated || busy"
                  @click="edit"
                >
                  <svg class="icon" aria-hidden="true" viewBox="0 0 24 24">
                    <path
                      d="m15.8 4.5 3.7 3.7M4 20l4.5-.8L21 6.7Q22.4 5.2 20.9 3.7L20.3 3.1Q18.8 1.6 17.3 3L4.8 15.5Z"
                    /></svg
                  >{{ editLabel }}</button
                ><button
                  class="run-button"
                  id="run-demo"
                  @pointerenter="hoverLayer($event, 2)"
                  @pointerleave="exitLayer"
                  :disabled="!hydrated"
                  :aria-disabled="busy"
                  :aria-label="`${runLabel} — simulated ${scenario} preview`"
                  @click="run"
                >
                  <svg class="icon" aria-hidden="true"><use href="#i-play" /></svg
                  ><span>{{ busy ? 'Running…' : runLabel }}</span>
                </button>
              </div>
            </div>
            <div
              id="demo-panel"
              role="tabpanel"
              :aria-labelledby="'demo-tab-' + scenario"
              :aria-busy="busy"
              tabindex="0"
            >
              <div class="excerpt" :class="{ unfolded: expanded }" :data-scenario="scenario">
                <div class="file-row">
                  <svg class="icon" aria-hidden="true"><use href="#i-file" /></svg
                  ><span id="demo-filename">{{
                    scenario === 'tests' ? 'CaseServiceTest.cls' : 'CaseService.cls'
                  }}</span
                  ><button
                    class="viewSource"
                    :disabled="!hydrated"
                    :aria-expanded="expanded"
                    aria-controls="demo-code"
                    @click="expanded = !expanded"
                  >
                    {{ expanded ? 'Excerpt −' : 'Full code +' }}
                  </button>
                </div>
                <div class="code-pane" id="demo-code" aria-label="Illustrative Apex source" tabindex="0">
                  <div
                    v-for="(line, index) in code"
                    :key="index"
                    class="code-line"
                    :id="'sample-line-' + (index + 1)"
                    :tabindex="sourceLayer(index) !== null ? -1 : undefined"
                    :data-ridge="sourceLayer(index)"
                    @pointerenter="hoverLine($event, index)"
                    @pointerleave="exitLayer"
                    :class="lineClass(index)"
                  >
                    <span class="line-no" aria-hidden="true">{{ index + 1 }}</span
                    ><span class="line-code"
                      ><span v-for="(token, i) in tokenize(line)" :key="i" :class="token.kind">{{
                        token.text
                      }}</span></span
                    >
                  </div>
                </div>
              </div>
              <div class="evidence" id="trace-result" tabindex="-1">
                <div @pointerenter="hoverLayer($event, scenario === 'tests' ? 2 : 1)" @pointerleave="exitLayer">
                  <p class="console-command">
                    <span class="prompt">$</span><span id="demo-command" tabindex="-1">{{ commands[scenario] }}</span>
                  </p>
                </div>
                <div @pointerenter="hoverLayer($event, 2)" @pointerleave="exitLayer">
                  <div class="console-output" id="demo-output" tabindex="-1" aria-live="polite" aria-atomic="true">
                    <div class="output-line" :class="output.kind">
                      <svg class="icon" aria-hidden="true">
                        <use
                          :href="`#i-${output.kind === 'success' ? 'check-circle' : output.kind === 'failure' ? 'close' : output.kind === 'warning' ? 'pause' : 'code'}`"
                        /></svg
                      ><span>{{ output.message }}</span
                      ><span v-if="output.pill" class="result-pill">{{ output.pill }}</span>
                    </div>
                    <div v-if="output.note" class="output-note">{{ output.note }}</div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
      <nav class="container shortcuts" id="features" aria-label="Test workflows">
        <a :href="withBase('/guide/workflows/apex-tests')"
          ><svg class="icon" aria-hidden="true"><use href="#i-check-circle" /></svg>Run one test<svg
            class="icon"
            aria-hidden="true"
          >
            <use href="#i-arrow-up" /></svg
        ></a>
        <a :href="withBase('/guide/affected-tests')"
          ><svg class="icon" aria-hidden="true"><use href="#i-branch" /></svg>Run affected tests<svg
            class="icon"
            aria-hidden="true"
          >
            <use href="#i-arrow-up" /></svg
        ></a>
        <a :href="withBase('/guide/local-testing#watch-mode')"
          ><svg class="icon" aria-hidden="true"><use href="#i-code" /></svg>Watch for edits<svg
            class="icon"
            aria-hidden="true"
          >
            <use href="#i-arrow-up" /></svg
        ></a>
      </nav>
      <section class="section container" id="workflow" tabindex="-1" aria-labelledby="workflow-title">
        <div class="workflow-layout">
          <div class="workflow-copy">
            <p class="unit kicker">Developer tools</p>
            <h2 class="section-title" id="workflow-title">
              {{
                tool === 'terminal'
                  ? 'Run from the CLI.'
                  : tool === 'agent'
                    ? 'Give your agent a test.'
                    : 'Step through Apex.'
              }}
            </h2>
            <p class="section-description">
              {{
                tool === 'terminal'
                  ? 'Check your Salesforce DX project and run the same test from the terminal.'
                  : tool === 'agent'
                    ? 'Use the CLI’s JSON output to give your agent a precise failure to work with.'
                    : 'Set a breakpoint, inspect the case and step through the insert in VS Code.'
              }}
            </p>
            <a
              class="text-link"
              :href="
                withBase(
                  tool === 'terminal'
                    ? '/reference/cli'
                    : tool === 'agent'
                      ? '/guide/ai-assisted-apex'
                      : '/guide/workflows/debug-apex'
                )
              "
              >{{
                tool === 'terminal'
                  ? 'Open CLI reference'
                  : tool === 'agent'
                    ? 'Set up an agent workflow'
                    : 'Debug in VS Code'
              }}
              <span aria-hidden="true">→</span></a
            >
          </div>
          <div class="workbench-wrap">
            <div
              class="tool-tabs"
              @keydown="tabKey($event)"
              role="tablist"
              aria-label="Explore Glade with your tools"
            >
              <button
                class="tool-tab"
                role="tab"
                id="tool-vscode"
                :aria-selected="tool === 'vscode'"
                aria-controls="panel-vscode"
                :tabindex="tool === 'vscode' ? 0 : -1"
                data-tool="vscode"
                :disabled="!hydrated"
                @click="tool = 'vscode'"
              >
                <svg class="icon" aria-hidden="true"><use href="#i-editor" /></svg> VS Code
              </button>
              <button
                class="tool-tab"
                role="tab"
                id="tool-terminal"
                :aria-selected="tool === 'terminal'"
                aria-controls="panel-terminal"
                :tabindex="tool === 'terminal' ? 0 : -1"
                data-tool="terminal"
                :disabled="!hydrated"
                @click="tool = 'terminal'"
              >
                <svg class="icon" aria-hidden="true"><use href="#i-code" /></svg> Terminal
              </button>
              <button
                class="tool-tab"
                role="tab"
                id="tool-agent"
                :aria-selected="tool === 'agent'"
                aria-controls="panel-agent"
                :tabindex="tool === 'agent' ? 0 : -1"
                data-tool="agent"
                :disabled="!hydrated"
                @click="tool = 'agent'"
              >
                <svg class="icon" aria-hidden="true"><use href="#i-spark" /></svg> AI workflow
              </button>
            </div>
            <div class="workbench">
              <div
                class="tool-panel"
                id="panel-vscode"
                role="tabpanel"
                aria-labelledby="tool-vscode"
                tabindex="0"
                :hidden="tool !== 'vscode'"
              >
                <div class="workbench-head">case-status · Visual Studio Code</div>
                <div class="workbench-body">
                  <div class="workbench-sidebar">
                    <p class="sidebar-label">Explorer</p>
                    <div class="sidebar-row">
                      <svg class="icon" aria-hidden="true"><use href="#i-folder" /></svg> force-app
                    </div>
                    <div class="sidebar-row indented">⌄ main / default</div>
                    <div class="sidebar-row indented">⌄ classes</div>
                    <div class="sidebar-row selected active-file">
                      <svg class="icon" aria-hidden="true"><use href="#i-file" /></svg> CaseService
                    </div>
                    <div class="sidebar-row">
                      <svg class="icon" aria-hidden="true"><use href="#i-file" /></svg> CaseServiceTest
                    </div>
                    <div class="sidebar-row">
                      <svg class="icon" aria-hidden="true"><use href="#i-sliders" /></svg> glade.yml
                    </div>
                  </div>
                  <div class="workbench-content">
                    <div class="workbench-file">
                      <svg class="icon" aria-hidden="true"><use href="#i-file" /></svg> CaseService.cls
                    </div>
                    <div class="debug-code" role="region" aria-label="Illustrative debug source" tabindex="0">
                      <div
                        v-for="(line, index) in caseService"
                        :key="index"
                        class="code-line"
                        :class="{ 'breakpoint-row': index === 3 }"
                      >
                        <span class="line-no" aria-hidden="true"
                          ><span v-if="index === 3" class="breakpoint-dot"></span>{{ index + 1 }}</span
                        ><span class="line-code"
                          ><span v-for="(token, i) in tokenize(line)" :key="i" :class="token.kind">{{
                            token.text
                          }}</span></span
                        >
                      </div>
                    </div>
                    <div class="inspector">
                      <div class="inspector-head">
                        <svg class="icon" aria-hidden="true"><use href="#i-pause" /></svg> Paused at breakpoint · line
                        4
                      </div>
                      <div class="variable">ticket.Status <span>"New"</span></div>
                    </div>
                  </div>
                </div>
                <div class="workbench-foot">
                  <span
                    ><svg class="icon" aria-hidden="true"><use href="#i-branch" /></svg> main</span
                  ><span
                    ><svg class="icon" aria-hidden="true"><use href="#i-breakpoint" /></svg> Glade · local debug</span
                  >
                </div>
              </div>
              <div
                class="tool-panel"
                id="panel-terminal"
                role="tabpanel"
                aria-labelledby="tool-terminal"
                tabindex="0"
                :hidden="tool !== 'terminal'"
              >
                <div class="workbench-head">case-status · Terminal</div>
                <div class="terminal-body">
                  <p class="term-line"><span class="term-prompt">$</span>glade doctor --project .</p>
                  <p class="term-success">✓ Parser ok (tree-sitter)</p>
                  <p class="term-line"><span class="term-prompt">$</span>glade check --project .</p>
                  <p class="term-success">✓ No diagnostics found</p>
                  <p class="term-line"><span class="term-prompt">$</span>{{ commands.tests }}</p>
                  <p class="method-id">CaseServiceTest.savesCaseStatus</p>
                  <p
                    :class="
                      demoOutcome === '1 failed'
                        ? 'stop-msg'
                        : demoOutcome === '1 passed'
                          ? 'term-success'
                          : 'method-id'
                    "
                  >
                    {{
                      demoOutcome === '1 failed'
                        ? '1 failed · Expected Closed, actual New'
                        : demoOutcome === '1 passed'
                          ? '1 selected, 1 passed, 0 failed'
                          : demoOutcome === 'Pending'
                            ? 'Pending · Run the example above.'
                            : 'Running…'
                    }}
                  </p>
                </div>
                <div class="workbench-foot">
                  <span
                    ><svg class="icon" aria-hidden="true"><use href="#i-branch" /></svg> main</span
                  ><span
                    ><svg class="icon" aria-hidden="true"><use href="#i-monitor" /></svg> Local project</span
                  >
                </div>
              </div>
              <div
                class="tool-panel"
                id="panel-agent"
                role="tabpanel"
                aria-labelledby="tool-agent"
                tabindex="0"
                :hidden="tool !== 'agent'"
              >
                <div class="workbench-head">An agent workflow using the Glade CLI</div>
                <div class="agent-body">
                  <div class="agent-instruction">
                    “Run the failing method. Report the smallest fix and the rerun result.”
                  </div>
                  <div class="agent-step">
                    <svg class="icon" aria-hidden="true"><use href="#i-check-circle" /></svg>
                    <div>
                      <strong>Select the failing method</strong>
                      <p>CaseServiceTest.savesCaseStatus</p>
                    </div>
                  </div>
                  <div class="agent-step">
                    <svg class="icon" aria-hidden="true"><use href="#i-check-circle" /></svg>
                    <div>
                      <strong>Proposed assertion</strong>
                      <p>Assert.areEqual('New', ticket.Status);</p>
                    </div>
                  </div>
                  <div class="agent-step">
                    <svg class="icon" aria-hidden="true"><use href="#i-check-circle" /></svg>
                    <div>
                      <strong>Verify locally</strong>
                      <p>{{ commands.tests }} --json</p>
                    </div>
                  </div>
                </div>
                <div class="workbench-foot">
                  <span>Bring your own agent</span><span>Glade provides the local feedback</span>
                </div>
              </div>
            </div>
            <p class="workbench-note">
              Simulated preview
              <a class="text-link" :href="withBase('/guide/workflows')"
                >All workflows<svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg
              ></a>
            </p>
          </div>
        </div>
      </section>
      <section class="records" id="extend" aria-labelledby="extend-title">
        <div class="receipt container">
          <div class="workflow-copy">
            <p class="unit kicker">Continuous integration</p>
            <h2 class="section-title" id="extend-title">
              One run.<br />
              Two reports.
            </h2>
            <p class="section-description">
              Run Apex tests in CI without org credentials. Keep JSON and JUnit reports even when a test fails.
            </p>
            <a class="text-link" :href="withBase('/guide/ci-artifacts#run-the-sample-in-ci')"
              >Set up CI <span aria-hidden="true">→</span></a
            >
          </div>
          <figure class="proof" aria-label="An example failure from the case status test with its two reports">
            <div class="report-frame">
              <div class="report-top">
                <a class="run-mark" :href="withBase('/guide/workflows/ci#case-reports')"
                  ><svg class="icon" aria-hidden="true"><use href="#i-branch" /></svg> Saved failing run ↗</a
                ><span class="unit">exit 100</span>
              </div>
              <div class="run-result">
                <svg class="icon" aria-hidden="true"><use href="#i-close" /></svg
                ><span>CaseServiceTest.<wbr />savesCaseStatus</span>
              </div>
              <div class="mismatch">
                <span>Expected <strong>Closed</strong></span
                ><span>Actual <strong>New</strong></span>
              </div>
            </div>
            <svg class="connect" aria-hidden="true" viewBox="0 0 500 92" preserveAspectRatio="none">
              <defs>
                <linearGradient id="wire" x1="0" x2="0" y1="0" y2="1">
                  <stop stop-color="#ff9cb5" />
                  <stop offset="1" stop-color="#8cbcff" />
                </linearGradient>
              </defs>
              <path d="M250 0V12C250 59 119 28 119 83V92M250 12C250 59 381 28 381 83V92" stroke="url(#wire)" />
              <path
                d="M239 0V10C239 50 110 20 110 83V92M261 0V10C261 50 390 20 390 83V92"
                stroke="#bad3ff"
                opacity=".24"
                stroke-dasharray="1 4"
              />
            </svg>
            <div class="artifacts">
              <a download :href="withBase('/reports/glade-test.json')"
                ><svg class="icon" aria-hidden="true"><use href="#i-braces" /></svg>glade-test.json<svg
                  class="icon"
                  aria-hidden="true"
                >
                  <use href="#i-download" /></svg
              ></a>
              <a download :href="withBase('/reports/glade-junit.xml')"
                ><svg class="icon" aria-hidden="true"><use href="#i-code" /></svg>glade-junit.xml<svg
                  class="icon"
                  aria-hidden="true"
                >
                  <use href="#i-download" /></svg
              ></a>
            </div>
          </figure>
        </div>
      </section>
      <section class="container fit" id="boundaries" aria-labelledby="compat-title">
        <div class="workflow-copy">
          <p class="unit kicker">Support Map</p>
          <h2 class="section-title" id="compat-title">What runs locally?</h2>
          <p class="section-description">Look up an Apex API before you depend on it.</p>
          <a class="text-link" :href="withBase('/guide/support-map')"
            >Explore the Support Map <span aria-hidden="true">→</span></a
          >
        </div>
        <div class="support-handoff">
          <form
            :action="withBase('/guide/support-map#support-explorer-heading')"
            role="search"
            @submit.prevent="findSupport"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="10.5" cy="10.5" r="6.8" />
              <path d="m16 16 5 5" />
            </svg>
            <input
              type="search"
              name="q"
              placeholder="Search Apex APIs"
              v-model="supportSearch"
              aria-label="Search the Support Map"
              autocomplete="off"
            />
            <button type="submit" aria-label="Search">
              <svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg>
            </button>
          </form>
          <div class="examples">
            <a
              v-for="name in ['Assert.areEqual', 'Database.insert', 'Answers.findSimilar']"
              :key="name"
              :href="withBase('/guide/support-map?q=' + name + '#support-explorer-heading')"
              >{{ name }}</a
            >
          </div>
          <div class="barrier">
            <span class="portal" aria-hidden="true"></span
            ><a class="gate-link" :href="withBase('/guide/support-map#project-fit')">Salesforce validation ↗</a
            ><span class="gate-detail">Deployment and org tests</span>
          </div>
        </div>
      </section>

      <section class="get-started" id="get-started" tabindex="-1" aria-labelledby="start-title">
        <div class="container">
          <p class="eyebrow">Install Glade</p>
          <h2 id="start-title">Run it on your machine.</h2>
          <p>macOS and Linux · Install with <code>curl</code> and Python 3. <a :href="withBase('/guide/installation#require-release-attestations')">Require attestations</a> with <code>gh</code>.</p>
          <div class="install-box" id="install-cmd">
            <code
              ><span class="install-prompt" aria-hidden="true">$</span
              ><span id="install-command" ref="installCommand">{{ INSTALL_COMMAND }}</span></code
            ><button
              class="copy-button"
              id="copy-install"
              :disabled="!hydrated"
              :aria-label="copied ? 'Install command copied' : 'Copy Glade install command'"
              @click="copyInstall"
            >
              <svg class="icon" aria-hidden="true"><use :href="copied ? '#i-check-circle' : '#i-copy'" /></svg
              ><span class="copy-label">{{ copied ? 'Copied' : 'Copy' }}</span>
            </button>
          </div>
          <div class="finish-links">
            <a class="button button-primary" :href="withBase('/guide/quickstart#_1-install-and-verify')"
              >Verify and run a test <span aria-hidden="true">→</span></a
            ><a class="project" :href="withBase('/case-status.zip')" download>Download sample ZIP ↓</a>
          </div>
          <div class="install-links">
            <a class="text-link" href="https://github.com/glade-sh/glade/blob/main/site/install.sh"
              >Read the installer<svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg></a
            ><a class="text-link" :href="withBase('/guide/security-trust#release-proof')"
              >Verify a download<svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg></a
            ><a class="text-link" :href="withBase('/guide/installation')"
              >Installation options<svg class="icon" aria-hidden="true"><use href="#i-arrow" /></svg
            ></a>
          </div>
        </div>
      </section>
    </main>
    <footer class="site-footer">
      <div class="container">
        <div class="footer-main">
          <div class="footer-brand">
            <a class="brand" href="#top" aria-label="Glade home"
              ><img class="brand-mark" :src="withBase('/logo-mark-topo.svg')" alt="" /><span
                >glade<span class="brand-domain">.sh</span></span
              ></a
            >
            <p class="footer-tagline">Run Apex tests locally before you deploy.</p>
          </div>
          <nav class="footer-links" aria-label="Footer navigation">
            <div class="footer-group">
              <p class="footer-label" id="footer-learn">Learn</p>
              <ul aria-labelledby="footer-learn">
                <li><a :href="withBase('/guide/')">Docs</a></li>
                <li><a :href="withBase('/guide/plugins')">Plugins</a></li>
                <li><a :href="withBase('/guide/support-map')">Support Map</a></li>
                <li><a :href="withBase('/help/')">Help</a></li>
              </ul>
            </div>
            <div class="footer-group">
              <p class="footer-label" id="footer-project">Project</p>
              <ul aria-labelledby="footer-project">
                <li>
                  <a href="https://github.com/glade-sh/glade"
                    ><svg class="icon" aria-hidden="true"><use href="#i-github" /></svg>GitHub</a
                  >
                </li>
                <li><a :href="withBase('/guide/security-trust')">Security</a></li>
                <li><a :href="withBase('/maintainer/')">Contributors</a></li>
                <li><a href="https://github.com/glade-sh/glade/issues/new/choose">Report an issue</a></li>
              </ul>
            </div>
            <div class="footer-group footer-release">
              <p class="footer-label" id="footer-release">Release</p>
              <ul aria-labelledby="footer-release">
                <li>
                  <a
                    class="home-release-version"
                    :href="`https://github.com/glade-sh/glade/releases/tag/${releaseManifest.version}`"
                    :aria-label="`Release ${releaseManifest.version}`"
                    >{{ releaseManifest.version }}</a
                  >
                </li>
                <li><a :href="withBase('/guide/support-map#release-evidence-and-scope')">Release evidence</a></li>
                <li><a href="https://github.com/glade-sh/glade/releases">Releases</a></li>
                <li><a href="https://github.com/glade-sh/glade/blob/main/site/install.sh">Installer source</a></li>
                <li>
                  <a :href="withBase('/guide/security-trust#release-proof')">Checksums, SBOM, and attestations</a>
                </li>
              </ul>
            </div>
          </nav>
        </div>
        <div class="footer-bottom">
          <p>
            Glade is an independent project with no Salesforce affiliation, sponsorship or endorsement. Salesforce and
            Apex are trademarks of Salesforce, Inc. Copyright 2026 Matt Simonis.
          </p>
          <a href="https://github.com/glade-sh/glade/blob/main/LICENSE">Open source · Apache-2.0</a>
        </div>
      </div>
    </footer>
    <div class="toast" :class="{ show: toast }" id="toast" role="status" aria-live="polite">{{ toast }}</div>
    <noscript
      >Enable JavaScript to use the simulated editor previews and copy controls. All documentation links work without
      it.</noscript
    >
  </div>
</template>
