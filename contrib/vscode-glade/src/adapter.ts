import { spawnSync } from "child_process";
import * as vscode from "vscode";
import { resolveGladeExecutable } from "./gladeCli";

export interface GladeDebugConfiguration extends vscode.DebugConfiguration {
  program: string;
  project?: string;
  dbPath?: string;
  dryRun?: boolean;
  className?: string;
  methodName?: string;
}

export function resolveGladeConfiguration(
  folder: vscode.WorkspaceFolder | undefined,
  config: GladeDebugConfiguration,
): vscode.ProviderResult<GladeDebugConfiguration> {
  let available = false;
  try {
    const probe = spawnSync(resolveGladeExecutable(), ["version"], { encoding: "utf8" });
    available = !probe.error && probe.status === 0;
  } catch {
    // The extension host PATH has no native Glade executable.
  }
  if (!available) {
    void vscode.window.showErrorMessage("The Glade debugger requires the native Glade executable on the extension host PATH.");
    return undefined;
  }
  const resolved = { ...config };
  resolved.type = resolved.type || "glade";
  resolved.request = resolved.request || "launch";
  resolved.name = resolved.name || "Glade Apex";
  resolved.project = resolved.project || folder?.uri.fsPath;
  return resolved;
}

export function adapterExecutable(config: GladeDebugConfiguration): vscode.DebugAdapterExecutable {
  return new vscode.DebugAdapterExecutable(resolveGladeExecutable(), debugAdapterArgs(config));
}

export function debugAdapterArgs(config: GladeDebugConfiguration): string[] {
  const args = ["dap"];
  if (config.project) {
    args.push("--project", config.project);
  }
  if (config.dbPath) {
    args.push("--db", config.dbPath);
  }
  if (config.dryRun) {
    args.push("--dry-run");
  }
  return args;
}
