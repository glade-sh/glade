<script setup lang="ts">
import { withBase } from 'vitepress'
import CopyButton from '../CopyButton.vue'

defineEmits<{ said: [message: string] }>()
const installAndPath = 'curl -fsSL https://glade.sh/install.sh | sh\nexport PATH="$HOME/.local/bin:$PATH"'
</script>

<template>
  <section id="start" class="steps" aria-labelledby="start-title">
    <div class="wrap two">
      <div>
        <h2 id="start-title">Start with one test</h2>
        <p class="note">No setup file needed. No project handy? <a :href="withBase('/get-started#no-project-handy')">Use the sample.</a></p>
        <p class="quiet">Free and open source · macOS and Linux</p>
      </div>
      <ol>
        <li>
          <h3><span aria-hidden="true">1</span>Install Glade</h3>
          <div class="cmd"><code>curl -fsSL <span class="nw">https://glade.sh/install.sh</span> <span class="nw">| sh</span>{{ '\n' }}export PATH="$HOME/.local/bin:$PATH"</code><CopyButton :text="installAndPath" label="Copy install command" @said="$emit('said', $event)" /></div>
        </li>
        <li>
          <h3><span aria-hidden="true">2</span>Open your project</h3>
          <div class="cmd"><code>cd my-salesforce-project</code><CopyButton text="cd my-salesforce-project" label="Copy open project command" @said="$emit('said', $event)" /></div>
        </li>
        <li>
          <h3><span aria-hidden="true">3</span>Run a test class</h3>
          <div class="cmd"><code>glade test --class MyTest</code><CopyButton text="glade test --class MyTest" label="Copy test command" @said="$emit('said', $event)" /></div>
        </li>
      </ol>
    </div>
  </section>
</template>
