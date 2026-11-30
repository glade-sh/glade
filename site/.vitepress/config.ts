import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitepress'
import routeManifest from '../routes.json'

const tunnelAllowedHosts = [
  '.trycloudflare.com',
  '.ngrok-free.app',
  '.ngrok.app',
  '.ngrok.io'
]

function isVueUsePureAnnotationWarning(warning: { code?: string; id?: string; message?: string }) {
  return (
    warning.code === 'INVALID_ANNOTATION' &&
    warning.id?.includes('@vueuse/core') &&
    warning.message?.includes('#__PURE__')
  )
}

const noindexRoutes = new Set(
  routeManifest.routes
    .filter((entry) => entry.classification === 'noindex' || entry.classification === 'redirect')
    .map((entry) => entry.route)
)
const buildCommit = process.env.CF_PAGES_COMMIT_SHA || process.env.GITHUB_SHA || 'local-preview'

const homeDescription = 'Check, test and debug Apex, and preview LWC and Visualforce, from your Salesforce DX project.'

const descriptions: Record<string, string> = {
  'index.md': homeDescription,
  'guide/index.md': 'Install Glade, run a small local Apex test, or choose a workflow for your Salesforce DX project. Find support boundaries and recovery steps.',
  'guide/installation.md': 'Choose a Glade release for macOS or Linux, review the installer, verify downloads, and resolve PATH or platform setup problems.',
  'guide/quickstart.md': 'Choose a small sample, a local browser example, or your own Salesforce DX project. Check the named test and executed count before moving on.',
  'guide/workflows.md': 'Choose a local Glade workflow for Apex tests, debugging, local data, UI previews, or CI.',
  'guide/known-limitations.md': 'Review known limits for Apex, automation, local data, permissions, and LWC and Visualforce previews.',
  'guide/support-map.md': 'Read supported local Apex paths, deterministic models, named limitations, and behaviors that still need Salesforce validation.',
  'guide/workbench.md': 'Explore local capability boundaries and replay prepared workflow output. This website does not execute Apex; run Glade locally for execution.',
  'guide/security-trust.md': 'Review local execution boundaries, private vulnerability reporting, and fail-closed download verification before using a Glade release.',
  'reference/cli.md': 'Look up Glade command behavior, flags, output formats, configuration, and local Salesforce compatibility.',
  'help/index.md': 'Diagnose a Glade project, test, editor, data or CI problem and follow a safe recovery path.',
  'help/troubleshooting.md': 'Diagnose project discovery, installation, test selection and editor problems. Follow scoped recovery steps and report a sanitized reproduction.',
  'maintainer/index.md': 'Improve a focused local workflow, documentation or accessibility. Find the right repository and distinguish implementation from compatibility evidence.'
}

function routeFor(relativePath: string) {
  if (relativePath === 'index.md') return '/'
  return `/${relativePath.replace(/(?:^|\/)index\.md$/, '').replace(/\.md$/, '')}${relativePath.endsWith('/index.md') ? '/' : ''}`
}

function descriptionFor(relativePath: string, title: string) {
  if (descriptions[relativePath]) return descriptions[relativePath]
  if (relativePath === '404.md') return 'No page is filed at this address. Browse the documentation or return home.'
  const sentence = /[.?!]$/.test(title) ? title : `${title}.`
  if (relativePath.startsWith('help/')) {
    return relativePath === 'help/troubleshooting.md'
      ? `${sentence} Follow the shortest diagnostic and recovery path.`
      : `${sentence} Follow a focused task guide with expected Glade results.`
  }
  if (relativePath.startsWith('reference/')) {
    return `${sentence} Find exact Glade behavior, supported local paths, and the boundary with Salesforce.`
  }
  if (relativePath.startsWith('guide/workflows/')) {
    return `${sentence} Follow the local workflow with commands, expected results, and Salesforce boundaries.`
  }
  if (relativePath.startsWith('maintainer/')) {
    return `${sentence} Use the checked Glade maintainer runbook and repository commands.`
  }
  return `${sentence} Understand the Glade task, complete the local work, and identify when Salesforce is required.`
}

function resolvedDescription(pageData: { relativePath: string; title: string; frontmatter?: Record<string, unknown> }) {
  const explicit = pageData.frontmatter?.description
  return typeof explicit === 'string' && explicit.trim()
    ? explicit.trim()
    : descriptionFor(pageData.relativePath, pageData.title)
}

// PNG stores its pixel size in the IHDR chunk. Fixed image dimensions reserve
// the layout box before a lazy screenshot loads.
function pngSize(publicPath: string) {
  try {
    const header = readFileSync(fileURLToPath(new URL(`../docs-src/public${publicPath}`, import.meta.url))).subarray(0, 24)
    if (header.toString('latin1', 1, 4) !== 'PNG') return null
    return { width: header.readUInt32BE(16), height: header.readUInt32BE(20) }
  } catch {
    return null
  }
}

// VitePress throttles the outline's scroll handler, so one call can land after
// the docs page unmounts and read a marker that is gone. Return early instead.
const outlineGuard = {
  name: 'glade-outline-unmount-guard',
  enforce: 'pre' as const,
  transform(code: string, id: string) {
    if (!id.includes('/theme-default/composables/outline.js')) return
    const head = 'function activateLink(hash) {'
    if (!code.includes(head)) throw new Error('VitePress outline changed; review the unmount guard in .vitepress/config.ts')
    return code.replace(head, `${head}\n        if (!container.value || !marker.value) return;`)
  }
}

// Local search ranks by title and text only. Rank a page's own entry and the
// task pages above sections that happen to share a word, and rank contributor
// pages below the user guide. VitePress serializes theme config to JSON, so a
// ranking function cannot be set there. Patch the search box defaults instead.
const searchTaskPages = [
  '/guide/installation', '/guide/quickstart', '/guide/support-map', '/guide/known-limitations',
  '/guide/automation', '/guide/plugins', '/guide/editor', '/guide/playground',
  '/reference/json-schema'
]
const searchRanking = {
  name: 'glade-search-ranking',
  enforce: 'pre' as const,
  transform(code: string, id: string) {
    if (id.includes('?') || !id.includes('/theme-default/components/VPLocalSearchBox.vue')) return
    const boost = 'boost: { title: 4, text: 2, titles: 1 },'
    if (!code.includes(boost)) throw new Error('VitePress search box changed; review the ranking patch in .vitepress/config.ts')
    const rank = `boostDocument: (id: string, _term: string, stored: { titles: string[] }) => {
            const page = id.split('#')[0]
            const group = page.startsWith('/maintainer/') ? 0.5
              : ${JSON.stringify(searchTaskPages)}.includes(page) || page.startsWith('/guide/workflows/') ? 1.5 : 1
            return (stored.titles.length === 0 ? 1.6 : 1) * group
          },`
    return code.replace(boost, `${boost}\n          ${rank}`)
  }
}

// Cloudflare Email Address Obfuscation rewrites name@version tokens in code
// (for example "@scope/pkg@1.2.0") into an email-protection link. It skips
// everything between these comments. Vue strips comments from compiled
// templates, so insert them into the built HTML. They go inside the <code>
// element, not around it, so sibling counts that Vue uses to hydrate static
// markup stay the same, and they are not part of textContent (copy buttons).
const emailOffOpen = '<!--email_off-->'
const emailOffClose = '<!--/email_off-->'
function protectCodeFromEmailObfuscation(html: string) {
  return html
    .split(/(<script\b[\s\S]*?<\/script>)/)
    .map((part, index) =>
      index % 2
        ? part
        : part.replace(/(<code\b[^>]*>)([\s\S]*?)(<\/code>)/g, (match, open, body, close) =>
            body.includes('@') ? `${open}${emailOffOpen}${body}${emailOffClose}${close}` : match
          )
    )
    .join('')
}

export default defineConfig({
  title: 'Glade',
  description: homeDescription,
  base: '/',
  srcDir: 'docs-src',
  outDir: '.vitepress/dist',
  cleanUrls: true,
  appearance: true,
  // Keep reference catalogs and demo code off unrelated reading routes.
  router: { prefetchLinks: false },
  sitemap: {
    hostname: 'https://glade.sh',
    transformItems: (items) => items.filter((item) => !noindexRoutes.has(new URL(item.url, 'https://glade.sh').pathname))
  },
  // Route-dependent tags live in frontmatter head. VitePress writes them into
  // the built HTML and swaps them on client-side navigation; transformHead
  // output is static and would go stale after the first SPA navigation.
  transformPageData(pageData) {
    const route = routeFor(pageData.relativePath)
    const canonical = `https://glade.sh${route}`
    const title = route === '/' ? 'Glade — Local Apex Runtime for Salesforce Developers' : `${pageData.title} | Glade`
    const description = resolvedDescription(pageData)
    const type = route === '/' ? 'website' : 'article'
    const generated: [string, Record<string, string>][] = [
      ['link', { rel: 'canonical', href: canonical }],
      ['meta', { property: 'og:title', content: title }],
      ['meta', { property: 'og:description', content: description }],
      ['meta', { property: 'og:type', content: type }],
      ['meta', { property: 'og:url', content: canonical }],
      ['meta', { name: 'twitter:title', content: title }],
      ['meta', { name: 'twitter:description', content: description }]
    ]
    if (pageData.isNotFound || noindexRoutes.has(route)) {
      generated.push(['meta', { name: 'robots', content: 'noindex' }])
    }
    const existing = Array.isArray(pageData.frontmatter?.head) ? pageData.frontmatter.head : []
    return {
      description,
      frontmatter: { ...pageData.frontmatter, head: [...existing, ...generated] }
    }
  },
  transformHtml(code, id) {
    // VitePress fills the 404 page's own description with "Not Found".
    if (id.endsWith('404.html')) {
      code = code.replace('<meta name="description" content="Not Found">', `<meta name="description" content="${descriptionFor('404.md', '')}">`)
    }
    return protectCodeFromEmailObfuscation(code)
  },
  lastUpdated: false,
  // Emit the page hash map and site data as a hashed asset, not an inline script,
  // so the Content-Security-Policy can name the remaining inline scripts by hash.
  metaChunk: true,
  markdown: {
    config(md) {
      const image = md.renderer.rules.image!
      md.renderer.rules.image = (tokens, index, options, env, self) => {
        const token = tokens[index]
        const size = pngSize(token.attrGet('src') || '')
        if (size) {
          token.attrSet('width', String(size.width))
          token.attrSet('height', String(size.height))
        }
        token.attrSet('loading', 'lazy')
        token.attrSet('decoding', 'async')
        return image(tokens, index, options, env, self)
      }
    }
  },
  vite: {
    plugins: [outlineGuard, searchRanking],
    server: {
      allowedHosts: tunnelAllowedHosts
    },
    preview: {
      allowedHosts: tunnelAllowedHosts
    },
    build: {
      rollupOptions: {
        onwarn(warning, warn) {
          if (isVueUsePureAnnotationWarning(warning)) return
          warn(warning)
        }
      }
    }
  },
  head: [
    ['link', { rel: 'icon', type: 'image/x-icon', sizes: '32x32', href: '/favicon.ico' }],
    ['link', { rel: 'apple-touch-icon', sizes: '180x180', href: '/apple-touch-icon.png' }],
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/logo-mark-topo.svg' }],
    ['meta', { name: 'theme-color', content: '#0b1119' }],
    ['meta', { property: 'og:site_name', content: 'Glade' }],
    ['meta', { property: 'og:image', content: 'https://glade.sh/social-card.png' }],
    ['meta', { property: 'og:image:secure_url', content: 'https://glade.sh/social-card.png' }],
    ['meta', { property: 'og:image:type', content: 'image/png' }],
    ['meta', { property: 'og:image:width', content: '1200' }],
    ['meta', { property: 'og:image:height', content: '630' }],
    ['meta', { property: 'og:image:alt', content: 'Glade. Test your Apex before you deploy it. Open source, macOS and Linux.' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['meta', { name: 'twitter:image', content: 'https://glade.sh/social-card.png' }],
    ['meta', { name: 'twitter:image:alt', content: 'Glade. Test your Apex before you deploy it. Open source, macOS and Linux.' }],
    ['meta', { name: 'glade:commit', content: buildCommit }]
  ],
  themeConfig: {
    siteTitle: 'glade.sh',
    logo: { light: '/logo-mark-topo-light.svg', dark: '/logo-mark-topo.svg' },
    search: { provider: 'local' },
    nav: [
      { text: 'Docs', link: '/guide/', activeMatch: '^/guide/(?!workflows(?:/|$)|support-map$|known-limitations$|workbench$|installation$)' },
      { text: 'Guides', link: '/guide/workflows', activeMatch: '^/guide/workflows(?:/|$)' },
      { text: 'Reference', link: '/reference/cli', activeMatch: '^/reference/' },
      { text: 'Compatibility', link: '/guide/support-map', activeMatch: '^/guide/(?:support-map|known-limitations|workbench)$' },
      { text: 'Help', link: '/help/', activeMatch: '^/help/' },
      { text: 'Install', link: '/guide/installation' }
    ],
    sidebar: {
      '/guide/': [
      {
        text: 'Start',
        items: [
          { text: 'Documentation home', link: '/guide/' },
          { text: 'What is Glade?', link: '/guide/overview' },
          { text: 'Installation', link: '/guide/installation' },
          { text: 'Quickstart', link: '/guide/quickstart' },
          { text: 'Choose a Glade workflow', link: '/guide/workflows' }
        ]
      },
      {
        text: 'Workflows',
        items: [
          { text: 'Run Apex tests', link: '/guide/workflows/apex-tests' },
          { text: 'Debug Apex', link: '/guide/workflows/debug-apex' },
          { text: 'Use the local Playground', link: '/guide/playground' },
          { text: 'Work with local data', link: '/guide/workflows/local-data' },
          { text: 'Preview LWC locally', link: '/guide/workflows/lwc-preview' },
          { text: 'Preview Visualforce locally', link: '/guide/workflows/visualforce-preview' },
          { text: 'Use Glade in VS Code', link: '/guide/editor' },
          { text: 'Glade CI quickstart', link: '/guide/workflows/ci' }
        ]
      },
      {
        text: 'Compatibility and trust',
        collapsed: true,
        items: [
          { text: 'What Glade runs locally', link: '/guide/support-map' },
          { text: 'Known limitations', link: '/guide/known-limitations' },
          { text: 'Website capability explorer', link: '/guide/workbench' },
          { text: 'Security & trust', link: '/guide/security-trust' },
          { text: 'Pilot Glade on a real project', link: '/guide/tester-field-guide' },
          { text: 'How Glade works', link: '/guide/modules' }
        ]
      },
      {
        text: 'Command line and CI',
        collapsed: true,
        items: [
          { text: 'CLI output modes', link: '/guide/cli-output' },
          { text: 'Automation and JSON', link: '/guide/automation' },
          { text: 'Run only affected tests', link: '/guide/affected-tests' },
          { text: 'Test startup cache', link: '/guide/test-startup-cache' },
          { text: 'CI reports and artifacts', link: '/guide/ci-artifacts' },
          { text: 'Reports and package artifacts', link: '/guide/rich-local-workflows' }
        ]
      },
      {
        text: 'Advanced',
        collapsed: true,
        items: [
          { text: 'Built-in examples', link: '/guide/examples' },
          { text: 'Run local Salesforce API routes', link: '/guide/local-api-server' },
          { text: 'Use Glade as an sf target', link: '/guide/glade-orgs' },
          { text: 'AI-assisted Apex with Glade', link: '/guide/ai-assisted-apex' },
          { text: 'Build Glade from source', link: '/guide/build-from-source' },
          { text: 'Plugins', link: '/guide/plugins' },
          { text: 'Install and manage plugins', link: '/guide/plugins/install-manage' },
          { text: 'Plugin lock files and CI', link: '/guide/plugins/lock-ci' },
          { text: 'First-party plugins', link: '/guide/plugins/first-party' }
        ]
      }
      ],
      '/reference/': [
      {
        text: 'Commands and output',
        items: [
          { text: 'CLI reference', link: '/reference/cli' },
          { text: 'Config reference', link: '/reference/config' },
          { text: 'Error codes', link: '/reference/errors' },
          { text: 'JSON envelope reference', link: '/reference/json-schema' }
        ]
      },
      {
        text: 'Support matrices',
        items: [
          { text: 'Apex language compatibility', link: '/reference/apex-language-compatibility' },
          { text: 'Apex support map', link: '/reference/apex-support' },
          { text: 'LWC support matrix', link: '/reference/lwc-support' },
          { text: 'Visualforce support matrix', link: '/reference/visualforce-support' }
        ]
      },
      {
        text: 'Protocols and local API',
        items: [
          { text: 'LSP reference', link: '/reference/lsp' },
          { text: 'DAP reference', link: '/reference/dap' },
          { text: 'Local API routes', link: '/reference/local-api-routes' }
        ]
      }
      ],
      '/help/': [
      {
        text: 'Help',
        items: [
          { text: 'Help home', link: '/help/' },
          { text: 'Fix a problem', link: '/help/troubleshooting' }
        ]
      },
      {
        text: 'Illustrated walkthroughs',
        collapsed: true,
        items: [
          { text: 'Illustrated first check', link: '/help/first-local-check' },
          { text: 'Run one Apex test locally', link: '/help/run-one-apex-test' },
          { text: 'Debug Apex in VS Code with breakpoints', link: '/help/debug-apex-vscode' },
          { text: 'Use anonymous Apex scratch in VS Code', link: '/help/anonymous-apex-scratch' },
          { text: 'Work with local data environments', link: '/help/local-data-environments' },
          { text: 'Run changed tests before a PR', link: '/help/changed-tests-before-pr' },
          { text: 'Set up a Glade org and import data with sf', link: '/help/glade-org-sf-data-import' },
          { text: 'Profile an Apex debug log', link: '/help/profile-apex-debug-log' },
          { text: 'CI walkthrough', link: '/help/ci-setup' }
        ]
      }
      ],
      '/maintainer/': [
      {
        text: 'Contributors',
        items: [
          { text: 'Contributors home', link: '/maintainer/' },
          { text: 'Extend runtime support', link: '/maintainer/extend-runtime' },
          { text: 'Release runbook', link: '/maintainer/release' },
          { text: 'Develop and package the VS Code extension', link: '/maintainer/editor-extension' },
          { text: 'glade-tools', link: '/maintainer/glade-tools' },
          { text: 'Plugin runtime', link: '/maintainer/plugin-runtime' }
        ]
      }
      ]
    },
    socialLinks: [
      { icon: 'github', link: 'https://github.com/glade-sh/glade' }
    ],
    footer: {
      message: 'Glade is an independent project and is not affiliated with, sponsored by, or endorsed by Salesforce. Salesforce and Apex are trademarks of Salesforce, Inc. · <a href="/maintainer/">Contributors</a> · <a href="/guide/security-trust">Security</a> · <a href="https://github.com/glade-sh/glade/releases">Releases</a> · <a href="https://github.com/glade-sh/glade/blob/main/LICENSE">Apache-2.0</a>',
      copyright: 'Copyright 2026 Matt Simonis.'
    }
  }
})
