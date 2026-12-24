import { expect, test } from '@playwright/test'

test('local search returns real results, handles empty searches, and restores focus', async ({ page }) => {
  await page.goto('/get-started')
  const searchButton = page.locator('.VPNavBarSearch button').first()
  await searchButton.click()
  const input = page.locator('#localsearch-input')
  await input.fill('shard-count')
  await expect(page.locator('#localsearch-list')).toContainText(/test|CLI/i)
  await input.fill('/guide/')
  await input.fill('zzzzqxjjvvkkqqzzzz')
  await expect(page.locator('.VPLocalSearchBox')).toContainText(/No results/i)
  await input.press('Escape')
  await expect(input).toHaveCount(0)
  await expect(searchButton).toBeFocused()
})

test('reading theme survives repeated home, docs, support search, and history navigation', async ({ page }) => {
  await page.goto('/get-started')
  await page.evaluate(() => localStorage.setItem('vitepress-theme-appearance', 'light'))
  await page.reload()
  for (let round = 0; round < 2; round++) {
    await page.locator('.VPNavBarTitle a').click()
    // The home page follows the reader's choice too.
    await expect(page.locator('.glade-home')).toHaveCSS('background-color', 'rgb(247, 249, 254)')
    await page.locator('.home-footer a[href="/help/"]').click()
    await expect(page.locator('html')).not.toHaveClass(/dark/)
    await page.goto('/guide/')
    await page.goto('/what-works?q=Answers.findSimilar')
    await expect(page.locator('.support-explorer-list')).toContainText('Answers.findSimilar')
    await page.goBack()
    expect(await page.evaluate(() => localStorage.getItem('vitepress-theme-appearance'))).toBe('light')
    await page.goto('/get-started')
  }
})

test('SPA navigation reuses route assets and keeps layout listeners stable', async ({ page }) => {
  await page.addInitScript(() => {
    const active = new Set<EventListenerOrEventListenerObject>()
    const add = EventTarget.prototype.addEventListener
    const remove = EventTarget.prototype.removeEventListener
    EventTarget.prototype.addEventListener = function (type, listener, options) {
      if (this === window && type === 'resize' && listener) active.add(listener)
      return add.call(this, type, listener, options)
    }
    EventTarget.prototype.removeEventListener = function (type, listener, options) {
      if (this === window && type === 'resize' && listener) active.delete(listener)
      return remove.call(this, type, listener, options)
    }
    const documentId = Math.random()
    Object.defineProperty(window, '__gladeResizeAudit', {
      value: () => ({ documentId, listeners: active.size })
    })
  })
  await page.goto('/')
  const counts = []
  // The address changes before the new page renders. A link picked up in between is removed from the page
  // before the click, and a removed link loads a whole new document. Wait for each page's own title.
  const titles: Record<string, RegExp> = { '/guide/': /^Guides/, '/what-works': /^What works/, '/': /^Run Apex/ }
  for (let visit = 0; visit < 3; visit++) {
    for (const path of ['/guide/', '/what-works', '/']) {
      // Use existing same-origin links so the document survives and VitePress
      // actually mounts/unmounts the route consumers under test.
      await page.locator(`a[href="${path}"]`).first().evaluate((link: HTMLAnchorElement) => link.click())
      await page.waitForURL((url) => url.pathname === path)
      await expect(page.locator('h1')).toHaveText(titles[path])
    }
    counts.push(await page.evaluate(() => Reflect.get(window, '__gladeResizeAudit')()))
  }
  expect(counts[2]).toEqual(counts[0])
})

test('articles and initial capability rows remain useful without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false })
  const page = await context.newPage()
  await page.goto('/get-started')
  await expect(page.locator('main')).toContainText('glade test --class MyTest')
  await expect(page.locator('main')).toContainText('case-status')
  await page.goto('/reference/lwc-support')
  expect(await page.locator('main table tbody tr').count()).toBeGreaterThan(10)
  await page.goto('/what-works')
  await expect(page.locator('.support-explorer-list > li')).toHaveCount(25)
  await context.close()
})


test('deep pages retain section navigation and readable article outlines', async ({ page }) => {
  for (const [path, section] of [
    ['/guide/workflows/apex-tests', 'Guides'],
    ['/reference/config', 'Reference'],
    ['/help/', 'Help'],
    ['/guide/known-limitations', 'What works']
  ]) {
    await page.goto(path)
    await expect(page.locator('.VPNavBarMenuLink.active')).toHaveText(section)
    await expect(page.getByRole('navigation', { name: 'Breadcrumb' }).getByRole('link')).toHaveText(section)
  }
  await page.goto('/get-started')
  if (page.viewportSize()!.width >= 1280) {
    const outline = page.locator('.VPDocAsideOutline .outline-link').filter({ hasText: 'Run a test class' })
    await expect(outline).toBeVisible()
    await expect(outline).toHaveCSS('white-space', 'normal')
    expect(await outline.evaluate((link) => link.scrollWidth - link.clientWidth)).toBeLessThanOrEqual(1)
    await outline.click()
    await expect(page.locator('#run-a-test-class')).toBeInViewport()
  }
})

test('Help leads with symptoms and links back to setup', async ({ page }) => {
  await page.goto('/maintainer/')
  await expect(page.getByRole('navigation', { name: 'Breadcrumb' })).toHaveText('Contributors')
  await page.goto('/help/')
  await expect(page.locator('.vp-doc h2').first()).toContainText('command not found')
  await page.locator('.vp-doc').getByRole('link', { name: 'installer', exact: true }).click()
  await expect(page.locator('#install')).toBeInViewport()
})
