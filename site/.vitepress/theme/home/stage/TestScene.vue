<script setup lang="ts">
// The test class and, under it in the same window, the recorded run of it.
import CodeLines from './CodeLines.vue'
import TitleBar from './TitleBar.vue'
import { data } from '../windows.data'
import { testCommand, testName, testSummary, testTime } from '../recordedOutput.js'

// the two assertions that passed
const lineClass = (n: number) => ({ checked: n === 6 || n === 7 })
</script>

<template>
  <div class="win term-scene test-scene">
    <TitleBar />
    <div class="source">
      <div class="tabs"><span class="etab"><i class="cloud"></i>CaseServiceTest.cls</span></div>
      <div class="code syn"><CodeLines :lines="data.test" :line-class="lineClass" /></div>
    </div>
    <div class="run">
      <div class="vhead">Terminal</div>
      <div class="term" tabindex="0" aria-label="Terminal">
        <div class="row cmdline"><span class="ps">$</span> {{ testCommand }}</div>
        <div class="out">
          <div class="row">&nbsp;</div>
          <div class="row">{{ testSummary.selected }} selected, <span class="ok">{{ testSummary.passed }} passed</span>, {{ testSummary.failed }} failed</div>
          <div class="row">&nbsp;</div>
          <div class="row result"><span class="ok">✓</span>{{ '  ' }}{{ testName }}{{ '  ' }}<span class="dim">{{ testTime }}</span></div>
        </div>
        <p class="short">Recorded output, shortened.</p>
      </div>
    </div>
  </div>
</template>
