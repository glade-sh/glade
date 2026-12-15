const assert = require("assert");
const fs = require("fs");
const path = require("path");
const { test } = require("node:test");
const { runInNewContext } = require("node:vm");
const ts = require("typescript");
const { commandFailure } = require("../out/gladeCli");

const source = fs.readFileSync(path.resolve(__dirname, "../src/extension.ts"), "utf8");

function commandBlock(command, nextCommand) {
  const start = source.indexOf(`vscode.commands.registerCommand("${command}"`);
  assert(start >= 0, `${command} registration must exist`);
  const end = nextCommand
    ? source.indexOf(`vscode.commands.registerCommand("${nextCommand}"`, start)
    : source.indexOf("vscode.workspace.onDidChangeConfiguration", start);
  assert(end > start, `${command} block must have an end marker`);
  return source.slice(start, end);
}

const runProof = commandBlock("glade.runLocalProof", "glade.createProjectOrg");
const runProofCatch = runProof.slice(runProof.indexOf("catch (error)"));
assert(runProofCatch.includes("startHereState.setLastRun"), "failed local proof must update Home run state");
assert(runProofCatch.includes("updateHome();"), "failed local proof must refresh Home");

const proofRegistration = ts.transpileModule(runProof.trim().replace(/,$/, ";"), {
  compilerOptions: { target: ts.ScriptTarget.ES2022 },
}).outputText;

for (const step of ["database inspection", "test discovery"]) {
  test("local proof retains its finished summary after " + step + " fails", async () => {
    const summary = { label: "Changed tests", passed: 3, failed: 2, durationMs: 45 };
    const error = new Error(step + " failed");
    const noop = () => {};
    let lastRun;
    let homeRun;
    let runsViewRun;
    let statusRun;
    const notices = [];
    const testOutput = [];
    const command = runInNewContext(proofRegistration, {
      Error,
      vscode: {
        commands: { registerCommand: (_id, callback) => callback },
        workspace: { getConfiguration: () => ({ get: () => undefined }) },
        window: { showErrorMessage: async (message) => { notices.push(message); } },
      },
      projectOrWarn: async () => ({}),
      configuredActiveEnvironment: () => ({ name: "test", dbPath: "local.sqlite" }),
      changedTestArgs: () => ["test", "--changed"],
      runChangedTests: async () => summary,
      startHereSummary: (label, run) => ({ ...run, label }),
      startHereState: {
        setLastRun: (run) => { lastRun = run; },
        snapshot: () => ({ watchRunning: false }),
        setLocalOrgSummary: noop,
        setMissingDb: noop,
      },
      runsView: { setState: (state) => { runsViewRun = state.lastRun; } },
      status: {
        setBusy: noop,
        setLastRun: (run) => { statusRun = { ...run }; },
        setMissingDb: noop,
        setChangedRecords: noop,
      },
      output: {
        tests: { show: noop, appendLine: (line) => { testOutput.push(line); } },
        databaseSummary: noop,
      },
      syncPluginViews: () => { homeRun = lastRun; },
      inspectLocalOrg: async () => {
        if (step === "database inspection") {
          throw error;
        }
        return {};
      },
      summaryFromInspect: () => ({}),
      commandFailure,
      tests: { discover: async () => { throw error; } },
      startHereView: { refresh: noop },
      localOrgView: { setInspect: noop, refresh: noop },
      debugView: { refresh: noop },
      updateHome: () => { homeRun = lastRun; },
    });

    await command();

    assert.deepStrictEqual(homeRun, summary);
    assert.deepStrictEqual(runsViewRun, summary);
    assert.deepStrictEqual(statusRun, summary);
    assert.deepStrictEqual(testOutput, ["$ glade test changed", "Glade changed tests failed"]);
    assert.deepStrictEqual(notices, ["Glade post-test refresh failed: " + error.message]);
  });
}

const seed = commandBlock("glade.seedLocalOrg", "glade.resetLocalOrg");
assert(seed.includes("startHereState.setLocalOrgSummary(undefined);"), "seed must clear stale local DB summary");
assert(seed.includes("updateHome();"), "seed must refresh Home");
assert(seed.includes('launchWithOutput("Glade Local Data", "Glade data seed", dbSeedArgs('), "seed must run Glade with a list of arguments and show output");

const reset = commandBlock("glade.resetLocalOrg", "glade.exportLocalOrg");
assert(reset.includes("startHereState.setLocalOrgSummary(undefined);"), "reset must clear stale local DB summary");
assert(reset.includes("updateHome();"), "reset must refresh Home");
assert(reset.includes('launchWithOutput("Glade Local Data", "Glade data reset", dbResetArgs('), "reset must run Glade with a list of arguments and show output");

const launcher = source.slice(source.indexOf("function launchWithOutput"), source.indexOf("async function runGladeWithOutput"));
assert(launcher.includes("await runGladeWithOutput(label, args, cwd);"),
  "Windows data commands must forward the argument list and project cwd to the output runner");
assert(launcher.indexOf("refresh?.();") > launcher.indexOf("await runGladeWithOutput("),
  "Windows must refresh Home after the native command finishes");
assert(launcher.includes("beforeLaunch: refresh"), "POSIX data commands must refresh Home before opening the terminal");

const schemaImport = commandBlock("glade.schemaImportDescribe", "glade.salesforceTargetStatus");
assert(schemaImport.includes('launchWithOutput("Glade", "Glade schema import", schemaImportDescribeArgs('), "schema import must run Glade with a list of arguments and show output");

const refreshProjectStart = source.indexOf("async function refreshProject");
const refreshProjectEnd = source.indexOf("async function projectOrWarn", refreshProjectStart);
const refreshProject = source.slice(refreshProjectStart, refreshProjectEnd);
assert(refreshProject.includes("salesforceTarget = undefined;"), "project refresh must invalidate Salesforce target state");
assert(refreshProject.includes("projectOrg = undefined;"), "project refresh must invalidate Glade org state");

const startProjectOrg = commandBlock("glade.startProjectOrg", "glade.stopProjectOrg");
assert(startProjectOrg.includes("orgStartArgs"), "start project org must build a glade org start command");
assert(startProjectOrg.includes("sendGladeTerminal"), "start project org must send the start command to a terminal");
assert(startProjectOrg.includes("project.projectRoot"), "start project org terminal must run from the project root");
assert(startProjectOrg.includes("projectOrg ="), "start project org must update Home org state");

const openTui = commandBlock("glade.openTui", "glade.openTestsTui");
assert(openTui.includes("tuiArgs(project, \"project\")"), "open TUI must launch the project board");
assert(openTui.includes("sendGladeTerminal"), "open TUI must send a glade tui command to a terminal");

const openTestsTui = commandBlock("glade.openTestsTui", "glade.openDataTui");
assert(openTestsTui.includes("tuiArgs(project, \"tests\")"), "open tests TUI must launch the tests board");
assert(openTestsTui.includes("sendGladeTerminal"), "open tests TUI must send a glade tui command to a terminal");

const openDataTui = commandBlock("glade.openDataTui", "glade.openPluginsTui");
assert(openDataTui.includes("configuredActiveEnvironment"), "open data TUI must use the active data environment");
assert(openDataTui.includes("salesforceTarget?.state === \"ready\""), "open data TUI must use a checked ready Salesforce target when present");
assert(openDataTui.includes("tuiArgs(project, \"data\", environment.dbPath, targetOrg)"), "open data TUI must launch the data board with a DB and target org");
assert(openDataTui.includes("sendLocalOrgTerminal"), "open data TUI must use the local data terminal");

const openPluginsTui = commandBlock("glade.openPluginsTui", "glade.runPluginAction");
assert(openPluginsTui.includes("tuiArgs(project, \"plugins\")"), "open plugins TUI must launch the plugins board");
assert(openPluginsTui.includes("sendGladeTerminal"), "open plugins TUI must send a glade tui command to a terminal");

const stopProjectOrg = commandBlock("glade.stopProjectOrg", "glade.projectOrgStatus");
assert(stopProjectOrg.includes("dispose();"), "stop project org must close the terminal started by the extension");
assert(stopProjectOrg.includes("projectOrg ="), "stop project org must update Home org state");

assert(source.includes("vscode.window.onDidCloseTerminal"), "closing the org terminal manually must update Home state");
assert(source.includes("terminal === projectOrgTerminal"), "terminal close handling must only react to the owned org terminal");

for (const [file, launch] of [
  ["lsp.ts", "command: resolveGladeExecutable()"],
  ["commands.ts", "spawn(resolveGladeExecutable(),"],
  ["tests/watch.ts", "spawn(resolveGladeExecutable(),"],
]) {
  const launcher = fs.readFileSync(path.resolve(__dirname, "../src", file), "utf8");
  assert(launcher.includes(launch), `${file} must launch Glade by its resolved absolute executable path`);
}
