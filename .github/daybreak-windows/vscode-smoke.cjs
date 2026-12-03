const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { downloadAndUnzipVSCode } =
  require(process.env.GLADE_EDITOR_SMOKE_TOOL);

async function main() {
  const root = process.env.GLADE_EDITOR_SMOKE_ROOT;
  const extensionDevelopmentPath = path.join(__dirname, "vscode-harness");
  const extensionTestsPath = path.join(extensionDevelopmentPath, "smoke.cjs");
  const workspace = path.join(root, "Ordinary Apex Project");
  fs.mkdirSync(path.join(workspace, "force-app"), { recursive: true });
  fs.writeFileSync(path.join(workspace, "sfdx-project.json"), JSON.stringify({
    packageDirectories: [{ path: "force-app", default: true }],
    sourceApiVersion: "65.0",
  }));
  process.env.PATH = path.join(root, "Host Tools") + path.delimiter + process.env.PATH;
  const vscodeExecutablePath = await downloadAndUnzipVSCode("stable");
  const cli = path.join(path.dirname(vscodeExecutablePath), "resources", "app", "out", "cli.js");
  for (const mode of ["trusted", "restricted"]) {
    const userDataDir = path.join(root, mode, "profile");
    const extensionsDir = path.join(root, mode, "extensions");
    const argvPath = path.join(root, mode, "argv.json");
    fs.mkdirSync(path.join(userDataDir, "User"), { recursive: true });
    fs.writeFileSync(path.join(userDataDir, "User", "settings.json"), JSON.stringify({
      "security.workspace.trust.enabled": true,
      "security.workspace.trust.startupPrompt": "never",
      "security.workspace.trust.banner": "never",
      "workbench.startupEditor": "none",
      "extensions.autoCheckUpdates": false,
      "extensions.autoUpdate": false,
      "update.mode": "none",
      "telemetry.telemetryLevel": "off",
    }));
    const profileArgs = ["--user-data-dir", userDataDir, "--extensions-dir", extensionsDir];
    execFileSync(vscodeExecutablePath, [cli, ...profileArgs, "--install-extension", process.env.GLADE_EDITOR_SMOKE_VSIX, "--force"], {
      stdio: "inherit", env: { ...process.env, ELECTRON_RUN_AS_NODE: "1" }, timeout: 90_000,
    });
    execFileSync(vscodeExecutablePath, [
      ...profileArgs, "--skip-welcome", "--skip-release-notes", "--disable-updates", "--disable-gpu",
      "--disable-gpu-sandbox", "--no-sandbox", "--no-cached-data",
      "--extensionDevelopmentPath=" + extensionDevelopmentPath,
      "--extensionTestsPath=" + extensionTestsPath,
      ...(mode === "trusted" ? ["--disable-workspace-trust"] : []),
      workspace,
    ], {
      stdio: "inherit", timeout: 120_000,
      env: { ...process.env, GLADE_EDITOR_SMOKE_MODE: mode, GLADE_EDITOR_SMOKE_ARGV: argvPath },
    });
  }
}

main().catch((error) => { console.error(error); process.exitCode = 1; });
