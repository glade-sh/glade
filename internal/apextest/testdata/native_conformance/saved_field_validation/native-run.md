# Saved field validation follow-up

On 2026-12-03 UTC, one disposable Developer scratch org accepted the fixture deployment. Each test class name had its numeric source API appended before deployment. The Lead trigger used source API 62.0. The case table records the planned POST requests, with the route API equal to the class API.

The first request, `accountNull` at 56.0, returned HTTP 401 with `INVALID_AUTH_HEADER`. Salesforce returned no Apex test result. The receipt preserves status, UTC, Content-Type, Allow and the JSON error body. Authentication material, cookies, request identifiers and limit counters were excluded. The lifecycle guard deleted the org, and a separate Dev Hub query found zero active allocations for its unique signup.

- **r3g4.1** — NOT-RUN for the supplemental saved Lead mixed-row and successful-insert probes at 62.0–68.0. The earlier twice-repeated Account and Contact observations remain the behavioral evidence.
- **r3g4.2** — INCONCLUSIVE for this saved Account request at 56.0. Its control, repeat and remaining saved Account and Contact requests at 56.0–61.0 were NOT-RUN. The earlier anonymous captures at 60.0–68.0 and historical ObjectPermissions saved tests at 56.0–61.0 have independent results.

Only the first entry in `cases.tsv` has an HTTP receipt. No Glade expectation derives from this supplemental attempt.

## Authenticated run on 2026-12-04

One fresh Developer scratch org accepted the same 13 versioned test classes and API 62.0 Lead trigger. One capture script read the existing case table, POSTed each of the 38 methods individually at its specified endpoint version, and repeated the full pass. All 76 requests returned HTTP 200 and reported one executed method. The authenticated receipts are in [org.tsv](authenticated/org.tsv).

At APIs 62.0–68.0, both Lead methods passed in each run. Partial insert exposed both field errors. Atomic insert reported the first error at each failed row index (0 and 2), with matching message, fields and status code. At APIs 56.0–61.0 the saved Account and Contact null-field reads each failed with `System.NullPointerException: Argument cannot be null.` The valid field reads passed.

The TSV retains status, Content-Type, Allow, UTC receipt time and JSON body. Log and class IDs are replaced with `[record]`. Test durations and receipt times vary. Session, request-tracing and limit headers were excluded. The lifecycle guard deleted the org, and an independent Dev Hub query for its unique signup returned zero active allocations.

The offline comparison runs each named method through the Glade Apex test runner at the captured class source version. It compares success or the full failure message and Apex stack. The HTTP columns describe the native Tooling transport.
