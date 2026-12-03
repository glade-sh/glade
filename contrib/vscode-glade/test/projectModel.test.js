const assert = require("assert");
const path = require("path");
const project = require("../out/projectModel");

const root = path.resolve("repo");
assert.strictEqual(
  project.nearestSfdxRoot(path.join(root, "force-app", "main", "default", "classes", "Foo.cls"), [
    path.join(root, "sfdx-project.json"),
  ]),
  root,
);

const config = {
  projectRoot: root,
  configFound: true,
  configPath: path.join(root, "glade.yml"),
  namespace: "otherpkg",
  sourceApiVersion: "63.0",
  packageDirs: ["force-app", "unpackaged"],
};
const workspaceFolder = path.dirname(root);
assert.deepStrictEqual(project.parseConfigShowInfo(config, workspaceFolder), {
  workspaceFolder,
  ...config,
});

assert.deepStrictEqual(
  project.parseConfigShowInfo({ schemaVersion: "1.0", command: "config show", status: "passed", exitCode: 0, data: config }),
  { workspaceFolder: root, ...config },
);
