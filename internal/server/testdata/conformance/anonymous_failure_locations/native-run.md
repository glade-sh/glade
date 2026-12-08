# Anonymous failure locations

The native observations in org.tsv come from individual Tooling GET requests to
`/services/data/v68.0/tooling/executeAnonymous`. Each request supplied one
UTF-8 source in the `anonymousBody` query parameter. The supplied comparisons
give the response coordinates for those requests. The native response file for
the recapture has SHA-256
`1bc8b8f835729d211a6bd0e94062fa6be2508466e59437f8025e8bbbe1deb599`.
The capture timestamp was unavailable.

The original enum-add and final-local request digests come from the supplied
row bindings. The classes lifecycle conformance fixture records the API 68
enum exception. The source syntax fixture also contains the original
final-local body and its full diagnostic. The list/set/map fixture records
the API 68 iterator request digest, exception and response-file digest.
The iterator receipt omits the compileProblem field. The replay compares the
recorded fields and checks each source against its digest before submitting it.

The line and column entries in location-ledger.tsv belong to the original
requests. The supplied comparisons reported 1/1 locally for the discrepancies.
The final-local control returned 6/1 on both systems.

## Pending capture

Submit enum-split.apex byte for byte over the same API 68.0 Tooling GET route.
Use UTF-8 with LF line endings and one final LF. Its SHA-256 is
`44aa45d127c0c26ac52c66031825b38c14c929123d017085a6d91d01241e6fe1`.
Preserve the full response. Run enum-add.apex as the same-fault control and
final-local.apex as the positive location control. Both controls report 6/1.

In enum-add.apex, enum declaration, list creation and mutation occupy line 6.
In enum-split.apex they occupy three distinct lines. The original captures
supply no coordinate for that layout. The iterator replay likewise places
iterator creation, collection modification and the next call on a single line.
