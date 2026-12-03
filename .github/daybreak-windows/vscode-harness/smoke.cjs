const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { setTimeout: sleep } = require("node:timers/promises");
const vscode = require("vscode");

exports.run = async function () {
  assert.equal(process.platform, "win32");
  const trusted = process.env.GLADE_EDITOR_SMOKE_MODE === "trusted";
  const argvPath = process.env.GLADE_EDITOR_SMOKE_ARGV;
  assert.equal(vscode.workspace.isTrusted, trusted, "expected VS Code trust state");
  const glade = vscode.extensions.getExtension("glade.vscode-glade");
  if (!trusted) {
    assert.ok(!glade?.isActive, "Glade activated in Restricted Mode");
    assert.equal(fs.existsSync(argvPath), false, "Glade launched in Restricted Mode");
    console.log("Restricted workspace kept the extension inactive.");
    return;
  }
  assert.ok(glade, "Glade VSIX is installed");
  await glade.activate();
  assert.ok(glade.isActive, "Glade activated in a trusted workspace");
  const root = fs.realpathSync.native(vscode.workspace.workspaceFolders[0].uri.fsPath);
  await vscode.commands.executeCommand("glade.openTui");
  for (let attempt = 0; attempt < 120; attempt++) {
    if (fs.existsSync(argvPath) && fs.statSync(argvPath).size > 0) {
      const args = JSON.parse(fs.readFileSync(argvPath, "utf8"));
      assert.equal(args.length, 5);
      assert.deepEqual(args.slice(0, 2), ["tui", "--project"]);
      assert.equal(path.normalize(args[2]).toLowerCase(), path.normalize(root).toLowerCase());
      assert.deepEqual(args.slice(3), ["--view", "project"]);
      console.log("Trusted workspace launched the native executable and preserved the spaced project argument.");
      return;
    }
    await sleep(250);
  }
  throw new Error("Glade's integrated terminal did not launch the native executable");
};
