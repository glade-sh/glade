import assert from 'node:assert/strict'
import { access, readdir, readFile } from 'node:fs/promises'
import { test } from 'node:test'
import { sampleCode, sampleFiles, workflowCode } from '../.vitepress/theme/home/sampleCode.js'

const read = path => readFile(new URL(path, import.meta.url), 'utf8')
const theme = '../.vitepress/theme/home/'
const [home, start, footer, baseCss, windowsCss, routesSource] = await Promise.all([
  read(theme + 'GladeHome.vue'),
  read(theme + 'sections/StartSection.vue'),
  read(theme + 'sections/HomeFooter.vue'),
  read(theme + 'home.css'),
  read(theme + 'windows.css'),
  read('../routes.json')
])
const css = baseCss + windowsCss
// every file of the page, by its path under the theme's home folder
const names = (await readdir(new URL(theme, import.meta.url), { recursive: true })).filter(name => /\.(vue|js|ts|css|glsl)$/.test(name))
const files = new Map(await Promise.all(names.map(async name => [name.replaceAll('\\', '/'), await read(theme + name)])))
const all = [...files.values()].join('\n')
const components = [...files].filter(([name]) => name.endsWith('.vue')).map(([, text]) => text).join('\n')
const published = new Set(JSON.parse(routesSource).routes
  .filter(entry => entry.classification !== 'redirect')
  .map(entry => entry.route))

test('the home page picture is decoration: loaded after the page, still under reduced motion, with a fallback, and nothing else plays by itself', async () => {
  assert.equal(components.match(/<h1\b/g).length, 1)
  assert.ok(home.indexOf('<h1') < home.search(/<h2\b|<TestJob/), 'no heading may come before the title')
  for (const [name, text] of files) if (!name.endsWith('.glsl')) assert.doesNotMatch(text, /On this page|Worker\b|home-demo|relief|editorSupport|type="search"/, name)
  for (const gone of ['home-demo.ts', 'relief.js', 'relief.worker.js', 'relief.css']) {
    await assert.rejects(access(new URL(theme + gone, import.meta.url)), gone)
  }
  // decorative, and in its own chunk that only an idle page asks for
  assert.match(home, /<div class="sky" aria-hidden="true"><PictureFallback \/><\/div>/)
  assert.match(home, /await import\('\.\/hill\/picture\.js'\)/)
  assert.match(home, /requestIdleCallback\(loadPicture/)
  assert.doesNotMatch(components, /^import [^\n]*'\.\.?\/(hill\/|hand\.js)/m)
  // reduced motion starts no frame loop; without the picture the logo mark shows
  assert.match(files.get('hill/picture.js'), /matchMedia\('\(prefers-reduced-motion: reduce\)'\)/)
  assert.match(files.get('hill/picture.js'), /if \(still\) paint\(\)\s*else \{\s*frameRequest = requestAnimationFrame\(loop\)/)
  assert.match(css, /\.sky\.no-picture \.hero-mark \{ display: block; \}/)
  assert.match(css, /@media \(scripting: none\)/)
  // the lamp is the one thing that moves on its own, and it lives in the picture's frame loop
  assert.doesNotMatch(all, /autoplay|setInterval|<video|@keyframes|animation:(?! none)/)
  for (const [name, text] of files) if (name !== 'hill/picture.js') assert.doesNotMatch(text, /requestAnimationFrame/, name)
})

test('every home page link goes to a published page', () => {
  const links = [...components.matchAll(/(?:link: '|withBase\(')(\/[^'#]*)(?:#[^']*)?'/g)].map(match => match[1])
  assert.ok(links.length > 10, 'expected the menu, jobs and footer links')
  // the logo files are the other things the page addresses with withBase
  for (const link of links.filter(link => !link.endsWith('.svg'))) assert.ok(published.has(link), `${link} is not a published page`)
})

test('the menu and the page work without JavaScript; only copy buttons need it', () => {
  assert.match(home, /<details class="home-menu">\s*<summary>/)
  const copy = files.get('CopyButton.vue')
  assert.match(copy, /<button v-if="canCopy" type="button" class="copy" :class="\{ done \}" :aria-label=/)
  assert.match(copy, /navigator\.clipboard\.writeText\(props\.text\)/)
  assert.match(home, /role="status"/)
})

test('install commands keep their line break and name the release the site is built for', () => {
  assert.match(start, /curl -fsSL https:\/\/glade\.sh\/install\.sh \| sh\\nexport PATH="\$HOME\/\.local\/bin:\$PATH"/)
  assert.match(css, /\.cmd code \{[^}]*white-space: pre-wrap/)
  assert.match(footer, /import releaseManifest from '(?:\.\.\/)+release-manifest\.json'/)
  assert.doesNotMatch(components, /\bv\d+\.\d+\.\d+/)
})

test('light and dark themes define the same home colors', () => {
  const names = block => new Set([...block.matchAll(/(--home-[\w-]+):/g)].map(match => match[1]))
  const light = names(css.match(/^\.glade-home \{([^}]*)\}/m)[1])
  const dark = names(css.match(/^html\.dark \.glade-home \{([^}]*)\}/m)[1])
  assert.ok(light.size > 8)
  assert.deepEqual([...dark].sort(), [...light].sort())
})

test('the footer keeps security, releases and the Salesforce trademark line', () => {
  assert.match(footer, /withBase\('\/guide\/security-trust'\)/)
  assert.match(footer, /releases\/tag\/\$\{releaseManifest\.version\}|releaseUrl/)
  assert.match(footer, /not affiliated with or endorsed by Salesforce/)
})

// The post-deploy smoke runs only against the live site, so a stale address in
// it would first show after a release.
test('the post-deploy smoke expects only published pages', async () => {
  const smoke = await read('../scripts/postdeploy-smoke.mjs')
  const pages = [...smoke.replaceAll('\\/', '/').matchAll(/href="(\/[^"#[]*)"/g)].map(match => match[1])
  assert.ok(pages.length > 0, 'expected the home call to action')
  for (const page of pages) assert.ok(published.has(page), `${page} is not a published page`)
})

const sample = '../examples/case-status/force-app/main/default/'
const sources = Object.fromEntries(await Promise.all(Object.values(sampleFiles).map(async path => [path, await read(sample + path)])))
const plain = ([indent, html]) => ' '.repeat(indent) + html.replace(/<[^>]+>/g, '').replaceAll('&lt;', '<').replaceAll('&gt;', '>').replaceAll('&amp;', '&').trimEnd()
const fileLines = text => text.replace(/\n+$/, '').split('\n').map(line => line.trimEnd())

test('the code in the windows and on the hill is the sample project, line for line', () => {
  const data = sampleCode(path => sources[path])
  for (const [shown, path] of [[data.service, sampleFiles.service], [data.test, sampleFiles.test], [data.page, sampleFiles.page]]) {
    assert.deepEqual(shown.map(plain), fileLines(sources[path]), path)
  }
  // the component's long tag is broken at its attributes, and nothing else changes
  const bare = text => text.replace(/\s+/g, '')
  assert.equal(bare(data.component.map(plain).join('')), bare(sources[sampleFiles.component]))
  const rows = data.stack.flatMap(row => row.alt ? [row, row.alt] : [row])
  for (const { label, code } of rows) {
    const [file, line] = label.split(':')
    const path = Object.values(sampleFiles).find(name => name.endsWith('/' + file))
    assert.equal(sources[path].split('\n')[line - 1].trim(), code, label)
  }
})

test('the build fails when a line the page talks about is gone', () => {
  const without = (path, text) => name => name === path ? sources[name].replace(text, '') : sources[name]
  assert.throws(() => sampleCode(without(sampleFiles.service, 'insert ticket;')), /line 4 no longer contains/)
  assert.throws(() => sampleCode(without(sampleFiles.page, 'Create case')), /no longer contains "Create case"/)
})

test('the CI window shows the guide\'s first workflow with the release filled in', async () => {
  const guide = await read('../docs-src/guide/workflows/ci.md')
  const block = guide.match(/^```yaml\n([\s\S]*?)^```$/m)[1].replaceAll('%GLADE_VERSION%', 'v9.9.9')
  assert.deepEqual(workflowCode(guide, 'v9.9.9').map(plain), fileLines(block))
  assert.throws(() => workflowCode('no workflow here', 'v9.9.9'), /no longer has a yaml workflow/)
})
