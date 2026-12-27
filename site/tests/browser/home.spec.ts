import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'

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
      const start = await page.locator('.hero .btn').boundingBox()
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
  await page.locator('#start').scrollIntoViewIfNeeded()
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
  // the steps' script is fetched as they come near
  await page.locator('#start').scrollIntoViewIfNeeded()
  await page.locator('#start').getByRole('button', { name: 'Copy install command' }).click()
  await expect(page.locator('.home-live')).toHaveText('Copied')
  expect(await page.evaluate(() => (window as any).__copied)).toBe('curl -fsSL https://glade.sh/install.sh | sh\nexport PATH="$HOME/.local/bin:$PATH"')
  await page.evaluate(() => { Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async () => { throw new Error('denied') } } }) })
  await page.getByRole('button', { name: 'Copy test command' }).click()
  await expect(page.locator('.home-live')).toContainText('Could not copy')
})

test('home reads and navigates without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false, viewport: { width: 375, height: 800 } })
  const page = await context.newPage()
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect(page.locator('.cmd code').first()).toContainText('curl -fsSL https://glade.sh/install.sh | sh')
  await expect(page.locator('.cmd button')).toHaveCount(0)
  // every window is there to read, the two preview files one after the other
  for (const text of ['insert ticket;', '1 selected', 'glade exec', 'lightning-button', 'apex:commandButton', 'runs-on: ubuntu-latest']) {
    await expect(page.locator('.glade-home .win').getByText(text).first()).toBeVisible()
  }
  await expect(page.getByText('Saved with status New.')).toHaveCount(2)
  for (const saved of await page.getByText('Saved with status New.').all()) await expect(saved).toBeVisible()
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

// The test browser renders WebGL in software, where the page shows the logo mark instead. The tests
// about the picture itself ask for it anyway.
const allowSoftwareGL = () => {
  const getContext = HTMLCanvasElement.prototype.getContext
  HTMLCanvasElement.prototype.getContext = function (this: HTMLCanvasElement, type: string, options?: any) {
    return (getContext as any).call(this, type, { ...options, failIfMajorPerformanceCaveat: false })
  } as typeof getContext
  const getExtension = WebGL2RenderingContext.prototype.getExtension
  WebGL2RenderingContext.prototype.getExtension = function (this: WebGL2RenderingContext, name: string) {
    return name === 'WEBGL_debug_renderer_info' ? null : (getExtension as any).call(this, name)
  } as typeof getExtension
}

// WebGL calls that draw, counted from before the page's own script
const countDraws = () => {
  (window as any).__draws = 0
  const draw = WebGL2RenderingContext.prototype.drawArrays
  WebGL2RenderingContext.prototype.drawArrays = function (...args) {
    (window as any).__draws += 1
    return draw.apply(this, args)
  }
}
const draws = (page: Page) => page.evaluate(() => (window as any).__draws as number)

test('the debugger steps, continues and moves its breakpoint', async ({ page }) => {
  await page.goto('/')
  const debug = page.locator('.stage .vs')
  const message = debug.locator('.tsub')
  await expect(message).toHaveText('Paused at CaseService.cls:4')
  await debug.getByRole('button', { name: 'Step over' }).click()
  await expect(message).toHaveText('Paused at CaseService.cls:5')
  await expect(debug.locator('.ln.cur')).toHaveAttribute('data-n', '5')
  await debug.getByRole('button', { name: 'Continue' }).click()
  await expect(message).toHaveText('1 passed')
  await debug.getByRole('button', { name: 'Breakpoint on line 3' }).click()
  await expect(message).toHaveText('Paused at CaseService.cls:3')
  await expect(debug.locator('.vv')).toHaveText('null')
  await debug.getByRole('button', { name: 'Step over' }).click()
  await debug.getByRole('button', { name: 'Restart' }).click()
  await expect(message).toHaveText('Paused at CaseService.cls:3')
})

test('the two preview files work by keyboard, and Create case answers in both', async ({ page }) => {
  await page.goto('/')
  const window = page.locator('.preview-scene')
  await window.scrollIntoViewIfNeeded()
  const component = window.getByRole('tab', { name: 'caseStatus.html' })
  const visualforce = window.getByRole('tab', { name: 'CaseStatus.page' })
  await expect(component).toHaveAttribute('aria-selected', 'true')
  for (const [tab, other, key] of [[component, visualforce, 'ArrowRight'], [visualforce, component, 'ArrowLeft']] as const) {
    const panel = window.getByRole('tabpanel')
    await expect(panel.locator('.saved')).toHaveClass(/off/)
    await panel.getByRole('button', { name: 'Create case' }).click()
    await expect(panel.locator('.saved')).not.toHaveClass(/off/)
    await expect(panel.locator('.ln.lit')).toHaveCount(2)
    await tab.focus()
    await page.keyboard.press(key)
    await expect(other).toBeFocused()
    await expect(other).toHaveAttribute('aria-selected', 'true')
  }
})

test('a press made before a section\'s script arrives still counts, once', async ({ page }) => {
  let release = () => {}
  const held = new Promise<void>(resolve => { release = resolve })
  await page.route(/\/assets\/chunks\/PreviewJob\.[\w-]+\.js$/, async route => { await held; await route.continue() })
  await page.goto('/')
  const create = page.locator('.preview-scene').getByRole('button', { name: 'Create case' }).first()
  const asked = page.waitForRequest(/\/PreviewJob\./)
  await create.scrollIntoViewIfNeeded()
  await asked
  await create.click()
  release()
  const panel = page.locator('.preview-scene').getByRole('tabpanel')
  await expect(panel).toHaveCount(1)
  await expect(panel.locator('.saved')).not.toHaveClass(/off/)
  await expect(panel.locator('.ln.lit')).toHaveCount(2)
  // and the next press is an ordinary one
  await page.locator('.preview-scene').getByRole('tab', { name: 'CaseStatus.page' }).click()
  await expect(page.locator('.preview-scene').getByRole('tabpanel').locator('.saved')).toHaveClass(/off/)
})

test('the first screen shows the headline on two lines from 500px and the window below it', async ({ page }) => {
  for (const [width, height] of [[1920, 1080], [1440, 900], [1280, 720], [1024, 768], [520, 806], [390, 844]]) {
    await page.setViewportSize({ width, height })
    await page.goto('/')
    const window = await page.locator('.stage .win').boundingBox()
    const buttons = await page.locator('.hero .cta').boundingBox()
    expect(window!.y, `${width}x${height} window shows`).toBeLessThan(height - 40)
    expect(window!.y - buttons!.y - buttons!.height, `${width}x${height} air above the window`).toBeGreaterThanOrEqual(40)
    if (width < 500) continue
    const lines = await page.locator('h1').evaluate(h1 => h1.getBoundingClientRect().height / parseFloat(getComputedStyle(h1).lineHeight))
    expect(Math.round(lines), `${width}x${height} headline lines`).toBe(2)
  }
})

test('with reduced motion the picture is drawn and then left alone', async ({ page }) => {
  test.setTimeout(120_000)
  await page.setViewportSize({ width: 520, height: 480 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.addInitScript(allowSoftwareGL)
  await page.addInitScript(countDraws)
  await page.goto('/')
  await expect(page.locator('.sky canvas')).toHaveCount(1)
  await page.waitForTimeout(1000)
  const first = await draws(page)
  expect(first).toBeGreaterThan(0)
  await page.waitForTimeout(800)
  expect(await draws(page)).toBe(first)
})

test('a software renderer gets the logo mark, not a stalled page', async ({ page, browserName }) => {
  test.skip(browserName !== 'chromium', 'only the Chromium test browser renders in software')
  await page.goto('/')
  await expect(page.locator('.sky.no-picture .hero-mark')).toBeVisible()
  await expect(page.locator('.sky canvas')).toHaveCount(0)
})

test('without WebGL2 the logo mark stands where the hill would be', async ({ page }) => {
  await page.addInitScript(() => {
    const getContext = HTMLCanvasElement.prototype.getContext
    HTMLCanvasElement.prototype.getContext = function (this: HTMLCanvasElement, type: string, ...rest: any[]) {
      return type === 'webgl2' ? null : (getContext as any).call(this, type, ...rest)
    } as typeof getContext
  })
  const errors: string[] = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/')
  await expect(page.locator('.sky.no-picture .hero-mark')).toBeVisible()
  await expect(page.locator('.sky canvas')).toHaveCount(0)
  expect(errors).toEqual([])
})

test('leaving and coming back ten times keeps one picture and raises no errors', async ({ page }) => {
  // software frames are slow: a small window keeps them cheap on a busy machine
  test.setTimeout(120_000)
  await page.setViewportSize({ width: 520, height: 480 })
  await page.addInitScript(allowSoftwareGL)
  const errors: string[] = []
  page.on('console', message => { if (['error', 'warning'].includes(message.type()) && !message.text().includes('GPU stall')) errors.push(message.text()) })
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/')
  await expect(page.locator('.sky canvas')).toHaveCount(1)
  for (let turn = 0; turn < 10; turn++) {
    await page.locator('.home-footer a[href="/help/"]').click()
    await expect(page.locator('.glade-home')).toHaveCount(0)
    await page.goBack()
    await expect(page.locator('.sky canvas')).toHaveCount(1)
  }
  await expect(page.locator('canvas')).toHaveCount(1)
  expect(errors).toEqual([])
})

test('a click on the hill blocks neither links nor text selection', async ({ page }) => {
  // software frames are slow, most of all at a phone's pixel ratio
  test.setTimeout(120_000)
  await page.addInitScript(allowSoftwareGL)
  await page.goto('/')
  await expect(page.locator('.sky canvas')).toHaveCount(1)
  const size = page.viewportSize()!
  await page.mouse.click(size.width - 80, 200)
  await page.locator('.lede').selectText()
  expect(await page.evaluate(() => String(getSelection()))).toContain('No org login.')
  await page.locator('.hero .btn').click()
  await expect(page).toHaveURL(/\/get-started$/)
})

test('the windows below the fold are whole without their script, which is fetched only when near', async ({ page }) => {
  const fetched: string[] = []
  page.on('request', request => { const chunk = request.url().match(/\/assets\/chunks\/(\w+(?:Job|Section|Scene|Footer))\./)?.[1]; if (chunk) fetched.push(chunk) })
  const errors: string[] = []
  page.on('console', message => { if (['error', 'warning'].includes(message.type())) errors.push(message.text()) })
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/')
  await page.waitForLoadState('networkidle')
  expect(fetched).toEqual([])
  const whole = ['savesCaseStatus', 'lightning-button', 'glade exec', 'runs-on: ubuntu-latest']
  for (const text of whole) await expect(page.locator('.job').getByText(text).first()).toBeAttached()

  await page.locator('.preview-scene').scrollIntoViewIfNeeded()
  await expect(page.locator('.preview-scene .saved').first()).toHaveClass(/off/)
  expect(fetched).toContain('PreviewJob')
  expect(fetched).not.toContain('TestJob')

  // reached by navigation, nothing is drawn yet, so every section is fetched and drawn
  await page.goto('/help/')
  await page.locator('a.title, .VPNavBarTitle a').first().click()
  await expect(page.locator('.glade-home')).toBeVisible()
  for (const text of whole) await expect(page.locator('.job').getByText(text).first()).toBeAttached()
  await expect(page.locator('.home-footer').getByRole('link', { name: 'Releases' })).toBeAttached()
  expect(errors.filter(text => !text.includes('GPU stall'))).toEqual([])
})
