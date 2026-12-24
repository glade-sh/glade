import { expect, test, type Page } from '@playwright/test'

function observeBrowserErrors(page: Page) {
  const errors: string[] = []
  page.on('console', (message) => {
    if (message.type() === 'error') errors.push(message.text())
  })
  page.on('pageerror', (error) => errors.push(error.message))
  return errors
}

test('mobile navigation, skip link, sidebar, and search remain reachable', async ({ page }) => {
  const errors = observeBrowserErrors(page)
  await page.goto('/get-started')

  await page.keyboard.press('Tab')
  const skipLink = page.getByText(/skip to content/i)
  await expect(skipLink).toBeFocused()

  const menuButton = page.getByRole('button', { name: 'Site navigation' })
  await expect(menuButton).toBeVisible()
  await menuButton.click()
  await expect(page.locator('.VPNavScreen')).toBeVisible()
  await expect(page.locator('.VPNavBarSearch')).toBeVisible()
  const docsLink = page.locator('.VPNavScreen').getByRole('link', { name: 'Guides', exact: true })
  await docsLink.focus()
  await docsLink.press('Escape')
  await expect(page.locator('.VPNavScreen')).toBeHidden()
  await expect(menuButton).toHaveAttribute('aria-expanded', 'false')
  await expect(menuButton).toBeFocused()

  const localNav = page.getByRole('button', { name: 'Pages', exact: true })
  await expect(localNav).toBeVisible()
  await localNav.click()
  await expect(page.getByRole('link', { name: 'Get started', exact: true })).toBeVisible()
  const dimensions = await page.evaluate(() => ({
    viewport: document.documentElement.clientWidth,
    page: document.documentElement.scrollWidth
  }))
  expect(dimensions.page).toBeLessThanOrEqual(dimensions.viewport + 1)
  expect(errors).toEqual([])
})

test('the button that opens the page list is called Pages on every section', async ({ page }) => {
  for (const route of ['/guide/', '/help/', '/reference/', '/what-works']) {
    await page.goto(route)
    await expect(page.locator('.VPLocalNav button.menu'), route).toHaveText('Pages')
  }
})
