# Glade documentation

Start with the [Quickstart](https://glade.sh/guide/quickstart) and check the
[known limitations](https://glade.sh/guide/known-limitations) for your project.

The supported window is Apex 62.0-68.0, LWC and Visualforce 59.0-67.0.
Apex source API below 62.0 is unsupported. DataWeave and Slack are excluded and
unsupported. ConnectApi types are passive shapes without the hosted services. See [RELEASE_POLICY.md](RELEASE_POLICY.md#salesforce-api-versions)
for endpoint versions and Execute Anonymous eligibility.

The generated capability reports are incomplete snapshots: their Flow limits
and Platform Cache entries summarize selected behavior. Use
[COMPATIBILITY.md](COMPATIBILITY.md) and the detailed guides alongside them;
an absent entry is not a support claim.

## Use Glade

1. Start and install: [INSTALL.md](INSTALL.md)
2. Small pilot and day-to-day workflow: [TESTER_FIELD_GUIDE.md](TESTER_FIELD_GUIDE.md)
3. Project configuration: [CONFIG.md](CONFIG.md)
4. Run Apex tests: [LOCAL_TESTING.md](LOCAL_TESTING.md); code coverage:
   [CODE_COVERAGE.md](CODE_COVERAGE.md)
5. Apex compiler rules and reserved identifiers:
   [APEX_LANGUAGE_COMPATIBILITY.md](APEX_LANGUAGE_COMPATIBILITY.md)
6. Preview LWC locally: [LWC_LOCAL_SHELL.md](LWC_LOCAL_SHELL.md)
7. Editor, Glade Home, and debug setup: [EDITOR.md](EDITOR.md)
8. CI outputs and saved artifacts: [CI_ARTIFACTS.md](CI_ARTIFACTS.md)
9. Security and release proof: [SECURITY_TRUST.md](SECURITY_TRUST.md)
10. Rich local workflows: [RICH_LOCAL_WORKFLOWS.md](RICH_LOCAL_WORKFLOWS.md)
11. Enterprise workflows: [ENTERPRISE_WORKFLOWS.md](ENTERPRISE_WORKFLOWS.md)
12. Test startup cache: [TEST_STARTUP_CACHE.md](TEST_STARTUP_CACHE.md)
13. Install and author plugins: [PLUGINS.md](PLUGINS.md)
14. Built-in commands and flags: [CLI_REFERENCE.md](CLI_REFERENCE.md)
15. Site guides:
   - [Choose a Glade workflow](https://glade.sh/guide/workflows)
   - [How Glade works](https://glade.sh/guide/modules)
   - [CLI reference](https://glade.sh/reference/cli)
   - [What Glade runs locally](https://glade.sh/guide/support-map)

## Checked support artifacts

These are checked published outputs from the first-party compatibility tooling.
Base `glade` consumes or publishes them; it does not regenerate them.

- [COMPATIBILITY.md](COMPATIBILITY.md) — support policy and top-level surface.
- [COMPATIBILITY_DASHBOARD.md](COMPATIBILITY_DASHBOARD.md) — checked capability
  rollup.
- [KNOWN_GAPS.md](KNOWN_GAPS.md) — explicit unsupported and unresolved rows.
- [STANDARD_OBJECT_COVERAGE.md](STANDARD_OBJECT_COVERAGE.md) — standard-object
  coverage evidence.
- [STANDARD_OBJECT_SCHEMA.md](STANDARD_OBJECT_SCHEMA.md) — checked standard
  object and field catalog.
- [STDLIB_COVERAGE.md](STDLIB_COVERAGE.md) — method-level platform library
  coverage.
- [LWC_SUPPORT.md](LWC_SUPPORT.md) — local LWC support boundary.
- [PRIVATE_CORPUS_ASSURANCE.md](PRIVATE_CORPUS_ASSURANCE.md) — historical release validation.
- [RELEASE_NOTES.md](RELEASE_NOTES.md) — stable and unreleased product changes.

Generated gap, standard-object, and method inventories are snapshots maintained
by the compat plugin. Read their scope alongside the hand-maintained
[compatibility matrix](COMPATIBILITY.md#initial-matrix); their counts and status
labels do not establish fresh release validation.

## Contribute

1. How a change moves from ticket to release: [WORKFLOW.md](WORKFLOW.md)
2. Runtime architecture: [ARCHITECTURE.md](ARCHITECTURE.md)
3. Product boundary for AI and human contributors: [../AGENTS.md](../AGENTS.md)
   and [AI_SETUP.md](AI_SETUP.md) for agent setup and validation by surface.
4. Clean-room rules: [CLEAN_ROOM.md](CLEAN_ROOM.md)
5. Storage model and DB behavior: [STORAGE_SCHEMA.md](STORAGE_SCHEMA.md)
6. Apex declaration parser: [APEX_PARSER.md](APEX_PARSER.md)
7. Apex language compatibility:
   [APEX_LANGUAGE_COMPATIBILITY.md](APEX_LANGUAGE_COMPATIBILITY.md)
8. CLI output contract: [CLI_OUTPUT_CONTRACT.md](CLI_OUTPUT_CONTRACT.md)
9. Release policy: [RELEASE_POLICY.md](RELEASE_POLICY.md)
10. Distribution workflow: [DISTRIBUTION_WORKFLOW.md](DISTRIBUTION_WORKFLOW.md)
11. Playground container runbook: [PLAYGROUND_HOSTING.md](PLAYGROUND_HOSTING.md)
