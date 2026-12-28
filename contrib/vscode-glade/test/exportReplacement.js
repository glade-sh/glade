// Run the publisher with a pause between the two halves of a file copy.
const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

if (require.main === module) {
  const [, target] = JSON.parse(Buffer.from(process.argv[2], "base64").toString());
  const replace = () => {
    const child = spawnSync(process.execPath, ["-e", `
      const fs = require("node:fs");
      const target = process.argv[1];
      if (process.argv[2] === "rename") {
        fs.writeFileSync(target + ".new", "other");
        fs.renameSync(target + ".new", target);
      } else {
        fs.writeFileSync(target, "other");
      }
    `, target, process.argv[4]]);
    assert.equal(child.status, 0, child.stderr.toString());
  };
  if (process.argv[4] === "unsupported") {
    // Neither exclusive publication mechanism is available.
    require("node:child_process").spawnSync = () => ({ status: 1 });
    fs.linkSync = () => { throw Object.assign(new Error("unsupported"), { code: "ENOTSUP" }); };
  } else fs.copyFileSync = (source, destination, flags) => {
    const data = fs.readFileSync(source);
    const fd = fs.openSync(destination, flags & fs.constants.COPYFILE_EXCL ? "wx" : "w");
    try {
      const half = Math.floor(data.length / 2);
      fs.writeSync(fd, data, 0, half);
      if (process.argv[4] === "interrupted") throw new Error("copy interrupted");
      replace();
      fs.writeSync(fd, data, half, data.length - half);
    } finally {
      fs.closeSync(fd);
    }
  };
  require("../exportLocalOrg.cjs");
} else {
  module.exports = root => {
    for (const mode of ["rewrite", "rename", "interrupted", "unsupported"]) {
      const stage = path.join(root, "stage");
      const target = path.join(root, "replaced.json");
      fs.writeFileSync(stage, "a complete export");
      const files = Buffer.from(JSON.stringify([stage, target])).toString("base64");
      const result = spawnSync(process.execPath, [__filename, files, "0", mode], { encoding: "utf8" });
      if (mode === "unsupported") {
        // The exclusive copy publishes the export.
        assert.equal(result.status, 0, result.stderr);
        assert.equal(fs.readFileSync(target, "utf8"), "a complete export");
        fs.unlinkSync(target);
      } else if (mode === "interrupted") {
        assert(!fs.existsSync(target), mode);
        assert.match(result.stderr, /copy interrupted/);
      } else {
        assert.equal(fs.readFileSync(target, "utf8"), "other", mode);
        assert.match(result.stderr, /choose a new file name/i);
        fs.unlinkSync(target);
      }
      if (mode !== "unsupported") assert.equal(result.status, 1, result.stderr);
      assert(!fs.existsSync(stage));
      assert(!fs.readdirSync(root).some(name => name.startsWith(".glade-export-")));
    }
  };
}
