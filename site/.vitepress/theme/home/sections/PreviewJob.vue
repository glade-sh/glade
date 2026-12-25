<script setup lang="ts">
import JobSection from '../JobSection.vue'
import PreviewScene from '../stage/PreviewScene.vue'
</script>

<template>
  <JobSection class="preview-job" id="preview-title" title="Preview LWC and Visualforce" text="Use a component in your browser, or open a page with its controller running." :links="[{ text: 'LWC preview guide', link: '/guide/workflows/lwc-preview' }, { text: 'Visualforce preview guide', link: '/guide/workflows/visualforce-preview' }]" window-left>
    <PreviewScene />
  </JobSection>
</template>
