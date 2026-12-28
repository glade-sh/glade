// Introduce the competing file at the final operation, including inside mv -n.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { spawnSync } = require("node:child_process");

if (require.main === module) {
  const [, target] = JSON.parse(Buffer.from(process.argv[2], "base64").toString());
  function compete() {
    const result = spawnSync(process.execPath, ["-e",
      'require("node:fs").writeFileSync(process.argv[1], "other", { flag: "wx" })', target]);
    assert.equal(result.status, 0, result.stderr.toString());
  }
  const copy = fs.copyFileSync;
  fs.copyFileSync = (from, to, flags) => {
    if (to === target) compete();
    return copy(from, to, flags);
  };
  fs.linkSync = () => { throw Object.assign(new Error("no links"), { code: "ENOTSUP" }); };
  require("node:child_process").spawnSync = (file, args, options) => {
    if (file === "/bin/mv") {
      // A check followed by rename can overwrite a file created in between.
      assert(!fs.existsSync(target));
      compete();
      fs.renameSync(args.at(-2), target);
      return { status: 0 };
    }
    compete();
    return spawnSync(file, args, options);
  };
  require("../exportLocalOrg.cjs");
} else {
  module.exports = root => {
    const stage = path.join(root, "stage");
    const target = path.join(root, "race.json");
    const files = Buffer.from(JSON.stringify([stage, target])).toString("base64");
    fs.writeFileSync(stage, "export");
    const result = spawnSync(process.execPath, [__filename, files, "0"], { encoding: "utf8" });
    assert.equal(fs.readFileSync(target, "utf8"), "other");
    assert.equal(result.status, 1, result.stderr);
    assert.match(result.stderr, /choose a new file name/i);
    assert(!fs.existsSync(stage));
    assert(!fs.readdirSync(root).some(name => name.startsWith(".glade-export-")));
    fs.unlinkSync(target);
  };
}
