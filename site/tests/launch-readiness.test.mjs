import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

const read = (path) => readFile(new URL(`../docs-src/${path}`, import.meta.url), 'utf8')

test('the limits page keeps the API version axes apart', async () => {
  const page = await read('guide/known-limitations.md')
  assert.match(page, /Apex source \| 50\.0-68\.0/)
  assert.match(page, /LWC bundles \| 50\.0-68\.0/)
  assert.match(page, /Visualforce \| 50\.0-68\.0/)
  assert.match(page, /Execute Anonymous admission \| Tooling GET 38\.0–68\.0, Tooling POST 65\.0–68\.0, native Apex SOAP 38\.0–68\.0/)
})

test('packaged-user setup and endpoint examples match their documented contracts', async () => {
  for (const path of ['guide/workflows/lwc-preview.md', 'guide/modules.md']) {
    const page = await read(path)
    assert.match(page, /glade toolchain status/)
    assert.doesNotMatch(page, /glade toolchain install/)
  }
  const support = await readFile(new URL('../../docs/LOCAL_TESTING.md', import.meta.url), 'utf8')
  assert.match(await read('reference/visualforce-support.md'), /LOCAL_TESTING\.md#run-visualforce-pages-locally/)
  assert.match(support, /services\/data\/v65\.0\/glade\/visualforce\/support/)
  assert.doesNotMatch(support, /services\/data\/v61\.0\/glade\/visualforce\/support/)
})

test('editor setup verifies the installed extension without requiring a screenshot theme', async () => {
  const editor = await read('guide/editor.md')
  assert.match(editor, /--list-extensions --show-versions/)
  assert.doesNotMatch(editor, /doctor command reports the selected editor and installed Glade/)
  for (const path of ['guide/editor.md', 'guide/playground.md', 'guide/workflows/local-data.md']) {
    assert.doesNotMatch(await read(path), /- .*Catppuccin|^- .*clean.*profile/gim)
  }
})

test('the team trial links to advisory CI and preserves safe feedback boundaries', async () => {
  const trial = await read('guide/tester-field-guide.md')
  const ci = await read('guide/workflows/ci.md')
  assert.match(trial, /\/guide\/workflows\/ci#advisory-pilot/)
  assert.match(ci, /^## Advisory trial \{#advisory-pilot\}$/m)
  assert.match(ci, /GLADE_VERSION=%GLADE_VERSION% sh/)
  assert.match(ci, /GLADE_REQUIRE_PROVENANCE=1/)
  assert.match(ci, /continue-on-error: true/)
  assert.match(ci, /if: always\(\)/)
  assert.match(trial, /package names/i)
})

test('AI guidance keeps valid Salesforce behavior and sandbox boundaries explicit', async () => {
  const page = await read('guide/ai-assisted-apex.md')
  assert.match(page, /Do not rewrite valid Salesforce behavior/)
  assert.match(page, /not an OS (?:security )?sandbox/)
})
