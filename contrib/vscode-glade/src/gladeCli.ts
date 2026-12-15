import { spawn } from "child_process";
import { accessSync, constants, realpathSync, statSync } from "fs";
import * as path from "path";

export interface GladeRunOptions {
  cwd?: string;
  env?: NodeJS.ProcessEnv;
}

export interface GladeRunResult {
  code: number | null;
  stdout: string;
  stderr: string;
}

class GladeCommandError extends Error {
  constructor(message: string, readonly exitCode: number | null) {
    super(message);
  }
}

// Keep the helper's diagnostic on the Error for the caller. Operational logs
// can report a fixed operation and the exit status without copying its output.
export function commandFailure(operation: string, errorOrCode: unknown): string {
  const code = errorOrCode instanceof GladeCommandError ? errorOrCode.exitCode : errorOrCode;
  if (code === null) return `${operation} terminated`;
  return code !== 0 && Number.isInteger(code) ? `${operation} failed (exit code ${code})` : `${operation} failed`;
}

export function buildGladeArgs(command: string, args: string[]): string[] {
  return [command, ...args];
}

export function runCommand(command: string, args: string[], options: GladeRunOptions = {}): Promise<GladeRunResult> {
  return new Promise((resolve, reject) => {
    const shim = process.platform === "win32" && /\.(cmd|bat)$/i.test(command);
    // Node refuses to spawn .cmd shims directly. Run them through the system
    // cmd.exe by absolute path; callers pass only fixed, trusted arguments.
    const child = shim
      ? spawn(path.join(process.env.SystemRoot ?? "C:\\Windows", "System32", "cmd.exe"), ["/d", "/s", "/c", `"${[`"${command}"`, ...args].join(" ")}"`], {
          cwd: options.cwd,
          env: { ...process.env, ...options.env },
          stdio: ["ignore", "pipe", "pipe"],
          shell: false,
          windowsVerbatimArguments: true,
        })
      : spawn(command, args, {
          cwd: options.cwd,
          env: { ...process.env, ...options.env },
          stdio: ["ignore", "pipe", "pipe"],
          shell: false,
        });
    let stdout = "";
    let stderr = "";
    child.stdout?.setEncoding("utf8").on("data", (chunk: string) => {
      stdout += chunk;
    });
    child.stderr?.setEncoding("utf8").on("data", (chunk: string) => {
      stderr += chunk;
    });
    child.on("error", reject);
    child.on("close", (code) => resolve({ code, stdout, stderr }));
  });
}

export function resolveGladeExecutable(): string {
  return resolveHostExecutable("glade", [".exe"]);
}

export function resolveSfExecutable(): string {
  return resolveHostExecutable("sf", [".exe", ".cmd"]);
}

// Resolve a tool from absolute entries of the extension host PATH only: never
// the workspace cwd, and on Windows only the listed extensions.
export function resolveHostExecutable(name: string, windowsExtensions: string[]): string {
  const windows = process.platform === "win32";
  const candidates = windows ? windowsExtensions.map((ext) => name + ext) : [name];
  // The extension host PATH is independent of workspace terminal settings.
  // Skip empty, drive-relative and current-drive paths before checking files.
  for (const entry of (process.env.PATH ?? "").split(path.delimiter)) {
    const directory = windows && entry.startsWith('"') && entry.endsWith('"') ? entry.slice(1, -1) : entry;
    if (!path.isAbsolute(directory) || (windows && path.parse(directory).root.length <= 1)) {
      continue;
    }
    for (const filename of candidates) {
      try {
        const executable = realpathSync.native(path.join(directory, filename));
        if ((windows && !windowsExtensions.includes(path.extname(executable).toLowerCase())) || !statSync(executable).isFile()) {
          continue;
        }
        accessSync(executable, constants.X_OK);
        return executable;
      } catch {
        // Try the next absolute host PATH entry.
      }
    }
  }
  throw new Error(`Glade could not find ${candidates.join(" or ")} on the extension host PATH.`);
}

export async function runGlade(args: string[], options: GladeRunOptions = {}): Promise<GladeRunResult> {
  return runCommand(resolveGladeExecutable(), args, options);
}

export function parseJSONOutput<T>(stdout: string, label: string): T {
  if (stdout.trim() === "") {
    throw new Error(`${label} produced no JSON output`);
  }
  try {
    return JSON.parse(stdout) as T;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(`${label} produced invalid JSON: ${message}`);
  }
}

export function parseJSONRunResult<T>(result: GladeRunResult, label: string, allowedCodes: Array<number | null> = [0]): T {
  if (!allowedCodes.includes(result.code)) {
    const detail = result.stderr.trim() || result.stdout.trim() || `exit code ${result.code}`;
    throw new GladeCommandError(`${label} failed: ${detail}`, result.code);
  }
  if (result.stdout.trim() === "" && result.stderr.trim() !== "") {
    throw new GladeCommandError(`${label} failed: ${firstLine(result.stderr.trim())}`, result.code);
  }
  return parseJSONOutput<T>(result.stdout, label);
}

// `glade ... --json` wraps most results in {schemaVersion, command, status,
// exitCode, data}. Return the payload for an enveloped result and the value
// itself for a flat one.
interface GladeJSONEnvelope {
  schemaVersion: string;
  command: string;
  exitCode: number;
  diagnostics?: Array<{ message?: string }>;
  data?: unknown;
}

export function isJSONEnvelope(value: unknown): value is GladeJSONEnvelope {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return typeof candidate.schemaVersion === "string" && typeof candidate.command === "string" && typeof candidate.exitCode === "number";
}

export function unwrapJSONEnvelope<T>(value: unknown, label: string): T {
  if (!isJSONEnvelope(value)) {
    return value as T;
  }
  if (value.data === undefined || value.data === null) {
    const detail = value.diagnostics?.find((entry) => entry.message)?.message;
    throw new Error(`${label} failed: ${detail || `${value.command} returned no data`}`);
  }
  return value.data as T;
}

export async function runGladeJSON<T>(
  args: string[],
  options: GladeRunOptions = {},
  label = "glade",
): Promise<T> {
  const result = await runGlade(args, options);
  return parseJSONRunResult<T>(result, label);
}

export async function runGladeJSONData<T>(
  args: string[],
  options: GladeRunOptions = {},
  label = "glade",
): Promise<T> {
  return unwrapJSONEnvelope<T>(await runGladeJSON<unknown>(args, options, label), label);
}

export async function runGladeJSONWithCodes<T>(
  args: string[],
  options: GladeRunOptions = {},
  label = "glade",
  allowedCodes: Array<number | null> = [0],
): Promise<T> {
  const result = await runGlade(args, options);
  return parseJSONRunResult<T>(result, label, allowedCodes);
}

function firstLine(value: string): string {
  return value.split(/\r?\n/, 1)[0] || value;
}
