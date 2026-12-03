const assert = require("assert");
const Module = require("module");
const path = require("path");

const terminals = [];
const projectRoot = path.resolve("test project");
const executable = path.resolve("host tool directory", process.platform === "win32" ? "glade.exe" : "glade");
const originalLoad = Module._load;
Module._load = function patchedLoad(request, parent, isMain) {
  if (request === "./gladeCli" && parent?.filename === require.resolve("../out/localOrg")) {
    return { ...originalLoad.call(this, request, parent, isMain), resolveGladeExecutable: () => executable };
  }
  if (request === "vscode") {
    return {
      workspace: { getConfiguration: () => ({ get: () => undefined }) },
      window: {
        createTerminal: (options) => {
          const terminal = {
            options,
            shown: false,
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
