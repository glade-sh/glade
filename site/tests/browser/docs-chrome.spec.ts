import { expect, test } from '@playwright/test'

// Documentation chrome: text stays at 12px or larger, every control meets the
// 24px WCAG 2.2 AA target size, and the small breadcrumb link keeps a 44px
// hit area.
test('documentation chrome keeps readable text and usable targets', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name.startsWith('mobile'), 'The desktop chrome is hidden behind the mobile menu.')
  await page.goto('/guide/installation')
  const measured = await page.evaluate(() => {
    const pick = (selector: string) => [...document.querySelectorAll<HTMLElement>(selector)]
      .filter((el) => el.getBoundingClientRect().width > 0)
      .map((el) => {
        const rect = el.getBoundingClientRect()
        return { selector, fontSize: parseFloat(getComputedStyle(el).fontSize), width: rect.width, height: rect.height }
      })
    return [
      ...pick('.VPNavBarMenuLink'),
      ...pick('.VPNavBarSearchButton'),
      ...pick('.VPSidebar a.link'),
      ...pick('.VPDocAsideOutline .outline-link'),
      ...pick('.glade-article-context nav a')
    ]
  })
  expect(measured.length).toBeGreaterThan(10)
  // The key hint is part of the search button, not a separate target.
  const hint = await page.locator('.VPNavBarSearchButton .keys').first().evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
  expect(hint).toBeGreaterThanOrEqual(12)
  for (const item of measured) {
    expect(item.fontSize, `${item.selector} font size`).toBeGreaterThanOrEqual(12)
    expect(item.height, `${item.selector} height`).toBeGreaterThanOrEqual(24)
  }
  const crumb = await page.locator('.glade-article-context nav a').evaluate((el) => {
    const rect = el.getBoundingClientRect()
    const x = rect.left + rect.width / 2
    const centre = rect.top + rect.height / 2
    const hits = (y: number) => document.elementFromPoint(x, y) === el
    let top = centre
    let bottom = centre
    while (top > centre - 40 && hits(top - 0.5)) top -= 0.5
    while (bottom < centre + 40 && hits(bottom + 0.5)) bottom += 0.5
    return bottom - top
  })
  expect(crumb).toBeGreaterThanOrEqual(43.5)
})
