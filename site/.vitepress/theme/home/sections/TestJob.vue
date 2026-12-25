<script setup lang="ts">
import JobSection from '../JobSection.vue'
import TestScene from '../stage/TestScene.vue'
</script>

<template>
  <JobSection class="test-job" id="tests-title" title="Run Apex tests" text="All of them, or just what you changed." :links="[{ text: 'Testing guide', link: '/guide/workflows/apex-tests' }]">
    <TestScene />
  </JobSection>
</template>
