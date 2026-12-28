<script setup lang="ts">
// One window, two files: the Lightning web component and the Visualforce page. Both panes share one
// cell, so changing file never moves the page below.
import { ref, useId } from 'vue'
import PreviewPane from './PreviewPane.vue'
import TitleBar from './TitleBar.vue'
import { data } from '../windows.data'

const files = ['caseStatus.html', 'CaseStatus.page']
const chosen = ref(0)
const id = useId()
const list = ref<HTMLElement>()

function onKey(event: KeyboardEvent, index: number) {
  const next = { ArrowRight: index + 1, ArrowLeft: index - 1, Home: 0, End: files.length - 1 }[event.key]
  if (next === undefined) return
  event.preventDefault()
  chosen.value = (next + files.length) % files.length
  list.value!.querySelectorAll<HTMLElement>('[role=tab]')[chosen.value].focus()
}
</script>

<template>
  <div class="win preview-scene">
    <TitleBar />
    <div ref="list" class="tabs filetabs" role="tablist" aria-label="File"><button v-for="(file, index) in files" :id="`${id}-tab-${index}`" :key="file" type="button" role="tab" class="etab" :aria-controls="`${id}-pane-${index}`" :aria-selected="chosen === index" :tabindex="chosen === index ? undefined : -1" @click="chosen = index" @keydown="onKey($event, index)"><i class="cloud"></i>{{ file }}</button></div>
    <div class="stack-panes">
      <PreviewPane :id="`${id}-pane-0`" class="lwc" :class="{ on: chosen === 0 }" role="tabpanel" :aria-labelledby="`${id}-tab-0`" file="caseStatus.html" name="caseStatus" kind="slds" :lines="data.component" />
      <PreviewPane :id="`${id}-pane-1`" class="vf" :class="{ on: chosen === 1 }" role="tabpanel" :aria-labelledby="`${id}-tab-1`" file="CaseStatus.page" name="CaseStatus" kind="classic" :lines="data.page" />
    </div>
  </div>
</template>
