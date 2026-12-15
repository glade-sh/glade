const assert = require("node:assert/strict");
const Module = require("node:module");
const { EventEmitter } = require("node:events");
const path = require("node:path");
const os = require("node:os");
const fs = require("node:fs");

const marker = "synthetic-private-value";
const lines = [];
const output = { appendLine: line => lines.push(line), clear() {}, show() {} };
const commands = new Map();
const launches = [];
const project = { projectRoot: marker };
const vscode = {
  workspace: { getConfiguration: () => ({ get: key => key === "enableLsp" || undefined }) },
  commands: {
    executeCommand: async () => {},
    registerCommand: (name, callback) => commands.set(name, callback),
  },
  window: {
    createOutputChannel: () => output,
    activeTextEditor: {
      selection: { isEmpty: true },
      document: { getText: () => marker },
    },
  },
  Uri: { file: name => name },
};

const originalLoad = Module._load;
Module._load = function(request, parent, isMain) {
  if (request === "vscode") return vscode;
  if (request === "./projectContext") return { findProjectContext: async () => project };
  if (request === "child_process") {
    return {
      spawn(command, args, options) {
        launches.push({ command, args, options });
        return Object.assign(new EventEmitter(), { stdout: new EventEmitter(), stderr: new EventEmitter() });
      },
    };
  }
  if (request === "vscode-languageclient/node") {
    return { LanguageClient: class {
      constructor(_id, _name, server) { launches.push(server); }
      async start() {}
      async stop() {}
    } };
  }
  return originalLoad.call(this, request, parent, isMain);
};
const { registerGladeCommands } = require("../out/commands");
const { GladeTestWatch } = require("../out/tests/watch");
const { GladeLspClient } = require("../out/lsp");
const { WorkbenchController } = require("../out/workbench/controller");
const { PluginController } = require("../out/plugins/controller");
const cli = require("../out/gladeCli");
const { GladeOutput } = require("../out/output");
const { salesforceTargetStateFromDisplay } = require("../out/hub/salesforce");
Module._load = originalLoad;

function checkLog(expected) {
  assert(!lines.some(line => line.includes(marker)), "operational output contains private input");
  assert.deepEqual(lines.splice(0), expected);
}

async function checkLaunchMessages(binary) {
  registerGladeCommands({ subscriptions: [] });
  await commands.get("glade.executeAnonymous")();
  new GladeTestWatch(output).start(project);
  const lsp = new GladeLspClient(output);
  await lsp.sync(project);
  await lsp.stop();
  checkLog(["> glade exec --debug-log -", "$ glade test --daemon --watch", "Glade LSP starting", "Glade LSP stopped."]);
  assert.equal(launches.length, 3);
  for (const launch of launches) {
    assert.equal(launch.command, binary);
    assert(launch.options.cwd === marker && launch.args.includes(marker));
  }
}

async function checkRegisteredHandlers(hints, summary) {
  // Use the extension entry point and its registered callbacks. Only the
  // editor surfaces and helper processes are substituted.
  const noop = () => {};
  const widget = class {
    constructor() { return new Proxy(this, { get: (target, key) => target[key] || noop }); }
    snapshot() { return {}; }
    plugins() { return []; }
    latestArtifacts() { return []; }
    actionRowsForView() { return []; }
  };
  const controls = new Proxy({ pluginArtifactRows: () => [], registerApexLogProviders: noop,
    registerGladeCommands: noop }, { get: (target, key) => target[key] || widget });
  const state = { ready: true };
  const replaySource = "\n\n" + marker;
  const local = { objects: 2, records: 9, path: marker, byObject: { [marker]: 7 } };
  const replacements = {
    "./hub/salesforce": { checkSalesforceTarget: async () => ({ state: "ready", label: marker }) },
    "./localOrg": { configuredActiveEnvironment: () => ({ name: marker, dbPath: marker }),
      inspectLocalOrg: async () => local },
    "./projectContext": { findProjectContext: async () => project },
    "./tests/runner": { runApexTest: async () => ({ summary: { ...summary, [marker]: marker } }) },
    "./gladeCli": { ...cli, runGladeJSON: async () => {
      if (!state.ready) throw new Error(marker);
      return { data: { source: replaySource, warnings: [...hints, marker] } };
    } },
  };
  const ui = /^(?:\.\/views\/|\.\/(?:status|startHereState|lsp|tests\/(?:watch|controller)|hub\/controller|workbench\/controller|plugins\/controller|apexLog\/(?:providers|cache|diagnostics)|commands)$)/;
  vscode.window.activeTextEditor = undefined;
  const hostSurface = original => new Proxy(original || {}, { get: (target, key) => key in target ? target[key] : noop });
  vscode.window = hostSurface({ ...vscode.window, showErrorMessage: async () => undefined });
  vscode.workspace = hostSurface(vscode.workspace);
  vscode.languages = hostSurface({ createDiagnosticCollection: () => ({ clear: noop }) });
  vscode.debug = hostSurface({ startDebugging: async (_, config) => {
    assert.equal(config.source, replaySource);
    return true;
  } });
  Module._load = function(request, parent, isMain) {
    if (request === "vscode") return vscode;
    if (parent?.filename.endsWith(path.join("out", "extension.js"))) {
      if (replacements[request]) return replacements[request];
      if (ui.test(request)) return controls;
    }
    return originalLoad.call(this, request, parent, isMain);
  };
  try {
    require("../out/extension").activate({ subscriptions: [], workspaceState: { get: noop } });
  } finally {
    Module._load = originalLoad;
  }
  await new Promise(resolve => setImmediate(resolve));
  await commands.get("glade.salesforceTargetStatus")();
  checkLog(["Salesforce target: ready"]);
  await commands.get("glade.replayDebugLog")({ fsPath: marker + ".log" });
  checkLog(["$ glade debug replay", ...hints.map(hint => "Replay warning: " + hint), "Replay reported 1 warning(s)"]);
  state.ready = false;
  await commands.get("glade.replayDebugLog")({ fsPath: marker + ".log" });
  checkLog(["$ glade debug replay", "Glade replay failed"]);
  await commands.get("glade.inspectEnvironment")();
  await commands.get("glade.inspectLocalOrg")();
  checkLog(["Database: 2 objects, 9 records", "Database: 2 objects, 9 records"]);
  await commands.get("glade.runLocalTestFromCodeLens")({ className: marker });
  checkLog(["$ glade test", JSON.stringify(summary, null, 2)]);
}

async function main() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), marker));
  try {
    const binary = path.join(root, process.platform === "win32" ? "glade.exe" : "glade");
    fs.writeFileSync(binary, "", { mode: 0o700 });
    process.env.PATH = root + path.delimiter + process.env.PATH;
    await checkLaunchMessages(fs.realpathSync(binary));
    const controller = new WorkbenchController(output, () => {});
    controller.setProject({ projectRoot: root });
    const query = "SELECT Id FROM Account WHERE Name = '" + marker + "'";
    const entry = await controller.createEntry("soql", marker, query);
    const calls = [];
    cli.runGlade = async (args, options) => {
      calls.push(args);
      assert(options.cwd === root);
      return { code: 0, stdout: '{"records":[],"totalSize":0}', stderr: "" };
    };
    await controller.runEntry(entry.id);
    await controller.describe(marker);
    assert(calls[0].includes(query) && calls[0].includes(root));
    assert(calls[1].includes(marker));
    checkLog(["$ glade db query", "SOQL returned 0 row(s)", "$ glade db describe"]);

    const { workbenchStorePath } = require("../out/workbench/store");
    fs.writeFileSync(workbenchStorePath(root, "soql"), JSON.stringify({ version: marker }));
    controller.reload();
    checkLog(["Glade Workbench store failed: unsupported workbench store version"]);
    fs.writeFileSync(workbenchStorePath(root, "soql"), JSON.stringify({version: 1, entries: marker}));
    controller.reload();
    checkLog(["Glade Workbench store failed: workbench store entries must be an array"]);

    fs.writeFileSync(workbenchStorePath(root, "soql"), "null");
    controller.reload();
    checkLog(["Glade Workbench store failed: workbench store must be an object"]);

    const notices = [];
    const plugin = new PluginController({
      project: async () => ({ projectRoot: root }),
      openDialog: async () => [marker],
      runGlade: async () => ({ code: 1, stdout: marker, stderr: "invalid plugin manifest: " + marker }),
      inputBox: async () => undefined,
      showError: msg => notices.push(msg),
      log: output.appendLine,
    });
    await plugin.refresh();
    await plugin.installPluginArchive();
    await plugin.runAction({ id: "example", title: marker, command: ["example"], args: [] });
    checkLog(["glade plugins list failed (exit code 1)", "glade plugins install failed (exit code 1)", "Plugin action failed (exit code 1)"]);

    assert.equal(notices.length, 3);
    assert(notices.every(msg => msg.includes("invalid plugin manifest") && !msg.includes(marker)));
    await plugin.runAction({ id: "example", command: ["example"], inputs: [{ name: "target", type: "text" }],
      args: ["${activeFile}", "${input.target}", "${" + marker + "}"] });
    checkLog(["Missing values for action tokens: activeFile, input.target, [REDACTED]"]);

    // Exercise the same output methods used by the extension command handlers.
    const channels = new GladeOutput();
    for (const identity of [{ username: marker }, { orgId: marker }]) {
      const target = salesforceTargetStateFromDisplay({ result: { ...identity, connectedStatus: "Connected" } });
      assert(target.label === marker);
      channels.salesforceStatus(target.state);
      checkLog(["Salesforce target: ready"]);
    }
    assert.throws(
      () => cli.parseJSONRunResult({ code: 2, stdout: "", stderr: marker }, "glade debug replay"),
      error => error.message.includes(marker) && cli.commandFailure("Glade replay", error) === "Glade replay failed (exit code 2)",
    );
    assert.throws(
      () => cli.parseJSONRunResult({ code: 0, stdout: "", stderr: marker }, "glade debug replay"),
      error => error.message.includes(marker) && cli.commandFailure("Glade replay", error) === "Glade replay failed",
    );
    const hints = ["entry point could not be inferred; capture Apex Code at DEBUG or higher",
      "no setup data could be inferred; capture Database at INFO or higher",
      "log has no METHOD_ENTRY detail; capture Apex Code at FINER or FINEST for better call-stack replay"];
    channels.replayWarnings([...hints, marker, hints[0] + marker]);
    checkLog([...hints.map(hint => "Replay warning: " + hint), "Replay reported 2 warning(s)"]);
    channels.databaseSummary({ path: marker, byObject: { [marker]: 7 }, objects: 2, records: 9 });
    channels.databaseSummary({ objects: marker, records: marker });
    checkLog(["Database: 2 objects, 9 records", "Database: ? objects, ? records"]);
    const summary = { total: 7, passed: 2, failed: 1, skipped: 4, compileErrors: 0, runtimeErrors: 0,
      unsupported: 0, errors: 0, durationMs: 12, excludedClasses: 1, coverageGateFailed: true };
    await checkRegisteredHandlers(hints, summary);
    channels.testSummary({ ...summary, [marker]: marker });
    channels.testSummary({ total: marker, coverageGateFailed: marker });
    checkLog([JSON.stringify(summary, null, 2), JSON.stringify({ total: "?", coverageGateFailed: "?" }, null, 2)]);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
}

main().catch(error => {
  // A failing assertion may contain the synthetic values under test.
  console.error(error.stack.replaceAll(marker, "[fixture]"));
  process.exitCode = 1;
});
