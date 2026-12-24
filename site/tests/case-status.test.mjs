import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import { strFromU8, unzipSync } from 'fflate'
import { sampleArchive } from '../scripts/render-local-trace.mjs'

test('Quickstart ships the exact Home source and line 7 matches both example reports', async () => {
  const zip = unzipSync(await sampleArchive())
  const classes = 'case-status/force-app/main/default/classes/'
  assert.equal(Object.keys(zip).length, 13)
  const main = 'case-status/force-app/main/default/'
  for (const file of ['classes/CaseStatusController.cls', 'lwc/caseStatus/caseStatus.js', 'pages/CaseStatus.page']) {
    assert.ok(zip[main + file], file)
  }
  for (const [name, data] of Object.entries(zip)) {
    assert.deepEqual(Buffer.from(data), await readFile(new URL('../examples/' + name, import.meta.url)))
  }
  const lines = strFromU8(zip[classes + 'CaseServiceTest.cls']).split('\n')
  assert.match(lines[4], /CaseService\.createCase\('New'\)/)
  assert.equal(lines[6].trim(), "Assert.areEqual('New', ticket.Status);")
  assert.equal(JSON.parse(strFromU8(zip['case-status/sfdx-project.json'])).sourceApiVersion, '65.0')

  const root = new URL('../docs-src/public/reports/', import.meta.url)
  const json = JSON.parse(await readFile(new URL('glade-test.json', root), 'utf8'))
  const xml = await readFile(new URL('glade-junit.xml', root), 'utf8')
  assert.equal(json.exitCode, 100)
  assert.equal(json.summary.total, 1)
  assert.equal(json.summary.failed, 1)
  for (const evidence of [JSON.stringify(json), xml]) {
    assert.match(evidence, /CaseServiceTest/)
    assert.match(evidence, /savesCaseStatus/)
    assert.match(evidence, /Expected: Closed, Actual: New/)
  }
})
