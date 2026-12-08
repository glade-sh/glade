const assert = require("assert");
const Module = require("module");
const path = require("path");

const terminals = [];
const exportsToFile = [];
const projectRoot = path.resolve("test project");
const executable = path.resolve("host tool directory", "glade.exe");
const originalLoad = Module._load;
Module._load = function patchedLoad(request, parent, isMain) {
  if (request === "./gladeCli" && parent?.filename === require.resolve("../out/localOrg")) {
    return {
      ...originalLoad.call(this, request, parent, isMain),
      resolveGladeExecutable: () => executable,
      async runGladeToFile(args, outputPath, options) {
        exportsToFile.push({ args, outputPath, options });
        return { code: 0, stdout: "", stderr: "" };
      },
    };
  }
  if (request === "vscode") {
    return {
      workspace: { getConfiguration: () => ({ get: () => undefined }) },
      window: {
        showInformationMessage() {},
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
  localOrg.dbExportArgs(
    { projectRoot: "/repo" },
    { name: "dev", dbPath: "/repo/.glade/envs/dev.sqlite" },
  ),
  ["db", "export", "--db", "/repo/.glade/envs/dev.sqlite", "--project", "/repo"],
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
async function checkLaunches() {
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

    await localOrg.exportLocalOrgToFile({ projectRoot }, { dbPath: database, name: "dev" }, "backup & data.json");
    assert.deepStrictEqual(exportsToFile, [{
      args: ["db", "export", "--db", database, "--project", projectRoot],
      outputPath: "backup & data.json",
      options: { cwd: projectRoot },
    }]);
    assert.strictEqual(terminals.length, 1);

    const beforeShell = () => assert.fail("Windows should only run the native command");
    assert.strictEqual(localOrg.launchGladeCommand("Glade", [], () => 7, { beforeLaunch: beforeShell }), 7);

    for (const platform of ["darwin", "linux"]) {
      Object.defineProperty(process, "platform", { value: platform });
      terminals.length = 0;
      const root = "/test project";
      const project = { projectRoot: root };
      const environment = { dbPath: "/local db", name: "dev" };
      const backup = "/backups/O'Brien & ${year}.json";
      await localOrg.exportLocalOrgToFile(project, environment, backup);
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
      assert(start === terminals[1], "Start Project Org must return its own terminal after export");
      assert.deepStrictEqual(terminals.map((terminal) => [terminal.options, terminal.command]), [
        ["Glade Local Data", "glade db export --db '/local db' --project '/test project' > '/backups/O'\\''Brien & ${year}.json'"],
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
      assert.strictEqual(exportsToFile.length, 1, "only Windows uses the native export");
    }
  } finally {
    Object.defineProperty(process, "platform", originalPlatform);
  }
}

void checkLaunches().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});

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
