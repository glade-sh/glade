// Replay the captured component controls. Native answers never enter this observer.
import fs from "node:fs";
import { createRequire } from "node:module";
import { pageCount } from "./browser_pages.mjs";

const config = JSON.parse(fs.readFileSync(0, "utf8"));
const { chromium } = createRequire(import.meta.url)(config.playwrightModule);
const browser = await chromium.launch({
  headless: true,
  ...(config.executablePath ? { executablePath: config.executablePath } : {}),
  timeout: 15000,
});
try {
  const values = {}, errors = {};
  // Every ?c__case=ID navigation recreates the component (including wireLast)
  // and document-local LDS caches keyed by endpoint/body. These routes and
  // components use no cookies, storage or service workers.
  // Metadata reads are server-locked; the five projected CRM definitions are
  // prepared up front, so lazy hydration adds no observed history prerequisites.
  const pages = pageCount(3, 18, config.specs.length);
  let next = 0;
  async function worker() {
    const context = await browser.newContext(); // one per page: see browser_pages.mjs
    const page = await context.newPage();
    let pageErrors = [];
    page.on("pageerror", error => pageErrors.push(error.name + ": " + error.message));
    while (next < config.specs.length) {
      const spec = config.specs[next++];
      pageErrors = [];
      try {
        const url = new URL(config.url);
        url.searchParams.set("c__case", spec.id);
        await page.goto(url.href, { waitUntil: "domcontentloaded", timeout: 30000 });
        const result = page.locator("[data-l10-host] [data-result]");
        // Playwright locators cross the component's shadow root.
        await result.waitFor({ state: "attached", timeout: 30000 });
        const startup = await page.evaluate(() => window.__l10Error);
        if (startup) throw new Error(startup.name + ": " + startup.message);
        const ready = JSON.parse(await result.textContent());
        if (ready.id !== spec.id || ready.stage !== "ready") {
          throw new Error("invalid owned ready acknowledgement");
        }
        await page.locator("[data-l10-host] [data-run]").click({ timeout: 30000 });
        await result.evaluate((node, id) => new Promise((resolve, reject) => {
          const complete = () => {
            try {
              const answer = JSON.parse(node.textContent);
              return answer.id === id && answer.stage === "done";
            } catch { return false; }
          };
          if (complete()) { resolve(); return; }
          const observer = new MutationObserver(() => {
            if (complete()) { observer.disconnect(); clearTimeout(timer); resolve(); }
          });
          // The component retains its captured 30000ms no-data/error window.
          // An observer timeout is missing local output, never that native answer.
          const timer = setTimeout(() => {
            observer.disconnect(); reject(new Error("owned acknowledgement timeout"));
          }, 45000);
          observer.observe(node, { subtree: true, childList: true, characterData: true });
        }), spec.id);
        const answer = JSON.parse(await result.textContent());
        if (answer.id !== spec.id || answer.stage !== "done" ||
            !answer.observation || typeof answer.observation !== "object" ||
            Array.isArray(answer.observation)) {
          throw new Error("invalid owned done acknowledgement");
        }
        values[spec.id] = answer.observation;
      } catch (error) {
        const startup = await page.evaluate(() => window.__l10Error).catch(() => null);
        errors[spec.id] = error.message +
          (startup ? "; " + startup.name + ": " + startup.message : "") +
          (pageErrors.length ? "; " + pageErrors.slice(0, 4).join("; ") : "");
      }
    }
    await context.close();
  }
  await Promise.all(Array.from({ length: pages }, worker));
  process.stdout.write(JSON.stringify({ values, errors }));
} finally {
  await browser.close();
}
