<script setup lang="ts">
import { withBase } from 'vitepress'
import CopyButton from '../CopyButton.vue'

defineEmits<{ said: [message: string] }>()
const install = 'curl -fsSL https://glade.sh/install.sh | sh'
</script>

<template>
  <section class="closing" aria-labelledby="close-title">
    <div class="wrap">
      <div class="close-in">
        <h2 id="close-title"><span>Try it on your</span> <span>own project.</span></h2>
        <a class="btn" :href="withBase('/get-started')">Get started</a>
        <span class="pill"><code>{{ install }}</code><CopyButton :text="install" label="Copy install command" @said="$emit('said', $event)" /></span>
      </div>
    </div>
  </section>
</template>
