---
pageType: guide
canonicalTask: /guide/tester-field-guide
---

# Pilot Glade on a real project

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Adoption guide</p>
  <p>Compare one representative local workflow with Salesforce before making Glade a team or CI gate.</p>
</div>

Glade does not replace Salesforce. This pilot establishes where a faster local
loop is useful and where hosted validation remains required.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## Before you start

Run the [Quickstart sample](/guide/quickstart#sample-project) first. It
separates installation from project behavior. Then choose a Salesforce DX
project you are authorized to evaluate and a representative local task. The installation and initialization steps are
included below; Salesforce comparison needs a separately authorized org.

## Pick your path

| | Individual developer | Team advisory trial |
| --- | --- | --- |
| Question | Does a local loop save me time on my own work? | Can we add Glade to CI without blocking merges? |
| Steps | 1-5, then 8 | 1-3, 6, then 8 |
| Output | One filled worksheet | One worksheet per evaluator, plus CI artifacts |
| Decision | Keep using it locally, or stop | Keep advisory, promote named paths, or stop |

### Individual: first day

- [ ] Run the [Quickstart sample](/guide/quickstart#sample-project) so installation is not the unknown.
- [ ] Install Glade. `glade doctor` ends with `Ready.` on your project (step 2).
- [ ] Run one test class you already trust (step 3). Run the same test in your org (for example with `sf apex run test`) and keep both results.
- [ ] Break the test on purpose. Confirm Glade fails it, then undo the change.
- [ ] Fill the worksheet in step 8.

Decide: keep it for the paths that matched, and keep using Salesforce for the rest.

### Team: advisory trial

- [ ] Each approved evaluator completes steps 1-3 on their own checkout and fills a worksheet.
- [ ] Add the advisory workflow from step 6 on one branch. Leave it non-required.
- [ ] Compare each evaluator's selected, passed, failed and unsupported counts with the Salesforce run of the same tests.
- [ ] Review the CI artifacts together after about two weeks of normal merges.

Decide: promote only the named paths with no unexplained mismatches. Everything else stays advisory.

## 1. Choose a representative path

Pick one project and one frequent job: check Apex, run one test class, debug a
test, or run changed tests. Avoid starting with the largest suite or a path
dominated by hosted services.

Record:

- the Salesforce DX project and package directory
- the exact Salesforce command/result used as the comparison
- the Glade version under evaluation
- whether the path uses live auth, hosted services, or org-only metadata

## 2. Establish project context

```bash
curl -fsSL https://glade.sh/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
glade version
cd path/to/salesforce-dx-project
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
```

Expected: doctor identifies the project and ends with `Ready.` before the pilot
uses source checks or tests.

## 3. Run the local equivalent

```bash
glade check --project .
glade test --project . --class RefinementServiceTest --json
```

Replace `RefinementServiceTest` with an actual class from the project. Save the command, exit code, diagnostic or
test result, runtime, and any local files written.

## 4. Compare the evidence

Compare result semantics, not only whether both commands passed. Record:

- diagnostics and source locations
- selected tests and pass/fail outcomes
- changed local data or fixtures
- named unsupported behavior
- the matching Salesforce result

Use [What Glade runs locally](/guide/support-map) to classify a difference as a
supported local path, a named limit, or behavior that requires Salesforce.

## 5. Try the daily interface

For VS Code, install the bundled extension and open Glade Home:

```bash
glade editor doctor vscode
glade editor install vscode --force
```

Confirm one diagnostic navigation, Test Explorer or CodeLens run, and—if it is
part of the chosen path—one debug session or Apex & SOQL scratch buffer. The
[Use Glade in VS Code](/guide/editor) shows each step on the sample.

## 6. Add a nonblocking CI trial

Use the pinned [advisory pilot workflow](/guide/ci-artifacts#advisory-pilot);
[Run the sample in CI](/guide/ci-artifacts#run-the-sample-in-ci) shows it on the
sample.
Its assessment and test steps use `continue-on-error: true`; setup failures
remain failures, and artifacts upload with `if: always()`. Full git history
is needed for affected-test selection. Do not make this job a required merge
gate during evaluation.

Keep the trial advisory until representative local results have been compared
with Salesforce. Promote only the paths the team has reviewed.

## 7. Exercise one deeper workflow

Choose only what the pilot needs:

- [AI-assisted Apex with Glade](/guide/ai-assisted-apex) for a repeatable agent check/fix/rerun contract
- `glade report refactor-proof --project . --since origin/main` for change evidence
- `glade dev vf --project . --addr 127.0.0.1:8080` for supported local Visualforce preview
- `glade dev lwc --project . --open` for the LWC Workbench Console
- [Plugins](/guide/plugins) when the default public plugin registry serves a needed first-party package

Exact hosted Visualforce, Lightning Experience, live auth, deployment, and
production governor behavior remain Salesforce validation work.

## 8. Decide and report

Useful pilot feedback includes:

- `glade version`
- full `glade doctor --project .` output
- the exact command and exit code
- the smallest source, metadata, fixture, or saved debug log that shows a mismatch
- the Salesforce comparison result
- the support-map classification

Open a reproducible [GitHub issue](https://github.com/glade-sh/glade/issues) for
an unexplained supported-path mismatch. Use neutral project labels. Do not
include proprietary source, private package names, credentials, customer
records, or unredacted support bundles. Vulnerabilities belong in
[Security & trust](/guide/security-trust), not public issues.

Copy this worksheet into a note or issue. No telemetry is involved. Fill it
from your own terminal; never paste private source into it.

```text
Project label:        (neutral, e.g. "macrodata-apex")
OS / architecture:    
Glade version:        (glade version)
Plugins and versions: (glade plugins list, or "none")
Source API version:   (sfdx-project.json)
Command:              (exact, e.g. glade test --project . --class <TestClass> --json --no-progress)
Cold or warm run:     (first run after clear-cache = cold)
Selected / passed / failed / unsupported:   
Expected result:      
Actual result:        
Duration, Glade:      
Duration, Salesforce: 
Local files written:  (git status --short --ignored)
Salesforce comparison: same / different / not comparable
Support-map class:    runs locally / limits / needs Salesforce
Mismatch or issue link: 
Next step clear?      yes / no (what was unclear)
Decision:             keep local / keep advisory / needs Salesforce / stop
```

Get the counts from the JSON summary, which carries `total`, `passed`,
`failed`, `unsupported` and `durationMs`:

```bash
glade test --project . --class <TestClass> --json --no-progress | jq -c .summary
```

Compare durations only when both runs are cold or both are warm. A first run
after `glade test clear-cache` is cold.

Start with 5-10 approved evaluators and report actual n/N outcomes per worksheet field. Try the
sample before a focused test in a real project the tester is authorized to use.
Fix repeated setup failures and false-success behavior before broader promotion.

## Pilot completion

The pilot is complete when the team can name which local paths are useful,
which paths remain advisory, which paths still require Salesforce, and what
evidence a future CI gate will retain.
