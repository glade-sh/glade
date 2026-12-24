<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { withBase } from 'vitepress'
import releaseManifest from '../../../release-manifest.json'

const menu = [
  { text: 'Get started', link: '/get-started' },
  { text: 'Guides', link: '/guide/' },
  { text: 'What works', link: '/what-works' },
  { text: 'Reference', link: '/reference/' },
  { text: 'Help', link: '/help/' }
]
const repository = 'https://github.com/glade-sh/glade'
const releaseUrl = `${repository}/releases/tag/${releaseManifest.version}`
const jobs = [
  { title: 'Run Apex tests', text: 'All of them, or just what you changed.', link: '/guide/workflows/apex-tests' },
  { title: 'Try anonymous Apex', text: 'Run a snippet from your terminal.', link: '/guide/playground' },
  { title: 'Preview LWC', text: 'Use a component in your browser.', link: '/guide/workflows/lwc-preview' },
  { title: 'Preview Visualforce', text: 'Open a page with its controller running.', link: '/guide/workflows/visualforce-preview' },
  { title: 'Debug in VS Code', text: 'Set a breakpoint and step through a test.', link: '/guide/editor' },
  { title: 'Run tests in CI', text: 'No org credentials needed.', link: '/guide/workflows/ci' }
]
const steps = [
  { title: 'Install Glade', label: 'Copy install command', command: 'curl -fsSL https://glade.sh/install.sh | sh\nexport PATH="$HOME/.local/bin:$PATH"' },
  { title: 'Open your project', label: 'Copy open project command', command: 'cd my-salesforce-project' },
  { title: 'Run a test class', label: 'Copy test command', command: 'glade test --class MyTest' }
]

// The page reads and navigates without JavaScript. Only the copy buttons need
// it, so they appear once it runs.
const canCopy = ref(false)
const announcement = ref('')
const copied = ref(-1)
let reset: ReturnType<typeof setTimeout> | undefined
onMounted(() => { canCopy.value = true })

async function copy(index: number) {
  clearTimeout(reset)
  try {
    await navigator.clipboard.writeText(steps[index].command)
    copied.value = index
    announcement.value = 'Copied'
    reset = setTimeout(() => { copied.value = -1; announcement.value = '' }, 2000)
  } catch {
    copied.value = -1
    announcement.value = 'Could not copy. Select the command and copy it.'
  }
}
</script>

<template>
  <div class="glade-home">
    <a class="skip-link" href="#main">Skip to content</a>
    <header class="home-header">
      <div class="wrap">
        <a class="logo" :href="withBase('/')" aria-label="Glade home">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 52 52" fill="none" aria-hidden="true">
<defs><linearGradient id="home-logo" x1="11" y1="6" x2="33" y2="47" gradientUnits="userSpaceOnUse"><stop stop-color="#78ddea" /><stop offset=".46" stop-color="#829eff" /><stop offset="1" stop-color="#a080ff" /></linearGradient><path id="home-logo-crest" d="M29.8 4.2C36.8 6.9 39.6 16.7 43.6 24.6C47.5 32.3 49.8 39.1 44.9 43.6C40.1 48 31.9 43.9 25.1 43.3C17.8 42.6 8.6 48.6 5.4 42.3C2.3 36.1 8.1 27 11.7 19.3C15.2 11.8 23.2 1.5 29.8 4.2Z" /></defs>
<g stroke="url(#home-logo)" stroke-linejoin="round" stroke-linecap="round"><use href="#home-logo-crest" transform="translate(0.00 0.00) scale(1)" stroke-width="1.55" /><use href="#home-logo-crest" transform="translate(5.98 6.44) scale(0.77)" stroke-width="2.01" /><use href="#home-logo-crest" transform="translate(11.96 12.88) scale(0.54)" stroke-width="2.87" /><use href="#home-logo-crest" transform="translate(17.94 19.32) scale(0.31)" stroke-width="5.00" /></g></svg>
          <span>glade<span class="logo-domain">.sh</span></span>
        </a>
        <nav class="home-nav" aria-label="Main"><a v-for="item in menu" :key="item.text" :href="withBase(item.link)">{{ item.text }}</a><a class="home-github" :href="repository">GitHub</a></nav>
        <details class="home-menu">
          <summary>Menu</summary>
          <nav aria-label="Main"><a v-for="item in menu" :key="item.text" :href="withBase(item.link)">{{ item.text }}</a><a :href="repository">GitHub</a></nav>
        </details>
      </div>
    </header>
    <main id="main" tabindex="-1">
      <section class="hero" aria-labelledby="hero-title">
        <div class="hero-mark" aria-hidden="true">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 52 52" fill="none" aria-hidden="true">
<defs><linearGradient id="home-field" x1="11" y1="6" x2="33" y2="47" gradientUnits="userSpaceOnUse"><stop stop-color="#78ddea" /><stop offset=".46" stop-color="#829eff" /><stop offset="1" stop-color="#a080ff" /></linearGradient><path id="home-field-crest" d="M29.8 4.2C36.8 6.9 39.6 16.7 43.6 24.6C47.5 32.3 49.8 39.1 44.9 43.6C40.1 48 31.9 43.9 25.1 43.3C17.8 42.6 8.6 48.6 5.4 42.3C2.3 36.1 8.1 27 11.7 19.3C15.2 11.8 23.2 1.5 29.8 4.2Z" /></defs>
<g stroke="url(#home-field)" stroke-linejoin="round" stroke-linecap="round"><use href="#home-field-crest" transform="translate(0.00 0.00) scale(1)" stroke-width="0.172" /><use href="#home-field-crest" transform="translate(5.98 6.44) scale(0.77)" stroke-width="0.223" /><use href="#home-field-crest" transform="translate(11.96 12.88) scale(0.54)" stroke-width="0.319" /><use href="#home-field-crest" transform="translate(17.94 19.32) scale(0.31)" stroke-width="0.556" /></g></svg>
        </div>
        <div class="wrap">
          <div>
            <h1 id="hero-title">Run Apex, LWC and Visualforce <em>without an org.</em></h1>
            <p class="sub">Run tests, try anonymous Apex, and preview components and pages on your own computer. <span class="nw">No org login.</span> <span class="nw">No deploy.</span></p>
            <a class="btn" :href="withBase('/get-started')">Get started</a>
            <p class="meta">Free and open source · macOS and Linux<br />Some features still need an org. <a :href="withBase('/what-works')">See which</a></p>
          </div>
          <figure class="term">
            <pre tabindex="0"><span class="prompt">$</span> glade test
1 selected, <span class="pass">1 passed</span>, 0 failed

<span class="prompt">$</span> glade exec "System.debug('Hi');"
<span class="pass">✓</span> Anonymous Apex executed</pre>
            <figcaption>Output from Glade {{ releaseManifest.version }}, shortened.</figcaption>
          </figure>
        </div>
      </section>

      <section aria-labelledby="jobs-title">
        <div class="wrap">
          <h2 id="jobs-title">What you can do</h2>
          <ul class="jobs">
            <li v-for="job in jobs" :key="job.title">
              <a :href="withBase(job.link)"><span><b>{{ job.title }}</b><span class="job-text">{{ job.text }}</span></span><i aria-hidden="true">→</i></a>
            </li>
          </ul>
        </div>
      </section>

      <section id="start" aria-labelledby="start-title">
        <div class="wrap">
          <h2 id="start-title">Start with one test</h2>
          <ol class="steps">
            <li v-for="(step, index) in steps" :key="step.title">
              <h3><span aria-hidden="true">{{ index + 1 }}</span>{{ step.title }}</h3>
              <div class="cmd" :class="{ copied: copied === index }">
                <code>{{ step.command }}</code>
                <button v-if="canCopy" type="button" :aria-label="step.label" @click="copy(index)">
                  <svg v-if="copied === index" aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 4 4L19 6" /></svg>
                  <svg v-else aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><rect x="8" y="8" width="12" height="12" rx="2.5" /><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2" /></svg>
                </button>
              </div>
            </li>
          </ol>
          <p class="note">No setup file needed. No project handy? <a :href="withBase('/get-started#no-project-handy')">Use the sample.</a></p>
          <p class="sr-only" role="status">{{ announcement }}</p>
        </div>
      </section>

      <section id="works" aria-labelledby="works-title">
        <div class="wrap">
          <h2 id="works-title">Will it work with my project?</h2>
          <p>Glade is not a full copy of Salesforce. Run your final tests in an org before you release.</p>
          <dl class="fit">
            <div class="fit-runs"><dt>Runs in Glade</dt><dd>Classes, triggers, SOQL and DML. API 50 to 68 for Apex, LWC and Visualforce.</dd></div>
            <div class="fit-limits"><dt>Runs with limits</dt><dd>LWC and Visualforce previews, permissions, sharing, Flow and managed packages.</dd></div>
            <div class="fit-org"><dt>Needs an org</dt><dd>Salesforce services: live logins, deployment, email delivery.</dd></div>
          </dl>
          <a class="more" :href="withBase('/what-works')">See what works</a>
        </div>
      </section>
    </main>
    <footer class="home-footer">
      <div class="wrap">
        <nav aria-label="Footer">
          <a :href="withBase('/help/')">Help</a>
          <a :href="withBase('/guide/security-trust')">Security</a>
          <a :href="releaseUrl">Releases</a>
          <a :href="`${repository}/issues`">Report a bug</a>
          <a :href="withBase('/maintainer/')">Contribute</a>
        </nav>
        <p><a :href="`${repository}/blob/main/LICENSE`">Apache-2.0</a>. Glade is an independent project, not affiliated with or endorsed by Salesforce. Salesforce and Apex are trademarks of Salesforce, Inc.</p>
      </div>
    </footer>
  </div>
</template>
