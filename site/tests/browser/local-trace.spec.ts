import { expect, test } from '@playwright/test'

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
