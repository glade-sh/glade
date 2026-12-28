<script setup lang="ts">
import { withBase } from 'vitepress'
import releaseManifest from '../../../../release-manifest.json'

const repository = 'https://github.com/glade-sh/glade'
const releaseUrl = `${repository}/releases/tag/${releaseManifest.version}`
</script>

<template>
  <footer class="home-footer">
    <div class="wrap">
      <nav aria-label="Footer">
        <a :href="withBase('/help/')">Help</a>
        <a :href="withBase('/guide/security-trust')">Security</a>
        <a :href="releaseUrl">Releases</a>
        <a :href="`${repository}/issues`">Report a bug</a>
        <a :href="withBase('/maintainer/')">Contribute</a>
      </nav>
      <p><a :href="`${repository}/blob/main/LICENSE`">Apache-2.0</a>. Glade is an independent project, not affiliated with or endorsed by Salesforce. Salesforce and Apex are trademarks of Salesforce, Inc.</p>
    </div>
  </footer>
</template>
