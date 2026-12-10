import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import path from "node:path";
import test from "node:test";
import { chromium } from "./shared-playwright.mjs";
import {
  buildDevServerBinary,
  newLocalPage,
  repoRoot,
  requireLWCToolchain,
  startLWCDevServer,
  testTempDir,
} from "./helpers.mjs";

const fixture = "testdata/local-tests/chatter-record-feed";
const accountId = "001000000000001AAA";
const otherAccountId = "001000000000002AAA";
const missingAccountId = "00100000000000ZAAQ";
const recordFeedRoute = (id) => `/lwc/preview/record/Account/${id}?page=Account_Chatter`;
const route = recordFeedRoute(accountId);

test("LWC record feed publishes a post and loads it again from local Apex", async (t) => {
  if (!requireLWCToolchain(t)) {
    return;
  }
  const binary = buildDevServerBinary(t);
  if (!binary) {
    return;
  }
  const project = path.join(repoRoot, fixture);
  const dbPath = path.join(testTempDir(t, "glade-chatter-record-feed-"), "local.sqlite");
  const runDB = (command, ...args) => {
    const result = spawnSync(binary, ["db", command, "--project", project, "--db", dbPath, ...args], {
      cwd: repoRoot,
      encoding: "utf8",
    });
    assert.equal(result.status, 0, result.error?.message ?? result.stderr);
    return result.stdout;
  };
  runDB("seed", "--no-progress", path.join(project, "data/accounts.json"));
  const readPosts = () => JSON.parse(runDB("query", "--json",
    "SELECT Id, ParentId, Body FROM FeedItem ORDER BY Id")).data.records.map((row) => ({
    ...row,
    Id: row.Id.slice(0, 15),
    ParentId: row.ParentId.slice(0, 15),
  }));
  const server = await startLWCDevServer(t, { projectRel: project, pagePath: route, dbPath });

  const browser = await chromium.launch({ headless: true });
  try {
    const page = await newLocalPage(browser);
    const pageErrors = [];
    page.on("pageerror", (error) => pageErrors.push(error.message));
    await page.goto(`${server.baseURL}${route}`);

    const feed = page.locator("c-chatter-record-feed");
    const message = feed.getByRole("textbox", { name: "Message" });
    const postButton = feed.getByRole("button", { name: "Post", exact: true });
    const posts = feed.getByRole("list", { name: "Feed posts" }).getByRole("listitem");
    const text = "The sample account is ready for review.";

    const alert = feed.getByRole("alert");
    await feed.getByText("No posts yet.").or(alert).waitFor();
    assert.deepEqual(await alert.allTextContents(), []);
    assert.equal(await postButton.isDisabled(), true);
    await message.fill(text);
    await postButton.click();
    await feed.getByText("Post published. Refresh the feed to see it.").or(alert).waitFor();
    assert.deepEqual(await alert.allTextContents(), []);
    assert.equal(await message.inputValue(), "");
    assert.equal(await posts.count(), 0);

    await feed.getByRole("button", { name: "Refresh feed" }).click();
    await posts.filter({ hasText: text }).waitFor();
    assert.deepEqual(await posts.allTextContents(), [text]);

    await page.setViewportSize({ width: 390, height: 844 });
    await page.reload();
    await posts.filter({ hasText: text }).waitFor();
    assert.deepEqual(await posts.allTextContents(), [text]);
    const postId = await posts.first().getAttribute("data-post-id");
    assert.match(postId, /^0D5\w{15}$/);
    const stored = [{ Id: postId.slice(0, 15), ParentId: accountId.slice(0, 15), Body: text }];
    assert.deepEqual(readPosts(), stored);
    for (const control of [message, postButton, feed.getByRole("button", { name: "Refresh feed" })]) {
      const bounds = await control.boundingBox();
      assert.ok(bounds && bounds.x >= 0 && bounds.x + bounds.width <= 390, "Feed control fits the narrow viewport");
    }
    assert.deepEqual(await alert.allTextContents(), []);

    await page.goto(`${server.baseURL}${recordFeedRoute(otherAccountId)}`);
    await feed.getByText("No posts yet.").waitFor();
    assert.equal(await posts.count(), 0);

    await page.goto(`${server.baseURL}${recordFeedRoute(missingAccountId)}`);
    await alert.getByText("Resource not found.").waitFor();
    await message.fill("This post must not be stored.");
    await postButton.click();
    await alert.getByText("You posted to a group that has been deleted or archived.").waitFor();
    assert.equal(await message.inputValue(), "This post must not be stored.");
    assert.deepEqual(readPosts(), stored);
    assert.deepEqual(pageErrors, []);
  } finally {
    await browser.close();
    await server.close();
  }
});
