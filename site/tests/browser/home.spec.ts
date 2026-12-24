import AxeBuilder from '@axe-core/playwright'
import { expect, test } from '@playwright/test'

const widths = [320, 375, 768, 1440]

test('home fits every width in both themes with no accessibility violations', async ({ browser }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop-1440', 'sets its own viewports')
  test.setTimeout(120_000)
  for (const colorScheme of ['dark', 'light'] as const) {
    for (const width of widths) {
      const context = await browser.newContext({ viewport: { width, height: 800 }, colorScheme })
      const page = await context.newPage()
      const errors: string[] = []
      page.on('console', message => { if (message.type() === 'error') errors.push(message.text()) })
      page.on('pageerror', error => errors.push(error.message))
      await page.goto('/')
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
      expect(overflow, `${colorScheme} ${width}`).toBeLessThanOrEqual(0)
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
      // The next step is on the first screen.
      const start = await page.locator('main .btn').boundingBox()
      expect(start!.y + start!.height, `${colorScheme} ${width} Get started`).toBeLessThanOrEqual(800)
      const scan = await new AxeBuilder({ page }).analyze()
      expect(scan.violations, `${colorScheme} ${width}`).toEqual([])
      expect(errors, `${colorScheme} ${width}`).toEqual([])
      await context.close()
    }
  }
})

test('every control on the home page has a 24px target', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('.cmd button').first()).toBeVisible()
  const small = await page.locator('.glade-home :is(a, button, summary)').evaluateAll(elements => elements
    .map(el => ({ text: el.textContent!.trim(), rect: el.getBoundingClientRect(), inline: getComputedStyle(el).display === 'inline' }))
    .filter(item => item.rect.width > 0 && item.rect.left >= 0 && !item.inline && (item.rect.width < 24 || item.rect.height < 24))
    .map(item => item.text))
  expect(small).toEqual([])
})

test('copy buttons put the exact command on the clipboard, or say they could not', async ({ page }) => {
  await page.goto('/')
  await page.evaluate(() => { Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async (value: string) => { (window as any).__copied = value } } }) })
  await page.getByRole('button', { name: 'Copy install command' }).click()
  await expect(page.getByRole('status')).toHaveText('Copied')
  expect(await page.evaluate(() => (window as any).__copied)).toBe('curl -fsSL https://glade.sh/install.sh | sh\nexport PATH="$HOME/.local/bin:$PATH"')
  await page.evaluate(() => { Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async () => { throw new Error('denied') } } }) })
  await page.getByRole('button', { name: 'Copy test command' }).click()
  await expect(page.getByRole('status')).toContainText('Could not copy')
})

test('home reads and navigates without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false, viewport: { width: 375, height: 800 } })
  const page = await context.newPage()
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page.locator('.cmd code').first()).toContainText('curl -fsSL https://glade.sh/install.sh | sh')
  await expect(page.locator('.cmd button')).toHaveCount(0)
  await page.locator('.home-menu summary').click()
  await expect(page.locator('.home-menu').getByRole('link', { name: 'Help' })).toBeVisible()
  await context.close()
})

test('the keyboard reaches the skip link and the menu', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 })
  await page.goto('/')
  await page.keyboard.press('Tab')
  await expect(page.getByRole('link', { name: 'Skip to content' })).toBeFocused()
  await page.locator('.home-menu summary').focus()
  await page.keyboard.press('Enter')
  await expect(page.locator('.home-menu nav')).toBeVisible()
  await page.keyboard.press('Tab')
  await expect(page.locator('.home-menu nav a').first()).toBeFocused()
})
