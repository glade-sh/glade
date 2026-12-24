import assert from 'node:assert/strict'
import { access, readFile } from 'node:fs/promises'
import { test } from 'node:test'

const read = path => readFile(new URL(path, import.meta.url), 'utf8')
const [home, css, routesSource] = await Promise.all([
  read('../.vitepress/theme/home/GladeHome.vue'),
  read('../.vitepress/theme/home/home.css'),
  read('../routes.json')
])
const published = new Set(JSON.parse(routesSource).routes
  .filter(entry => entry.classification !== 'redirect')
  .map(entry => entry.route))

test('the home page is a plain page: no animation, demo or heading above the title', async () => {
  assert.equal(home.match(/<h1\b/g).length, 1)
  assert.ok(home.indexOf('<h1') < home.indexOf('<h2'), 'no heading may come before the title')
  assert.doesNotMatch(home, /On this page|<canvas|Worker|home-demo|relief|editorSupport|type="search"/)
  for (const gone of ['home-demo.ts', 'relief.js', 'relief.worker.js', 'relief.css']) {
    await assert.rejects(access(new URL(`../.vitepress/theme/home/${gone}`, import.meta.url)), gone)
  }
})

test('every home page link goes to a published page', () => {
  const links = [...home.matchAll(/(?:link: '|withBase\(')(\/[^'#]*)(?:#[^']*)?'/g)].map(match => match[1])
  assert.ok(links.length > 10, 'expected the menu, jobs and footer links')
  for (const link of links) assert.ok(published.has(link), `${link} is not a published page`)
})

test('the menu and the page work without JavaScript; only copy buttons need it', () => {
  assert.match(home, /<details class="home-menu">\s*<summary>/)
  assert.match(home, /<button v-if="canCopy" type="button" :aria-label=/)
  assert.match(home, /navigator\.clipboard\.writeText\(steps\[index\]\.command\)/)
  assert.match(home, /role="status"/)
})

test('install commands keep their line break and name the release the site is built for', () => {
  assert.match(home, /curl -fsSL https:\/\/glade\.sh\/install\.sh \| sh\\nexport PATH="\$HOME\/\.local\/bin:\$PATH"/)
  assert.match(css, /\.cmd code \{[^}]*white-space: pre-wrap/)
  assert.match(home, /import releaseManifest from '(?:\.\.\/)+release-manifest\.json'/)
  assert.doesNotMatch(home, /\bv\d+\.\d+\.\d+/)
})

test('light and dark themes define the same home colors', () => {
  const names = block => new Set([...block.matchAll(/(--home-[\w-]+):/g)].map(match => match[1]))
  const light = names(css.match(/^\.glade-home \{([^}]*)\}/m)[1])
  const dark = names(css.match(/^html\.dark \.glade-home \{([^}]*)\}/m)[1])
  assert.ok(light.size > 8)
  assert.deepEqual([...dark].sort(), [...light].sort())
})

test('the footer keeps security, releases and the Salesforce trademark line', () => {
  assert.match(home, /withBase\('\/guide\/security-trust'\)/)
  assert.match(home, /releases\/tag\/\$\{releaseManifest\.version\}|releaseUrl/)
  assert.match(home, /not affiliated with or endorsed by Salesforce/)
})

// The post-deploy smoke runs only against the live site, so a stale address in
// it would first show after a release.
test('the post-deploy smoke expects only published pages', async () => {
  const smoke = await read('../scripts/postdeploy-smoke.mjs')
  const pages = [...smoke.replaceAll('\\/', '/').matchAll(/href="(\/[^"#[]*)"/g)].map(match => match[1])
  assert.ok(pages.length > 0, 'expected the home call to action')
  for (const page of pages) assert.ok(published.has(page), `${page} is not a published page`)
})
