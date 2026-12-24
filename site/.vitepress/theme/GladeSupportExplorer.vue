<script setup lang="ts">
import { withBase } from 'vitepress'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { editorSupportCatalog } from './generated/editorSupport'

const query = ref('')
const status = ref('all')
const page = ref(1)
const resultList = ref<HTMLElement | null>(null)
const pageSize = 25
const statuses = ['all', 'supported', 'partial', 'stub', 'unsupported', 'unknown']
const entries = editorSupportCatalog.rows
const sourceUrl = `https://github.com/glade-sh/glade/blob/main/${editorSupportCatalog.generatedFrom}`
const isConnectApiQuery = computed(() => /^connectapi(?:[.\s]|$)/i.test(query.value.trim()))
const hasFilters = computed(() => query.value.trim() !== '' || status.value !== 'all')
const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase()
  return entries.filter((entry) =>
    (status.value === 'all' || entry.status === status.value) &&
    (!needle || `${entry.area}.${entry.api} ${entry.notes}`.toLowerCase().includes(needle))
  )
})
const pageCount = computed(() => Math.max(1, Math.ceil(filtered.value.length / pageSize)))
const shown = computed(() => filtered.value.slice((page.value - 1) * pageSize, page.value * pageSize))
let restoring = false
let mounted = false
function readState() {
  restoring = true
  const params = new URLSearchParams(window.location.search)
  query.value = params.get('q') || ''
  const savedStatus = params.get('status') || 'all'
  status.value = statuses.includes(savedStatus) ? savedStatus : 'all'
  const savedPage = Number(params.get('page'))
  page.value = Math.min(pageCount.value, Math.max(1, Number.isSafeInteger(savedPage) ? savedPage : 1))
  restoring = false
}
function writeState(push = false) {
  if (!mounted || restoring) return
  const url = new URL(window.location.href)
  for (const [key, value] of [['q', query.value.trim()], ['status', status.value === 'all' ? '' : status.value], ['page', page.value === 1 ? '' : String(page.value)]]) {
    if (value) url.searchParams.set(key, value)
    else url.searchParams.delete(key)
  }
  if (url.href !== window.location.href) window.history[push ? 'pushState' : 'replaceState'](window.history.state, '', url)
}
watch([query, status], () => {
  if (restoring) return
  page.value = 1
  writeState()
}, { flush: 'sync' })
async function changePage(value: number) {
  page.value = Math.max(1, Math.min(pageCount.value, value))
  writeState(true)
  await nextTick()
  resultList.value?.focus({ preventScroll: true })
  resultList.value?.scrollIntoView({ block: 'start' })
}
function clearFilters() {
  query.value = ''
  status.value = 'all'
}
onMounted(() => {
  readState()
  mounted = true
  writeState()
  window.addEventListener('popstate', readState)
})
onBeforeUnmount(() => window.removeEventListener('popstate', readState))
function statusClass(value: string) {
  if (value === 'supported') return 'docs-status-supported'
  if (value === 'partial' || value === 'stub') return 'docs-status-partial'
  if (value === 'unsupported') return 'docs-status-unsupported'
  return 'docs-status-unknown'
}
</script>

<template>
  <section class="support-explorer" aria-labelledby="support-explorer-heading">
    <div class="support-explorer-heading">
      <h2 id="support-explorer-heading">Look up an API</h2>

    </div>

    <div class="support-explorer-controls">
      <label>Search<input v-model="query" type="search" placeholder="Try Database.insert or Answers" autocomplete="off"></label>
      <label>Status<select v-model="status">
        <option value="all">All statuses</option>
        <option value="supported">supported — Runs locally</option>
        <option value="partial">partial — Runs locally with limits</option>
        <option value="stub">stub — Local stand-in</option>
        <option value="unsupported">unsupported — Requires Salesforce</option>
        <option value="unknown">unknown — Not measured</option>
      </select></label>
      <button class="support-explorer-button" type="button" @click="clearFilters">Clear filters</button>
    </div>
    <p class="support-explorer-scope">Notes on selected Apex APIs. They describe what Glade does, and do not promise the same result as Salesforce.</p>
    <p class="support-explorer-result" role="status" aria-live="polite">
      <template v-if="filtered.length">
        <template v-if="hasFilters">{{ filtered.length }} matching note{{ filtered.length === 1 ? '' : 's' }}.</template>
        <!-- The page number shows between the buttons; here it is announced. -->
        <span v-if="pageCount > 1" class="support-explorer-announce"> Page {{ page }} of {{ pageCount }}.</span>
      </template>
      <template v-else-if="isConnectApiQuery">
        No matching notes. Glade has ConnectApi types and selected local test behavior.
        Hosted ConnectApi services require Salesforce. <a :href="withBase('/guide/known-limitations#api-versions-and-hosted-services')">Read the ConnectApi limits</a>.
      </template>
      <template v-else>
        No matching notes. That does not mean it fails. Try your test, then check
        <a :href="withBase('/guide/known-limitations')">Known limits</a>.
      </template>
    </p>
    <ul v-if="shown.length" ref="resultList" class="support-explorer-list" tabindex="-1" aria-label="Capability notes">
      <li v-for="entry in shown" :key="entry.id" :data-status="entry.status">
        <div><code>{{ entry.api }}</code><span :class="['docs-status-chip', statusClass(entry.status)]">{{ editorSupportCatalog.statusLabels[entry.status] }}</span></div>
        <p>{{ entry.notes || 'No behavior detail recorded.' }} <a :href="sourceUrl">Source</a></p>
      </li>
    </ul>
    <nav v-if="pageCount > 1" class="support-explorer-pagination" aria-label="Capability result pages">
      <button class="support-explorer-button" type="button" :disabled="page === 1" @click="changePage(1)">First</button>
      <button class="support-explorer-button" type="button" aria-label="Previous" :disabled="page === 1" @click="changePage(page - 1)">Prev</button>
      <span aria-hidden="true">Page {{ page }} of {{ pageCount }}</span>
      <button class="support-explorer-button" type="button" :disabled="page >= pageCount" @click="changePage(page + 1)">Next</button>
      <button class="support-explorer-button" type="button" :disabled="page >= pageCount" @click="changePage(pageCount)">Last</button>
    </nav>
    <p class="support-explorer-foot">The <a :href="sourceUrl">full report</a> links the tests.</p>
    <noscript>Search and pagination need JavaScript. The <a href="https://github.com/glade-sh/glade/blob/main/docs/STDLIB_COVERAGE.md">full report</a> is readable without it.</noscript>
  </section>
</template>

<style scoped>
.support-explorer-heading .docs-card-kicker { margin: 0 0 8px; }
.support-explorer-button { height: 40px; min-height: 40px; padding: 0 14px; border: 1px solid var(--glade-border); border-radius: 9px; color: var(--glade-text); background: transparent; font: inherit; font-size: 14px; font-weight: 550; white-space: nowrap; cursor: pointer; transition: border-color .18s, background-color .18s; }
.support-explorer-button:hover:not(:disabled) { border-color: color-mix(in srgb, var(--glade-action) 60%, var(--glade-border)); background: var(--glade-active); }
.support-explorer-button:disabled { opacity: .45; cursor: default; }
.support-explorer-button:focus-visible, .support-explorer-list:focus-visible { outline: 2px solid var(--vp-c-brand-1); outline-offset: 3px; }
.support-explorer-pagination { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; margin: 16px 0 12px; }
.support-explorer-pagination > .support-explorer-button { height: 44px; min-width: 64px; }
.support-explorer-pagination > span { padding-inline: 8px; color: var(--glade-muted); font-size: 13px; font-variant-numeric: tabular-nums; }
.support-explorer-list code { overflow-wrap: anywhere; }
.support-explorer-list p { margin: 8px 0 0; font-size: 14px; line-height: 1.6; overflow-wrap: anywhere; }
.support-explorer-list { scroll-margin-top: 140px; }
.support-explorer-announce { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
@media (pointer: coarse), (max-width: 767px) { .support-explorer-button { height: 44px; min-height: 44px; } }
@media (max-width: 640px) {
    .support-explorer-pagination { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px; }
  .support-explorer-pagination > span { grid-column: 1 / -1; grid-row: 1; text-align: center; }
  .support-explorer-pagination > button { min-width: 0; padding-inline: 4px; font-size: 13px; }
}
</style>
