const assert = require('assert');
const fs = require('fs');
const Module = require('module');
const os = require('os');
const path = require('path');
const originalLoad = Module._load;
class Collection {
  constructor() { this.items = new Map(); }
  add(item) { this.items.set(item.id, item); }
  get(id) { return this.items.get(id); }
  forEach(fn) { this.items.forEach(fn); }
  replace(items) { this.items.clear(); items.forEach(item => this.add(item)); }
}
class Item {
  constructor(id) { this.id = id; this.label = id; this.children = new Collection(); }
}
const events = [];
const controller = { items: new Collection(), createRunProfile() {}, createTestRun() { return { started() {}, appendOutput: text => events.push(['output', text]), passed: item => events.push(['passed', item.id]), failed: (item, msg) => events.push(['failed', item.id, msg.message]), errored: (item, msg) => events.push(['errored', item.id, msg.message]), end() {} }; } };
const vscode = { CancellationTokenSource: class { constructor() { this.token = { isCancellationRequested: false }; } dispose() {} }, TestRunRequest: class { constructor(include) { this.include = include; } }, tests: { createTestController: () => controller }, TestRunProfileKind: { Run: 1, Debug: 2 }, TestMessage: class { constructor(message) { this.message = message; } }, workspace: { getConfiguration: () => ({ get: () => undefined }) }, window: {} };
vscode.Uri = { file: fsPath => ({ fsPath }) };
vscode.Location = class {};
vscode.Position = class {};
vscode.RelativePattern = class {};
Module._load = function(request, parent, isMain) { return request === 'vscode' ? vscode : originalLoad.call(this, request, parent, isMain); };
const runner = require('../out/tests/runner');
const { GladeTestController } = require('../out/tests/controller');
const runApexTest = runner.runApexTest;
const cli = require('../out/gladeCli');
const failedCounts = [];
const logLines = [];
const instance = new GladeTestController({ subscriptions: [] }, { appendLine: line => logLines.push(line) }, undefined, count => failedCounts.push(count));
instance.project = { projectRoot: '/repo' };
const cls = new Item('Example');
const a = new Item('Example.a'); const b = new Item('Example.b');
a.parent = cls; b.parent = cls; cls.children.add(a); cls.children.add(b); controller.items.add(cls);
instance.itemData.set(cls, { className: 'Example' });
instance.itemData.set(a, { className: 'Example', methodName: 'a' });
instance.itemData.set(b, { className: 'Example', methodName: 'b' });
const calls = [];
let report;
runner.runApexTest = async (_project, className, methodName) => { calls.push([className, methodName]); return report; };
const makeReport = cases => ({ summary: { durationMs: 1 }, suites: cases });
const row = (methodName, status, message) => ({ className: 'Example', methodName, status, problem: message ? { message } : undefined });
const suite = cases => [{ name: 'Example', cases }];
async function run(include, exclude) { calls.length = 0; events.length = 0; await instance.run({ include, exclude }, { isCancellationRequested: false }); }
async function testCapturedRuns() {
  const summaries = [];
  const explorer = new GladeTestController({ subscriptions: [] }, undefined, summary => summaries.push(summary));
  explorer.project = { projectRoot: '/repo' };
  explorer.logCommand = () => {};
  function addClass(className, methods) {
    const cls = new Item(className);
    explorer.itemData.set(cls, { className });
    for (const methodName of methods) {
      const item = new Item(`${className}.${methodName}`);
      cls.children.add(item);
      explorer.itemData.set(item, { className, methodName });
    }
    controller.items.add(cls);
    return cls;
  }
  controller.items.replace([]);
  const testClass = addClass('ATest', ['good', 'bad', 'noSuch']);
  runner.runApexTest = runApexTest;
  let output;
  const commands = [];
  cli.runGlade = async args => {
    commands.push(args);
    return { code: output.exitCode, stdout: JSON.stringify(output), stderr: '' };
  };
  const capture = name => require(`./fixtures/cli/${name}.json`);
  const runItem = item => explorer.run({ include: [item] }, { isCancellationRequested: false });
  const checkExclusions = () => {
    for (const { className, message } of output.data.excludedClasses || []) {
      const diagnostic = `Excluded ${className}: ${message}`;
      assert(summaries.at(-1).commandError?.includes(diagnostic), diagnostic);
      assert(events.some(([state, text]) => state === 'output' && text.includes(diagnostic)), diagnostic);
    }
  };
  for (const [fixture, changed] of [['test-failed', false], ['test-changed-failed', true], ['mixed-ordinary', false], ['mixed-changed', true]]) {
    output = capture(fixture);
    events.length = 0;
    if (changed) await explorer.runChanged();
    else await runItem(testClass);
    assert.equal(commands.at(-1)[1] === 'changed', changed);
    assert(events.some(([state, id]) => state === 'passed' && id === 'ATest.good'));
    assert(events.some(([state, id, message]) => state === 'failed' && id === 'ATest.bad' && /Assertion Failed/.test(message)));
    assert.equal(summaries.at(-1).passed, 1);
    assert.equal(summaries.at(-1).failed, 1);
    checkExclusions();
  }

  // A now-invalid saved selector must disappear without consuming its sibling's failure.
  explorer.clearFailedItems();
  const bad = testClass.children.get('ATest.bad');
  const stale = testClass.children.get('ATest.noSuch');
  await runItem(bad);
  explorer.setFailedItem(stale);
  output = capture('test-missing-method');
  await runItem(stale);
  const missingMethod = output.data.suites[0].cases[0].problem.message;
  assert.deepEqual(events.at(-1), ['errored', stale.id, missingMethod]);
  assert.equal(summaries.at(-1).commandError, missingMethod);
  commands.length = 0;
  output = capture('test-failed');
  await explorer.runFailed();
  assert.deepEqual(commands, [runner.apexTestArgs(explorer.project, 'ATest', 'bad')]);

  output = capture('test-missing-class');
  const missingClass = output.data.suites[0].cases[0].problem.message;
  const removedClass = new Item('NoSuchClassAnywhere');
  explorer.itemData.set(removedClass, { className: removedClass.id });
  controller.items.add(removedClass);
  const removedMethod = new Item(removedClass.id + '.formerlyFailed');
  removedClass.children.add(removedMethod);
  explorer.itemData.set(removedMethod, { className: removedClass.id, methodName: 'formerlyFailed' });
  explorer.setFailedItem(removedMethod);
  explorer.setFailedItem(removedClass);
  await runItem(removedClass);
  assert.deepEqual(events.at(-1), ['errored', removedClass.id, missingClass]);
  commands.length = 0;
  output = capture('test-failed');
  await explorer.runFailed();
  assert.deepEqual(commands, [runner.apexTestArgs(explorer.project, 'ATest', 'bad')]);

  const runGood = () => runItem(testClass.children.get('ATest.good'));
  for (const [fixture, run] of [
    ['test-compile-error', () => runItem(testClass)], ['test-compile-error', runGood],
    ['test-compile-error', () => explorer.runChanged()], ['mixed-selected', runGood],
  ]) {
    output = capture(fixture);
    events.length = 0;
    await run();
    const summary = summaries.at(-1);
    assert.equal(summary.passed, 1);
    assert.equal(summary.failed, 0);
    checkExclusions();
    assert(events.some(([state, id]) => state === 'passed' && id === 'ATest.good'));
    assert(events.some(([state, text]) => state === 'output' && text.trim() === summary.commandError));
    assert(!events.some(([state]) => state === 'errored' || state === 'failed'));
  }
  output = capture('test-bad-body');
  const badBody = addClass('BadBodyTest', ['constructsUnknownType']).children.get('BadBodyTest.constructsUnknownType');
  events.length = 0;
  await runItem(badBody);
  const diagnostic = output.data.suites[0].cases[0].problem.message;
  assert(events.some(([state, id, message]) => state === 'failed' && id === badBody.id && message === diagnostic));
  assert(!events.some(([state]) => state === 'passed'));

  output = capture('test-dependency-signature');
  const dependency = await runner.runApexTest(explorer.project, 'RunnerCompileProbeTest', 'readsDependency');
  assert.equal(dependency.summary.failed, 0);
  assert.equal(dependency.summary.compileErrors, 1);
  assert.equal(runner.startHereSummary('Test Explorer', dependency).failed, 1);
}

(async () => {
  report = makeReport([{ name: 'test selector', cases: [{ name: 'selector', status: 'runtime_error', problem: { type: 'Selector', message: 'no test method matched', detail: 'check the selector' } }] }]);
  await run([a]); assert(events.some(e => e[0] !== 'passed' && e[1] === a.id && e[2].includes('Selector') && e[2].includes('no test method matched') && e[2].includes('check the selector')));
  assert.deepStrictEqual(logLines, ['$ glade test']);
  report = makeReport(suite([row('b', 'pass')]));
  await run([a]); assert(!events.some(e => e[0] === 'passed' && e[1] === a.id));
  report = makeReport(suite([row('a', 'fail', 'assertion failed')]));
  await run([a]); assert(events.some(e => e[0] === 'failed' && e[2].includes('assertion failed')));
  report = makeReport(suite([row('a', 'pass')]));
  await run([a]); assert(events.some(e => e[0] === 'passed' && e[1] === a.id));
  report = makeReport(suite([row('a', 'pass'), row('b', 'fail', 'unrelated')]));
  await run([a]); assert(events.some(e => e[0] === 'passed' && e[1] === a.id));
  report = makeReport([...suite([row('a', 'pass')]), { name: 'Other', cases: [{ className: 'Other', methodName: 'bad', status: 'fail', problem: { message: 'unrelated' } }] }]);
  await run([cls]); assert(events.some(e => e[0] === 'passed' && e[1] === cls.id));
  report = makeReport(suite([row('b', 'fail', 'unrelated')]));
  await run([a]); assert(events.some(e => e[0] === 'errored' && e[1] === a.id));
  report = makeReport(suite([row('a', 'pass'), row('b', 'pass')]));
  await run([cls], [b]); assert.deepStrictEqual(calls, [['Example', 'a']]);
  await run([cls, a], []); assert.deepStrictEqual(calls, [['Example', undefined]]);
  await run([a], [cls]); assert.deepStrictEqual(calls, []);
  await run([cls], [cls]); assert.deepStrictEqual(calls, []);
  await run([], []); assert.deepStrictEqual(calls, []);
  await run(undefined, []); assert.deepStrictEqual(calls, [['Example', undefined]]);
  report = makeReport(suite([row('a', 'fail', 'failure')]));
  await run([a]);
  const refreshedClass = new Item('Example');
  const refreshedA = new Item('Example.a');
  refreshedClass.children.add(refreshedA);
  controller.items.replace([refreshedClass]);
  instance.itemData.set(refreshedClass, { className: 'Example' });
  instance.itemData.set(refreshedA, { className: 'Example', methodName: 'a' });
  calls.length = 0; events.length = 0;
  await instance.runFailed();
  assert.deepStrictEqual(calls, [['Example', 'a']]);
  assert(events.some(e => e[0] === 'failed' && e[1] === refreshedA.id));

  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'glade-discovery-'));
  try {
    const source = path.join(root, 'Example.cls');
    fs.writeFileSync(source, '@IsTest class Example { @IsTest static void b() {} }');
    vscode.workspace.findFiles = async () => [{ fsPath: source }];
    controller.createTestItem = id => new Item(id);
    const messages = [];
    vscode.window.showInformationMessage = message => messages.push(message);
    instance.project = { projectRoot: root };
    await instance.discover();
    assert.strictEqual(controller.items.get('Example').children.get('Example.a'), undefined);
    assert.strictEqual(failedCounts.at(-1), 0);
    calls.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, []);
    assert.deepStrictEqual(messages, ['Glade has no failed local Apex tests to rerun.']);

    // A class run with one failing and one passing method records the method
    // and the class. Deleting the failing method must clear both.
    const both = '@IsTest class Example { @IsTest static void a() {} @IsTest static void b() {} }';
    const onlyB = '@IsTest class Example { @IsTest static void b() {} }';
    const runClass = async () => { calls.length = 0; events.length = 0; await instance.run({ include: [controller.items.get('Example')] }, { isCancellationRequested: false }); };
    fs.writeFileSync(source, both);
    await instance.discover();
    report = makeReport(suite([row('a', 'fail', 'assertion failed'), row('b', 'pass')]));
    await runClass();
    assert(events.some(e => e[0] === 'failed' && e[1] === 'Example') && events.some(e => e[0] === 'failed' && e[1] === 'Example.a'));
    assert.strictEqual(failedCounts.at(-1), 2);
    calls.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, [['Example', undefined]]);
    assert.strictEqual(failedCounts.at(-1), 2);
    fs.writeFileSync(source, onlyB);
    await instance.discover();
    assert.strictEqual(failedCounts.at(-1), 0);
    calls.length = 0; messages.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, []);
    assert.deepStrictEqual(messages, ['Glade has no failed local Apex tests to rerun.']);

    // The class also stops being failed when its only failing method passes.
    fs.writeFileSync(source, both);
    await instance.discover();
    report = makeReport(suite([row('a', 'fail', 'assertion failed'), row('b', 'pass')]));
    await runClass();
    assert.strictEqual(failedCounts.at(-1), 2);
    report = makeReport(suite([row('a', 'pass')]));
    calls.length = 0;
    await instance.run({ include: [controller.items.get('Example').children.get('Example.a')] }, { isCancellationRequested: false });
    assert.strictEqual(failedCounts.at(-1), 0);

    // With two failing methods the class stays failed until both are gone.
    report = makeReport(suite([row('a', 'fail', 'first'), row('b', 'fail', 'second')]));
    await runClass();
    assert.strictEqual(failedCounts.at(-1), 3);
    fs.writeFileSync(source, onlyB);
    await instance.discover();
    assert.strictEqual(failedCounts.at(-1), 2);
    calls.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, [['Example', undefined]]);

    // A class that failed on its own, with no failed method behind it, is
    // kept when discovery drops one of its methods.
    fs.writeFileSync(source, both);
    await instance.discover();
    report = makeReport(suite([row('a', 'pass'), row('b', 'pass')]));
    await runClass();
    assert.strictEqual(failedCounts.at(-1), 0);
    // Refresh discovery after the run starts and before its report arrives.
    const runAcrossRefresh = async (results, startRun = runClass, runnerName = 'runApexTest') => {
      fs.writeFileSync(source, both);
      await instance.discover();
      const normalRunner = runner[runnerName];
      let finish;
      runner[runnerName] = () => new Promise(resolve => { finish = resolve; });
      try {
        const pending = startRun();
        assert.strictEqual(typeof finish, 'function');
        fs.writeFileSync(source, onlyB);
        await instance.discover();
        finish(makeReport(suite(results)));
        await pending;
      } finally {
        runner[runnerName] = normalRunner;
      }
    };
    await runAcrossRefresh([row('a', 'fail', 'removed during run'), row('b', 'pass')]);
    calls.length = 0; messages.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, []);
    assert.deepStrictEqual(messages, ['Glade has no failed local Apex tests to rerun.']);
    assert.strictEqual(failedCounts.at(-1), 0);
    assert(events.some(e => e[0] === 'failed' && e[1] === 'Example.a'));

    // A failure from a method still in discovery keeps the class eligible.
    await runAcrossRefresh([row('a', 'fail', 'removed during run'), row('b', 'fail', 'still present')]);
    assert.strictEqual(failedCounts.at(-1), 2);
    calls.length = 0;
    report = makeReport(suite([row('b', 'pass')]));
    await instance.runFailed();
    assert.deepStrictEqual(calls, [['Example', undefined]]);
    assert.strictEqual(failedCounts.at(-1), 0);

    const removedMethodFailure = row('a', 'fail', 'removed during run');
    const runSelectedMethod = () => run([controller.items.get('Example').children.get('Example.a')]);
    vscode.workspace.getConfiguration = () => ({ get: (_name, fallback) => fallback });
    const runChanged = () => { events.length = 0; return instance.runChanged(); };
    for (const [scope, startRun, runnerName, results] of [
      ['Selected method', runSelectedMethod, 'runApexTest', [removedMethodFailure]],
      ['Changed tests', runChanged, 'runChangedTests', [removedMethodFailure, row('b', 'pass')]],
    ]) {
      await runAcrossRefresh(results, startRun, runnerName);
      const failedEvents = events.filter(e => e[0] === 'failed');
      calls.length = 0; messages.length = 0;
      await instance.runFailed();
      assert.deepStrictEqual(calls, [], scope);
      assert.deepStrictEqual(messages, ['Glade has no failed local Apex tests to rerun.'], scope);
      assert.strictEqual(failedCounts.at(-1), 0, scope);
      assert.deepStrictEqual(failedEvents, [['failed', 'Example.a', 'removed during run']], scope);
    }

    report = makeReport([{ name: 'test selector', cases: [{ name: 'selector', status: 'runtime_error', problem: { type: 'Selector', message: 'no test method matched' } }] }]);
    await runClass();
    assert.strictEqual(failedCounts.at(-1), 1);
    fs.writeFileSync(source, onlyB);
    await instance.discover();
    assert.strictEqual(failedCounts.at(-1), 1);
    calls.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, [['Example', undefined]]);

    vscode.workspace.findFiles = async () => [];
    await instance.discover();
    assert.strictEqual(failedCounts.at(-1), 0);

    fs.writeFileSync(source, both);
    vscode.workspace.findFiles = async () => [{ fsPath: source }];
    await instance.discover();
    report = makeReport(suite([row('a', 'fail', 'before project switch'), row('b', 'pass')]));
    await runClass();
    assert.strictEqual(failedCounts.at(-1), 2);
    instance.setProject({ projectRoot: path.join(root, 'other-project') });
    await instance.discover();
    assert.strictEqual(failedCounts.at(-1), 0);
    calls.length = 0;
    await instance.runFailed();
    assert.deepStrictEqual(calls, []);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
  await testCapturedRuns();
})().catch(error => { console.error(error); process.exitCode = 1; });
