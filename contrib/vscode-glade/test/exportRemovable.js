// Model a destination volume that cannot create hard links.
const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

if (require.main === module) {
  const [, target] = JSON.parse(Buffer.from(process.argv[2], "base64").toString());
  const [code, collision, unavailable] = process.argv.slice(4);
  fs.linkSync = () => { throw Object.assign(new Error("no hard links"), { code }); };
  if (collision) {
    // Race publication after the publisher's last existence check.
    require("node:child_process").spawnSync = (...args) => {
      const child = spawnSync(process.execPath, ["-e",
        'require("node:fs").writeFileSync(process.argv[1], "other")', target]);
      assert.equal(child.status, 0, child.stderr.toString());
      return spawnSync(...args);
    };
  }
  // No exclusive rename on this volume or system.
  if (unavailable) require("node:child_process").spawnSync = () => ({ status: 1 });
  require("../exportLocalOrg.cjs");
} else {
  module.exports = (root, collisions = true) => {
    const stage = path.join(root, "stage");
    const target = path.join(root, "new 'export'.json");
    const files = Buffer.from(JSON.stringify([stage, target])).toString("base64");
    for (const code of ["EPERM", "EOPNOTSUPP", "ENOTSUP", "ENOSYS", "EXDEV"]) {
      for (const [collision, unavailable] of [...(collisions ? [["", ""], ["late", ""]] : [["", ""]]), ["", "no-rename"]]) {
        fs.writeFileSync(stage, "whole export");
        const result = spawnSync(process.execPath, [__filename, files, "0", code, collision, unavailable], { encoding: "utf8" });
        assert.equal(result.status, collision ? 1 : 0, code + ": " + result.stderr);
        if (collision) assert.match(result.stderr, /choose a new file name/i);
        assert.equal(fs.readFileSync(target, "utf8"), collision ? "other" : "whole export");
        fs.unlinkSync(target);
        assert(!fs.existsSync(stage));
        assert(!fs.readdirSync(root).some(name => name.startsWith(".glade-export-")));
      }
    }
  };
}
