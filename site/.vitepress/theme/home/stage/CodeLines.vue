<script setup lang="ts">
// Highlighted lines of a sample file, as the data loader made them: [indent, html].
defineProps<{ lines: [number, string][], lineClass?: (n: number) => Record<string, boolean> }>()
</script>

<template>
  <div v-for="([indent, html], index) in lines" :key="index" class="ln" :class="lineClass?.(index + 1)" :data-n="index + 1"><i class="no">{{ index + 1 }}</i><code :style="`--ind:${indent}ch`" v-html="html" /><slot :n="index + 1" /></div>
</template>
