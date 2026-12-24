import { expect, test } from '@playwright/test'

test('the CI guide renders its edit and evidence without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false })
  try {
    const page = await context.newPage()
    for (const route of ['/guide/workflows/ci']) {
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
