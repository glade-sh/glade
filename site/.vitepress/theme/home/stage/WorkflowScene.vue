<script setup lang="ts">
// The CI workflow, as the CI guide gives it. The line that runs the tests is marked.
import CodeLines from './CodeLines.vue'
import TitleBar from './TitleBar.vue'
import { data } from '../windows.data'

const run = data.workflow.findIndex(([, html]) => html.replace(/<[^>]+>/g, '').includes('glade test')) + 1
const lineClass = (n: number) => ({ cur: n === run })
</script>

<template>
  <div class="win workflow-scene">
    <TitleBar />
    <div class="tabs"><span class="etab"><i class="cloud"></i>.github/workflows/apex-tests.yml</span></div>
    <div class="code syn" tabindex="0" aria-label="Workflow file"><CodeLines :lines="data.workflow" :line-class="lineClass" /></div>
  </div>
</template>
