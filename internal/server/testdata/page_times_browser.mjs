// Opens each page in a browser whose own zone is not the user's, reads the
// inputs, works through the steps, and reads the inputs again after a reload.
import fs from 'node:fs';
import { createRequire } from 'node:module';

const config = JSON.parse(fs.readFileSync(0, 'utf8'));
const require = createRequire(import.meta.url);
const { chromium } = require(config.playwrightModule);
const browser = await chromium.launch({
  headless: true,
  ...(config.executablePath ? { executablePath: config.executablePath } : {}),
  timeout: 20000,
});
const saves = /wire\/(update|create)Record|db-manager\/objects\/.*\/records/;
const results = {};

async function run(page, step) {
  const target = step.button ? page.getByRole('button', { name: step.button, exact: true }).first() : page.locator(step.selector).nth(step.nth || 0);
  if (step.value === undefined) {
    await target.click({ timeout: 8000 });
  } else {
    await target.fill(step.value, { timeout: 8000 });
    await target.press('Tab');
  }
  await page.waitForTimeout(200);
}

try {
  const context = await browser.newContext({ timezoneId: config.browserZone, locale: 'en-US' });
  for (const item of config.cases) {
    const page = await context.newPage();
    const out = results[item.id] = { errors: [] };
    page.on('pageerror', error => out.errors.push(error.message));
    page.on('console', message => { if (message.type() === 'error') out.errors.push(message.text()); });
    page.on('request', request => { if (saves.test(request.url()) && request.method() !== 'GET') out.sent = request.postData(); });
    const read = () => page.locator(item.inputs).evaluateAll(inputs => inputs.map(input => input.value));
    try {
      const open = async () => {
        await page.goto(config.url + item.path, { waitUntil: 'networkidle', timeout: 40000 });
        for (const step of item.open || []) await run(page, step);
        await page.locator(item.inputs).first().waitFor({ state: 'visible', timeout: 15000 });
        await page.waitForTimeout(400);
      };
      await open();
      out.before = await read();
      for (const step of item.steps) await run(page, step);
      await page.waitForTimeout(1200);
      out.events = await page.evaluate(() => window.pageEvents || []);
      out.text = (await page.locator('main, body').first().innerText()).slice(0, 2000);
      await open();
      out.after = await read();
    } catch (error) {
      out.errors.push(error.message.split('\n')[0]);
    }
    await page.close();
  }
} finally {
  await browser.close();
}
process.stdout.write(JSON.stringify(results));
