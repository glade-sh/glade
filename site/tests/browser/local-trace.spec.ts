import { expect, test } from '@playwright/test'

test('the first paint holds the flat mark until the relief can rise', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  const posters: string[] = []
  page.on('request', request => {
    if (request.url().endsWith('/local-trace.png')) posters.push(request.url())
  })
  const app = Promise.withResolvers<void>()
  const worker = Promise.withResolvers<void>()
  await page.route('**/assets/app.*.js', async route => {
    await app.promise
    await route.continue()
  })
  await page.route('**/assets/relief.worker*.js', async route => {
    await worker.promise
    await route.continue()
  })
  const map = page.locator('.atlas')
  const contours = map.locator('svg.relief')
  const wires = map.locator('.wires')
  try {
    await page.goto('/', { waitUntil: 'commit' })
    await expect(wires).toHaveCSS('opacity', '0')
    await expect(contours).toHaveCSS('opacity', '1')
    await expect(contours.locator('.contour')).toHaveCount(4)
    await expect(contours.locator('.contour').first()).toBeVisible()
    await expect(map.locator('img.relief')).toBeHidden()
    const requested = page.waitForRequest('**/assets/relief.worker*.js')
    app.resolve()
    await requested
    await expect(map.locator('.map-tools')).toBeVisible()
    await expect(contours).toHaveCSS('opacity', '1')
    await expect(wires).toHaveCSS('opacity', '0')
  } finally {
    app.resolve()
    worker.resolve()
  }
  await expect(map.locator('canvas.lit')).toBeVisible()
  await expect(contours).toHaveCSS('opacity', '0')
  await expect(wires).toHaveCSS('opacity', '1')
  expect(posters).toEqual([])
})

test('the flat mark connects its labels if the app cannot load', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.route('**/assets/app.*.js', route => route.abort())
  await page.goto('/')
  const map = page.locator('.atlas')
  await expect(map.locator('svg.relief')).toHaveCSS('opacity', '1')
  await expect(map.locator('.flat-leads')).toBeVisible()
  await expect(map.locator('.flat-leads')).not.toHaveCSS('opacity', '0')
  await expect(map.locator('.verdict')).toContainText('1 passed')
})

test('the static relief has connected contours even before the poster loads', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.route('**/local-trace.png', route => route.abort())
  await page.goto('/')
  const map = page.locator('.atlas')
  await expect(map.locator('svg.relief .contour').first()).toBeVisible()
  await expect(map.locator('svg.relief')).not.toHaveCSS('opacity', '0')
  await expect(map.locator('.wires')).toHaveCSS('opacity', '1')
  await expect(map.locator('canvas')).toBeHidden()
})

test('resuming the map keeps the raised projection until the next frame', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.goto('/')
  const map = page.locator('.atlas')
  await expect(map.locator('canvas.lit')).toBeVisible()
  await map.getByRole('button', { name: 'Pause motion' }).click()
  await expect(map.locator('canvas')).toBeHidden()
  const opacity = await map.getByRole('button', { name: 'Resume motion' }).evaluate(async (button: HTMLButtonElement) => {
    button.click()
    await new Promise(requestAnimationFrame)
    return getComputedStyle(document.querySelector('.atlas .wires')!).opacity
  })
  expect(opacity).toBe('1')
  await expect(map.locator('canvas.lit')).toBeVisible()
})

test('the local trace follows the assertion and stops before Salesforce', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  const trace = page.locator('.atlas')
  await expect(trace).toHaveAttribute('data-state', 'pass')
  await expect(trace.locator('.start')).toContainText('New')
  await expect(trace.locator('.run')).toContainText('New')
  await expect(page.locator('#sample-line-7')).toContainText("Assert.areEqual('New', ticket.Status)")
  await page.locator('#demo-change').click()
  await expect(trace).toHaveAttribute('data-state', 'pending')
  await expect(trace.locator('.run')).toContainText('Closed')
  await page.locator('#run-demo').click()
  await expect(trace).toHaveAttribute('data-state', 'fail')
  await expect(trace.locator('.verdict')).toContainText('1 failed')
  await expect(trace.locator('.statusnote')).toHaveText('Not run')
  await expect(trace.locator('img.relief')).toBeVisible()
  await expect(trace.locator('canvas')).toBeHidden()
  await page.locator('#demo-change').click()
  await page.locator('#run-demo').click()
  await expect(trace).toHaveAttribute('data-state', 'pass')
  await expect(trace.locator('.statusnote')).toHaveText('Not run')
  await page.locator('input[name=q]').fill('Assert.areEqual')
  await page.locator('input[name=q]').press('Enter')
  await expect(page).toHaveURL(/\/guide\/support-map\?q=Assert\.areEqual#support-explorer-heading/)
  await expect(page.locator('#support-explorer-heading')).toBeVisible()
})

test('guides render the same edit, boundary and evidence without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false })
  try {
    const page = await context.newPage()
    for (const route of ['/guide/quickstart', '/guide/support-map', '/guide/workflows/ci']) {
      await page.goto(route)
      const figure = page.locator('.local-trace')
      await expect(figure).toContainText('Closed')
      await expect(figure).toContainText('New')
      await expect(figure).toContainText(/not run/i)
      if (route.endsWith('/ci')) {
        for (const name of ['glade-test.json', 'glade-junit.xml']) {
          const url = await figure.getByRole('link', { name }).getAttribute('href')
          const report = await page.request.get(url!)
          expect(report.ok()).toBeTruthy()
          expect(await report.text()).toContain('Expected: Closed, Actual: New')
        }
      }
    }
  } finally {
    await context.close()
  }
})

test('replaying a paused relief starts a fresh rise', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.goto('/')
  const map = page.locator('.atlas')
  await expect(map.locator('canvas.lit')).toBeVisible()
  await map.getByRole('button', { name: 'Pause motion' }).click()
  await expect(map.locator('img.relief')).toBeVisible()
  await map.getByRole('button', { name: 'Replay map rise' }).click()
  await expect(map).toHaveClass(/rising/)
  for (const label of ['.start', '.run', '.verdict']) {
    await expect(map.locator('.call' + label)).toHaveCSS('opacity', '1')
  }
  await expect(map).not.toHaveClass(/rising/)
  await expect(map.locator('canvas.lit')).toBeVisible()
})

test('the sample link lands below the header even when guide styles arrive late', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await page.route('**/css/documentation.css', async route => {
    await new Promise(resolve => setTimeout(resolve, 250))
    await route.continue()
  })
  await page.locator('.hero-cta').getByRole('link', { name: 'Run sample locally' }).click()
  await expect(page).toHaveURL(/\/guide\/quickstart#sample-project$/)
  const sample = page.locator('#sample-project')
  await expect(sample).toBeVisible()
  await page.waitForFunction(() => document.querySelector<HTMLLinkElement>('link[href="/css/documentation.css"][rel="stylesheet"]')?.sheet != null)
  await expect.poll(() => sample.evaluate(el => Math.round(el.getBoundingClientRect().top))).toBeLessThan(160)
  expect((await sample.boundingBox())!.y).toBeGreaterThan(56)
})
