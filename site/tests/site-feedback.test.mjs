import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

async function source(path) {
  return readFile(new URL(path, import.meta.url), 'utf8').catch(() => '')
}

const [
  packageJSON,
  syncReleaseManifest,
  gitignore,
  home,
  config,
  getStarted,
  workflows,
  help,
  routesSource,
  writeSiteBuild,
  builtSiteCheck,
  postdeploySmoke,
  supportExplorer,
  themeIndex,
  homeCSS,
  themeCSS,
  editorGuide,
  lspReference,
  dapReference,
  editorMaintainer,
  playground
] = await Promise.all([
  source('../package.json'),
  source('../scripts/sync-release-manifest.mjs'),
  source('../.gitignore'),
  Promise.all(['GladeHome', 'sections/HomeFooter'].map(name => source(`../.vitepress/theme/home/${name}.vue`))).then(parts => parts.join('\n')),
  source('../.vitepress/config.ts'),
  source('../docs-src/get-started.md'),
  source('../docs-src/guide/index.md'),
  source('../docs-src/help/index.md'),
  source('../routes.json'),
  source('../scripts/write-site-build.mjs'),
  source('../scripts/check-built-site.mjs'),
  source('../scripts/postdeploy-smoke.mjs'),
  source('../.vitepress/theme/GladeSupportExplorer.vue'),
  source('../.vitepress/theme/index.ts'),
  source('../.vitepress/theme/home/home.css'),
  source('../.vitepress/theme/custom.css'),
  source('../docs-src/guide/editor.md'),
  source('../docs-src/reference/editor-protocols.md'),
  source('../docs-src/reference/editor-protocols.md'),
  source('../docs-src/maintainer/editor-extension.md'),
  source('../docs-src/guide/playground.md')
])

test('stable release and deployed commit share one generated site-build contract', () => {
  assert.match(syncReleaseManifest, /https:\/\/downloads\.glade\.sh\/latest\/release-manifest\.json/)
  assert.match(syncReleaseManifest, /manifest\.channel, 'stable'/)
  assert.match(syncReleaseManifest, /\['darwin\/amd64', 'darwin\/arm64', 'linux\/amd64', 'linux\/arm64'\]/)
  assert.match(JSON.parse(packageJSON).scripts['build:site'], /^node scripts\/sync-release-manifest\.mjs && /)
  assert.match(gitignore, /^release-manifest\.json$/m)
  assert.match(home, /import releaseManifest from '(?:\.\.\/)+release-manifest\.json'/)
  assert.doesNotMatch(home, /releases\/tag\/v\d+\.\d+\.\d+|>v\d+\.\d+\.\d+</)
  assert.match(packageJSON, /write-site-build\.mjs/)
  assert.match(writeSiteBuild, /site-build\.json/)
  assert.match(writeSiteBuild, /releaseVersion/)
  assert.match(writeSiteBuild, /CF_PAGES_COMMIT_SHA/)
  assert.match(builtSiteCheck, /site-build\.json/)
})

test('postdeploy smoke reconciles homepage, live manifest, latest release, checksums, and assets', () => {
  for (const contract of [
    /site-build\.json/,
    /releases\/latest/,
    /SHA256SUMS\.txt/,
    /manifestPayload\.assets/,
    /releaseVersion/,
    /primary CTA/i,
    /malformed copy token/i
  ]) assert.match(postdeploySmoke, contract)
})

test('navigation uses jobs, one canonical surface location, and separate recovery', () => {
  for (const label of ['Guides', 'Reference', 'What works', 'Help', 'Get started']) {
    assert.match(config, new RegExp(`text: '${label}'`))
  }
  assert.match(config, /\{ text: 'Help', link: '\/help\/', activeMatch: '[^']+' \}/)
  assert.match(config, /\{ text: 'Guides', link: '\/guide\/' \}/)
  assert.match(themeCSS, /VPNavBarMenuLink\[href="\/get-started"\]/)
  for (const link of ['/guide/playground', '/guide/plugins', '/guide/editor']) {
    assert.equal(config.split(`link: '${link}'`).length - 1, 1, `${link} should have one canonical sidebar location`)
  }
  assert.match(help, /^# Help$/m)
  assert.match(help, /What works/)
  assert.match(help, /\/guide\/security-trust#report-a-vulnerability/)
})

test('guides index keeps the debug and anonymous Apex destinations', () => {
  assert.match(workflows, /\[Debug in VS Code\]\(\/guide\/editor\)/);
  assert.match(workflows, /\[Try anonymous Apex\]\(\/guide\/playground\)/);
});

test('support explorer is generated, searchable, status-filterable, and announced', () => {
  assert.match(themeIndex, /GladeSupportExplorer/)
  assert.match(supportExplorer, /editorSupportCatalog/)
  assert.match(supportExplorer, /editorSupportCatalog\.rows/)
  assert.match(supportExplorer, /type="search"/)
  assert.match(supportExplorer, /aria-live="polite"/)
  assert.match(supportExplorer, /Runs locally with limits/)
  assert.match(supportExplorer, /Requires Salesforce/)
})

test('editor user workflow is separate from protocol and extension development reference', () => {
  assert.match(editorGuide, /^# Debug in VS Code/m)
  assert.match(editorGuide, /run-one-apex-test-03-test-explorer\.png/)
  assert.doesNotMatch(editorGuide, /npm --prefix contrib\/vscode-glade/)
  assert.match(lspReference, /^## Language server \(LSP\)/m)
  assert.match(lspReference, /glade lsp --project \./)
  assert.match(dapReference, /^## Debug adapter \(DAP\)/m)
  assert.match(dapReference, /glade dap --project/)
  assert.match(editorMaintainer, /^# Develop the VS Code extension/m)
  assert.match(editorMaintainer, /npm --prefix contrib\/vscode-glade run package/)
  for (const route of ['/reference/editor-protocols', '/maintainer/editor-extension']) {
    assert.match(routesSource, new RegExp(`"route": "${route}"`))
  }
})

test('the anonymous Apex page shows the command, a real product view and reset', () => {
  assert.match(playground, /playground-overview\.png/)
  assert.match(playground, /glade exec "System\.debug\('Hi'\);"/)
  assert.match(playground, /nothing is saved unless you name a database/)
  assert.match(playground, /reset-on-start/)
})

test('built content and narrow layouts guard copy integrity and reflow', () => {
  assert.match(builtSiteCheck, /malformed angle-bracket placeholder/)
  assert.match(builtSiteCheck, /duplicate id/)
  assert.match(homeCSS, /@media \(max-width:359px\)/)
  assert.match(themeCSS, /support-explorer/)
})
