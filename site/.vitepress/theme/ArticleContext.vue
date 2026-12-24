<script setup lang="ts">
import { computed } from 'vue'
import { useData, withBase } from 'vitepress'
const { page } = useData()
const reference = ['local-api-server', 'glade-orgs', 'lwc-local-shell', 'rich-local-workflows', 'modules'].map(name => `guide/${name}.md`)
const section = computed(() => {
  const path = page.value.relativePath
  if (path.startsWith('maintainer/')) return { label: 'Contributors', href: '/maintainer/' }
  if (path === 'get-started.md' || path === 'guide/installation.md') return { label: 'Get started', href: '/get-started' }
  if (path.startsWith('help/') || path === 'guide/security-trust.md') return { label: 'Help', href: '/help/' }
  if (path.startsWith('reference/') || reference.includes(path)) return { label: 'Reference', href: '/reference/' }
  if (path === 'what-works.md' || path === 'guide/known-limitations.md') return { label: 'What works', href: '/what-works' }
  return { label: 'Guides', href: '/guide/' }
})
</script>

<template>
  <section class="glade-article-context" aria-label="Page context" v-if="!page.isNotFound && page.relativePath !== 'get-started.md'">
    <nav aria-label="Breadcrumb"><a :href="withBase(section.href)">{{ section.label }}</a></nav>
  </section>
</template>
