<script setup lang="ts">
// A component or page beside (or above) its source. Pressing its button answers in the preview and
// in the two source lines behind it at once.
import { onMounted, ref } from 'vue'
import CodeLines from './CodeLines.vue'

const props = defineProps<{ file: string, name: string, kind: 'slds' | 'classic', lines: [number, string][] }>()

const pressed = ref(false)
// the preview waits for the press once the page is live; without JavaScript it shows the result
const live = ref(false)
const lineWith = (text: string) => props.lines.findIndex(([, html]) => html.replace(/<[^>]+>/g, '').includes(text)) + 1
const answering = [lineWith('Create case'), lineWith('Saved with status')]
const lineClass = (n: number) => ({ lit: pressed.value && answering.includes(n) })

onMounted(() => {
  live.value = true
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) pressed.value = true
})
</script>

<template>
  <div class="web">
    <div class="tabs filename"><span class="etab"><i class="cloud"></i>{{ file }}</span></div>
    <div class="panes">
      <div class="codeview"><div class="code syn"><CodeLines :lines="lines" :line-class="lineClass" /></div></div>
      <div class="viewport">
        <div class="vhead">Local preview <b>{{ name }}</b></div>
        <div class="page"><div class="card" :class="kind"><h3>Case status</h3><div class="card-body"><button type="button" class="press" @click="pressed = true">Create case</button><p class="saved" :class="{ off: live && !pressed }" aria-live="polite"><span>Saved with status New.</span></p></div></div></div>
      </div>
    </div>
  </div>
</template>
