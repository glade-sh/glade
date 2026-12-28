<script setup lang="ts">
import JobSection from '../JobSection.vue'
import WorkflowScene from '../stage/WorkflowScene.vue'
</script>

<template>
  <JobSection class="workflow-job" id="ci-title" title="Run tests in CI" text="No org credentials needed." :links="[{ text: 'CI guide', link: '/guide/workflows/ci' }]" window-left>
    <WorkflowScene />
  </JobSection>
</template>
