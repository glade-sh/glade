---
pageType: guide
canonicalTask: /guide/workflows/debug-apex
---

# Profile an Apex debug log

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Task guide</p>
  <p>Turn a Salesforce Apex debug log into a local profile report.</p>
  <ul>
    <li>Run <code>glade debug profile</code> on a saved log.</li>
    <li>Read limits, categories, and Hot events.</li>
    <li>Save JSON for automation or follow-up review.</li>
  </ul>
</div>

For the main task path, use [the guide](/guide/workflows/debug-apex). This walkthrough keeps the
illustrated steps and recovery details for this interface.

## Before you start

- You have a Salesforce debug log saved on disk.
- Run from the Salesforce DX project root when you want project context nearby.
- You have a terminal open at the project root.
- The log does not contain secrets you should not store in local reports.

## Steps

### 1. Profile the log

```bash
glade debug profile --log <debug-log> --format markdown
```

Expected: Glade prints a runtime summary, limit counts, categories, and Hot events.

![Terminal showing an Apex debug log profile](/help/screenshots/profile-apex-debug-log-01-profile.png)

### Try it on a sanitized log

Save this as `sample.log`. It has no org ids, user names or record ids:

```text
64.0 APEX_CODE,DEBUG;APEX_PROFILING,INFO;DB,INFO;SYSTEM,DEBUG
12:00:00.0 (1000000)|EXECUTION_STARTED
12:00:00.0 (2000000)|CODE_UNIT_STARTED|[EXTERNAL]|BatchRun.run()
12:00:00.0 (3000000)|SOQL_EXECUTE_BEGIN|[12]|Aggregations:0|SELECT Id, Name FROM Account
12:00:00.0 (9000000)|SOQL_EXECUTE_END|[12]|Rows:200
12:00:00.0 (10000000)|DML_BEGIN|[20]|Op:Update|Type:Account|Rows:200
12:00:00.0 (310000000)|DML_END|[20]
12:00:00.0 (311000000)|USER_DEBUG|[22]|DEBUG|done
12:00:00.0 (312000000)|CUMULATIVE_LIMIT_USAGE
12:00:00.0 (312000001)|LIMIT_USAGE_FOR_NS|(default)|
  Number of SOQL queries: 1 out of 100
  Number of query rows: 200 out of 50000
  Number of DML statements: 1 out of 150
  Number of DML rows: 200 out of 10000
  Maximum CPU time: 12 out of 10000

12:00:00.0 (313000000)|CODE_UNIT_FINISHED|BatchRun.run()
12:00:00.0 (314000000)|EXECUTION_FINISHED
```

Run `glade debug profile --log sample.log --format markdown`. Trimmed output (the real report has more columns and tables):

```text
## Runtime summary

SOQL: 1 queries / 200 rows
DML: 1 statements / 200 rows
CPU: 12 ms

## Hot events

| Rank | Event | Category | Count | Rows |
| 1 | `SELECT Id, Name FROM Account` | `apex.soql` | 1 | 200 |
| 2 | `apex.debug` | `apex.debug` | 1 | 0 |
| 3 | `apex.dml.update` | `apex.dml` | 1 | 200 |
```

One finding to take from it: the code reads 200 accounts with one query and updates them with one DML statement. That is 1 of 100 queries and 200 of 10,000 DML rows, so this run is far from the limits. A real log would show the same pattern as a high `Count` on one event, such as a query repeated per record. Fix that one first.

### 2. Save JSON for automation

```bash
mkdir -p reports
glade debug profile --log <debug-log> --json > reports/apex-debug-profile.json
```

Expected: the JSON report records the profile status, summary limits, and hot event rows.

![Terminal showing Apex debug log profile JSON](/help/screenshots/profile-apex-debug-log-02-json.png)

## Common wrong turn

`glade profile analyze` reads Glade native trace JSON from `glade test --trace`. Use `glade debug profile` for Salesforce Apex debug logs.

## Next

- [Use anonymous Apex scratch in VS Code](/help/anonymous-apex-scratch)
- [CLI reference](/reference/cli)
