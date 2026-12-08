import * as fs from "fs";
import * as vscode from "vscode";
import { debugTestConfig } from "../commandModel";
import { configuredActiveEnvironment } from "../localOrg";
import { StartHereRunSummary } from "../startHereModel";
import { flattenTestCases, FlatTestCaseResult } from "../testResults";
import { GladeProjectContext } from "../projectModel";
import { discoverApexTests } from "./discovery";
import { changedTestArgs, runApexTest, runChangedTests, apexTestArgs, startHereSummary } from "./runner";

interface TestData {
  className: string;
  methodName?: string;
}

export class GladeTestController {
  readonly controller = vscode.tests.createTestController("gladeApexTests", "Glade Apex");
  private project?: GladeProjectContext;
  private readonly itemData = new WeakMap<vscode.TestItem, TestData>();
  private readonly failedItems = new Map<string, vscode.TestItem>();
  // The failed methods behind a class that failed only because they did. A
  // failed class with no entry here failed on its own.
  private readonly failedMethods = new Map<string, Set<string>>();

  constructor(
    private readonly context: vscode.ExtensionContext,
    private readonly output?: vscode.OutputChannel,
    private readonly onRunComplete?: (summary: StartHereRunSummary) => void,
    private readonly onFailedCountChange?: (failedCount: number) => void,
  ) {
    context.subscriptions.push(this.controller);
    this.controller.refreshHandler = () => this.discover();
    this.controller.createRunProfile("Run", vscode.TestRunProfileKind.Run, (request, token) => this.run(request, token), true);
    this.controller.createRunProfile("Debug", vscode.TestRunProfileKind.Debug, (request) => this.debug(request), true);
  }

  setProject(project: GladeProjectContext | undefined): void {
    if (this.project?.projectRoot !== project?.projectRoot) {
      this.clearFailedItems();
    }
    this.project = project;
    void this.discover();
  }

  async discover(): Promise<void> {
    const project = this.project;
    if (!project) {
      this.controller.items.replace([]);
      this.clearFailedItems();
      return;
    }
    const pattern = new vscode.RelativePattern(project.projectRoot, "**/*.cls");
    const files = await vscode.workspace.findFiles(pattern, "**/{node_modules,.sfdx,.sf,.glade}/**");
    if (this.project !== project) {
      return;
    }
    const items: vscode.TestItem[] = [];
    for (const file of files) {
      const source = fs.readFileSync(file.fsPath, "utf8");
      const discovered = discoverApexTests(file.fsPath, source);
      if (!discovered) {
        continue;
      }
      const classItem = this.controller.createTestItem(discovered.className, discovered.className, file);
      classItem.canResolveChildren = false;
      this.itemData.set(classItem, { className: discovered.className });
      for (const method of discovered.methods) {
        const methodItem = this.controller.createTestItem(`${discovered.className}.${method}`, method, file);
        this.itemData.set(methodItem, { className: discovered.className, methodName: method });
        classItem.children.add(methodItem);
      }
      items.push(classItem);
    }
    this.controller.items.replace(items);
    const previousFailedCount = this.failedItems.size;
    for (const [id, item] of this.failedItems) {
      const current = this.currentItem(item);
      if (current) {
        this.failedItems.set(id, current);
      } else {
        this.failedItems.delete(id);
        this.failedMethods.delete(id);
      }
    }
    this.dropSettledClassFailures();
    if (this.failedItems.size !== previousFailedCount) {
      this.onFailedCountChange?.(this.failedItems.size);
    }
  }

  async run(request: vscode.TestRunRequest, token: vscode.CancellationToken): Promise<void> {
    if (!this.project) {
      return;
    }
    const run = this.controller.createTestRun(request);
    const queue = selectedItems(this.controller.items, request.include, request.exclude);
    for (const item of queue) {
      if (token.isCancellationRequested) {
        break;
      }
      await this.runItem(run, item);
    }
    run.end();
  }

  async runFailed(): Promise<void> {
    const failed = [...this.failedItems.values()];
    if (failed.length === 0) {
      vscode.window.showInformationMessage("Glade has no failed local Apex tests to rerun.");
      return;
    }
    const source = new vscode.CancellationTokenSource();
    try {
      await this.run(new vscode.TestRunRequest(failed), source.token);
    } finally {
      source.dispose();
    }
  }

  async runChanged(): Promise<void> {
    if (!this.project) {
      return;
    }
    const since = vscode.workspace.getConfiguration("glade").get<string>("changedSince", "origin/main");
    const request = new vscode.TestRunRequest();
    const run = this.controller.createTestRun(request, `Glade changed tests since ${since}`);
    const startedClasses = new Map(collectionItems(this.controller.items).map((item) => [item.id, item]));
    this.logCommand(changedTestArgs(this.project, since));
    try {
      const result = await runChangedTests(this.project, since);
      const summary = startHereSummary("Changed tests", result);
      this.onRunComplete?.(summary);
      for (const testCase of flattenTestCases(result)) {
        const item = this.findTestItem(testCase, startedClasses.get(testCase.className));
        if (!item) {
          continue;
        }
        run.started(item);
        this.recordResult(run, item, testCase);
      }
      if (summary.commandError) {
        run.appendOutput(summary.commandError + "\r\n");
      }
    } catch (error) {
      const message = new vscode.TestMessage(error instanceof Error ? error.message : String(error));
      for (const item of collectionItems(this.controller.items)) {
        run.errored(item, message);
      }
    } finally {
      run.end();
    }
  }

  async debugTestItem(item: vscode.TestItem | undefined): Promise<void> {
    if (!item || !this.project) {
      return;
    }
    const data = this.itemData.get(item);
    if (!data) {
      return;
    }
    if (!data.methodName) {
      void vscode.window.showInformationMessage("Select a local Apex test method to debug.");
      return;
    }
    const environment = configuredActiveEnvironment(this.project);
    const folder = vscode.workspace.getWorkspaceFolder(vscode.Uri.file(this.project.projectRoot));
    await vscode.debug.startDebugging(
      folder,
      debugTestConfig(this.project.projectRoot, data.className, data.methodName, environment.dbPath),
    );
  }

  private async runItem(run: vscode.TestRun, item: vscode.TestItem): Promise<void> {
    const data = this.itemData.get(item);
    if (!data || !this.project) {
      return;
    }
    run.started(item);
    this.startChildren(run, item);
    this.logCommand(apexTestArgs(this.project, data.className, data.methodName));
    try {
      const result = await runApexTest(this.project, data.className, data.methodName);
      const summary = startHereSummary("Test Explorer", result);
      this.onRunComplete?.(summary);
      const flat = flattenTestCases(result);
      const childResults = flat.filter((testCase) => testCase.className === data.className && (!data.methodName || testCase.methodName === data.methodName));
      // The item's failure is only its methods' when every failing result
      // belongs to a method item recorded as failed.
      const failedMethods = new Set<string>();
      let ownFailure = false;
      for (const testCase of childResults) {
        const child = data.methodName ? this.currentItem(item) : this.findTestItem(testCase);
        const startedMethod = testCase.methodName ? item.children.get(testCase.id) : undefined;
        if (startedMethod && !this.currentItem(startedMethod)) {
          // Finish the historical run without retaining a removed method for Run Failed.
          this.recordResult(run, startedMethod, testCase);
          continue;
        }
        if (child && child !== item) {
          this.recordResult(run, child, testCase);
          if (testCase.status !== "pass") {
            failedMethods.add(child.id);
          }
        } else if (testCase.status !== "pass") {
          ownFailure = true;
        }
      }
      const selectorFailure = childResults.length === 0
        ? flat.find((candidate) => candidate.className === "test selector" && candidate.problemType === "Selector" && candidate.status !== "pass")
        : undefined;
      const failed = childResults.find((candidate) => candidate.status !== "pass") || selectorFailure;
      if (summary.commandError && !selectorFailure) {
        run.appendOutput(summary.commandError + "\r\n");
      }
      if (summary.commandError && selectorFailure) {
        run.errored(item, new vscode.TestMessage(summary.commandError));
        this.deleteFailedItem(item);
        if (selectorFailure.methodName === "missing test class") {
          for (const stale of this.failedItems.values()) {
            if (this.itemData.get(stale)?.className === data.className) {
              this.deleteFailedItem(stale);
            }
          }
        }
      } else if (failed) {
        run.failed(item, testMessage(failed), result.summary.durationMs);
        if (ownFailure || selectorFailure) {
          this.setFailedItem(item);
        } else if (failedMethods.size > 0) {
          this.setFailedItem(item, failedMethods);
        }
      } else if (childResults.length === 0) {
        run.errored(item, new vscode.TestMessage("No matching test result was returned."));
        this.setFailedItem(item);
      } else {
        run.passed(item, result.summary.durationMs);
        this.deleteFailedItem(item);
      }
    } catch (error) {
      run.errored(item, new vscode.TestMessage(error instanceof Error ? error.message : String(error)));
    }
  }

  private startChildren(run: vscode.TestRun, item: vscode.TestItem): void {
    item.children.forEach((child) => run.started(child));
  }

  private recordResult(run: vscode.TestRun, item: vscode.TestItem, result: FlatTestCaseResult): void {
    if (result.status === "pass") {
      run.passed(item, result.durationMs);
      this.deleteFailedItem(item);
      return;
    }
    run.failed(item, testMessage(result), result.durationMs);
    this.setFailedItem(item);
  }

  private clearFailedItems(): void {
    if (this.failedItems.size === 0) {
      return;
    }
    this.failedItems.clear();
    this.failedMethods.clear();
    this.onFailedCountChange?.(0);
  }

  private setFailedItem(item: vscode.TestItem, failedMethods?: Set<string>): void {
    const current = this.currentItem(item);
    if (!current) {
      return;
    }
    const before = this.failedItems.size;
    this.failedItems.set(current.id, current);
    if (failedMethods) {
      this.failedMethods.set(current.id, failedMethods);
    } else {
      this.failedMethods.delete(current.id);
    }
    if (this.failedItems.size !== before) {
      this.onFailedCountChange?.(this.failedItems.size);
    }
  }

  // A class that failed only because of its methods stays failed while one
  // of those methods is still recorded as failed.
  private dropSettledClassFailures(): void {
    for (const [classId, methods] of this.failedMethods) {
      for (const methodId of methods) {
        if (!this.failedItems.has(methodId)) {
          methods.delete(methodId);
        }
      }
      if (methods.size === 0) {
        this.failedMethods.delete(classId);
        this.failedItems.delete(classId);
      }
    }
  }

  private currentItem(item: vscode.TestItem): vscode.TestItem | undefined {
    const data = this.itemData.get(item);
    if (!data) {
      return undefined;
    }
    const classItem = this.controller.items.get(data.className);
    return data.methodName ? classItem?.children.get(item.id) : classItem;
  }

  private deleteFailedItem(item: vscode.TestItem): void {
    if (!this.failedItems.delete(item.id)) {
      return;
    }
    this.failedMethods.delete(item.id);
    this.dropSettledClassFailures();
    this.onFailedCountChange?.(this.failedItems.size);
  }

  private findTestItem(result: FlatTestCaseResult, startedClass?: vscode.TestItem): vscode.TestItem | undefined {
    const classItem = this.controller.items.get(result.className);
    if (!classItem || !result.methodName) {
      return classItem;
    }
    // A method removed during the run can still receive its historical result.
    return classItem.children.get(result.id) || startedClass?.children.get(result.id) || classItem;
  }

  private async debug(request: vscode.TestRunRequest): Promise<void> {
    const first = request.include?.[0];
    if (!first) {
      return;
    }
    await this.debugTestItem(first);
  }

  private logCommand(args: string[]): void {
    const environment = this.project ? configuredActiveEnvironment(this.project) : undefined;
    if (environment) {
      this.output?.appendLine(`Environment: ${environment.name} (${environment.dbPath})`);
    }
    this.output?.appendLine(`$ glade ${args.join(" ")}`);
  }
}

function selectedItems(collection: vscode.TestItemCollection, include?: readonly vscode.TestItem[], exclude?: readonly vscode.TestItem[]): vscode.TestItem[] {
  const excluded = new Set((exclude || []).map((item) => item.id));
  const included = include === undefined ? undefined : new Set(include.map((item) => item.id));
  const queue: vscode.TestItem[] = [];
  const visit = (item: vscode.TestItem, selected: boolean, blocked: boolean): void => {
    blocked = blocked || excluded.has(item.id);
    selected = selected || included === undefined || included.has(item.id);
    if (blocked) return;
    const children = collectionItems(item.children);
    const containsExclusion = (candidate: vscode.TestItem): boolean =>
      excluded.has(candidate.id) || collectionItems(candidate.children).some(containsExclusion);
    if (selected && !children.some(containsExclusion)) {
      queue.push(item);
    } else {
      for (const child of children) visit(child, selected, blocked);
    }
  };
  for (const item of collectionItems(collection)) visit(item, false, false);
  return queue;
}

function collectionItems(collection: vscode.TestItemCollection): vscode.TestItem[] {
  const items: vscode.TestItem[] = [];
  collection.forEach((item) => items.push(item));
  return items;
}

function testMessage(result: FlatTestCaseResult): vscode.TestMessage {
  const message = new vscode.TestMessage(result.message || result.status);
  if (result.file && result.line !== undefined) {
    const line = Math.max(0, result.line - 1);
    const column = Math.max(0, (result.column || 1) - 1);
    message.location = new vscode.Location(vscode.Uri.file(result.file), new vscode.Position(line, column));
  }
  return message;
}
