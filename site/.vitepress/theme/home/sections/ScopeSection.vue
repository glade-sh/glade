<script setup lang="ts">
import { withBase } from 'vitepress'
</script>

<template>
  <section id="works" class="scopes" aria-labelledby="works-title">
    <div class="wrap two">
      <div>
        <h2 id="works-title">Will it work with my project?</h2>
        <p class="intro">Glade is not a full copy of Salesforce. Run your final tests in an org before you release.</p>
        <a class="more" :href="withBase('/what-works')">See what works</a>
      </div>
      <dl class="fit">
        <div class="fit-runs"><dt>Runs in Glade</dt><dd>Classes, triggers, SOQL and DML. API 50 to 68 for Apex, LWC and Visualforce.</dd></div>
        <div class="fit-limits"><dt>Runs with limits</dt><dd>LWC and Visualforce previews, permissions, sharing, Flow and managed packages.</dd></div>
        <div class="fit-org"><dt>Needs an org</dt><dd>Salesforce services: live logins, deployment, email delivery.</dd></div>
      </dl>
    </div>
  </section>
</template>
