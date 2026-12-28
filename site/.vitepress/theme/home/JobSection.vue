<script setup lang="ts">
// One job: a few words beside the window that shows it. The words come first in the document; the
// window takes the other side on every second section.
import { withBase } from 'vitepress'

defineProps<{ id: string, title: string, text: string, links: { text: string, link: string }[], windowLeft?: boolean }>()
</script>

<template>
  <section class="job" :class="{ flipped: windowLeft }" :aria-labelledby="id">
    <div class="wrap">
      <div class="job-words">
        <h2 :id="id">{{ title }}</h2>
        <p>{{ text }}</p>
        <ul><li v-for="item in links" :key="item.link"><a :href="withBase(item.link)">{{ item.text }}</a></li></ul>
      </div>
      <div class="winbox"><slot /></div>
    </div>
  </section>
</template>
