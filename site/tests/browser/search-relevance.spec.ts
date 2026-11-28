import { expect, test } from '@playwright/test'

// Task queries should land on the page that does the task. Each query lists
// the pages that count as a direct answer and how far down the list one may
// appear. The ranking lives in the searchRanking plugin in .vitepress/config.ts.
const queries: [string, string[], number][] = [
  ['install', ['/guide/installation'], 1],
  ['first test', ['/guide/quickstart', '/guide/workflows/apex-tests'], 3],
  ['debug', ['/guide/workflows/debug-apex'], 1],
  ['unsupported', ['/guide/known-limitations', '/guide/support-map'], 3],
  ['JSON', ['/reference/json-schema', '/guide/automation'], 1],
  ['Flow', ['/guide/automation'], 1],
  ['plugin', ['/guide/plugins', '/guide/plugins/install-manage', '/guide/plugins/first-party'], 1]
]

test('local search puts direct task pages ahead of passing mentions', async ({ page }) => {
  test.skip(page.viewportSize()!.width < 768, 'The nav search button is in the mobile menu.')
  await page.goto('/guide/')
  for (const [query, pages, within] of queries) {
    const input = page.locator('#localsearch-input')
    // The shortcut is bound after hydration, so retry until the box opens.
    await expect(async () => {
      if (!(await input.isVisible())) await page.keyboard.press('Control+k')
      await expect(input).toBeVisible({ timeout: 1000 })
    }).toPass({ timeout: 15000 })
    await input.fill(query)
    await expect(page.locator('#localsearch-list .result').first()).toBeVisible()
    await page.waitForTimeout(400)
    const hrefs = await page.locator('#localsearch-list .result').evaluateAll((links) =>
      links.slice(0, 5).map((link) => (link.getAttribute('href') || '').split('#')[0].replace(/\.html$/, ''))
    )
    const first = hrefs.findIndex((href) => pages.includes(href))
    expect(first, `"${query}" results: ${hrefs.join(', ')}`).toBeGreaterThanOrEqual(0)
    expect(first, `"${query}" results: ${hrefs.join(', ')}`).toBeLessThan(within)
    await page.keyboard.press('Escape')
  }
})
