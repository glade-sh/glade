<script setup lang="ts">
// The debugger, found as a debugger is: paused at line 4. Lines 3 to 5 take the breakpoint.
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'

const props = defineProps<{ lines: [number, string][], testName: string, passed: number }>()

const breakable = [3, 4, 5]
const breakpoint = ref(4)
const line = ref(4) // 0 once the run has finished
const shownLine = ref(4) // the stack and status bar keep the last place
const expanded = ref(true)
const mounted = ref(false)
const code = ref<HTMLElement>()
const band = ref<HTMLElement>()

const paused = computed(() => line.value > 0)
const beforeTicket = computed(() => line.value === 3) // line 3 has not run yet, so ticket is null
const state = computed(() => paused.value ? 'paused' : 'passed')
const message = computed(() => paused.value ? `Paused at CaseService.cls:${line.value}` : `${props.passed} passed`)

// the band under the current line glides from line to line; arriving from nowhere it only fades in
function placeBand() {
  const el = band.value
  if (!el) return
  const current = line.value ? code.value!.querySelectorAll<HTMLElement>('.ln')[line.value - 1] : null
  el.classList.toggle('glide', el.classList.contains('on') && !!current)
  el.classList.toggle('on', !!current)
  if (current) Object.assign(el.style, { top: current.offsetTop + 'px', height: current.offsetHeight + 'px' })
}
function pause(n: number) {
  line.value = n
  if (n) shownLine.value = n
  nextTick(placeBand)
}
function toggleBreakpoint(n: number) {
  breakpoint.value = n
  pause(n)
}
const stepOver = () => pause(line.value >= 5 ? 0 : line.value + 1)

onMounted(() => {
  mounted.value = true
  nextTick(placeBand)
  addEventListener('resize', placeBand)
  document.fonts.ready.then(placeBand)
})
onUnmounted(() => removeEventListener('resize', placeBand))
</script>

<template>
  <div class="win vs" :class="{ paused }">
    <div class="titlebar"><span class="lights"><i></i><i></i><i></i></span><span class="ttl">case-status</span></div>
    <div class="vs-body">
      <aside class="side">
        <div class="sec vars">
          <h3><span>Variables</span></h3>
          <ul class="varlist">
            <li class="v" :class="{ off: !paused }">
              <button type="button" class="twisty" :aria-expanded="expanded" :disabled="beforeTicket" @click="expanded = !expanded"><span class="vn">ticket</span> = <span class="vv">{{ beforeTicket ? 'null' : 'Case' }}</span></button>
              <ul class="kids" :hidden="beforeTicket || !expanded">
                <li class="v" :class="{ off: !paused }"><span class="r"><span class="vn">Status</span> = <span class="str">New</span></span></li>
                <li class="v" :class="{ off: !paused }"><span class="r"><span class="vn">Subject</span> = <span class="str">Login help</span></span></li>
                <li class="v" :class="{ off: !paused }"><span class="r"><span class="vn">Origin</span> = <span class="str">Web</span></span></li>
              </ul>
            </li>
            <li class="v" :class="{ off: !paused }"><span class="r"><span class="vn">status</span> = <span class="str">New</span></span></li>
          </ul>
        </div>
        <div class="sec stack">
          <h3><span>Call stack</span></h3>
          <ul class="calls"><li><span>CaseService.createCase</span><b>{{ shownLine }}:5</b></li><li><span>{{ testName }}</span><b>5:5</b></li></ul>
        </div>
      </aside>
      <div class="editor">
        <div class="tabs">
          <span class="etab"><i class="cloud"></i>CaseService.cls</span>
          <div class="toolbar" role="toolbar" aria-label="Debug controls">
            <button type="button" title="Continue" aria-label="Continue" @click="pause(0)"><svg viewBox="0 0 16 16" class="g"><path d="M2.5 2h2v12h-2zM6 2.2 15 8l-9 5.8z" /></svg></button>
            <button type="button" title="Step over" aria-label="Step over" @click="stepOver"><svg viewBox="0 0 16 16"><path class="s" d="M2 9a6 6 0 0 1 11.5-2.4M13.8 2.5v4.3H9.6" /><circle cx="8" cy="12.5" r="1.8" /></svg></button>
            <button type="button" title="Restart" aria-label="Restart" @click="pause(breakpoint)"><svg viewBox="0 0 16 16" class="g"><path class="s" d="M4 4.2A5.5 5.5 0 1 0 8 2.5M3.7 1v3.6h3.6" /></svg></button>
          </div>
        </div>
        <div ref="code" class="code svc syn" :class="{ banded: mounted }">
          <i v-if="mounted" ref="band" class="curline" aria-hidden="true"></i>
          <div v-for="([indent, html], index) in lines" :key="index" class="ln" :class="{ cur: line === index + 1 }" :data-n="index + 1"><i class="no">{{ index + 1 }}</i><code :style="`--ind:${indent}ch`" v-html="html" /><button v-if="mounted && breakable.includes(index + 1)" type="button" class="bpbtn" :data-n="index + 1" :aria-label="`Breakpoint on line ${index + 1}`" :aria-pressed="breakpoint === index + 1" @click="toggleBreakpoint(index + 1)"></button></div>
        </div>
        <section class="panel" aria-label="Test results">
          <div class="trow" :data-state="state"><i class="state" aria-hidden="true"></i><span class="tname">{{ testName }}</span></div>
          <p class="tsub" :data-state="state" role="status">{{ message }}</p>
        </section>
      </div>
    </div>
    <div class="status"><span class="remote">Glade: dev no DB</span><span class="grow"></span><span>Ln {{ shownLine }}, Col 5</span><span>Apex</span></div>
  </div>
</template>
