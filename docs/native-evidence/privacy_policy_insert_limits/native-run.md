# PrivacyPolicyDefinition partial insert accounting

One fresh Developer scratch org with no additional features ran the four probes at API 62.0, 64.0, 67.0 and 68.0. The Dev Hub subsequently reported the scratch allocation as `Deleted` and returned zero matching `ActiveScratchOrg` records.

Each observation used a separate Tooling REST `GET /services/data/v{api}/tooling/executeAnonymous/` request with the Apex source from `cases.tsv`. The client sent `Accept: application/json` and `Cache-Control: no-cache` with a unique query parameter on each request. Each repetition ran the same source in a new transaction. The supported-record control used the same route, headers and two-argument insert overload.

Each transaction began with zero DML. The final assertion reports both absolute counters, the success or failure of each returned row in input order, and every error code and message. For the scalar call it reports the caught exception. The final assertion rolls back any accepted Account inserts.

## Scrubbed response bodies

Each case produced the same JSON body in both repetitions at every API. The case IDs link the Apex sources to their expected exceptions. [Cases](../../../internal/apextest/testdata/conformance/privacy_policy_insert_limits/cases.tsv) · [Native outcomes](../../../internal/apextest/testdata/conformance/privacy_policy_insert_limits/org.tsv)

### `refused_rows`

```json
{
  "line": 15,
  "column": 1,
  "compiled": true,
  "success": false,
  "compileProblem": null,
  "exceptionStackTrace": "AnonymousBlock: line 15, column 1",
  "exceptionMessage": "System.AssertException: Assertion Failed: OBS|failed|CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:DML not allowed on PrivacyPolicyDefinition|failed|CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:DML not allowed on PrivacyPolicyDefinition|failed|CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:DML not allowed on PrivacyPolicyDefinition|statements=1|rows=3"
}
```

### `mixed_rows`

```json
{
  "line": 17,
  "column": 1,
  "compiled": true,
  "success": false,
  "compileProblem": null,
  "exceptionStackTrace": "AnonymousBlock: line 17, column 1",
  "exceptionMessage": "System.AssertException: Assertion Failed: OBS|saved|failed|CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:DML not allowed on PrivacyPolicyDefinition|saved|statements=1|rows=3"
}
```

### `scalar_row`

```json
{
  "line": 15,
  "column": 1,
  "compiled": true,
  "success": false,
  "compileProblem": null,
  "exceptionStackTrace": "AnonymousBlock: line 15, column 1",
  "exceptionMessage": "System.AssertException: Assertion Failed: OBS|System.TypeException:DML not allowed on PrivacyPolicyDefinition|statements=1|rows=1"
}
```

### `control_rows`

```json
{
  "line": 16,
  "column": 1,
  "compiled": true,
  "success": false,
  "compileProblem": null,
  "exceptionStackTrace": "AnonymousBlock: line 16, column 1",
  "exceptionMessage": "System.AssertException: Assertion Failed: OBS|saved|saved|statements=1|rows=2"
}
```

## Request observations

All responses returned HTTP 200 with `Content-Type: application/json;charset=UTF-8` and `Cache-Control: no-cache,must-revalidate,max-age=0,no-store,private`. The table records the volatile HTTP date and API usage header for each request. Request identifiers, cookies, authorization data and instance names are omitted.

| Case | API | Repeat | Date (GMT) | Sforce-Limit-Info |
| --- | --- | --- | --- | --- |
| refused_rows | 62.0 | 1 | Tue, 01 Dec 2026 21:21:37 GMT | api-usage=6/5000000 |
| refused_rows | 64.0 | 1 | Tue, 01 Dec 2026 21:21:39 GMT | api-usage=7/5000000 |
| refused_rows | 67.0 | 1 | Tue, 01 Dec 2026 21:21:42 GMT | api-usage=9/5000000 |
| refused_rows | 68.0 | 1 | Tue, 01 Dec 2026 21:21:44 GMT | api-usage=7/5000000 |
| mixed_rows | 62.0 | 1 | Tue, 01 Dec 2026 21:21:46 GMT | api-usage=8/5000000 |
| mixed_rows | 64.0 | 1 | Tue, 01 Dec 2026 21:21:49 GMT | api-usage=10/5000000 |
| mixed_rows | 67.0 | 1 | Tue, 01 Dec 2026 21:21:51 GMT | api-usage=10/5000000 |
| mixed_rows | 68.0 | 1 | Tue, 01 Dec 2026 21:21:54 GMT | api-usage=13/5000000 |
| scalar_row | 62.0 | 1 | Tue, 01 Dec 2026 21:21:56 GMT | api-usage=15/5000000 |
| scalar_row | 64.0 | 1 | Tue, 01 Dec 2026 21:21:58 GMT | api-usage=12/5000000 |
| scalar_row | 67.0 | 1 | Tue, 01 Dec 2026 21:22:00 GMT | api-usage=13/5000000 |
| scalar_row | 68.0 | 1 | Tue, 01 Dec 2026 21:22:02 GMT | api-usage=12/5000000 |
| control_rows | 62.0 | 1 | Tue, 01 Dec 2026 21:22:04 GMT | api-usage=12/5000000 |
| control_rows | 64.0 | 1 | Tue, 01 Dec 2026 21:22:06 GMT | api-usage=17/5000000 |
| control_rows | 67.0 | 1 | Tue, 01 Dec 2026 21:22:07 GMT | api-usage=15/5000000 |
| control_rows | 68.0 | 1 | Tue, 01 Dec 2026 21:22:10 GMT | api-usage=15/5000000 |
| refused_rows | 62.0 | 2 | Tue, 01 Dec 2026 21:22:12 GMT | api-usage=8/5000000 |
| refused_rows | 64.0 | 2 | Tue, 01 Dec 2026 21:22:13 GMT | api-usage=16/5000000 |
| refused_rows | 67.0 | 2 | Tue, 01 Dec 2026 21:22:15 GMT | api-usage=18/5000000 |
| refused_rows | 68.0 | 2 | Tue, 01 Dec 2026 21:22:17 GMT | api-usage=20/5000000 |
| mixed_rows | 62.0 | 2 | Tue, 01 Dec 2026 21:22:20 GMT | api-usage=19/5000000 |
| mixed_rows | 64.0 | 2 | Tue, 01 Dec 2026 21:22:22 GMT | api-usage=17/5000000 |
| mixed_rows | 67.0 | 2 | Tue, 01 Dec 2026 21:22:25 GMT | api-usage=35/5000000 |
| mixed_rows | 68.0 | 2 | Tue, 01 Dec 2026 21:22:27 GMT | api-usage=32/5000000 |
| scalar_row | 62.0 | 2 | Tue, 01 Dec 2026 21:22:29 GMT | api-usage=38/5000000 |
| scalar_row | 64.0 | 2 | Tue, 01 Dec 2026 21:22:31 GMT | api-usage=40/5000000 |
| scalar_row | 67.0 | 2 | Tue, 01 Dec 2026 21:22:33 GMT | api-usage=42/5000000 |
| scalar_row | 68.0 | 2 | Tue, 01 Dec 2026 21:22:34 GMT | api-usage=34/5000000 |
| control_rows | 62.0 | 2 | Tue, 01 Dec 2026 21:22:36 GMT | api-usage=46/5000000 |
| control_rows | 64.0 | 2 | Tue, 01 Dec 2026 21:22:39 GMT | api-usage=33/5000000 |
| control_rows | 67.0 | 2 | Tue, 01 Dec 2026 21:22:41 GMT | api-usage=50/5000000 |
| control_rows | 68.0 | 2 | Tue, 01 Dec 2026 21:22:43 GMT | api-usage=57/5000000 |

An initial HTTP client request received 401 before Apex execution. The Salesforce CLI authenticated to the same scratch org for the reported captures. Only complete repetitions appear above.

## API 50.0 through 68.0

One fresh Developer scratch org with no additional features ran all 19 original cases, including both Account controls. Each pass issued 361 separate Tooling REST `executeAnonymous` requests. Each request sent the file listed in `cases.tsv` to the endpoint at the specified API, with a unique query parameter, `Cache-Control: no-cache` and `Accept: application/json`. All requests returned HTTP 200. All cases compiled. The two passes matched on compilation, success, exception type, full message, stack trace, line and column.

At APIs 50.0–56.0 all 17 policy cases raised `System.NullPointerException: Attempt to de-reference a null object` when calling `newSObject()`. The separate `policy_describe` probe ran twice at each version. Both `containsKey` and a non-null `get` first reported the object at API 57.0. From 57.0 through 68.0 every policy case returned its previously recorded DML outcome. The two Account controls produced the same saved rows and counters at every version. The Dev Hub reported `Deleted` and zero matching active scratch org records after cleanup.

The table gives the first and last HTTP response times for the 19 original cases in each pass on 2026-12-01 UTC. [Cases](../../../internal/apextest/testdata/conformance/privacy_policy_insert_limits/cases.tsv) · [Native outcomes](../../../internal/apextest/testdata/conformance/privacy_policy_insert_limits/org.tsv)

| API | Pass 1 (UTC) | Pass 2 (UTC) |
| --- | --- | --- |
| 50.0 | 22:03:37–22:03:42 | 22:05:09–22:05:13 |
| 51.0 | 22:03:42–22:03:46 | 22:05:13–22:05:18 |
| 52.0 | 22:03:46–22:03:50 | 22:05:18–22:05:22 |
| 53.0 | 22:03:51–22:03:55 | 22:05:23–22:05:27 |
| 54.0 | 22:03:55–22:03:59 | 22:05:27–22:05:31 |
| 55.0 | 22:03:59–22:04:03 | 22:05:31–22:05:36 |
| 56.0 | 22:04:03–22:04:08 | 22:05:36–22:05:40 |
| 57.0 | 22:04:08–22:04:14 | 22:05:40–22:05:45 |
| 58.0 | 22:04:14–22:04:18 | 22:05:45–22:05:49 |
| 59.0 | 22:04:18–22:04:23 | 22:05:49–22:05:54 |
| 60.0 | 22:04:23–22:04:28 | 22:05:54–22:05:59 |
| 61.0 | 22:04:28–22:04:32 | 22:05:59–22:06:03 |
| 62.0 | 22:04:33–22:04:37 | 22:06:04–22:06:08 |
| 63.0 | 22:04:38–22:04:43 | 22:06:08–22:06:13 |
| 64.0 | 22:04:43–22:04:48 | 22:06:13–22:06:18 |
| 65.0 | 22:04:48–22:04:53 | 22:06:19–22:06:24 |
| 66.0 | 22:04:53–22:04:58 | 22:06:24–22:06:29 |
| 67.0 | 22:04:58–22:05:03 | 22:06:29–22:06:34 |
| 68.0 | 22:05:03–22:05:08 | 22:06:34–22:06:39 |
