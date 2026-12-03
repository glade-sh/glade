const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { resolveGladeExecutable, runGlade } = require(process.env.GLADE_EDITOR_SMOKE_MODULE);

async function main() {
  assert.equal(process.platform, "win32");
  const root = process.env.GLADE_EDITOR_SMOKE_ROOT;
  const hostTools = path.join(root, "Host Tools");
  const project = path.join(root, "Native Project With Spaces");
  fs.mkdirSync(project, { recursive: true });
  process.env.PATH = hostTools + path.delimiter + process.env.PATH;
  process.env.GLADE_EDITOR_SMOKE_ARGV = path.join(root, "launcher-argv.json");
  assert.equal(resolveGladeExecutable(), fs.realpathSync.native(path.join(hostTools, "glade.exe")));
  const args = ["tui", "--project", project, "--view", "tests"];
  assert.equal((await runGlade(args, { cwd: project })).code, 0);
  assert.deepEqual(JSON.parse(fs.readFileSync(process.env.GLADE_EDITOR_SMOKE_ARGV, "utf8")), args);
  console.log("Native launcher preserved the executable and project paths containing spaces.");
}

main().catch((error) => { console.error(error); process.exitCode = 1; });
