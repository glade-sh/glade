import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

const config = await readFile(new URL('../.vitepress/config.ts', import.meta.url), 'utf8')
const docsEnhancer = await readFile(new URL('../.vitepress/theme/DocsEnhancer.vue', import.meta.url), 'utf8')

test('search and the user-selected theme remain available on every route', () => {
  assert.match(config, /appearance: true/)
  assert.doesNotMatch(config, /force-dark/)
})

test('sidebar disclosure controls have one keyboard target', () => {
  assert.match(docsEnhancer, /repairSidebarDisclosureControls/)
  assert.match(docsEnhancer, /\.item\[role="button"\] \.caret\[role="button"\]/)
  assert.match(docsEnhancer, /removeAttribute\('tabindex'\)/)
})
