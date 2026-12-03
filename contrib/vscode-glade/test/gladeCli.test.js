const assert = require("assert");
const fs = require("fs");
const os = require("os");
const path = require("path");
const glade = require("../out/gladeCli");

assert.deepStrictEqual(
  glade.buildGladeArgs("config", ["show", "--project", "/repo", "--json"]),
  ["config", "show", "--project", "/repo", "--json"],
);

assert.deepStrictEqual(glade.parseJSONOutput('{"ok":true}\n', "glade test"), { ok: true });

assert.throws(
  () => glade.parseJSONOutput("not json", "glade test"),
  /glade test produced invalid JSON/,
);

assert.throws(
  () => glade.parseJSONOutput("", "glade test changed"),
  /glade test changed produced no JSON output/,
);

assert.deepStrictEqual(
  glade.parseJSONRunResult({ code: 1, stdout: '{"summary":{"failed":1}}\n', stderr: "" }, "glade test", [0, 1]),
  { summary: { failed: 1 } },
);

assert.throws(
  () =>
    glade.parseJSONRunResult(
      { code: 1, stdout: "", stderr: "glade: bad revision origin/main\n" },
      "glade test changed",
      [0, 1],
    ),
  /glade test changed failed: glade: bad revision origin\/main/,
);

assert.throws(
  () => glade.parseJSONRunResult({ code: 2, stdout: '{"summary":{"failed":1}}\n', stderr: "bad args" }, "glade test", [0, 1]),
  /glade test failed: bad args/,
);

function assertAbsoluteHostExecutableResolution() {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "vscode-glade-executable-"));
  const previousPath = process.env.PATH;
  const previousDir = process.cwd();
  const filename = process.platform === "win32" ? "glade.exe" : "glade";
  try {
    const trustedDir = path.join(directory, "host tools");
    const workspaceDir = path.join(directory, "project");
    fs.mkdirSync(trustedDir);
    fs.mkdirSync(path.join(workspaceDir, "relative-bin"), { recursive: true });
    fs.writeFileSync(path.join(trustedDir, filename), "host path fixture", { mode: 0o700 });
    fs.writeFileSync(path.join(workspaceDir, filename), "workspace path fixture", { mode: 0o700 });
    fs.writeFileSync(path.join(workspaceDir, "relative-bin", filename), "relative path fixture", { mode: 0o700 });
    process.chdir(workspaceDir);
    process.env.PATH = ["", "relative-bin", trustedDir].join(path.delimiter);
    assert.strictEqual(glade.resolveGladeExecutable(), fs.realpathSync.native(path.join(trustedDir, filename)));
    process.env.PATH = ["", "relative-bin"].join(path.delimiter);
    assert.throws(() => glade.resolveGladeExecutable(), /extension host PATH/);
  } finally {
    process.chdir(previousDir);
    if (previousPath === undefined) {
      delete process.env.PATH;
    } else {
      process.env.PATH = previousPath;
    }
    fs.rmSync(directory, { recursive: true, force: true });
  }
}

assertAbsoluteHostExecutableResolution();

function assertSfResolutionIgnoresCwd() {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "vscode-glade-sf-"));
  const previousPath = process.env.PATH;
  const previousDir = process.cwd();
  const names = process.platform === "win32" ? ["sf.exe", "sf.cmd"] : ["sf"];
  try {
    const trustedDir = path.join(directory, "host tools");
    const workspaceDir = path.join(directory, "project");
    fs.mkdirSync(trustedDir);
    fs.mkdirSync(path.join(workspaceDir, "relative-bin"), { recursive: true });
    for (const name of names) {
      fs.writeFileSync(path.join(workspaceDir, name), "planted", { mode: 0o700 });
      fs.writeFileSync(path.join(workspaceDir, "relative-bin", name), "planted", { mode: 0o700 });
    }
    process.chdir(workspaceDir);
    process.env.PATH = ["", "relative-bin"].join(path.delimiter);
    assert.throws(() => glade.resolveSfExecutable(), /extension host PATH/);
    fs.writeFileSync(path.join(trustedDir, names[names.length - 1]), "host sf", { mode: 0o700 });
    process.env.PATH = ["", "relative-bin", trustedDir].join(path.delimiter);
    assert.strictEqual(glade.resolveSfExecutable(), fs.realpathSync.native(path.join(trustedDir, names[names.length - 1])));
  } finally {
    process.chdir(previousDir);
    if (previousPath === undefined) {
      delete process.env.PATH;
    } else {
      process.env.PATH = previousPath;
    }
    fs.rmSync(directory, { recursive: true, force: true });
  }
}

assertSfResolutionIgnoresCwd();

async function assertDirectFileOutput() {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "vscode-glade-export-"));
  const outputPath = path.join(directory, "local data & backups.json");
  const payload = Buffer.from([0x7b, 0x22, 0x26, 0xff, 0x22, 0x7d]);
  const script = `process.stdout.write(Buffer.from("${payload.toString("base64")}", "base64"))`;
  try {
    const result = await glade.runCommandToFile(process.execPath, ["-e", script], outputPath);
    assert.deepStrictEqual(result, { code: 0, stdout: "", stderr: "" });
    assert.deepStrictEqual(fs.readFileSync(outputPath), payload);
    const failed = await glade.runCommandToFile(process.execPath, [
      "-e", "process.stdout.write('incomplete'); process.stderr.write('export stopped'); process.exitCode = 3;",
    ], outputPath);
    assert.deepStrictEqual(failed, { code: 3, stdout: "", stderr: "export stopped" });
    assert.deepStrictEqual(fs.readFileSync(outputPath), payload);
    assert.deepStrictEqual(fs.readdirSync(directory), [path.basename(outputPath)]);
  } finally {
    fs.rmSync(directory, { recursive: true, force: true });
  }
}

void assertDirectFileOutput().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
