import assert from 'node:assert/strict'
import { access, readFile } from 'node:fs/promises'
import { test } from 'node:test'

const config = await readFile(new URL('../.vitepress/config.ts', import.meta.url), 'utf8')
const routes = JSON.parse(await readFile(new URL('../routes.json', import.meta.url), 'utf8'))
const homepageSource = await readFile(new URL('../docs-src/index.md', import.meta.url), 'utf8')
const guide = await readFile(new URL('../docs-src/guide/index.md', import.meta.url), 'utf8')
const redirects = await readFile(new URL('../docs-src/public/_redirects', import.meta.url), 'utf8')
const ciWorkflow = await readFile(new URL('../../.github/workflows/ci.yml', import.meta.url), 'utf8')
const browserTests = await readFile(new URL('./browser/site.spec.ts', import.meta.url), 'utf8')
const performanceTests = await readFile(new URL('./browser/performance.spec.ts', import.meta.url), 'utf8')
const builtSiteCheck = await readFile(new URL('../scripts/check-built-site.mjs', import.meta.url), 'utf8')
const reference = await readFile(new URL('../docs-src/reference/index.md', import.meta.url), 'utf8')
const performanceBaseline = JSON.parse(await readFile(new URL('./performance-baseline.json', import.meta.url), 'utf8'))

test('public IA has a guide landing, consistent navigation, and scoped sidebars', () => {
  assert.match(guide, /^# Guides$/m)
  for (const label of ['Guides', 'Get started', 'Reference', 'What works', 'Help']) assert.match(config, new RegExp(`text: '${label}'`))
  assert.match(config, /\{ text: 'Help', link: '\/help\/', activeMatch: '[^']+' \}/)
  assert.match(config, /\{ text: 'Guides', link: '\/guide\/' \}/)
  for (const prefix of ['/guide/', '/reference/', '/help/', '/maintainer/']) assert.match(config, new RegExp(`'${prefix}': \\[`))
  assert.doesNotMatch(config, /text: 'Product areas'/)
  assert.match(redirects, /\/guide\/cli-reference \/reference\/cli 301/)
})

test('the Reference page groups its links under headings, like Guides', () => {
  for (const group of ['Look up', 'Connect other tools', 'More']) assert.match(reference, new RegExp(`^## ${group} \\{#[a-z-]+\\}$`, 'm'))
  assert.doesNotMatch(reference, /^\*\*[^*]+\*\*$/m)
})

test('broken fragments fail the built-site check', () => {
  assert.match(builtSiteCheck, /missing local fragment/)
  assert.match(builtSiteCheck, /decodeURIComponent/)
})

test('routes classify every published page and metadata is generated per route', () => {
  assert.ok(routes.routes.some((entry) => entry.route === '/guide/' && entry.classification === 'nav'))
  assert.ok(routes.routes.every((entry) => ['nav', 'deep-link', 'redirect', 'noindex'].includes(entry.classification)))
  assert.match(config, /sitemap:/)
  assert.match(config, /transformPageData\(pageData\)/)
  assert.doesNotMatch(config, /transformHead\(/, 'route tags must not be static transformHead output')
  assert.match(config, /resolvedDescription\(pageData/)
  assert.match(config, /const description = resolvedDescription\(pageData\)/)
  assert.match(config, /frontmatter: \{ \.\.\.pageData\.frontmatter, head:/)
  assert.match(config, /rel: 'canonical'/)
  assert.match(config, /property: 'og:url'/)
})

test('homepage metadata names what runs without an org without losing its social card', () => {
  assert.match(homepageSource, /^title: "Glade: run Apex, LWC and Visualforce without an org"$/m)
  assert.match(config, /const homeTitle = 'Glade: run Apex, LWC and Visualforce without an org'/)
  assert.match(config, /property: 'og:image'/)
  assert.match(config, /social-card\.png/)
})

test('legacy docs routes redirect to the guide without Markdown duplicates', () => {
  for (const route of ['/docs', '/docs/']) {
    const entry = routes.routes.find((candidate) => candidate.route === route)
    assert.deepEqual(entry, { route, classification: 'redirect', destination: '/guide/' })
  }
  assert.match(redirects, /^\/docs \/guide\/ 301$/m)
  assert.match(redirects, /^\/docs\/ \/guide\/ 301$/m)
})

test('redirect-only routes have no duplicate Markdown source', async () => {
  const redirectEntries = routes.routes.filter((entry) => entry.classification === 'redirect')
  assert.ok(redirectEntries.length > 0)
  for (const entry of redirectEntries) {
    assert.equal(entry.source, undefined, `${entry.route} should not retain a searchable source`)
    assert.equal(typeof entry.destination, 'string', `${entry.route} should declare its destination`)
    await assert.rejects(access(new URL(`../docs-src${entry.route}.md`, import.meta.url)))
  }
})

test('CI enforces the rendered site gates', () => {
  assert.match(ciWorkflow, /playwright install (?:--with-deps )?chromium/)
  assert.match(ciWorkflow, /npm run check:built --prefix site/)
  assert.match(ciWorkflow, /npm run test:browser --prefix site/)
  assert.match(ciWorkflow, /npm run smoke:preview --prefix site/)
})

test('browser projects do not report conditional no-op cases as passes', () => {
  assert.doesNotMatch(browserTests, /if \(!testInfo\.project\.name\.startsWith\('mobile'\)\) return/)
  assert.doesNotMatch(performanceTests, /if \(testInfo\.project\.name !== 'desktop-1440'\) return/)
})

test('performance policy gates timing only when the runner is calibrated', () => {
  assert.equal(typeof performanceBaseline.runner.platform, 'string')
  assert.match(performanceTests, /performancePolicy\(baseline\.runner, process\.platform\)/)
  assert.match(performanceTests, /if \(policy\.enforceTimingBudgets\)/)
  assert.doesNotMatch(performanceTests, /stored\.tbtMs \* 1\.15/)
  assert.match(performanceTests, /TBT budget/)
})

test('every old address reaches its final page in one step', () => {
  const published = new Set(routes.routes.filter((entry) => entry.classification !== 'redirect').map((entry) => entry.route))
  for (const entry of routes.routes.filter((entry) => entry.classification === 'redirect')) {
    assert.ok(published.has(entry.destination.split('#')[0]), `${entry.route} must not redirect to another redirect`)
    assert.ok(redirects.split('\n').includes(`${entry.route} ${entry.destination} 301`), `${entry.route} needs its redirect rule`)
  }
})
