<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'

const props = defineProps<{ text: string, label: string }>()
const emit = defineEmits<{ said: [message: string] }>()

// Only copying needs JavaScript, so the button appears once it runs.
const canCopy = ref(false)
const done = ref(false)
let reset: ReturnType<typeof setTimeout> | undefined
onMounted(() => { canCopy.value = true })
onUnmounted(() => clearTimeout(reset))

// bound, not written into the template: VitePress drops the text of static markup from the script it
// sends first, and this button is only ever drawn by that script
const sheet = { x: 8, y: 8, width: 12, height: 12, rx: 2.5 }
const behind = 'M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2'
const tick = 'm5 12 4 4L19 6'

async function copy() {
  clearTimeout(reset)
  try {
    await navigator.clipboard.writeText(props.text)
    done.value = true
    emit('said', 'Copied')
    reset = setTimeout(() => { done.value = false; emit('said', '') }, 1600)
  } catch {
    done.value = false
    emit('said', 'Could not copy. Select the command and copy it.')
  }
}
</script>

<template>
  <span class="copy-slot">
    <button v-if="canCopy" type="button" class="copy" :class="{ done }" :aria-label="label" @click="copy">
      <svg viewBox="0 0 24 24" aria-hidden="true"><rect v-bind="sheet" /><path :d="behind" /></svg>
      <svg class="ok" viewBox="0 0 24 24" aria-hidden="true"><path :d="tick" /></svg>
    </button>
  </span>
</template>
