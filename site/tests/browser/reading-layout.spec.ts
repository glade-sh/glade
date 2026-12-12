import { expect, test } from '@playwright/test'

test('the demo identifies the simulation before the result and keeps both values in view', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  const label = page.locator('.intro .sim:visible')
  const result = page.locator('#demo-output')
  await expect(label).toContainText('Simulated preview')
  expect((await label.boundingBox())!.y).toBeLessThan((await result.boundingBox())!.y)
  const example = page.locator('.examples a').first()
  await expect(example).toHaveCSS('text-decoration-line', 'underline')
  if (page.viewportSize()!.width < 640) {
    expect((await page.locator('.header-inner').boundingBox())!.height).toBeLessThanOrEqual(64)
    expect((await example.boundingBox())!.height).toBeGreaterThanOrEqual(36)
  }
  await page.locator('#demo-change').click()
  await page.locator('#run-demo').click()
  await expect(page.locator('.atlas .verdict')).toContainText('1 failed')
  await expect(page.locator('.atlas .verdict')).toContainText('Actual New')
  await expect(page.locator('.atlas .statusnote')).toHaveText('Not run')
})

test('the first Quickstart command and project recovery are easy to find', async ({ page }) => {
  await page.goto('/guide/quickstart')
  const first = page.locator('.vp-doc pre code').first()
  await expect(first).toContainText('curl')
  expect((await first.boundingBox())!.y).toBeLessThan(605)
  await page.goto('/help/ci-setup')
  await expect(page.locator('.vp-doc a[href="/guide/quickstart#initialize-existing-project"]').first()).toBeVisible()
  await page.goto('/help/')
  const table = page.locator('.vp-doc table').first()
  await expect(table).toBeVisible()
  expect(await table.evaluate(el => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(1)
})

test('the stable download is separate from historical verification totals', async ({ page }) => {
  await page.goto('/guide/support-map')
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
  for (const route of ['/guide/quickstart#edit', '/guide/support-map#project-fit', '/guide/workflows/ci#case-reports']) {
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
