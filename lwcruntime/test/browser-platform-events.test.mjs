import assert from "node:assert/strict";
import path from "node:path";
import test from "node:test";
import { chromium } from "./shared-playwright.mjs";
import {
  localClientFetch,
  newLocalPage,
  requireLWCToolchain,
  startLWCDevServer,
  testTempDir,
} from "./helpers.mjs";

const projectRel = "testdata/local-tests/browser-platform-events";
const pagePath = "/lwc/preview/component/c/browserEventFeed";
const committedChannel = "/event/BrowserCommitted__e";
const immediateChannel = "/event/BrowserImmediate__e";

async function recordedMessages(server, channel, after = -2) {
  const query = new URLSearchParams({ channel, after });
  const response = await localClientFetch(`${server.baseURL}/lightning/local/emp.json?${query}`);
  assert.equal(response.status, 200);
  const { events } = await response.json();
  return events.map((event) => {
    assert.equal(event.channel, channel);
    assert.ok(Number.isSafeInteger(event.data.event.replayId));
    return event.data.payload.Message__c;
  });
}

async function accountNames(server) {
  const query = new URLSearchParams({ q: "SELECT Name FROM Account ORDER BY Name" });
  const response = await localClientFetch(`${server.baseURL}/services/data/v67.0/query?${query}`);
  assert.equal(response.status, 200);
  const { records } = await response.json();
  return records.map((record) => record.Name);
}

async function openFeed(browser, server) {
  const page = await newLocalPage(browser);
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.goto(`${server.baseURL}${pagePath}`);
  const feed = page.locator("c-browser-event-feed");
  const committed = feed.getByRole("list", { name: "Committed events" }).getByRole("listitem");
  const immediate = feed.getByRole("list", { name: "Immediate events" }).getByRole("listitem");
  const action = (name) => feed.getByRole("button", { name, exact: true }).click();
  const status = (text) => feed.getByText(text, { exact: true }).waitFor();
  await action("Subscribe");
  await status("Subscribed");
  return {
    committed, immediate, action, status, errors,
    async send(message, outcome = "Commit") {
      await feed.getByRole("textbox", { name: "Message" }).fill(message);
      await action(outcome);
      if (outcome === "Fail") {
        await status("The action failed after publishing.");
      } else {
        await status(`Finished: ${message}`);
      }
    },
  };
}

test("LWC EMP delivers local Apex platform events with transaction and org boundaries", async (t) => {
  if (!requireLWCToolchain(t)) {
    return;
  }
  const temp = testTempDir(t, "glade-browser-platform-events-");
  const first = await startLWCDevServer(t, { projectRel, pagePath, dbPath: path.join(temp, "first.sqlite") });
  const second = await startLWCDevServer(t, { projectRel, pagePath, dbPath: path.join(temp, "second.sqlite") });
  if (!first || !second) {
    return;
  }

  const browser = await chromium.launch({ headless: true });
  try {
    const left = await openFeed(browser, first);
    const right = await openFeed(browser, second);

    await left.send("Alpha");
    await left.committed.getByText("Alpha second", { exact: true }).waitFor();
    await left.immediate.getByText("Alpha", { exact: true }).waitFor();
    assert.deepEqual(await left.committed.allTextContents(), ["Alpha first", "Alpha second"]);
    const ids = await left.committed.evaluateAll((rows) => rows.map((row) => Number(row.dataset.replayId)));
    assert.ok(ids[0] > 0 && ids[1] > ids[0]);
    assert.deepEqual(await recordedMessages(first, committedChannel, ids[0]), ["Alpha second"]);
    assert.deepEqual(await recordedMessages(first, committedChannel, -1), []);

    await left.send("Explicit rollback", "Rollback");
    await left.immediate.getByText("Explicit rollback", { exact: true }).waitFor();
    await left.send("Unhandled rollback", "Fail");
    await left.immediate.getByText("Unhandled rollback", { exact: true }).waitFor();
    await left.send("Failed queued job", "Fail queued job");
    await left.immediate.getByText("Failed queued job", { exact: true }).waitFor();
    assert.deepEqual(await recordedMessages(first, committedChannel), ["Alpha first", "Alpha second"]);
    assert.deepEqual(await left.immediate.allTextContents(), [
      "Alpha", "Explicit rollback", "Unhandled rollback", "Failed queued job",
    ]);
    assert.deepEqual(await accountNames(first), ["Alpha"]);
    assert.deepEqual(await recordedMessages(second, immediateChannel), []);

    await right.send("Beta");
    await right.committed.getByText("Beta second", { exact: true }).waitFor();
    await right.immediate.getByText("Beta", { exact: true }).waitFor();
    assert.deepEqual(await right.committed.allTextContents(), ["Beta first", "Beta second"]);
    assert.deepEqual(await right.immediate.allTextContents(), ["Beta"]);
    assert.deepEqual(await accountNames(second), ["Beta"]);
    assert.deepEqual(await recordedMessages(first, committedChannel), ["Alpha first", "Alpha second"]);

    await left.action("Unsubscribe");
    await left.status("Unsubscribed");
    await left.send("While unsubscribed");
    assert.deepEqual(await recordedMessages(first, committedChannel), [
      "Alpha first", "Alpha second", "While unsubscribed first", "While unsubscribed second",
    ]);
    await left.action("Subscribe");
    await left.status("Subscribed");
    await left.send("After resubscribing");
    await left.committed.getByText("After resubscribing second", { exact: true }).waitFor();
    await left.immediate.getByText("After resubscribing", { exact: true }).waitFor();
    assert.deepEqual(await left.committed.allTextContents(), [
      "Alpha first", "Alpha second", "After resubscribing first", "After resubscribing second",
    ]);
    assert.deepEqual(await left.immediate.allTextContents(), [
      "Alpha", "Explicit rollback", "Unhandled rollback", "Failed queued job", "After resubscribing",
    ]);
    assert.deepEqual([...left.errors, ...right.errors], []);
  } finally {
    await browser.close();
  }
});
