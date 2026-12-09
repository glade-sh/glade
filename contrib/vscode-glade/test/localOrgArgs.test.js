const assert = require("assert");
const fs = require("fs");
const Module = require("module");
const os = require("os");
const path = require("path");

const terminals = [];
const projectRoot = path.resolve("test project");
const executable = path.resolve("host tool directory", "glade.exe");
const vscodeEnv = { shell: "cmd.exe" };
const originalLoad = Module._load;
Module._load = function patchedLoad(request, parent, isMain) {
  if (request === "./gladeCli" && parent?.filename === require.resolve("../out/localOrg")) {
    return {
      ...originalLoad.call(this, request, parent, isMain),
      resolveGladeExecutable: () => executable,
    };
  }
  if (request === "vscode") {
    return {
      env: vscodeEnv,
      workspace: { getConfiguration: () => ({ get: () => undefined }) },
      window: {
        showInformationMessage() {},
        onDidCloseTerminal() {
          return { dispose() {} };
        },
        createTerminal: (options) => {
          const terminal = {
            options,
            shown: false,
            sendText(command) {
              this.command = command;
            },
            show() {
              this.shown = true;
            },
          };
          terminals.push(terminal);
          return terminal;
        },
      },
    };
  }
  return originalLoad.call(this, request, parent, isMain);
};

const localOrg = require("../out/localOrg");
Module._load = originalLoad;

assert.deepStrictEqual(
  localOrg.schemaImportDescribeArgs({ projectRoot: "/repo" }, "/repo/reports/org-describe.json"),
  ["schema", "import", "describe", "--input", "/repo/reports/org-describe.json", "--project-cache", "/repo"],
);

assert.deepStrictEqual(
  localOrg.salesforceTargetStatusArgs(),
  ["org", "display", "--json"],
);

assert.deepStrictEqual(
  localOrg.orgCreateArgs({ projectRoot: "/repo" }, "my-glade-org"),
  ["org", "create", "my-glade-org", "--project", "/repo"],
);

assert.deepStrictEqual(
  localOrg.orgStartArgs({ projectRoot: "/repo" }, "my-glade-org"),
  ["org", "start", "my-glade-org", "--project", "/repo"],
);

assert.deepStrictEqual(
  localOrg.orgStatusArgs({ projectRoot: "/repo" }, "my-glade-org"),
  ["org", "status", "my-glade-org", "--project", "/repo", "--json"],
);

assert.deepStrictEqual(
  localOrg.tuiArgs({ projectRoot: "/repo" }, "project"),
  ["tui", "--project", "/repo", "--view", "project"],
);

assert.deepStrictEqual(
  localOrg.tuiArgs({ projectRoot: "/repo" }, "tests"),
  ["tui", "--project", "/repo", "--view", "tests"],
);

assert.deepStrictEqual(
  localOrg.tuiArgs({ projectRoot: "/repo" }, "data", "/repo/.glade/envs/dev.sqlite"),
  ["tui", "--project", "/repo", "--view", "data", "--db", "/repo/.glade/envs/dev.sqlite"],
);

assert.deepStrictEqual(
  localOrg.tuiArgs({ projectRoot: "/repo" }, "data", "/repo/.glade/envs/dev.sqlite", "devhub"),
  ["tui", "--project", "/repo", "--view", "data", "--db", "/repo/.glade/envs/dev.sqlite", "--target-org", "devhub"],
);

const originalPlatform = Object.getOwnPropertyDescriptor(process, "platform");
try {
  Object.defineProperty(process, "platform", { value: "win32" });
  const database = path.join(projectRoot, "Billing & reporting.sqlite");
  const terminal = localOrg.sendLocalOrgTerminal(["tui", "--db", database], projectRoot);
  assert.strictEqual(terminal.shown, true);
  assert.strictEqual(terminals.length, 1);
  assert.deepStrictEqual(
    terminal.options,
    {
      name: "Glade Local Data",
      cwd: projectRoot,
      shellPath: executable,
      shellArgs: ["tui", "--db", database],
      env: { ...process.env },
      strictEnv: true,
    },
  );
  assert.throws(
    () => localOrg.sendGladeTerminal(["tui", "--db", "template-${year}.sqlite"], projectRoot),
    /integrated terminal cannot use a path or argument/,
  );
  assert.strictEqual(terminals.length, 1);

  const beforeShell = () => assert.fail("Windows should only run the native command");
  assert.strictEqual(localOrg.launchGladeCommand("Glade", [], () => 7, { beforeLaunch: beforeShell }), 7);

  // The Windows shell export names the resolved host executable, never a bare
  // `glade` that cmd would look up in the terminal's working directory first.
  const exportDir = fs.mkdtempSync(path.join(os.tmpdir(), "glade-export-args-"));
  try {
    for (const [shell, prefix] of [["cmd.exe", `"${executable}" db export `], ["powershell.exe", `& { & '${executable}' db export `], ["pwsh.exe", `& { & '${executable}' db export `]]) {
      vscodeEnv.shell = shell;
      terminals.length = 0;
      localOrg.exportLocalOrg({ projectRoot: exportDir }, { name: "dev", dbPath: path.join(exportDir, "dev.sqlite") }, path.join(exportDir, "out.json"));
      assert.strictEqual(terminals.length, 1);
      assert(terminals[0].command.startsWith(prefix), `${shell} export must start with the host executable: ${terminals[0].command}`);
      assert(!/(^|[\s{;])glade db export/.test(terminals[0].command), `${shell} export must not run a bare glade`);
      if (shell === "cmd.exe") {
        // The publisher line runs a nested cmd. A bare `cmd` would also be looked up in the working directory first.
        const systemCmd = path.join(process.env.SystemRoot ?? "C:\\Windows", "System32", "cmd.exe");
        const lines = terminals[0].command.split("\r\n");
        assert.strictEqual(lines.length, 2, `cmd export must send two lines: ${terminals[0].command}`);
        assert(lines[1].startsWith(`"${systemCmd}" /d /s /c "`), `cmd export must run cmd by absolute path: ${lines[1]}`);
        assert(!lines.some(line => /^cmd(\.exe)?\s/i.test(line)), `cmd export must not run a bare cmd: ${terminals[0].command}`);
      }
    }
  } finally {
    fs.rmSync(exportDir, { recursive: true, force: true });
  }

  for (const platform of ["darwin", "linux"]) {
    Object.defineProperty(process, "platform", { value: platform });
    terminals.length = 0;
    const root = "/test project";
    const project = { projectRoot: root };
    const environment = { dbPath: "/local db", name: "dev" };
    const start = localOrg.sendGladeTerminal(localOrg.orgStartArgs({ projectRoot: "." }, "dev"), root);
    for (const view of ["project", "tests", "plugins"]) {
      localOrg.sendGladeTerminal(localOrg.tuiArgs(project, view), root);
    }
    localOrg.sendLocalOrgTerminal(localOrg.tuiArgs(project, "data", environment.dbPath, "dev"), root);
    const input = "/data/import file.json";
    const unexpectedNativeRun = () => assert.fail("expected the configured terminal");
    let countAtRefresh;
    localOrg.launchGladeCommand("Glade Local Data", localOrg.dbSeedArgs(project, environment, input), unexpectedNativeRun, {
      beforeLaunch: () => { countAtRefresh = terminals.length; },
    });
    assert.strictEqual(countAtRefresh, terminals.length - 1, "refresh Home before opening the seed terminal");
    localOrg.launchGladeCommand("Glade Local Data", localOrg.dbResetArgs(project, environment), unexpectedNativeRun);
    localOrg.launchGladeCommand("Glade", localOrg.schemaImportDescribeArgs(project, input), unexpectedNativeRun);
    assert(start === terminals[0], "Start Project Org must return its own terminal");
    assert.deepStrictEqual(terminals.map((terminal) => [terminal.options, terminal.command]), [
      [{ name: "Glade", cwd: root }, "glade org start dev --project ."],
      ...["project", "tests", "plugins"].map((view) => [
        { name: "Glade", cwd: root }, `glade tui --project '/test project' --view ${view}`,
      ]),
      ["Glade Local Data", "glade tui --project '/test project' --view data --db '/local db' --target-org dev"],
      ["Glade Local Data", "glade db seed --db '/local db' --project '/test project' --json '/data/import file.json'"],
      ["Glade Local Data", "glade db reset --db '/local db' --project '/test project' --json"],
      ["Glade", "glade schema import describe --input '/data/import file.json' --project-cache '/test project'"],
    ]);
    assert(terminals.every((terminal) => terminal.shown));
  }
} finally {
  Object.defineProperty(process, "platform", originalPlatform);
}

assert.deepStrictEqual(
  localOrg.projectOrgStateFromStatus({
    alias: "my-glade-org",
    status: "running",
    instanceUrl: "http://127.0.0.1:17911",
    db: ".glade/orgs/my-glade-org.sqlite",
  }),
  {
    alias: "my-glade-org",
    state: "running",
    detail: "http://127.0.0.1:17911",
  },
);
