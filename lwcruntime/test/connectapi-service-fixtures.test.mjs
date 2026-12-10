import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import test from "node:test";
import { chromium } from "./shared-playwright.mjs";
import {
  newLocalPage,
  repoRoot,
  requireLWCToolchain,
  startLWCDevServer,
  testTempDir,
} from "./helpers.mjs";

const fixture = "testdata/local-tests/connectapi-service-fixtures";
const route = "/lwc/preview/component/c/connectApiServiceFixture";

test("LWC renders typed prompt and CMS fixtures and reports service errors", async (t) => {
  if (!requireLWCToolchain(t)) {
    return;
  }
  const project = path.join(testTempDir(t, "glade-connectapi-fixtures-"), "project");
  fs.cpSync(path.join(repoRoot, fixture), project, { recursive: true });
  const server = await startLWCDevServer(t, { projectRel: project, pagePath: route });
  if (!server) {
    return;
  }
  const browser = await chromium.launch({ headless: true });
  try {
    const page = await newLocalPage(browser);
    await page.goto(server.baseURL + route);
    const component = page.locator("c-connect-api-service-fixture");
    const input = component.getByRole("textbox", { name: "Language" });
    const output = component.getByRole("status");
    const alert = component.getByRole("alert");

    async function run(button, method, language, fixtureID) {
      await input.fill(language);
      const [response] = await Promise.all([
        page.waitForResponse((res) => {
          if (!res.url().endsWith("/lightning/wire/apex")) {
            return false;
          }
          const request = res.request().postDataJSON();
          return request?.className === "ServiceFixturePreview" && request.method === method &&
            request.params?.language === language;
        }),
        component.getByRole("button", { name: button }).click(),
      ]);
      assert.equal(response.headers()["x-glade-connectapi-fixture"], fixtureID);
    }

    await run("Generate greeting", "renderPrompt", "en", "greeting-en");
    await output.filter({ hasText: "Hello from the workshop." }).waitFor();
    await run("Generate greeting", "renderPrompt", "fr", "greeting-fr");
    await output.filter({ hasText: "Bonjour de l’atelier." }).waitFor();
    await run("Generate greeting", "renderPrompt", "offline", "greeting-error");
    await alert.filter({ hasText: /temporarily unavailable/ }).waitFor();
    await run("Generate greeting", "renderPrompt", "unknown", undefined);
    await alert.filter({ hasText: /no local ConnectApi fixture matches/ }).waitFor();
    await run("Show content", "renderContent", "fr", "welcome-fr");
    await output.filter({ hasText: "Bienvenue (fr)" }).waitFor();
    await run("Show content", "renderContent", "en", "welcome-missing");
    await output.filter({ hasText: "No content." }).waitFor();

    const responses = path.join(project, ".glade", "responses.json");
    fs.writeFileSync(responses, fs.readFileSync(responses, "utf8").replace("Hello from the workshop.", "Hello after editing."));
    await page.reload();
    await run("Generate greeting", "renderPrompt", "en", "greeting-en");
    await output.filter({ hasText: "Hello after editing." }).waitFor();
  } finally {
    await browser.close();
    await server.close();
  }
});
