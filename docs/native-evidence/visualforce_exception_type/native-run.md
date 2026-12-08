# Visualforce exception names in named Apex test results

Captured on 2026-12-01 in one fresh Developer scratch org. Each class used the same API version as its Tooling requests, either 62.0 or 67.0. Each method ran alone in a new asynchronous test job, including the passing arithmetic control. A second submission of every method produced 28 jobs in total. The two passes returned identical outcome, message and stack trace for every method at each API.

| Throw in the named test | ApexTestResult.Message | Caught getTypeName() |
| --- | --- | --- |
| User-thrown | `System.VisualforceException: x` | `System.VisualforceException` |
| Rethrow of the caught getContent() exception | `Methods defined as TestMethod do not support getContent call` | `System.VisualforceException` |
| New VisualforceException with the caught message | `System.VisualforceException: Methods defined as TestMethod do not support getContent call` | `System.VisualforceException` |

The companion methods catch the exception from the same throw and pass `caught=<getTypeName()>|<getMessage()>` to a failing assertion. This makes both accessor values observable in the result row. The rethrow has no type prefix or stack trace in the named result. The caught message is `x` for the user throw and the getContent diagnostic for both page cases.

## Tooling requests and responses

The source column in `cases.tsv` is the complete body of each `@IsTest static void` method. The classes are named `VfExceptionTest62` and `VfExceptionTest67`. No page metadata was deployed. Before each submission the class lookup verified its source API.

1. POST `/services/data/v<api>/tooling/runTestsAsynchronous/` with `{"tests":[{"classId":"<class-id>","testMethods":["<method>"]}]}`. Each HTTP 200 response carried one JSON string, `"<job-id>"`.
2. GET `/services/data/v<api>/tooling/query/` with the URL-encoded query `SELECT MethodName,Outcome,Message,StackTrace FROM ApexTestResult WHERE AsyncApexJobId='<job-id>'` until the result was available. Every final response was HTTP 200 with one record. The `observation` column of `org.tsv` holds the complete scrubbed final JSON body for each job.

Both endpoints used `Accept: application/json`. The submission used `Content-Type: application/json`. Every submission and final query returned `Content-Type: application/json;charset=UTF-8`. The TSV records the final HTTP Date in GMT. Dates, job and record identifiers, request identifiers, limit usage and polling times can vary. The record URL retains its path with the result identifier replaced. The assertions compare the selected method, outcome, exception type, message, and stack trace.

Deleted the scratch org and independently queried the Dev Hub for its unique signup. The query returned zero active scratch orgs at 2026-12-01T21:47:01+00:00.

[Named method bodies](../../../internal/apextest/testdata/conformance/visualforce_exception_type/cases.tsv) · [Native responses](../../../internal/apextest/testdata/conformance/visualforce_exception_type/org.tsv)
