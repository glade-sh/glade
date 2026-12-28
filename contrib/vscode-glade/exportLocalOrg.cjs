const fs = require("node:fs");
const path = require("node:path");
const { spawnSync } = require("node:child_process");

// A separate existence check, including mv -n, can race another publisher.
// Use a single no-replace operation on volumes without hard links. False means
// the volume or the system has none.
function moveExclusive(copy, target) {
  const exists = name => fs.lstatSync(name, { throwIfNoEntry: false }) !== undefined;
  const collision = () => Object.assign(new Error("Destination exists"), { code: "EEXIST" });
  if (exists(target)) throw collision();
  let result;
  if (process.platform === "win32") {
    const powershell = path.join(process.env.SystemRoot || "C:\\Windows", "System32", "WindowsPowerShell", "v1.0", "powershell.exe");
    result = spawnSync(powershell, ["-NoProfile", "-NonInteractive", "-Command",
      "$ErrorActionPreference = 'Stop'; [IO.File]::Move($env:GLADE_COPY, $env:GLADE_TARGET)"], {
      env: { ...process.env, GLADE_COPY: copy, GLADE_TARGET: target }, windowsHide: true,
    });
  } else if (process.platform === "darwin") {
    // RENAME_EXCL. The system JavaScript bridge can call libc directly.
    result = spawnSync("/usr/bin/osascript", ["-l", "JavaScript", "-e", `
      function run(argv) {
        ObjC.bindFunction("renamex_np", ["int", ["char *", "char *", "unsigned int"]]);
        if ($.renamex_np(argv[0], argv[1], 4) !== 0) throw Error("rename failed");
      }`, copy, target]);
  } else if (process.platform === "linux") {
    // AT_FDCWD and RENAME_NOREPLACE. Never fall back to ordinary rename.
    result = spawnSync("/usr/bin/python3", ["-I", "-c", `
import ctypes, os, sys
src, dst = map(os.fsencode, sys.argv[1:])
sys.exit(ctypes.CDLL(None).renameat2(-100, src, -100, dst, 1) != 0)
`, copy, target]);
  }
  if (result?.status === 0 && !exists(copy)) return true;
  if (exists(target)) throw collision();
  return false;
}

function publish(stage, target) {
  // The terminal's temporary folder can be on another volume. Finish the
  // copy beside the destination, then create its name in one exclusive step.
  const directory = fs.mkdtempSync(path.dirname(target) + path.sep + ".glade-export-");
  const copy = directory + path.sep + "data";
  try {
    fs.copyFileSync(stage, copy, fs.constants.COPYFILE_EXCL);
    try {
      fs.linkSync(copy, target);
    } catch (error) {
      if (error.code === "EEXIST") throw error;
      // The last resort still never overwrites, but shows the file while it grows.
      if (!moveExclusive(copy, target)) fs.copyFileSync(copy, target, fs.constants.COPYFILE_EXCL);
    }
  } finally {
    fs.rmSync(copy, { force: true });
    fs.rmdirSync(directory);
  }
}

const [stage, target] = JSON.parse(Buffer.from(process.argv[2], "base64").toString());
try {
  if (process.argv[3] === "0") publish(stage, target);
  else process.exitCode = Number(process.argv[3]) || 1;
} catch (error) {
  console.error(error.code === "EEXIST" ? "The export destination already exists. Choose a new file name." : error.message);
  process.exitCode = 1;
} finally {
  fs.rmSync(stage, { force: true });
}
