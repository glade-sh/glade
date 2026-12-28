import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitepress'
import { pageStyles } from './pageStyles'
import { shaderPlugin } from './minifyShader'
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

const homeTitle = 'Glade: run Apex, LWC and Visualforce without an org'
const homeDescription = 'Run Apex tests and anonymous Apex, and preview LWC and Visualforce, on your own computer. No org login. No deploy. Free, for macOS and Linux.'

// Every other page states its description in its own frontmatter. There is no
// generic text to fall back on: check-built-site fails a page without one.
const descriptions: Record<string, string> = {
  'index.md': homeDescription
}

const notFoundDescription = 'There is no page at this address. Get started, search the site or open Help.'

function routeFor(relativePath: string) {
  if (relativePath === 'index.md') return '/'
  return `/${relativePath.replace(/(?:^|\/)index\.md$/, '').replace(/\.md$/, '')}${relativePath.endsWith('/index.md') ? '/' : ''}`
}

function resolvedDescription(pageData: { relativePath: string; frontmatter?: Record<string, unknown> }) {
  const explicit = pageData.frontmatter?.description
  return typeof explicit === 'string' && explicit.trim()
    ? explicit.trim()
    : descriptions[pageData.relativePath] ?? (pageData.relativePath === '404.md' ? notFoundDescription : '')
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
  '/get-started', '/what-works', '/guide/installation', '/guide/known-limitations',
  '/reference/output', '/guide/plugins', '/guide/editor', '/guide/playground'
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

const fontPreloads = [
  /inter-latin-wght-normal\.[\w-]+\.woff2$/,
  /ibm-plex-mono-latin-400-normal\.[\w-]+\.woff2$/
]

// Sidebar names are the page titles.
const guideSidebar = [
  {
    text: 'Start',
    items: [
      { text: 'Get started', link: '/get-started' },
      { text: 'Install options', link: '/guide/installation' }
    ]
  },
  {
    text: 'Test and build',
    items: [
      { text: 'Guides', link: '/guide/' },
      { text: 'Run tests', link: '/guide/workflows/apex-tests' },
      { text: 'Debug in VS Code', link: '/guide/editor' },
      { text: 'Run tests in CI', link: '/guide/workflows/ci' },
      { text: 'Try anonymous Apex', link: '/guide/playground' },
      { text: 'Preview LWC', link: '/guide/workflows/lwc-preview' },
      { text: 'Preview Visualforce', link: '/guide/workflows/visualforce-preview' },
      { text: 'Work with local data', link: '/guide/workflows/local-data' }
    ]
  },
  {
    text: 'With your team',
    items: [
      { text: 'Use with AI agents', link: '/guide/ai-assisted-apex' },
      { text: 'Try it with your team', link: '/guide/tester-field-guide' },
      { text: 'Plugins', link: '/guide/plugins' }
    ]
  }
]

const whatWorksSidebar = [
  {
    text: 'What works',
    items: [
      { text: 'What works', link: '/what-works' },
      { text: 'Known limits', link: '/guide/known-limitations' },
      { text: 'Apex support', link: '/reference/apex-support' },
      { text: 'LWC support', link: '/reference/lwc-support' },
      { text: 'Visualforce support', link: '/reference/visualforce-support' }
    ]
  }
]

const referenceSidebar = [
  {
    text: 'Reference',
    items: [
      { text: 'Reference', link: '/reference/' },
      { text: 'Commands', link: '/reference/cli' },
      { text: 'Config', link: '/reference/config' },
      { text: 'Errors', link: '/reference/errors' },
      { text: 'Output and exit codes', link: '/reference/output' }
    ]
  },
  {
    text: 'Connect tools',
    items: [
      { text: 'Local API server', link: '/guide/local-api-server' },
      { text: 'Use with the sf CLI', link: '/guide/glade-orgs' },
      { text: 'Editor protocols', link: '/reference/editor-protocols' }
    ]
  },
  {
    text: 'More',
    items: [
      { text: 'Apex support', link: '/reference/apex-support' },
      { text: 'LWC support', link: '/reference/lwc-support' },
      { text: 'Visualforce support', link: '/reference/visualforce-support' },
      { text: 'LWC preview options', link: '/guide/lwc-local-shell' },
      { text: 'Project reports', link: '/guide/rich-local-workflows' },
      { text: 'How Glade works', link: '/guide/modules' }
    ]
  }
]

const helpSidebar = [
  {
    text: 'Help',
    items: [
      { text: 'Help', link: '/help/' },
      { text: 'Security', link: '/guide/security-trust' }
    ]
  }
]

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
    // A page with titleTemplate: false states its whole title.
    const title = route === '/' ? homeTitle
      : pageData.frontmatter?.titleTemplate === false ? pageData.title
        : `${pageData.title} | Glade`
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
    for (const href of pageStyles(route)) {
      generated.push(['link', { rel: 'stylesheet', href }])
    }
    if (pageData.isNotFound || noindexRoutes.has(route)) {
      generated.push(['meta', { name: 'robots', content: 'noindex' }])
    }
    const existing = Array.isArray(pageData.frontmatter?.head) ? pageData.frontmatter.head : []
    return {
      description,
      frontmatter: { ...pageData.frontmatter, head: [...existing, ...generated] }
    }
  },
  transformHtml(code, id, { assets }) {
    // VitePress fills the 404 page's own description with "Not Found".
    // It also gets no page stylesheet, which left its header overflowing at 768 px.
    if (id.endsWith('404.html')) {
      code = code.replace('<meta name="description" content="Not Found">', `<meta name="description" content="${notFoundDescription}">`)
        .replace('</head>', () => `${pageStyles('/404').map((href) => `<link rel="stylesheet" href="${href}">`).join('')}</head>`)
    }
    // Fetch the text and code fonts with the page. When one arrives late, lines
    // rewrap and everything below them jumps. The tags are the same on every page.
    const preloads = fontPreloads.map((name) => {
      const font = assets.find((asset) => name.test(asset))
      if (!font) throw new Error(`${name} is missing from the build; review the font preload in .vitepress/config.ts`)
      return `<link rel="preload" href="${font}" as="font" type="font/woff2" crossorigin="">`
    })
    return protectCodeFromEmailObfuscation(code.replace('</head>', () => `${preloads.join('')}</head>`))
  },
  lastUpdated: false,
  // Emit the page hash map and site data as a hashed asset, not an inline script,
  // so the Content-Security-Policy can name the remaining inline scripts by hash.
  metaChunk: true,
  markdown: {
    config(md) {
      // %GLADE_VERSION% in a code block is the release this site is built for.
      // Substitute it here: a Vue expression inside a block that also holds an
      // email-protection comment breaks hydration and repeats the code.
      md.core.ruler.push('glade-release', (state) => {
        for (const token of state.tokens) {
          if (token.type !== 'fence' || !token.content.includes('%GLADE_VERSION%')) continue
          const manifest = JSON.parse(readFileSync(fileURLToPath(new URL('../release-manifest.json', import.meta.url)), 'utf8'))
          token.content = token.content.replaceAll('%GLADE_VERSION%', manifest.version)
        }
      })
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
    plugins: [outlineGuard, searchRanking, shaderPlugin],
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
    ['meta', { name: 'theme-color', content: '#0a1120' }],
    ['meta', { property: 'og:site_name', content: 'Glade' }],
    ['meta', { property: 'og:image', content: 'https://glade.sh/social-card.png' }],
    ['meta', { property: 'og:image:secure_url', content: 'https://glade.sh/social-card.png' }],
    ['meta', { property: 'og:image:type', content: 'image/png' }],
    ['meta', { property: 'og:image:width', content: '1200' }],
    ['meta', { property: 'og:image:height', content: '630' }],
    ['meta', { property: 'og:image:alt', content: 'Glade. Run Apex, LWC and Visualforce without an org. Open source, macOS and Linux.' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['meta', { name: 'twitter:image', content: 'https://glade.sh/social-card.png' }],
    ['meta', { name: 'twitter:image:alt', content: 'Glade. Run Apex, LWC and Visualforce without an org. Open source, macOS and Linux.' }],
    ['meta', { name: 'glade:commit', content: buildCommit }]
  ],
  themeConfig: {
    siteTitle: 'glade.sh',
    sidebarMenuLabel: 'Pages',
    logo: { light: '/logo-mark-topo-light.svg', dark: '/logo-mark-topo.svg' },
    search: { provider: 'local' },
    nav: [
      { text: 'Get started', link: '/get-started', activeMatch: '^/(?:get-started|guide/installation)$' },
      { text: 'Guides', link: '/guide/', activeMatch: '^/guide/(?!(?:installation|known-limitations|security-trust|local-api-server|glade-orgs|lwc-local-shell|rich-local-workflows|modules)$)' },
      { text: 'What works', link: '/what-works', activeMatch: '^/(?:what-works|guide/known-limitations)$' },
      { text: 'Reference', link: '/reference/', activeMatch: '^/(?:reference/|guide/(?:local-api-server|glade-orgs|lwc-local-shell|rich-local-workflows|modules)$)' },
      { text: 'Help', link: '/help/', activeMatch: '^/(?:help/|guide/security-trust$)' },
      { text: 'GitHub', link: 'https://github.com/glade-sh/glade' }
    ],
    sidebar: {
      '/what-works': whatWorksSidebar,
      '/get-started': guideSidebar,
      // Single pages come before '/guide/'. VitePress sorts these keys only by their number of slashes,
      // so among equals the first match wins.
      '/guide/known-limitations': whatWorksSidebar,
      '/guide/local-api-server': referenceSidebar,
      '/guide/glade-orgs': referenceSidebar,
      '/guide/lwc-local-shell': referenceSidebar,
      '/guide/rich-local-workflows': referenceSidebar,
      '/guide/modules': referenceSidebar,
      '/guide/security-trust': helpSidebar,
      '/guide/': [...guideSidebar],
      '/reference/': [...referenceSidebar],
      '/help/': [...helpSidebar],
      '/maintainer/': [
      {
        text: 'Contributors',
        items: [
          { text: 'Contributors', link: '/maintainer/' },
          { text: 'Extend runtime support', link: '/maintainer/extend-runtime' },
          { text: 'Release runbook', link: '/maintainer/release' },
          { text: 'Develop the VS Code extension', link: '/maintainer/editor-extension' },
          { text: 'glade-tools', link: '/maintainer/glade-tools' },
          { text: 'Plugin runtime', link: '/maintainer/plugin-runtime' }
        ]
      }
      ]
    },
    footer: {
      message: '<a href="/help/">Help</a>&nbsp;· <a href="/guide/security-trust">Security</a>&nbsp;· <a href="https://github.com/glade-sh/glade/releases">Releases</a>&nbsp;· <a href="https://github.com/glade-sh/glade/issues">Report a bug</a>&nbsp;· <a href="/maintainer/">Contribute</a><br><a href="https://github.com/glade-sh/glade/blob/main/LICENSE">Apache-2.0</a>. Glade is an independent project, not affiliated with or endorsed by Salesforce. Salesforce and Apex are trademarks of Salesforce, Inc.'
    }
  }
})
