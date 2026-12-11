// Runs the extension against a stand-in `glade` that replays real CLI output
// (test/fixtures/cli) and exits with the code the CLI uses.
const assert = require("assert");
const childProcess = require("child_process");
const fs = require("fs");
const Module = require("module");
const os = require("os");
const path = require("path");

const { registeredCommands } = require("./registeredCommands");

let testFixture;
let testArgs;
let failInspect = false;
const fixtures = path.join(__dirname, "fixtures", "cli");
// The extension runs Glade from an absolute host PATH entry, never by bare name.
const hostTools = fs.mkdtempSync(path.join(os.tmpdir(), "vscode-glade-host-"));
const hostGlade = path.join(hostTools, process.platform === "win32" ? "glade.exe" : "glade");
fs.writeFileSync(hostGlade, "stand-in", { mode: 0o700 });
const resolvedGlade = fs.realpathSync.native(hostGlade);
const previousPath = process.env.PATH;
process.env.PATH = [hostTools, previousPath].join(path.delimiter);
const spawn = childProcess.spawn;
childProcess.spawn = (command, args, options) => {
  assert.strictEqual(command, resolvedGlade);
  if (args[0] === "test") testArgs = args;
  if (failInspect && args[0] === "db" && args[1] === "inspect") {
    return spawn(process.execPath, ["-e", "console.error('cannot open database'); process.exitCode = 1"], options);
  }
  if (args[0] === "org" && args[1] === "status" && args[2] === "running") {
    return spawn(process.execPath, ["-p", 'JSON.stringify({alias:"running",status:"running"})'], options);
  }
  const file = args[0] === "test" ? testFixture : { "db inspect": "db-inspect.json", "org status": "org-status-stopped.json" }[args.slice(0, 2).join(" ")];
  assert(file, `Unexpected glade command: ${args.join(" ")}`);
  const replay = "const body = require('fs').readFileSync(process.argv[1]); process.stdout.write(body); process.exitCode = JSON.parse(body).exitCode";
  return spawn(process.execPath, ["-e", replay, path.join(fixtures, file)], options);
};

const originalLoad = Module._load;
Module._load = function patchedLoad(request, parent, isMain) {
  if (request === "vscode") {
    return { workspace: { getConfiguration: () => ({ get: () => undefined }) }, window: {}, Uri: { file: (value) => ({ fsPath: value }) } };
  }
  return originalLoad.call(this, request, parent, isMain);
};
const localOrg = require("../out/localOrg");
Module._load = originalLoad;

async function checkTestCommands(project) {
  const lines = [];
  const errors = [];
  let lastStatus;
  let homeSnapshot;
  const vscode = {
    EventEmitter: class { fire() {} }, TreeItem: class {}, StatusBarAlignment: { Left: 1 },
    workspace: { getConfiguration: () => ({ get: () => undefined }) },
    languages: { createDiagnosticCollection() {} },
    window: {
      registerTreeDataProvider() {},
      createOutputChannel: name => ({ show() {}, appendLine(text) { if (name === "Glade Tests") lines.push(text); } }),
      showErrorMessage: async message => { errors.push(message); },
    },
  };
  const services = {
    "./hub/controller": { GladeHomeController: class {
      constructor(_context, options) { homeSnapshot = options.snapshot; }
      update() {}
    } },
    "./projectContext": { findProjectContext: () => project },
    "./tests/controller": { GladeTestController: class { discover() {} } },
    "./status": { GladeStatus: class {
      setBusy() {} setPluginActionCount() {} setChangedRecords() {} setMissingDb() {}
      setLastRun(summary) { lastStatus = summary; }
    } },
  };
  const home = "glade.runLocalProof";
  const lens = "glade.runLocalTestFromCodeLens";
  const commands = registeredCommands([home, lens], vscode, services, [
    "./gladeCli", "./output", "./localOrg", "./localOrgModel", "./tests/runner", "./startHereState",
    "./plugins/controller", "./plugins/model", "./views/startHereView", "./views/runsView", "./views/localOrgView",
    "./views/debugView", "./views/pluginsView",
  ]);
  for (const [command, fixture, patterns, methodName] of [
    [home, "test-changed-failed", [/ATest\.good: pass/, /ATest\.bad: fail/, /1 pass, 1 fail/]],
    [lens, "test-failed", [/ATest\.good: pass/, /ATest\.bad: fail/, /1 pass, 1 fail/]],
    [home, "mixed-changed", [/ATest\.good: pass/, /ATest\.bad: fail/, /1 pass, 1 fail/]],
    [lens, "mixed-ordinary", [/ATest\.good: pass/, /ATest\.bad: fail/, /1 pass, 1 fail/]],
    [lens, "mixed-selected", [/ATest\.good: pass/, /1 pass, 0 fail/], "good"],
    [lens, "test-missing-method", [/no test method matched --class "ATest" --method "noSuch"/], "noSuch"],
    [lens, "test-dependency-signature", [/readsDependency: compile_error/, /0 pass, 1 fail/, /"failed": 0/, /"compileErrors": 1/]],
    [home, "test-compile-error", [/ATest\.good: pass/, /1 pass, 0 fail/, /Invalid type: MissingType/]],
    [lens, "test-compile-error", [/ATest\.good: pass/, /1 pass, 0 fail/, /Invalid type: MissingType/]],
  ]) {
    testFixture = fixture + ".json";
    lines.length = 0;
    const target = { className: fixture === "test-dependency-signature" ? "RunnerCompileProbeTest" : "ATest" };
    if (methodName) target.methodName = methodName;
    testArgs = undefined;
    await commands[command](target);
    assert.deepStrictEqual(testArgs, command === home
      ? ["test", "changed", "--project", project.projectRoot, "--since", "origin/main", "--json"]
      : ["test", "--project", project.projectRoot, "--json", "--class", target.className, ...(target.methodName ? ["--method", target.methodName] : [])]);
    assert.deepStrictEqual(errors, []);
    for (const pattern of patterns) assert.match(lines.join("\n"), pattern, command + " " + fixture);
    for (const { className, message } of require(path.join(fixtures, testFixture)).data.excludedClasses || []) {
      const diagnostic = `Excluded ${className}: ${message}`;
      assert(lines.some(line => line.includes(diagnostic)), command + " " + diagnostic);
      if (command === home) assert(lastStatus.commandError.includes(diagnostic));
    }
    if (command === home && fixture === "mixed-changed") {
      assert.match(require("../out/statusModel").buildStatusText({ ...homeSnapshot(), projectReady: true }), /1 fail/);
    }
    if (command === home && fixture === "test-compile-error") {
      const snapshot = { ...homeSnapshot(), project, projectReady: true };
      assert.deepStrictEqual(snapshot.lastRun, lastStatus);
      const hub = require("../out/hub/model");
      const task = hub.buildHubHome(snapshot).find(group => group.id === "run");
      const state = hub.buildHubState(snapshot).find(section => section.id === "tests");
      const start = require("../out/startHereModel").buildStartHereRows(snapshot).find(row => row.id === "last-run");
      assert.equal(task.status.tone, "error");
      assert.equal(state.tone, "error");
      for (const message of [task.status.label, state.rows.find(row => row.label === "Last run").value, start.description]) {
        assert.match(message, /1 pass, 0 fail/);
        assert.match(message, /Invalid type: MissingType/);
      }
      assert.match(require("../out/statusModel").buildStatusText(snapshot), /command failed/);

      failInspect = true;
      lastStatus = undefined;
      await commands[home]();
      failInspect = false;
      assert.deepStrictEqual(lastStatus, snapshot.lastRun);
      assert.deepStrictEqual(homeSnapshot().lastRun, snapshot.lastRun);
      assert.deepStrictEqual(errors.splice(0), ["Glade post-test refresh failed: glade db inspect failed: cannot open database"]);
    }
  }
}

(async () => {
  try {
    const project = { projectRoot: __dirname };
    const inspect = await localOrg.inspectLocalOrg(project, { name: "dev", dbPath: "d.sqlite" });
    assert.strictEqual(inspect.objects, 230);
    assert.strictEqual(inspect.records, 521);
    assert.strictEqual(inspect.profiles, 38);
    const rows = await localOrg.inspectLocalOrgRows(project, { name: "dev", dbPath: "d.sqlite" });
    assert.strictEqual(rows.length, 230);
    assert.strictEqual(rows.reduce((total, row) => total + row.rows, 0), 521);
    assert.deepStrictEqual(rows.filter((row) => ["Account", "BusinessHours", "Profile", "User"].includes(row.name)), [
      { name: "Account", rows: 0 }, { name: "BusinessHours", rows: 1 }, { name: "Profile", rows: 38 }, { name: "User", rows: 2 },
    ]);

    const state = await localOrg.checkProjectOrg(project, "dev");
    assert.strictEqual(state.state, "stopped");
    assert.strictEqual(state.alias, "dev");
    assert(state.detail.includes("connection refused"), state.detail);

    // A flat payload is still read as before.
    assert.strictEqual((await localOrg.checkProjectOrg(project, "running")).state, "running");
    await checkTestCommands(project);
  } finally {
    childProcess.spawn = spawn;
    process.env.PATH = previousPath;
    fs.rmSync(hostTools, { recursive: true, force: true });
  }
})().catch((error) => {
  console.error(error);
  process.exit(1);
});
