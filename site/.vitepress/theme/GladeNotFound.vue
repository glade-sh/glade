<script setup lang="ts">
import { onMounted, ref } from 'vue'

// The search button opens the header's search box, which needs JavaScript.
const canSearch = ref(false)
onMounted(() => { canSearch.value = true })

function search() {
  document.querySelector<HTMLButtonElement>('.VPNavBarSearch button')?.click()
}
</script>

<template>
  <main class="glade-not-found" aria-labelledby="not-found-heading">
    <p class="code">404</p>
    <h1 id="not-found-heading">Page not found</h1>
    <p>There is no page at this address.</p>
    <nav aria-label="Page recovery">
      <a class="VPButton medium brand" href="/get-started">Get started</a>
      <button v-if="canSearch" type="button" class="VPButton medium alt" @click="search">Search</button>
      <a class="VPButton medium alt" href="/help/">Help</a>
    </nav>
  </main>
</template>

<style scoped>
.glade-not-found { max-width: 640px; margin: 0 auto; padding: 80px 24px 120px; text-align: center; }
.code { color: var(--glade-accent); font-size: 12px; font-weight: 500; letter-spacing: 1px; }
h1 { margin: 16px 0; font-size: clamp(32px, 5vw, 44px); font-weight: 550; letter-spacing: -1px; line-height: 1.2; }
main > p:not(.code) { color: var(--glade-muted); font-size: 16px; line-height: 1.75; }
nav { display: flex; justify-content: center; flex-wrap: wrap; gap: 12px; margin-top: 28px; }
a, button { display: inline-flex; align-items: center; justify-content: center; min-height: 44px; padding: 10px 20px; border: 1px solid var(--glade-control); border-radius: 9px; color: var(--glade-text); font-size: 14px; font-weight: 550; }
a.brand { border-color: var(--glade-action); background: var(--glade-action); color: var(--glade-action-text); }
a:hover, button:hover { border-color: var(--glade-link); }
</style>
