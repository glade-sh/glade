import { readFileSync } from 'node:fs'
import { expect, test } from '@playwright/test'

const supportCounts: Record<string, number> = JSON.parse(
  readFileSync(new URL('../../docs-src/public/data/editor-support.json', import.meta.url), 'utf8')
).summary

test('support catalog filters complete ledger rows and paginates the display', async ({ page }) => {
  await page.goto('/what-works')
  const result = page.getByRole('status')

  await expect(result).toHaveText('Page 1 of 12.')
  await expect(page.getByRole('heading', { name: 'Look up an API' })).toBeVisible()
  await expect(page.locator('.support-explorer-summary')).toHaveCount(0)
  await page.getByRole('searchbox', { name: 'Search', exact: true }).fill('Visualforce full rendering lifecycle')
  await expect(result).toContainText('1 matching note')
  await expect(page.locator('.support-explorer-list')).toContainText('Visualforce full rendering lifecycle')

  await page.getByRole('searchbox', { name: 'Search', exact: true }).fill('List.clear')
  await expect(result).toContainText('No matching notes. That does not mean it fails.')
  await expect(result.getByRole('link', { name: 'Known limits' })).toHaveAttribute('href', '/guide/known-limitations')
})

test('support catalog status filters preserve ledger counts and row classifications', async ({ page }) => {
  await page.goto('/what-works')
  const status = page.getByRole('combobox', { name: 'Status' })
  const result = page.getByRole('status')
  const rows = page.locator('.support-explorer-list > li')
  for (const [value, count] of Object.entries(supportCounts)) {
    await status.selectOption(value)
    await expect(result).toContainText(count === 0 ? 'No matching notes' : `${count} matching note`)
    await expect(rows).toHaveCount(Math.min(count, 25))
    for (const row of await rows.all()) {
      await expect(row).toHaveAttribute('data-status', value)
    }
  }
})
