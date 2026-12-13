import { expect, test } from '@playwright/test'

test('Run has room for focus and stays in place while busy', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.goto('/')
  const run = page.locator('#run-demo')
  await expect(run).toBeEnabled()
  const before = (await run.boundingBox())!
  const tab = (await page.locator('#demo-tab-tests').boundingBox())!
  const source = (await page.locator('.viewSource').boundingBox())!
  const stacked = tab.y + tab.height <= before.y
  const above = before.y - tab.y - (stacked ? tab.height : 0)
  const below = (stacked ? source.y : tab.y + tab.height) - before.y - before.height
  expect.soft(above).toBeGreaterThanOrEqual(12)
  expect.soft(below).toBeGreaterThanOrEqual(stacked ? 6 : 12)
  await run.press('Enter')
  await expect(run).toHaveText('Running…')
  expect.soft(Math.abs(before.width - (await run.boundingBox())!.width)).toBeLessThan(1)
  await expect(page.locator('.atlas')).toHaveAttribute('data-state', 'pass')
  expect.soft(await run.evaluate(el => el === document.activeElement)).toBe(true)
  await run.press('Enter')
  await page.keyboard.press('Tab')
  await expect(page.locator('.atlas')).toHaveAttribute('data-state', 'pass')
  await expect(run).not.toBeFocused()
  await page.locator('#demo-tab-debug').click()
  await run.click()
  await expect(page.locator('#demo-output')).toContainText('Local debug session completed')
  expect(await page.locator('.actionline button:visible').count()).toBe(1)
  await run.click()
  await expect(page.locator('#demo-output')).toContainText('Paused at breakpoint')
})

test('short laptops show the assertion and result', async ({ page, isMobile }) => {
  test.skip(isMobile || page.viewportSize()!.width !== 1440, 'Laptop height sweep runs once.')
  await page.goto('/')
  for (const [width, height] of [[1280, 720], [1366, 768], [1440, 768]]) {
    await page.setViewportSize({ width, height })
    await page.evaluate(() => document.fonts.ready)
    for (const selector of ['#sample-line-7', '#demo-output']) {
      const rect = (await page.locator(selector).boundingBox())!
      expect.soft(rect.y + rect.height, selector + ' at ' + width).toBeLessThanOrEqual(height - 8)
    }
  }
})

test('activating a contour reveals its target on a short phone', async ({ page, isMobile }) => {
  test.skip(!isMobile, 'Uses a touch viewport.')
  await page.setViewportSize({ width: 375, height: 667 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await page.locator('.atlas .run small').tap()
  await expect(page.locator('#ridge-button-1')).toHaveAttribute('aria-pressed', 'true')
  await expect(page.locator('#sample-line-7')).toBeInViewport({ ratio: 1 })
  await page.locator('#demo-change').tap()
  await page.locator('#run-demo').tap()
  await expect(page.locator('#demo-output')).toContainText('Expected: Closed')
  await expect(page.locator('#demo-output')).toBeInViewport({ ratio: 1 })
})

test('a command copied from CI finds the test command first', async ({ page }) => {
  await page.goto('/reference/cli')
  const field = page.locator('[data-command-lookup]')
  await expect(field).toHaveAttribute('data-enhanced', 'true')
  for (const query of ['glade test', 'glade test --junit', 'test junit', '--junit', '--changed-since']) {
    await field.fill(query)
    const matches = await page.locator('.docs-command-lookup-results a').allTextContents()
    expect.soft(matches[0], query).toBe('glade test')
  }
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
