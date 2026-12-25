import AxeBuilder from '@axe-core/playwright'
import { readFileSync } from 'node:fs'
import { expect, test, type Page } from '@playwright/test'

const representativeRoutes = [
  '/',
  '/guide/',
  '/guide/installation',
  '/get-started',
  '/what-works',
  '/guide/security-trust',
  '/reference/cli',
  '/help/'
]

function observeBrowserErrors(page: Page) {
  const errors: string[] = []
  page.on('console', (message) => {
    if (message.type() === 'error') errors.push(message.text())
  })
  page.on('pageerror', (error) => errors.push(error.message))
  return errors
}

function contrastRatio(foreground: string, background: string) {
  const rgb = (color: string) => color.match(/\d+(?:\.\d+)?/g)!.slice(0, 3).map((value) => Number(value) * (color.startsWith('color(srgb') ? 255 : 1))
  const luminance = (color: string) => rgb(color).map((channel) => {
    const value = channel / 255
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4
  }).reduce((total, channel, index) => total + channel * [0.2126, 0.7152, 0.0722][index], 0)
  const [first, second] = [luminance(foreground), luminance(background)].sort((a, b) => b - a)
  return (first + 0.05) / (second + 0.05)
}

async function expectNoHorizontalOverflow(page: Page) {
  const dimensions = await page.evaluate(() => ({
    viewport: document.documentElement.clientWidth,
    page: document.documentElement.scrollWidth
  }))
  expect(dimensions.page).toBeLessThanOrEqual(dimensions.viewport + 1)
}

test('homepage keeps its title, social card, next step and release links', async ({ page }) => {
  const errors = observeBrowserErrors(page)
  const title = 'Glade: run Apex, LWC and Visualforce without an org'
  await page.goto('/')
  await expect(page).toHaveTitle(title)
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute('href', 'https://glade.sh/')
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', title)
  await expect(page.locator('meta[property="og:image"]')).toHaveAttribute('content', 'https://glade.sh/social-card.png')
  await expect(page.locator('link[rel="icon"][sizes="32x32"]')).toHaveAttribute('href', '/favicon.ico')
  await expect(page.locator('link[rel="apple-touch-icon"]')).toHaveAttribute('href', '/apple-touch-icon.png')
  await expect(page.getByRole('main')).toHaveCount(1)
  await expect(page.locator('.hero .btn')).toHaveAttribute('href', '/get-started')
  await expect(page.locator('.home-footer').getByRole('link', { name: 'Releases' })).toHaveAttribute('href', /\/releases\/tag\/v\d+\.\d+\.\d+$/)
  await expectNoHorizontalOverflow(page)
  expect(errors).toEqual([])
})

test('frontmatter descriptions stay aligned across normal and social metadata', async ({ page }) => {
  await page.goto('/help/')
  const expected = 'Fix a missing command, an empty test run or a result that differs from Salesforce.'
  await expect(page.locator('meta[name="description"]')).toHaveAttribute('content', expected)
  await expect(page.locator('meta[property="og:description"]')).toHaveAttribute('content', expected)
  await expect(page.locator('meta[name="twitter:description"]')).toHaveAttribute('content', expected)
})

test('header Get started link stays compact while mobile navigation keeps a full touch target', async ({ page }) => {
  await page.goto('/guide/')
  const desktopInstall = page.locator('.VPNavBarMenuLink[href="/get-started"]')
  if (await desktopInstall.isVisible()) {
    const box = await desktopInstall.boundingBox()
    expect(box?.height).toBeLessThanOrEqual(40)
  } else {
    await page.getByRole('button', { name: 'Site navigation' }).click()
    const mobileInstall = page.locator('.VPNavScreen').getByRole('link', { name: 'Get started', exact: true })
    const box = await mobileInstall.boundingBox()
    expect(box?.height).toBeGreaterThanOrEqual(44)
  }
})

test('primary documentation routes use one shared background treatment', async ({ page }) => {
  const backgrounds = []
  for (const route of ['/guide/', '/guide/playground', '/reference/cli', '/help/', '/what-works', '/guide/security-trust']) {
    await page.goto(route)
    backgrounds.push(await page.evaluate(() => ({
      body: getComputedStyle(document.body).backgroundImage,
      contour: getComputedStyle(document.body, '::before').backgroundImage,
      opacity: getComputedStyle(document.body, '::before').opacity
    })))
  }
  expect(backgrounds[0].body).toBe('none')
  expect(backgrounds[0].contour).toBe('none')
  expect(backgrounds[0].opacity).toBe('1')
  expect(backgrounds.every((background) => JSON.stringify(background) === JSON.stringify(backgrounds[0]))).toBe(true)
})

test('docs landing identifies itself in the sidebar', async ({ page }) => {
  await page.goto('/guide/')
  await expect(page.locator('.VPSidebar a[aria-current="page"]')).toHaveText('Guides')
})

test('every page highlights itself, once, in its page list', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop-1440', 'The page list is the same data at every width.')
  test.setTimeout(120_000)
  const { routes } = JSON.parse(readFileSync(new URL('../../routes.json', import.meta.url), 'utf8')) as { routes: { route: string; classification: string }[] }
  const pages = routes.filter(({ route, classification }) => route !== '/' && (classification === 'nav' || classification === 'deep-link'))
  expect(pages.length).toBeGreaterThan(25)
  for (const { route } of pages) {
    await page.goto(route)
    const current = page.locator('.VPSidebar a[aria-current="page"]')
    await expect.soft(current, route).toHaveCount(1, { timeout: 3000 })
    if (await current.count() === 1) {
      await expect.soft(current, route).toHaveAttribute('href', route, { timeout: 1000 })
    }
  }
})

test('Get started supports direct navigation and code copy', async ({ page }) => {
  const errors = observeBrowserErrors(page)
  await page.goto('/get-started')
  await expect(page.getByRole('heading', { level: 1, name: /^Get started/ })).toBeVisible()
  const copyButton = page.locator('.vp-doc button.copy').first()
  await expect(copyButton).toBeVisible()
  await copyButton.click()
  await expect(copyButton).toHaveClass(/copied/)
  await expectNoHorizontalOverflow(page)
  expect(errors).toEqual([])
})

test('CLI filter reports results and remains keyboard reachable', async ({ page }) => {
  const errors = observeBrowserErrors(page)
  await page.goto('/reference/cli')
  const filter = page.getByRole('searchbox', { name: 'Filter command groups' })
  await filter.focus()
  await expect(filter).toBeFocused()
  await filter.fill('doctor')
  await expect(page.locator('[data-command-filter-status]')).toContainText(/command group.*match/i)
  await expect(page.locator('.docs-command-card:not([hidden])')).toHaveCount(1)
  await expectNoHorizontalOverflow(page)
  expect(errors).toEqual([])
})

test('SPA navigation returns home without losing route-scoped behavior', async ({ page }) => {
  const errors = observeBrowserErrors(page)
  await page.goto('/')
  await expect(page.locator('.glade-home')).toBeVisible()
  await page.locator('.home-footer a[href="/help/"]').click()
  await expect(page).toHaveURL(/\/help\/$/)
  await expect(page.locator('.glade-home')).toHaveCount(0)
  await page.locator('.VPNavBarTitle a').click()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.locator('#start').getByRole('button', { name: 'Copy install command' })).toBeVisible()
  expect(errors).toEqual([])
})

test('representative routes have no serious or critical axe violations', async ({ page }) => {
  // A full scan of every page in both themes takes about 100s on a busy host.
  test.setTimeout(180_000)
  const errors = observeBrowserErrors(page)
  for (const theme of ['dark', 'light']) {
    await page.goto('/')
    await page.evaluate((appearance) => {
      localStorage.setItem('vitepress-theme-appearance', appearance)
    }, theme)
    for (const route of representativeRoutes) {
      await page.goto(route)
      const results = await new AxeBuilder({ page })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
        .analyze()
      const highImpact = results.violations.filter(
        (violation) => violation.impact === 'serious' || violation.impact === 'critical'
      )
      expect(highImpact, `${theme} ${route}: ${highImpact.map((item) => item.id).join(', ')}`).toEqual([])
      await expectNoHorizontalOverflow(page)
    }
  }
  expect(errors).toEqual([])
})

test('support rows can be searched and filtered with announced results', async ({ page }) => {
  const errors = observeBrowserErrors(page)
  await page.goto('/what-works')
  const search = page.getByRole('searchbox', { name: 'Search', exact: true })
  await search.fill('Answers.findSimilar')
  await expect(page.getByRole('status')).toContainText('1 matching note')
  await expect(page.locator('.support-explorer-list')).toContainText('Answers.findSimilar')
  await page.getByRole('combobox', { name: 'Status' }).selectOption('unsupported')
  await expect(page.getByRole('status')).toContainText('No matching notes')
  await expectNoHorizontalOverflow(page)
  expect(errors).toEqual([])
})

test('forced colors keep the home heading and next step', async ({ page }) => {
  await page.goto('/')
  await page.emulateMedia({ forcedColors: 'active' })
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page.locator('.hero .btn')).toBeVisible()
})
