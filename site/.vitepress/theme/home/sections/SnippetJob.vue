<script setup lang="ts">
import JobSection from '../JobSection.vue'
import SnippetScene from '../stage/SnippetScene.vue'
</script>

<template>
  <JobSection class="snippet-job" id="snippet-title" title="Try anonymous Apex" text="Run a snippet from your terminal." :links="[{ text: 'Snippet guide', link: '/guide/playground' }]">
    <SnippetScene />
  </JobSection>
</template>
