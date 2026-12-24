import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

const read = (path) => readFile(new URL(path, import.meta.url), 'utf8')

test('security page derives the stable download and puts recent evidence first', async () => {
  const page = await read('../docs-src/guide/security-trust.md')
  assert.match(page, /Stable download: Glade \{\{ releaseManifest\.version \}\}/)
  const [current, historical] = page.split('### Earlier releases')
  assert.match(current, /477 of 477 required checks, including 412 compiler, 53 runtime, and 12 lifecycle/)
  assert.match(current, /const authorityUrl = `https:\/\/github\.com\/glade-sh\/glade\/releases\/download\/\$\{stable\}\/salesforce-release-authority\.json`/)
  const [download, example] = current.split('### Historical Salesforce validation {#verified-example}')
  assert.match(download, /Stable download: Glade \{\{ releaseManifest\.version \}\}[\s\S]*:href="authorityUrl"/)
  assert.doesNotMatch(download, /477 of 477/)
  assert.match(example, /\{\{ verifiedVersion \}\}\*\* passed 477 of 477/)
  assert.match(current, /full CodeQL scan[\s\S]*did not finish/)
  assert.match(current, /const verifiedVersion = 'v0\.3\.16'/)
  assert.doesNotMatch(current.split('{#release-checks}')[1], /v0\.2\.15/)
  assert.match(historical, /v0\.3\.15[^\n]*477 of 477/)
  assert.match(historical, /v0\.2\.15[^\n]*475 of 475 required Salesforce checks/)
})

test('trust pages lead with release verification and scope the old inventory', async () => {
  for (const path of ['../../docs/SECURITY_TRUST.md', '../docs-src/guide/security-trust.md']) {
    const page = await read(path)
    const [releaseProof, historical] = page.split('### Historical example')
    assert.match(releaseProof, /archive[\s\S]*SBOM[\s\S]*verify/i)
    assert.doesNotMatch(releaseProof, /128–129/)
    assert.match(historical, /v0\.2\.15 binaries[\s\S]*128–129/)
  }
})
