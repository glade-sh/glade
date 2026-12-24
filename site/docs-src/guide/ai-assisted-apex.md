---
description: "Give a coding agent a local test loop: the commands to run, the JSON to read and what still needs your org."
pageType: guide
canonicalTask: /guide/ai-assisted-apex
---

# Use with AI agents

Give your coding agent the loop you would use yourself: a failing test, a small change, the same test again. Paste a block below into the file your agent reads, such as `AGENTS.md` or `CLAUDE.md` in the project root, or your user-level instructions if most of its work is Apex.

Glade is separate from your AI provider. Core checks do not upload source to a Glade service, but your agent, plugins, imports and custom code may use the network. Check the provider's sharing and execution settings, and do not send it source or credentials you may not share. Local tests are not an OS sandbox.

## Project file {#short-project-file}

Replace the bracketed names.

```text
# Apex with Glade

Run from the Salesforce DX project root. No Glade setup file is needed.
Check that the project compiles with glade check --no-progress.

- Before you edit Apex, write or reuse one focused test and run it:
  glade test --class [TestClass] --method [testMethod] --json --no-progress
  For a behavior change or bug, it must fail for the expected reason first.
  For a refactor, it must pass first. Use the project's test factories.
- Make the smallest change, then run the same command until it passes.
- Before reporting done, pick an existing git ref [base-ref] and run:
  mkdir -p reports
  glade check --json --no-progress > reports/glade-check.json
  glade test changed --since [base-ref] --json --no-progress > reports/glade-test-changed.json
- Read both files. Report the commands, exit codes, diagnostics and the test
  counts: total, passed, failed, errors, skipped, unsupported. Zero selected
  tests is not evidence: run a relevant test by name.
- Do not connect to a Salesforce org unless asked.
- Salesforce is the final check. If Glade says a feature is unsupported, report
  it as unverified. Do not rewrite valid Salesforce behavior to
  get around a Glade limit.
- Live auth, hosted services, deploy and retrieve, Lightning Experience
  behavior, Streaming, Pub/Sub, GraphQL and exact governor accounting need an org.
- More: https://glade.sh/guide/ai-assisted-apex
```

## For one task {#task-prompt}

```text
Implement this change with Glade, following the project's Apex rules.
Show the test you added or reused, its first result (failing, or passing for a
refactor), the change, and the final commands with their counts.
```

## Commands it needs {#commands}

- [Run tests](/guide/workflows/apex-tests): selectors and changed tests.
- [Output and exit codes](/reference/output): JSON for tools.
- [Apex language rules](/reference/apex-support#language): reserved words and names.
- [What works](/what-works): where local results stop.
