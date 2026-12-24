import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

test('capability reports are identified as incomplete snapshots', async () => {
  const text = await readFile(new URL('../../docs/README.md', import.meta.url), 'utf8')
  assert.match(text, /generated capability (?:reports|catalog)[\s\S]{0,200}incomplete/i)
  assert.match(text, /(?:Flow|Cache)[\s\S]{0,150}(?:Flow|Cache)/)
  assert.match(text, /COMPATIBILITY\.md|reference\/apex-support/)
})

test('the API lookup says once that its notes are selected and promise no Salesforce result', async () => {
  const explorer = await readFile(new URL('../.vitepress/theme/GladeSupportExplorer.vue', import.meta.url), 'utf8')
  assert.equal(explorer.match(/do not promise the same result as Salesforce/g)?.length, 1)
  assert.match(explorer, /Notes on selected Apex APIs/)
  const page = await readFile(new URL('../docs-src/what-works.md', import.meta.url), 'utf8')
  assert.match(page, /No match\? That does not mean it fails/)
})
