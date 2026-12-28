<script setup lang="ts">
import { defineAsyncComponent, onMounted, onUnmounted, ref } from 'vue'
import { withBase } from 'vitepress'
import PictureFallback from './PictureFallback.vue'
import DebugScene from './stage/DebugScene.vue'
import { data } from './home.data'
import { onlyIfNotDrawn, whenNear } from './whenNear'

// Everything under the first screen is whole in the server's HTML, and its script is fetched apart.
// What answers the reader (the preview, the copy buttons) is fetched when it comes near; the rest has
// nothing to do, and is never fetched on a first visit.
const left = new AbortController()
const near = (selector: string, load: () => Promise<any>) => defineAsyncComponent(whenNear(`.glade-home ${selector}`, load, left.signal))
const never = (selector: string, load: () => Promise<any>) => defineAsyncComponent(onlyIfNotDrawn(`.glade-home ${selector}`, load))
const TestJob = never('.test-job', () => import('./sections/TestJob.vue'))
const PreviewJob = near('.preview-job', () => import('./sections/PreviewJob.vue'))
const SnippetJob = never('.snippet-job', () => import('./sections/SnippetJob.vue'))
const WorkflowJob = never('.workflow-job', () => import('./sections/WorkflowJob.vue'))
const StartSection = near('.steps', () => import('./sections/StartSection.vue'))
const ScopeSection = never('.scopes', () => import('./sections/ScopeSection.vue'))
const ClosingSection = near('.closing', () => import('./sections/ClosingSection.vue'))
const HomeFooter = never('.home-footer', () => import('./sections/HomeFooter.vue'))

const menu = [
  { text: 'Guides', link: '/guide/' },
  { text: 'What works', link: '/what-works' },
  { text: 'Reference', link: '/reference/' },
  { text: 'Help', link: '/help/' }
]
const getStarted = { text: 'Get started', link: '/get-started' }
const repository = 'https://github.com/glade-sh/glade'
const announcement = ref('')

// The picture is its own chunk, fetched once the page is usable. The words never wait for it.
const root = ref<HTMLElement>()
let picture: { resized: () => void, stop: () => void } | undefined
// the page owns this listener for as long as it is open, whenever the picture arrives
const resized = () => picture?.resized()
let cancelWait = () => {}

const drawn = (...selectors: string[]) => new Promise<void>(resolve => {
  const all = () => selectors.every(selector => root.value?.querySelector(selector))
  if (all()) return resolve()
  const changes = new MutationObserver(() => { if (all()) { changes.disconnect(); resolve() } })
  changes.observe(root.value!, { childList: true, subtree: true })
  left.signal.addEventListener('abort', () => changes.disconnect())
})

async function loadPicture() {
  try {
    const { startHill } = await import('./hill/picture.js')
    if (left.signal.aborted) return
    // reached by navigation, the sections the picture measures may still be on their way
    await drawn('.close-in', '.scopes', '.home-footer')
    if (!left.signal.aborted) picture = startHill({ root: root.value! })
  } catch (error) {
    console.warn('home page picture did not load', error)
    if (!left.signal.aborted) root.value!.querySelector('.sky')!.classList.add('no-picture')
  }
}
onMounted(() => {
  addEventListener('resize', resized)
  if ('requestIdleCallback' in window) {
    const id = requestIdleCallback(loadPicture, { timeout: 1500 })
    cancelWait = () => cancelIdleCallback(id)
  } else {
    const id = setTimeout(loadPicture, 0)
    cancelWait = () => clearTimeout(id)
  }
})
onUnmounted(() => {
  left.abort()
  cancelWait()
  removeEventListener('resize', resized)
  picture?.stop()
})
</script>

<template>
  <div ref="root" class="glade-home">
    <div class="sky" aria-hidden="true"><PictureFallback /></div>
    <a class="skip-link" href="#main">Skip to content</a>
    <header class="home-header">
      <div class="wrap">
        <a class="logo" :href="withBase('/')" aria-label="Glade home"><img class="lg-dark" :src="withBase('/logo-mark-topo.svg')" alt=""><img class="lg-light" :src="withBase('/logo-mark-topo-light.svg')" alt=""><span>glade<span class="logo-domain">.sh</span></span></a>
        <nav class="home-nav" aria-label="Main"><a v-for="item in menu" :key="item.text" :href="withBase(item.link)">{{ item.text }}</a><a class="home-github" :href="repository">GitHub</a></nav>
        <details class="home-menu">
          <summary>Menu</summary>
          <nav aria-label="Main"><a v-for="item in [getStarted, ...menu]" :key="item.text" :href="withBase(item.link)">{{ item.text }}</a><a :href="repository">GitHub</a></nav>
        </details>
      </div>
    </header>

    <main id="main" tabindex="-1">
      <section class="hero" aria-labelledby="hero-title">
        <div class="wrap">
          <div class="hero-in">
            <h1 id="hero-title"><span class="one"><span class="l1">Run Apex, LWC</span> <span class="l2">and Visualforce</span></span> <span class="grad">without an org.</span></h1>
            <p class="lede">Run tests, try anonymous Apex, and preview components and pages on your own computer. <span class="nw">No org login.</span> <span class="nw">No deploy.</span></p>
            <div class="cta">
              <a class="btn" :href="withBase('/get-started')">Get started</a>
              <a class="see" :href="withBase('/what-works')">See what works <span aria-hidden="true">→</span></a>
            </div>
          </div>
        </div>
      </section>

      <section class="stage" aria-labelledby="jobs-title">
        <div class="wrap">
          <h2 id="jobs-title" class="for-readers">What you can do</h2>
          <div class="winbox"><DebugScene :lines="data.service" :test-name="data.testName" :passed="data.passed" /></div>
          <p class="under"><span>Set a breakpoint and step through a test.</span> <a :href="withBase('/guide/editor')">Debug in VS Code</a></p>
        </div>
      </section>

      <TestJob />
      <PreviewJob />
      <SnippetJob />
      <WorkflowJob />

      <div class="night">
        <StartSection @said="announcement = $event" />

        <ScopeSection />
      </div>

      <ClosingSection @said="announcement = $event" />
    </main>

    <HomeFooter />
    <p class="home-live" role="status">{{ announcement }}</p>
  </div>
</template>
