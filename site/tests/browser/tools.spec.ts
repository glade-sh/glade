import { readFileSync } from 'node:fs'
import { expect, test } from '@playwright/test'

test('every capability row is reachable and pagination survives reload and history', async ({ page }) => {
  await page.goto('/what-works')
  const results = page.locator('.support-explorer-result')
  const rows = page.locator('.support-explorer-list > li')
  const next = page.getByRole('button', { name: 'Next', exact: true })
  await expect(rows).toHaveCount(25)
  const seen: string[] = []
  const catalog = JSON.parse(readFileSync(new URL('../../docs-src/public/data/editor-support.json', import.meta.url), 'utf8'))
  const expected = catalog.rows.map((row: { api: string }) => row.api)
  let total = 0
  do {
    for (const label of await rows.locator(':scope > div > code').allTextContents()) { seen.push(label); total++ }
    if (await next.isDisabled()) break
    await next.click()
  } while (true)
  expect(total).toBeGreaterThan(50)
  expect(seen.sort()).toEqual(expected.sort())
  await expect(results).toHaveText(`Page ${Math.ceil(total / 25)} of ${Math.ceil(total / 25)}.`)
  const lastURL = page.url()
  await page.reload()
  await expect(next).toBeDisabled()
  expect(page.url()).toBe(lastURL)
  await page.goBack()
  await expect(next).toBeEnabled()
  await page.getByRole('button', { name: 'First', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Previous', exact: true })).toBeDisabled()
  await expect(page).not.toHaveURL(/page=/)
})

test('capability raw statuses, query restoration, empty recovery, and model limits stay distinct', async ({ page }) => {
  await page.goto('/what-works?q=Answers.findSimilar&status=supported&page=999')
  const results = page.locator('.support-explorer-result')
  await expect(page.getByRole('searchbox', { name: 'Search', exact: true })).toHaveValue('Answers.findSimilar')
  await expect(results).toContainText('1 matching note')
  await expect(page.locator('.support-explorer-list')).toContainText(/deterministic empty.*List<Id>/)
  await expect(page.locator('.support-explorer-list > li')).toHaveAttribute('data-status', 'supported')
  await expect(page.locator('.support-explorer-list').getByRole('link', { name: 'Source' })).toHaveAttribute('href', /STDLIB_COVERAGE\.md$/)
  // The limit is said once, above the results.
  await expect(page.getByText('do not promise the same result as Salesforce', { exact: false })).toBeVisible()
  const status = page.getByRole('combobox', { name: 'Status', exact: true })
  for (const value of ['partial', 'stub', 'unknown', 'unsupported']) {
    await status.selectOption(value)
    await expect(results).toContainText('No matching notes')
    await expect(page).toHaveURL(new RegExp(`status=${value}`))
  }
  await page.reload()
  await expect(status).toHaveValue('unsupported')
  await page.getByRole('button', { name: 'Clear filters' }).click()
  await expect(page.getByRole('searchbox', { name: 'Search', exact: true })).toHaveValue('')
  await expect(status).toHaveValue('all')
  await expect(page.locator('.support-explorer-list > li')).toHaveCount(25)
})

test('command lookup searches actual flags and preserves complete reference anchors', async ({ page }) => {
  await page.goto('/reference/cli')
  const search = page.locator('[data-command-lookup]')
  await expect(search).toBeInViewport()
  await search.fill('--shard-count')
  const matches = page.locator('.docs-command-lookup-results')
  await expect(matches).toContainText('glade test')
  await expect(matches).toContainText('--shard-count')
  await expect(page.locator('#glade-test')).toBeAttached()
  await expect(page.locator('#glade-version')).toBeAttached()
  const link = matches.getByRole('link', { name: 'glade test', exact: true })
  await link.click()
  await expect(page).toHaveURL(/#glade-test$/)
  await search.fill('--project')
  expect(await matches.locator('li').count()).toBeGreaterThan(20)
  expect((await matches.boundingBox())!.height).toBeLessThanOrEqual(450)
  await matches.focus()
  await page.keyboard.press('ControlOrMeta+End')
  const lastMatch = matches.locator('a').last()
  await lastMatch.scrollIntoViewIfNeeded()
  await lastMatch.focus()
  await expect(lastMatch).toBeInViewport()
  await lastMatch.press('Enter')
  const target = new URL(page.url()).hash
  await expect(page.locator(target)).toBeInViewport()
  await search.fill('not-a-real-flag-98347')
  await expect(page.locator('[data-command-lookup-status]')).toContainText('0 reference sections')
  await expect(matches.locator('li')).toHaveCount(0)
})

test('the three answers about what works are on the first screens, before the search', async ({ page }) => {
  await page.goto('/what-works')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('What works')
  const top = async (selector: string) => (await page.locator(selector).boundingBox())!.y
  expect(await top('#runs')).toBeLessThan(page.viewportSize()!.height)
  expect(await top('#needs-an-org')).toBeLessThan(await top('.support-explorer'))
})

test('the capability list scrolls with the page and shows its page number once', async ({ page }) => {
  await page.goto('/what-works')
  const list = page.locator('.support-explorer-list')
  expect(await list.evaluate((el) => el.scrollHeight - el.clientHeight)).toBeLessThanOrEqual(1)
  await expect(page.locator('.support-explorer').getByText(/^Page 1 of \d+$/)).toHaveCount(1)
  await page.getByRole('button', { name: 'Next', exact: true }).click()
  await expect(page.getByRole('status')).toHaveText(/Page 2 of \d+\./)
})
