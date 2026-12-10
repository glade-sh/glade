# Anonymous DML method and record counts

Two passes on a disposable Developer scratch org compared Tooling GET and POST at API 67.0 and 68.0. Both methods carried the same anonymous statement and explicitly set `Content-Type: application/json`. Each pass ran once with `Accept: application/json` and once without an explicit Accept header. GET sent the source as a query parameter. POST sent the source in the JSON field `anonymousBody`.

Before and after every request, a REST count selected Accounts named `Method routing probe`. Anonymous Apex then compared the same SOQL count with the value read through REST. The observation table keeps both counts, the response status, media type, Allow header and complete JSON body.

All eight POST requests returned HTTP 405, advertised `HEAD,GET`, and left the count unchanged. All eight GET requests returned HTTP 200 and added one matching Account each. The sixteen observations were received between 2026-12-03T04:56:22.743010+00:00 and 2026-12-03T04:56:39.436120+00:00 UTC.
