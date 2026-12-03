const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { downloadAndUnzipVSCode, resolveCliPathFromVSCodeExecutablePath } =
  require(process.env.GLADE_EDITOR_SMOKE_TOOL);

function installVSIX(cli, profileArgs, vsixPath) {
  // Use the official Windows launcher. This SDK's test runner always disables
  // Workspace Trust, so only use the CLI wrapper to install the local VSIX.
  const args = [cli, ...profileArgs, "--install-extension", vsixPath, "--force"];
  if (args.some((arg) => /["%\r\n]/.test(arg))) {
    throw new Error("Validation CLI path contains a command-interpreter metacharacter");
  }
  const command = args.map((arg) => '"' + arg + '"').join(" ");
  execFileSync(process.env.ComSpec, ["/d", "/v:off", "/s", "/c", '"' + command + '"'], {
    stdio: "inherit", windowsVerbatimArguments: true, timeout: 90_000,
  });
}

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
  const cli = resolveCliPathFromVSCodeExecutablePath(vscodeExecutablePath);
  for (const mode of ["restricted", "trusted"]) {
    const userDataDir = path.join(root, mode, "profile");
    const extensionsDir = path.join(root, mode, "extensions");
    const argvPath = path.join(root, mode, "argv.json");
    fs.mkdirSync(path.join(userDataDir, "User"), { recursive: true });
    fs.writeFileSync(path.join(userDataDir, "User", "settings.json"), JSON.stringify({
      "security.workspace.trust.enabled": true,
      "security.workspace.trust.startupPrompt": "never",
      "security.workspace.trust.banner": "never",
      "workbench.startupEditor": "none",
      "glade.enableTestExplorer": false,
      "extensions.autoCheckUpdates": false,
      "extensions.autoUpdate": false,
      "update.mode": "none",
      "telemetry.telemetryLevel": "off",
    }));
    const profileArgs = ["--user-data-dir", userDataDir, "--extensions-dir", extensionsDir];
    installVSIX(cli, profileArgs, process.env.GLADE_EDITOR_SMOKE_VSIX);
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
