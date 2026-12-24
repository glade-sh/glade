import { expect, test } from '@playwright/test'

test('a command copied from CI finds the test command first', async ({ page }) => {
  await page.goto('/reference/cli')
  const field = page.locator('[data-command-lookup]')
  await expect(field).toHaveAttribute('data-enhanced', 'true')
  for (const query of ['glade test', 'glade test --junit', 'test junit', '--junit', '--changed-since']) {
    await field.fill(query)
    const matches = await page.locator('.docs-command-lookup-results a').allTextContents()
    expect.soft(matches[0], query).toBe('glade test')
  }
  await field.fill('glade test --unknown-flag')
  await expect(page.locator('[data-command-lookup-status] a').first()).toHaveAttribute('href', '#glade-test')
})

test('the CI counts occupy their own row below the JUnit endpoint', async ({ page }) => {
  await page.goto('/guide/workflows/ci#case-reports')
  await page.evaluate(() => document.fonts.ready)
  const figure = page.locator('.local-trace .proof')
  const result = figure.getByText('1 selected, 0 passed, 1 failed', { exact: true })
  const label = figure.locator('.nodeid.c')
  if (await label.isVisible()) {
    const end = (await label.boundingBox())!
    expect((await result.boundingBox())!.y).toBeGreaterThanOrEqual(end.y + end.height + 4)
  }
  await expect(figure).toContainText('Expected Closed')
})

test('limits and workarounds stay together on a phone', async ({ page, isMobile }) => {
  test.skip(!isMobile, 'The table stacks on phones.')
  await page.goto('/guide/known-limitations')
  const limits = page.locator('.glade-limits-table')
  await expect(limits).toBeVisible()
  expect(await limits.evaluate(table => table.scrollWidth - table.clientWidth)).toBeLessThanOrEqual(1)
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/reference/config')
  const tables = page.locator('.vp-doc table')
  await expect(tables.first()).toHaveAttribute('data-overflow', '')
  await expect(tables.first()).toHaveAttribute('tabindex', '0')
  await page.setViewportSize({ width: 768, height: 1024 })
  await expect(tables.nth(1)).not.toHaveAttribute('tabindex', '0')
  expect(errors).toEqual([])
})

test('the CI workflow reads the same after the page loads, so it can be copied', async ({ page }) => {
  await page.goto('/guide/workflows/ci')
  await page.waitForLoadState('networkidle')
  const sample = await page.locator('.vp-doc div[class*="language-yaml"] pre code').first().textContent()
  expect(sample!.match(/actions\/checkout@v4/g)).toHaveLength(1)
  expect(sample!.match(/install\.sh \| env GLADE_VERSION=v\d+\.\d+\.\d+ sh/g)).toHaveLength(1)
  expect(sample!.trimEnd().endsWith('path: reports/')).toBe(true)
})
