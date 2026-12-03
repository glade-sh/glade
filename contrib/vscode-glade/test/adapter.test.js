const assert = require("assert");
const Module = require("module");
const path = require("path");

const executable = path.resolve("host tools", process.platform === "win32" ? "glade.exe" : "glade");
const probes = [];
const originalLoad = Module._load;
Module._load = function patchedLoad(request, parent, isMain) {
  if (request === "vscode") {
    return {
      DebugAdapterExecutable: class DebugAdapterExecutable {
        constructor(command, args) {
          this.command = command;
          this.args = args;
        }
      },
    };
  }
  if (request === "./gladeCli") {
    return { resolveGladeExecutable: () => executable };
  }
  if (request === "child_process") {
    return {
      spawnSync(command, args) {
        probes.push({ command, args });
        return { status: 0 };
      },
    };
  }
  return originalLoad.call(this, request, parent, isMain);
};

const adapter = require("../out/adapter");
Module._load = originalLoad;

assert.deepStrictEqual(
  adapter.debugAdapterArgs({ project: "/repo", dbPath: "/repo/.glade/envs/dev.sqlite", dryRun: true }),
  ["dap", "--project", "/repo", "--db", "/repo/.glade/envs/dev.sqlite", "--dry-run"],
);

assert.deepStrictEqual(
  adapter.debugAdapterArgs({ project: "/repo" }),
  ["dap", "--project", "/repo"],
);

const resolved = adapter.resolveGladeConfiguration(undefined, { project: "/repo" });
assert.deepStrictEqual(probes, [{ command: executable, args: ["version"] }]);
const descriptor = adapter.adapterExecutable(resolved);
assert.strictEqual(descriptor.command, executable);
assert.deepStrictEqual(descriptor.args, ["dap", "--project", "/repo"]);
