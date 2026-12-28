const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { registeredCommands } = require("./registeredCommands");

const root = fs.mkdtempSync(path.join(os.tmpdir(), "glade-export-"));
const db = path.join(root, "dev '${workspaceFolder}'.sqlite");
const contents = Buffer.alloc(8192, 0xa5);
const errors = [];
const commands = [];
const closeListeners = new Set();
let destination;
let dbPath = db;
const vscode = {
  env: { shell: process.platform === "win32" ? "cmd.exe" : "sh" },
  workspace: { getConfiguration: () => ({ get: key => key === "environments" ? [{ name: "dev", dbPath }] : undefined }) },
  languages: { createDiagnosticCollection() {} },
  window: {
    registerTreeDataProvider() {},
    onDidCloseTerminal(listener) {
      closeListeners.add(listener);
      return { dispose() { closeListeners.delete(listener); } };
    },
    showSaveDialog: () => ({ fsPath: destination }),
    showErrorMessage: message => errors.push(message),
    createTerminal(options) {
      assert.equal(options.name || options, "Glade Local Data");
      const terminal = { show() {}, sendText: command => commands.push({ terminal, command, env: options.env }) };
      return terminal;
    },
  },
};
const services = {
  "./projectContext": { findProjectContext: () => ({ projectRoot: root }) },
  child_process: { spawn() { assert.fail("export launched from the extension host"); } },
};
if (process.platform === "win32") {
  // Windows shells run the host-resolved executable; point it at the wrapper below.
  services["./gladeCli"] = { ...require("../out/gladeCli"), resolveGladeExecutable: () => path.join(root, "glade.cmd") };
}

(async () => {
  try {
    const run = registeredCommands(["glade.exportLocalOrg"], vscode, services, ["./localOrg"])["glade.exportLocalOrg"];
    const previous = path.join(root, "previous.json");
    const hard = path.join(root, "hard-link");

    const original = "older export".repeat(100);
    fs.writeFileSync(previous, original);
    await refuse(db);
    assert(!fs.existsSync(db));
    fs.writeFileSync(db, contents);
    fs.linkSync(db, hard);
    const existing = [db, path.basename(db), hard];
    const alias = path.join(root, "alias");
    const dangling = path.join(root, "dangling");
    try {
      fs.symlinkSync(db, alias);
      fs.symlinkSync(path.join(root, "absent"), dangling);
      for (const file of [db, db + "-wal", db + "-shm", db + "-journal"]) {
        const link = path.join(root, path.basename(file) + "-link");
        fs.symlinkSync(file, link);
        existing.push(link);
      }
      fs.symlinkSync(root, path.join(root, "dir-link"), "dir");
      existing.push(alias, dangling, path.join(root, "dir-link", path.basename(db)));
    } catch (error) {
      if (process.platform !== "win32" || error.code !== "EPERM") throw error;
    }
    const upper = path.join(root, path.basename(db).toUpperCase());
    if (fs.existsSync(upper)) existing.push(upper);
    async function refuse(file) {
      destination = file;
      await run();
      assert.deepEqual(commands, [], file);
      assert.match(errors.pop(), /choose a new file name/i);
    }
    for (const file of existing) await refuse(file);
    for (const file of [db + "-wal", db + "-shm", db + "-journal"]) {
      await refuse(file);
      assert(!fs.existsSync(file));
      fs.writeFileSync(file, contents);
      await refuse(file);
      assert.deepEqual(fs.readFileSync(file), contents);
    }
    assert.equal(fs.readFileSync(previous, "utf8"), original);

    // This Glade wrapper is available only inside the integrated terminal.
    fs.writeFileSync(path.join(root, "glade"), '#!/usr/bin/env node\nconsole.log(JSON.stringify([...process.argv.slice(2), process.env.DATA])); process.exitCode = process.env.DATA ? 0 : 7;\n', { mode: 0o755 });
    fs.writeFileSync(path.join(root, "glade.cmd"), '@echo off\r\nnode "%~dp0glade" %*\r\n');
    destination = path.join(root, "new '${workspaceFolder}'.json");
    await run();
    function replay(data, shell = vscode.env.shell, setup = "") {
      const { terminal, command, env } = commands.shift();
      const cmd = shell === "cmd.exe";
      const result = spawnSync(shell, cmd ? ["/d", "/q"] : ["-c", setup + command], { encoding: "utf8",
        input: cmd ? command + "\r\nexit %errorlevel%\r\n" : undefined, env: {
        ...process.env, ...env, TMPDIR: root, TEMP: root, TMP: root, PATH: root + path.delimiter + process.env.PATH, DATA: data,
      } });
      for (const close of closeListeners) close(terminal);
      return result;
    }
    assert.equal(replay("").status, 7);
    assert(!fs.existsSync(destination), "failed Glade output must stay unpublished");
    await run();
    fs.writeFileSync(destination, "previous export");
    assert.equal(replay("").status, 7);
    assert.equal(fs.readFileSync(destination, "utf8"), "previous export");
    fs.linkSync(previous, previous + ".link");
    fs.chmodSync(root, 0o555);
    try {
      await refuse(previous);
    } finally {
      fs.chmodSync(root, 0o755);
    }
    assert.equal(fs.readFileSync(previous, "utf8"), original);
    assert.equal(fs.readFileSync(previous + ".link", "utf8"), original);
    const reserved = ["other-WaL", "other-ShM", "other-JoUrNaL"];
    if (process.platform === "win32") reserved.push("other-WaL. ");
    for (const name of reserved) await refuse(path.join(root, name));

    destination = path.join(root, "retry '${workspaceFolder}'.json");
    await Promise.all([run(), run()]);
    assert.equal(replay("terminal export").status, 0);
    assert.match(replay("late export").stderr, /choose a new file name/i);
    assert.deepEqual(JSON.parse(fs.readFileSync(destination, "utf8")), ["db", "export", "--db", db, "--project", root, "terminal export"]);

    if (process.platform !== "win32") {
      for (const [shell, setup] of [
        ["bash", "glade() { echo from-function; }; "],
        ["bash", "set -o noclobber; glade() { echo from-function; }; "],
        ["fish", "function glade; echo from-function; end; "],
      ]) {
        vscode.env.shell = shell;
        destination = path.join(root, "function.json");
        await run();
        const { command } = commands[0];
        const result = replay("", shell, setup);
        // Fish is optional on development machines. Always check its dispatch.
        if (result.error?.code === "ENOENT" && shell === "fish") {
          assert.match(command, /\bglade db export\b/);
          console.log("Fish replay unavailable");
        } else {
          assert.equal(result.status, 0, result.stderr);
          assert.equal(fs.readFileSync(destination, "utf8").trim(), "from-function");
          fs.unlinkSync(destination);
        }
      }
      vscode.env.shell = "sh";
    }

    const powershell = process.platform === "win32" ? "powershell.exe" : "pwsh";
    if (!spawnSync(powershell, ["-NoProfile", "-Command", "exit 0"]).error) {
      vscode.env.shell = powershell;
      destination = path.join(root, "powershell.json");
      await run();
      assert.notEqual(replay("").status, 0);
      assert(!fs.existsSync(destination));
      await run();
      fs.writeFileSync(destination, original);
      const collision = replay("delayed");
      assert.notEqual(collision.status, 0);
      assert.match(collision.stderr, /choose a new file name/i);
      assert.equal(fs.readFileSync(destination, "utf8"), original);
      vscode.env.shell = process.platform === "win32" ? "cmd.exe" : "sh";
    }

    // On Windows the publisher is the editor's GUI-subsystem executable. Both
    // shells must wait for it, or a failed copy loses its exit status.
    function generated(shell) {
      vscode.env.shell = shell;
      destination = path.join(root, "generated.json");
      return run().then(() => {
        const { terminal, command } = commands.shift();
        for (const close of closeListeners) close(terminal);
        return command;
      });
    }
    assert.match(await generated("powershell.exe"), /\$code \| Out-Host \}/);
    assert.match(await generated("pwsh"), /\$code \| Out-Host \}/);
    assert.match(await generated("cmd.exe"), /&&start "" \/b \/wait "[^"]+" "[^"]+" "[^"]+" %errorlevel%"$/);
    // PowerShell treats U+2018-U+201B like an ASCII single quote.
    dbPath = path.join(root, "o\u{2019}\u{201b}hara.sqlite");
    assert(
      (await generated("powershell.exe")).includes(`--db '${path.join(root, "o\u{2019}\u{2019}\u{201b}\u{201b}hara.sqlite")}'`),
      "typographic single quotes must be doubled",
    );
    // cmd cannot escape a double quote inside a quoted argument.
    dbPath = path.join(root, 'a" & calc & ".sqlite');
    vscode.env.shell = "cmd.exe";
    destination = path.join(root, "generated.json");
    await run();
    assert.deepEqual(commands, []);
    assert.match(errors.pop(), /double quotes/i);
    dbPath = db;
    vscode.env.shell = process.platform === "win32" ? "cmd.exe" : "sh";

    destination = path.join(root, "late.json");
    await run();
    if (fs.existsSync(alias)) fs.symlinkSync(db, destination);
    else fs.linkSync(db, destination);
    const collision = replay("delayed");
    assert.notEqual(collision.status, 0);
    assert.match(collision.stderr, /choose a new file name/i);
    destination = path.join(root, "late-hard-link");
    await run();
    fs.linkSync(db, destination);
    const replaced = replay("delayed overwrite");
    assert.notEqual(replaced.status, 0);
    assert.match(replaced.stderr, /choose a new file name/i);
    if (fs.existsSync(alias)) {
      fs.unlinkSync(db);
      fs.renameSync(hard, db + ".original");
      fs.symlinkSync(db + ".original", db);
      await refuse(previous);
      fs.unlinkSync(db);
      fs.symlinkSync(previous, db);
      assert.equal(fs.readFileSync(db, "utf8"), original);
      destination = path.join(root, "retarget.json");
      await run();
      fs.writeFileSync(destination, contents);
      fs.unlinkSync(db);
      fs.symlinkSync(destination, db);
      assert.match(replay("retargeted").stderr, /choose a new file name/i);
    }
    assert.deepEqual(fs.readFileSync(db), contents);
    assert.equal(closeListeners.size, 0);
    require("./exportReplacement")(root);
    require("./exportRemovable")(root);
    require("./exportExclusive")(root);
    assert(!fs.readdirSync(root).some(name => name.startsWith("glade-export-")));
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
