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
  await run.press('Space')
  await page.keyboard.press('Tab')
  await expect(page.locator('.atlas')).toHaveAttribute('data-state', 'pass')
  await expect(run).not.toBeFocused()
  await page.locator('#demo-tab-debug').click()
  await run.click()
  await expect(page.locator('.debug-position')).not.toContainText('Paused')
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

test('both Quickstart paths return from installation to the chosen first step', async ({ page }) => {
  for (const [route, path, step] of [
    ['sample-project', 'sample', '_2a-open-the-sample-project'],
    ['existing-project', 'project', '_2b-enter-the-project']
  ]) {
    await page.goto('/guide/quickstart#' + route)
    await page.locator('a[href="#install-for-' + path + '"]').click()
    const next = page.locator('.quickstart-install-return a:visible')
    await expect(next).toHaveCount(1)
    await expect(next).toHaveAttribute('href', '#' + step)
    await next.click()
    await expect(page).toHaveURL(new RegExp('#' + step + '$'))
    await expect(page.locator('#' + step)).toBeInViewport()
  }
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

test('switching paths after opening an installation link keeps one return action', async ({ page }) => {
  await page.goto('/guide/quickstart#install-for-sample')
  const links = page.locator('.quickstart-install-return')
  await expect(links).toHaveAttribute('data-route', 'sample')
  await page.locator('a[href="#install-for-project"]').click()
  await expect(links).toHaveAttribute('data-route', 'project')
  await expect(links.locator('a:visible')).toHaveText('Continue with my project')
})

test('keyboard activation follows a ridge to an offscreen source line', async ({ page, isMobile }) => {
  test.skip(!isMobile, 'The code is below the fold on a short phone.')
  await page.setViewportSize({ width: 375, height: 667 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  const ridge = page.locator('#ridge-button-1')
  await expect(ridge).toBeEnabled()
  await ridge.focus()
  const line = page.locator('#sample-line-7')
  await expect(line).not.toBeInViewport()
  await ridge.press('Enter')
  await expect(line).toBeInViewport({ ratio: 1 })
  await expect(line).toBeFocused()
})

test('the Home wordmark fits next to Search on a small phone', async ({ page, isMobile }) => {
  test.skip(!isMobile, 'Uses a phone header.')
  await page.setViewportSize({ width: 320, height: 568 })
  await page.goto('/')
  await page.evaluate(() => document.fonts.ready)
  const brand = page.locator('.header-inner .brand')
  expect(await brand.evaluate(el => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(1)
})
