import type { Theme } from 'vitepress'
import { pageStyles } from '../pageStyles'
import DefaultTheme from 'vitepress/theme-without-fonts'
import { defineAsyncComponent, h } from 'vue'
import { useData } from 'vitepress'
import '@fontsource-variable/inter/wght.css'
import '@fontsource/ibm-plex-mono/400.css'
import '@fontsource/ibm-plex-mono/500.css'
import './styles/base.css'
import './styles/tokens.css'
import './styles/trace.css'
import ArticleContext from './ArticleContext.vue'
import DocsEnhancer from './DocsEnhancer.vue'
import GladeNotFound from './GladeNotFound.vue'

// VitePress scrolls to the new anchor as soon as it replaces the article.
// Warm missing styles before that swap so late CSS cannot move the target.
function preloadStyle(href: string) {
  if (document.head.querySelector('link[rel="stylesheet"][href="' + href + '"]')) return
  return new Promise<void>(resolve => {
    const link = document.createElement('link')
    link.rel = 'preload'
    link.as = 'style'
    link.href = href
    link.onload = link.onerror = () => {
      link.remove()
      resolve()
    }
    document.head.append(link)
  })
}

export default {
  extends: DefaultTheme,
  enhanceApp({ app, router }) {
    if (typeof document !== 'undefined') {
      let latest = 0
      router.onBeforePageLoad = async url => {
        const request = ++latest
        const path = new URL(url, location.href).pathname
        await Promise.all(pageStyles(path).map(preloadStyle))
        return request === latest
      }
    }
    app.component('GladeEditorWorkbench', defineAsyncComponent(() => import('./GladeEditorWorkbench.vue')))
    app.component('GladeSupportExplorer', defineAsyncComponent(() => import('./GladeSupportExplorer.vue')))
  },
  Layout() {
    const { frontmatter } = useData()
    // Keep VitePress layout watchers mounted across home/docs navigation.
    // The homepage's layout:false uses its native bare-Content branch.
    return h(DefaultTheme.Layout, { class: frontmatter.value.gladeHomepage ? undefined : 'glade-docs' }, {
      'doc-before': () => h(ArticleContext),
      'not-found': () => h(GladeNotFound),
      'layout-bottom': () => h(DocsEnhancer)
    })
  }
} satisfies Theme
