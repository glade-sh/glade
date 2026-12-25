<script setup lang="ts">
// The recorded run of one snippet of anonymous Apex.
import TitleBar from './TitleBar.vue'
import { execDebug, execLimits } from '../recordedOutput.js'
</script>

<template>
  <div class="win term-scene snip">
    <TitleBar />
    <div class="vhead">Terminal</div>
    <div class="term" tabindex="0" aria-label="Terminal">
      <div class="row cmdline"><span class="ps">$</span> glade exec <span class="str">"Case ticket = CaseService.createCase('New');</span></div>
      <div class="row cmdline cont"><span class="str">{{ '  ' }}System.debug(ticket.Status);"</span></div>
      <div class="out">
        <div class="row">&nbsp;</div>
        <div class="row"><span class="ok">✓</span> Anonymous Apex executed</div>
        <div class="row">&nbsp;</div>
        <div class="row">Debug:</div>
        <div class="row hot">{{ '  ' }}{{ execDebug }}</div>
        <div class="row">&nbsp;</div>
        <div class="row dim">Limits:</div>
        <div v-for="limit in execLimits" :key="limit" class="row dim">{{ '  ' }}{{ limit }}</div>
      </div>
      <p class="short">Recorded output, shortened.</p>
    </div>
  </div>
</template>
