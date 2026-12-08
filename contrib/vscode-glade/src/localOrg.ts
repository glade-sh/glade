import * as fs from "fs";
import * as os from "os";
import * as path from "path";
import * as vscode from "vscode";
import { activeEnvironment, GladeEnvironment, normalizeEnvironments } from "./environments";
import { parseJSONRunResult, resolveGladeExecutable, runGlade, runGladeJSONData, unwrapJSONEnvelope } from "./gladeCli";
import type { ProjectOrgState } from "./hub/model";
import { DBInspectResult, LocalOrgObjectRow, objectRowsFromInspect } from "./localOrgModel";
import { GladeProjectContext } from "./projectModel";

export { salesforceTargetStatusArgs } from "./hub/salesforce";

export function configuredEnvironments(project: GladeProjectContext): GladeEnvironment[] {
  const config = vscode.workspace.getConfiguration("glade");
  const raw = config.get<GladeEnvironment[]>("environments") || [];
  return normalizeEnvironments(raw, project.projectRoot);
}

export function configuredActiveEnvironment(project: GladeProjectContext): GladeEnvironment {
  const config = vscode.workspace.getConfiguration("glade");
  return activeEnvironment(config.get<string>("activeEnvironment") || "dev", configuredEnvironments(project));
}

export async function inspectLocalOrg(
  project: GladeProjectContext,
  environment = configuredActiveEnvironment(project),
): Promise<DBInspectResult> {
  return runGladeJSONData<DBInspectResult>(
    dbInspectArgs(project, environment),
    { cwd: project.projectRoot },
    "glade db inspect",
  );
}

export async function inspectLocalOrgRows(
  project: GladeProjectContext,
  environment = configuredActiveEnvironment(project),
): Promise<LocalOrgObjectRow[]> {
  return objectRowsFromInspect(await inspectLocalOrg(project, environment));
}

export function defaultEnvironmentEntry(name: string): GladeEnvironment {
  return { name, dbPath: path.join(".glade", "envs", `${name}.sqlite`) };
}

export function dbSeedArgs(project: GladeProjectContext, environment: GladeEnvironment, fixture: string): string[] {
  return ["db", "seed", "--db", environment.dbPath, "--project", project.projectRoot, "--json", fixture];
}

export function dbResetArgs(project: GladeProjectContext, environment: GladeEnvironment): string[] {
  return ["db", "reset", "--db", environment.dbPath, "--project", project.projectRoot, "--json"];
}

export function exportLocalOrg(project: GladeProjectContext, environment: GladeEnvironment, destination: string): void {
  const target = path.isAbsolute(destination) ? destination : project.projectRoot + path.sep + destination;
  const basename = path.basename(target);
  const name = process.platform === "win32" ? basename.replace(/[ .]+$/, "") : basename;
  if (/-(wal|shm|journal)$/i.test(name) || path.resolve(target) === path.resolve(environment.dbPath.split("?", 1)[0]) ||
      fs.lstatSync(target, { throwIfNoEntry: false })) {
    throw new Error("Existing files and SQLite database names are reserved. Choose a new file name.");
  }
  const shell = path.basename(vscode.env.shell).toLowerCase().replace(/\.exe$/, "");
  const powershell = shell === "powershell" || shell === "pwsh";
  // cmd has no escape for a double quote inside a quoted argument, and Windows paths cannot contain one.
  if (shell === "cmd" && /"/.test(environment.dbPath + project.projectRoot)) {
    throw new Error("Paths containing double quotes cannot be exported from cmd.");
  }
  // cmd searches the current directory before PATH, so Windows shells get the
  // resolved host executable. POSIX shells keep the user's own `glade`.
  const executable = process.platform === "win32" ? resolveGladeExecutable() : undefined;

  // The shell writes only inside a private directory. The publisher exclusively
  // creates the requested file after Glade succeeds, including for queued exports.
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "glade-export-"));
  const stage = path.join(directory, "data");
  const quote = (arg: string) => {
    if (shell === "cmd") return `"${arg.replace(/%/g, "%GLADE_PERCENT%")}"`;
    // PowerShell also treats the typographic single quotes as quote characters.
    if (powershell) return `'${arg.replace(/['\u{2018}-\u{201b}]/gu, "$&$&")}'`;
    return shellQuote(shell === "fish" ? arg.replace(/\\/g, "\\\\") : arg);
  };
  const program = executable === undefined ? "glade" : powershell ? `& ${quote(executable)}` : quote(executable);
  const glade = `${program} db export --db ${quote(environment.dbPath)} --project ${quote(project.projectRoot)} > ${quote(stage)}`;
  const files = Buffer.from(JSON.stringify([stage, target])).toString("base64");
  const publish = [process.execPath, path.join(__dirname, "..", "exportLocalOrg.cjs"), files].map(quote).join(" ");
  const terminal = shell === "cmd"
    ? vscode.window.createTerminal({ name: "Glade Local Data", env: { GLADE_PERCENT: "%" } })
    : vscode.window.createTerminal("Glade Local Data");
  const closed = vscode.window.onDidCloseTerminal(item => {
    if (item === terminal) {
      closed.dispose();
      fs.rmSync(directory, { recursive: true, force: true });
    }
  });
  let command: string;
  // On Windows the publisher is the editor's GUI-subsystem executable, which
  // neither cmd nor PowerShell waits for unless told to. Waiting keeps its exit status.
  if (shell === "cmd") {
    // A fresh input line expands %errorlevel% after Glade has finished. The
    // inner cmd is named by absolute path for the same working-directory reason.
    const cmd = quote(path.join(process.env.SystemRoot ?? "C:\\Windows", "System32", "cmd.exe"));
    command = `${glade}\r\n${cmd} /d /s /c "set ELECTRON_RUN_AS_NODE=1&&start "" /b /wait ${publish} %errorlevel%"`;
  } else if (powershell) {
    command = `& { ${glade}; $code = if ($?) { 0 } elseif ($LASTEXITCODE) { $LASTEXITCODE } else { 1 }; ` +
      `$saved = $env:ELECTRON_RUN_AS_NODE; try { $env:ELECTRON_RUN_AS_NODE="1"; & ${publish} $code | Out-Host } finally { $env:ELECTRON_RUN_AS_NODE=$saved }; ` +
      'if ($LASTEXITCODE) { throw "Glade export failed (exit $LASTEXITCODE)." } }';
  } else {
    command = `${glade}; env ELECTRON_RUN_AS_NODE=1 ${publish} ${shell === "fish" ? "$status" : "$?"}`;
  }
  terminal.show();
  terminal.sendText(command);
}

export function dbInspectArgs(project: GladeProjectContext, environment: GladeEnvironment): string[] {
  return ["db", "inspect", "--db", environment.dbPath, "--project", project.projectRoot, "--json"];
}

export type TUIView = "project" | "tests" | "data" | "plugins";

export function tuiArgs(
  project: Pick<GladeProjectContext, "projectRoot">,
  view: TUIView,
  dbPath?: string,
  targetOrg?: string,
): string[] {
  const args = ["tui", "--project", project.projectRoot, "--view", view];
  if (dbPath) {
    args.push("--db", dbPath);
  }
  if (targetOrg) {
    args.push("--target-org", targetOrg);
  }
  return args;
}

export function schemaImportDescribeArgs(project: Pick<GladeProjectContext, "projectRoot">, input: string): string[] {
  return ["schema", "import", "describe", "--input", input, "--project-cache", project.projectRoot];
}

export interface ProjectOrgStatus {
  alias?: string;
  status?: string;
  error?: string;
  instanceUrl?: string;
  db?: string;
}

export function orgCreateArgs(project: Pick<GladeProjectContext, "projectRoot">, alias: string): string[] {
  return ["org", "create", alias, "--project", project.projectRoot];
}

export function orgStartArgs(project: Pick<GladeProjectContext, "projectRoot">, alias: string): string[] {
  return ["org", "start", alias, "--project", project.projectRoot];
}

export function orgStatusArgs(project: Pick<GladeProjectContext, "projectRoot">, alias: string): string[] {
  return ["org", "status", alias, "--project", project.projectRoot, "--json"];
}

export async function checkProjectOrg(
  project: Pick<GladeProjectContext, "projectRoot">,
  alias: string,
): Promise<ProjectOrgState> {
  const result = await runGlade(orgStatusArgs(project, alias), { cwd: project.projectRoot });
  if (result.code !== 0) {
    return { alias, state: "missing", detail: conciseOrgError(result.stderr || result.stdout || `exit code ${result.code}`) };
  }
  return projectOrgStateFromStatus(
    unwrapJSONEnvelope<ProjectOrgStatus>(parseJSONRunResult<unknown>(result, "glade org status"), "glade org status"),
    alias,
  );
}

export async function createProjectOrg(
  project: Pick<GladeProjectContext, "projectRoot">,
  alias: string,
): Promise<void> {
  const result = await runGlade(orgCreateArgs(project, alias), { cwd: project.projectRoot });
  if (result.code !== 0) {
    throw new Error(conciseOrgError(result.stderr || result.stdout || `exit code ${result.code}`));
  }
}

export function projectOrgStateFromStatus(status: ProjectOrgStatus, fallbackAlias = "my-glade-org"): ProjectOrgState {
  const alias = status.alias || fallbackAlias;
  if (status.status === "running") {
    return { alias, state: "running", detail: status.instanceUrl || status.db };
  }
  if (status.status === "stopped") {
    return { alias, state: "stopped", detail: status.error || status.db || "not running" };
  }
  return { alias, state: "unknown", detail: status.error || status.status || "not checked" };
}

export function terminalCommand(args: string[]): string {
  return args.map(shellQuote).join(" ");
}

// On Windows the shell's command lookup searches the current directory first,
// so Glade runs the resolved host executable directly. POSIX shells do not.
export function launchGladeCommand<T>(
  name: string,
  args: string[],
  runOnWindows: () => T,
  shell: { cwd?: string; beforeLaunch?: () => void } = {},
): vscode.Terminal | T {
  if (process.platform === "win32") {
    return runOnWindows();
  }
  shell.beforeLaunch?.();
  const terminal = shell.cwd
    ? vscode.window.createTerminal({ name, cwd: shell.cwd })
    : vscode.window.createTerminal(name);
  terminal.show();
  terminal.sendText(terminalCommand(["glade", ...args]));
  return terminal;
}

export function sendGladeTerminal(args: string[], cwd: string): vscode.Terminal {
  return launchGladeCommand("Glade", args, () => createGladeTerminal("Glade", args, cwd), { cwd });
}

export function sendLocalOrgTerminal(args: string[], cwd: string): vscode.Terminal {
  return launchGladeCommand("Glade Local Data", args, () => createGladeTerminal("Glade Local Data", args, cwd));
}

function createGladeTerminal(name: string, args: string[], cwd: string): vscode.Terminal {
  const executable = resolveGladeExecutable();
  // VS Code expands variables in terminal launch paths and arguments.
  if ([executable, cwd, ...args].some((value) => value.includes("${"))) {
    throw new Error("Glade's integrated terminal cannot use a path or argument containing '${'.");
  }
  const terminal = vscode.window.createTerminal({
    name,
    cwd,
    shellPath: executable,
    shellArgs: args,
    env: { ...process.env },
    strictEnv: true,
  });
  terminal.show();
  return terminal;
}

function shellQuote(value: string): string {
  if (/^[A-Za-z0-9_./:=+-]+$/.test(value)) {
    return value;
  }
  return `'${value.replace(/'/g, "'\\''")}'`;
}

function conciseOrgError(value: string): string {
  const first = value.trim().split(/\r?\n/, 1)[0] || value;
  if (/no such file|cannot find|not exist|open .*org\.json/i.test(first)) {
    return "Create the local org first.";
  }
  return first;
}
