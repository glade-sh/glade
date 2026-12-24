---
description: Compare Glade with your org on your own tests, add an advisory CI job and record what you find.
pageType: guide
canonicalTask: /guide/tester-field-guide
---

# Try it with your team

Compare Glade with your org on a real project before you depend on it. Start with the [sample](/get-started#no-project-handy), so that installing is not the unknown, then use a project you are allowed to evaluate. The comparison needs an org you are authorized to use.

## 1. Pick one job {#choose}

Choose something frequent: check Apex, run one test class, debug a test, or run changed tests. Do not start with your largest suite or a path full of hosted services. Note the project, the Glade version, the Salesforce command and result you will compare with, and whether the job uses live auth, hosted services or metadata that only exists in the org.

## 2. Set up {#setup}

[Install Glade](/get-started), then in your project:

```bash
glade version
glade doctor
```

`doctor` should end with `Ready.` If it reports no `glade.yml`, run `glade init --project . --yes` (check the file before you commit it) and `glade config validate`.

## 3. Run it both ways {#run}

```bash
glade test --class MyTest --json --no-progress | jq -c .summary
sf apex run test --class-names MyTest --target-org <alias>
```

Also run `glade check`. Break the test on purpose and confirm that Glade fails it, then undo the change. Compare what each run reports, not only pass or fail: diagnostics and their lines, tests selected, outcomes, data changes, and anything Glade calls unsupported. Compare durations only when both runs are cold or both warm; a Glade run after `glade test clear-cache` is cold.

Use [What works](/what-works) to sort each difference: should work, runs with limits, or needs an org.

## 4. Try what you would use daily {#daily}

[Debug in VS Code](/guide/editor), [preview LWC](/guide/workflows/lwc-preview) or [Visualforce](/guide/workflows/visualforce-preview), or a change report: `glade report refactor-proof --since origin/main` ([Project reports](/guide/rich-local-workflows)). For VS Code, check one diagnostic, one test run and, if your job needs it, one debug session. Exact hosted Visualforce, Lightning Experience, live auth, deployment and production governor behavior stay Salesforce work.

## 5. Add CI without blocking {#team}

For a team, have each person do steps 1 to 4 on their own checkout. Start with 5 to 10 people and report how many of them got each result. Add the [advisory CI job](/guide/workflows/ci#advisory-pilot) on one branch and do not make it required. Review the results together after about two weeks of normal merges. Make it block only for the jobs that matched with no unexplained difference; keep the rest advisory.

## 6. Record and decide {#decide}

Copy this into a note. No telemetry is involved. Do not paste private source.

```text
Project (neutral name):
OS and CPU:
glade version:
Plugins (glade plugins list):
Source API version (sfdx-project.json):
Command:
Cold or warm:
Selected / passed / failed / unsupported:
Expected result:
Actual result:
Duration, Glade / Salesforce:
Local files written (git status --short --ignored):
Compared with Salesforce: same / different / not comparable
What works class: runs / limits / needs an org
Mismatch or issue link:
Was the next step clear? yes / no
Decision: use locally / keep advisory / use Salesforce / stop
```

Fix repeated setup failures, and any run that looked successful but was not, before you widen the trial. You are done when the team can say which jobs are useful, which stay advisory, which still need Salesforce, and what a CI gate would keep.

For an unexplained difference on a job that should work, open a [GitHub issue](https://github.com/glade-sh/glade/issues) with `glade version`, `glade doctor` output, the exact command and exit code, the Salesforce result and the smallest source that shows it. Leave out private source, package names, credentials and customer records. Report vulnerabilities [privately](/guide/security-trust#report-a-vulnerability).
