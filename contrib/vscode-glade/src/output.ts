import * as vscode from "vscode";
import type { SalesforceTargetState } from "./hub/model";
import type { DBInspectResult } from "./localOrgModel";
import type { GladeRunSummary } from "./tests/model";

// CLI JSON is untrusted at runtime, even when its TypeScript model expects a count.
function count(value: unknown): number | "?" {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 ? value : "?";
}

// debuglog.replayWarnings emits these fixed capture instructions.
const replayHints = new Set([
  "entry point could not be inferred; capture Apex Code at DEBUG or higher",
  "no setup data could be inferred; capture Database at INFO or higher",
  "log has no METHOD_ENTRY detail; capture Apex Code at FINER or FINEST for better call-stack replay",
]);

export class GladeOutput {
  readonly tests = vscode.window.createOutputChannel("Glade Tests");
  readonly logs = vscode.window.createOutputChannel("Glade");

  salesforceStatus(state: SalesforceTargetState["state"]): void {
    this.logs.appendLine(`Salesforce target: ${state}`);
  }

  replayWarnings(warnings: string[] | undefined): void {
    if (!Array.isArray(warnings)) return;
    let unknown = 0;
    for (const warning of warnings) {
      if (replayHints.has(warning)) this.logs.appendLine(`Replay warning: ${warning}`);
      else unknown++;
    }
    if (unknown) this.logs.appendLine(`Replay reported ${unknown} warning(s)`);
  }

  databaseSummary(result: DBInspectResult): void {
    this.logs.appendLine(`Database: ${count(result.objects)} objects, ${count(result.records)} records`);
  }

  testSummary(summary: GladeRunSummary): void {
    const fields: Record<string, number | boolean | "?"> = {};
    for (const key of ["total", "passed", "failed", "skipped", "compileErrors", "runtimeErrors",
      "unsupported", "errors", "durationMs", "excludedClasses"] as const) {
      if (summary?.[key] !== undefined) {
        fields[key] = count(summary[key]);
      }
    }
    if (summary?.coverageGateFailed !== undefined) {
      fields.coverageGateFailed = typeof summary.coverageGateFailed === "boolean" ? summary.coverageGateFailed : "?";
    }
    this.tests.appendLine(JSON.stringify(fields, null, 2));
  }

  dispose(): void {
    this.tests.dispose();
    this.logs.dispose();
  }
}
