import * as vscode from "vscode";
import { isJSONEnvelope, parseJSONRunResult, runGlade } from "../gladeCli";
import { GladeProjectContext } from "../projectModel";
import { describeTestRun, StartHereRunSummary } from "../startHereModel";
import { flattenTestCases } from "../testResults";
import { GladeTestRun } from "./model";

export function apexTestArgs(project: GladeProjectContext, className?: string, methodName?: string): string[] {
  const args = ["test", "--project", project.projectRoot, "--json"];
  if (className) {
    args.push("--class", className);
  }
  if (methodName) {
    args.push("--method", methodName);
  }
  return args;
}

export function changedTestArgs(project: GladeProjectContext, since = "origin/main"): string[] {
  return ["test", "changed", "--project", project.projectRoot, "--since", since, "--json"];
}

async function runTestCommand(project: GladeProjectContext, args: string[], label: string): Promise<GladeTestRun> {
  const result = await runGlade(args, { cwd: project.projectRoot });
  const report = parseJSONRunResult<GladeTestRun>(result, label, [0, 1, 100]);
  if (isJSONEnvelope(report) && report.schemaVersion === "1.0" && report.command === "test") {
    const run = report.data as GladeTestRun | undefined;
    if (run?.summary && Array.isArray(run.suites)) {
      return { ...run, commandExitCode: result.code ?? undefined };
    }
  }
  // Legacy flat reports used the original 0/1 exit convention.
  return result.code === 100 ? parseJSONRunResult(result, label, [0, 1]) : report;
}

export async function runApexTest(
  project: GladeProjectContext,
  className?: string,
  methodName?: string,
): Promise<GladeTestRun> {
  return runTestCommand(project, apexTestArgs(project, className, methodName), "glade test");
}

export async function runChangedTests(project: GladeProjectContext, since = "origin/main"): Promise<GladeTestRun> {
  return runTestCommand(project, changedTestArgs(project, since), "glade test changed");
}

export function startHereSummary(label: string, run: GladeTestRun): StartHereRunSummary {
  const cases = run.commandExitCode ? run.suites.flatMap(suite => suite.cases || []) : [];
  const invalidatedMethods = run.commandExitCode === 100
    ? cases.filter(test => test.status === "compile_error" && test.reason === "dependency-signature").length
    : 0;
  const failed = (run.summary?.failed || 0) + invalidatedMethods;
  const diagnostics = run.commandExitCode
    ? (run.excludedClasses || []).map(excluded => `Excluded ${excluded.className}: ${excluded.message}`)
    : [];
  const selector = cases.find(test => test.problem?.type === "Selector")?.problem?.message;
  if (selector && !failed) diagnostics.unshift(selector);
  const commandError = diagnostics.join(" | ") || (run.commandExitCode && !failed ? `exit code ${run.commandExitCode}` : undefined);
  return {
    label,
    ...(commandError && { commandError }),
    passed: run.summary?.passed || 0,
    failed,
    durationMs: run.summary?.durationMs,
  };
}

export function testRunOutput(run: GladeTestRun, summary: StartHereRunSummary): string {
  return [
    ...flattenTestCases(run).map(test => `${test.id}: ${test.status}${test.message ? ` — ${test.message}` : ""}`),
    describeTestRun(summary),
  ].join("\n");
}

export function testUri(file: string): vscode.Uri {
  return vscode.Uri.file(file);
}
