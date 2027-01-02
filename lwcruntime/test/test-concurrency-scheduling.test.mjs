import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

const packageJSON = JSON.parse(
  await readFile(new URL("../package.json", import.meta.url), "utf8"),
);
const runner = await readFile(new URL("./run.sh", import.meta.url), "utf8");

test("runtime test files use bounded configurable concurrency", () => {
  assert.equal(packageJSON.scripts.test, "bash test/run.sh");
  assert.match(
    runner,
    /node --test "--test-concurrency=\$\{GLADE_LWCRUNTIME_TEST_CONCURRENCY:-2\}"/,
  );
});
