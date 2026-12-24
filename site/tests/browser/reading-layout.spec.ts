import { expect, test } from '@playwright/test'

test('the first Get started command and project recovery are easy to find', async ({ page }) => {
  await page.goto('/get-started')
  const first = page.locator('.vp-doc pre code').first()
  await expect(first).toContainText('curl')
  expect((await first.boundingBox())!.y).toBeLessThan(605)
  await page.goto('/help/')
  await expect(page.locator('.vp-doc a[href="/get-started#install"]').first()).toBeVisible()
  const table = page.locator('.vp-doc table').first()
  await expect(table).toBeVisible()
  expect(await table.evaluate(el => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(1)
})

test('the stable download is separate from historical verification totals', async ({ page }) => {
  await page.goto('/guide/security-trust')
  const current = page.locator('#current-stable-release')
  const historical = page.locator('#verified-example')
  await expect(current).toBeAttached()
  await expect(historical).toBeAttached()
  await expect(historical.locator('+ p')).toContainText(/v0\.3\.16.*477 of 477/)
  await expect(current.locator('+ p')).toContainText('Stable download')
  await expect(current.locator('+ p')).not.toContainText('477')
})

test('direct links leave the example heading below the sticky navigation', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  for (const route of ['/get-started#run-a-test-class', '/what-works#needs-an-org', '/guide/workflows/ci#case-reports']) {
    await page.goto(route)
    const heading = page.locator('.vp-doc :target')
    await expect(heading).toBeInViewport()
    await expect.poll(() => heading.evaluate(el => {
      const bars = Array.from(document.querySelectorAll('.VPNavBar, .VPLocalNav'))
      const bottom = Math.max(...bars.map(bar => bar.getBoundingClientRect().bottom))
      return el.getBoundingClientRect().top - bottom
    }), { message: route, timeout: 2500 }).toBeGreaterThanOrEqual(8)
  }
})

test('tables fill their box and never widen the page', async ({ page }, testInfo) => {
  test.setTimeout(120_000)
  const widths = testInfo.project.name === 'desktop-1440' ? [320, 375, 768, 1440] : [page.viewportSize()!.width]
  const routes = [
    '/guide/installation', '/guide/editor', '/guide/playground', '/guide/plugins', '/guide/modules',
    '/guide/known-limitations', '/guide/local-api-server', '/guide/security-trust', '/guide/workflows/apex-tests',
    '/guide/workflows/ci', '/guide/workflows/local-data', '/reference/cli', '/reference/config', '/reference/errors',
    '/reference/output', '/reference/editor-protocols', '/reference/apex-support', '/reference/lwc-support', '/help/'
  ]
  for (const route of routes) {
    await page.goto(route)
    await page.evaluate(() => document.fonts.ready)
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 })
      const found = await page.evaluate(() => ({
        sideways: document.documentElement.scrollWidth - document.documentElement.clientWidth,
        tables: Array.from(document.querySelectorAll<HTMLTableElement>('.vp-doc table')).flatMap((table, index) => {
          // The limits table stacks into plain blocks on phones.
          if (table.classList.contains('glade-limits-table') && window.innerWidth < 768) return []
          const row = table.rows[table.rows.length - 1]
          // A table that is not a block counts its own borders in clientWidth.
          const borders = getComputedStyle(table).display === 'table' ? 2 : 0
          return [{ index, short: table.clientWidth - borders - row.getBoundingClientRect().width }]
        })
      }))
      expect(found.sideways, `${route} at ${width}px scrolls sideways`).toBeLessThanOrEqual(0)
      expect(found.tables.length + (width < 768 ? 1 : 0), `${route} at ${width}px has a table`).toBeGreaterThan(0)
      for (const table of found.tables) {
        expect(table.short, `${route} table ${table.index} at ${width}px stops short of its border`).toBeLessThanOrEqual(1)
      }
    }
  }
})
