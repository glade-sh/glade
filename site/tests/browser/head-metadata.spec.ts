import { expect, test, type Page } from '@playwright/test'

// Route-dependent head tags must follow the SPA route, stay unique, and match
// the statically built HTML for a direct load.
test.skip(({ viewport }) => (viewport?.width ?? 0) < 1200, 'navigation uses the desktop nav bar')

const SELECTORS = {
  canonical: 'link[rel="canonical"]',
  ogUrl: 'meta[property="og:url"]',
  ogTitle: 'meta[property="og:title"]',
  ogDescription: 'meta[property="og:description"]',
  ogType: 'meta[property="og:type"]',
  twTitle: 'meta[name="twitter:title"]',
  twDescription: 'meta[name="twitter:description"]',
  robots: 'meta[name="robots"]'
}

async function snapshot(page: Page) {
  return page.evaluate((selectors) => {
    const out: Record<string, { count: number; value: string | null }> = {}
    for (const [key, selector] of Object.entries(selectors)) {
      const nodes = [...document.head.querySelectorAll(selector)]
      out[key] = {
        count: nodes.length,
        value: nodes[0] ? nodes[0].getAttribute('href') ?? nodes[0].getAttribute('content') : null
      }
    }
    return { ...out, title: { count: 1, value: document.title } }
  }, SELECTORS)
}

// Wait for the route's tags to settle, then assert values and uniqueness.
// `title` is the expected social title; it defaults to the document title,
// which VitePress also updates on navigation.
async function expectRoute(page: Page, route: string, indexable: boolean, title?: string) {
  const url = `https://glade.sh${route}`
  await expect.poll(async () => {
    const s = await snapshot(page)
    return s.canonical.value === url && s.ogTitle.value === (title ?? s.title.value)
  }, { message: `${route} head tags settle` }).toBe(true)
  const s = await snapshot(page)
  for (const key of ['canonical', 'ogUrl', 'ogTitle', 'ogDescription', 'ogType', 'twTitle', 'twDescription'] as const) {
    expect(s[key].count, `${route} ${key} count`).toBe(1)
  }
  expect(s.ogUrl.value).toBe(url)
  expect(s.twTitle.value).toBe(s.ogTitle.value)
  expect(s.ogDescription.value).toBeTruthy()
  expect(s.twDescription.value).toBe(s.ogDescription.value)
  expect(await page.locator('meta[name="description"]').count(), `${route} description meta count`).toBe(1)
  expect(s.robots.count, `${route} robots count`).toBe(indexable ? 0 : 1)
  if (!indexable) expect(s.robots.value).toBe('noindex')
  return s
}

test('route metadata follows client-side navigation without duplicates', async ({ page }) => {
  await page.goto('/guide/plugins/install-manage')
  const install = await expectRoute(page, '/guide/plugins/install-manage', true)

  await page.locator('.VPNavBarMenu a[href="/guide/support-map"]').click()
  const support = await expectRoute(page, '/guide/support-map', true)
  expect(support.ogTitle.value).not.toBe(install.ogTitle.value)
  expect(support.ogDescription.value).not.toBe(install.ogDescription.value)

  await page.goBack()
  await expectRoute(page, '/guide/plugins/install-manage', true, install.ogTitle.value!)
  await page.goForward()
  await expectRoute(page, '/guide/support-map', true, support.ogTitle.value!)
})

test('contributor noindex policy does not leak across routes', async ({ page }) => {
  await page.goto('/guide/build-from-source')
  const start = await expectRoute(page, '/guide/build-from-source', true)
  await page.locator('main a[href="/maintainer/"]').first().click()
  const maintainer = await expectRoute(page, '/maintainer/', false)
  await page.locator('.VPNavBarMenu a[href="/guide/support-map"]').click()
  await expectRoute(page, '/guide/support-map', true)
  await page.goBack()
  await expectRoute(page, '/maintainer/', false, maintainer.ogTitle.value!)
  await page.goBack()
  await expectRoute(page, '/guide/build-from-source', true, start.ogTitle.value!)
})

test('home page custom layout hands metadata to docs routes and back', async ({ page }) => {
  const homeTitle = 'Glade — Local Apex Runtime for Salesforce Developers'
  await page.goto('/')
  expect((await expectRoute(page, '/', true, homeTitle)).ogType.value).toBe('website')
  await page.locator('main a[href="/guide/quickstart#_1-install-and-verify"]').click()
  const quick = await expectRoute(page, '/guide/quickstart', true)
  expect(quick.ogType.value).toBe('article')
  await page.locator('.VPNavBarMenu a[href="/reference/cli"]').click()
  await expectRoute(page, '/reference/cli', true)
  await page.goBack()
  await expectRoute(page, '/guide/quickstart', true, quick.ogTitle.value!)
  await page.goBack()
  expect((await expectRoute(page, '/', true, homeTitle)).ogType.value).toBe('website')
})
