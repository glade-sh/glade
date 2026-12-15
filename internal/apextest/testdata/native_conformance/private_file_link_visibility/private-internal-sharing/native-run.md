# Direct file reads with private internal User sharing

On 2026-12-04 UTC a fresh Enterprise scratch org accepted the adjacent User metadata. An independent EntityDefinition query reported Private internal and external defaults for both User and Account. The six methods in the enclosing PrivateFileLinkProbe.cls ran separately through Tooling runTestsSynchronous at each class and endpoint API (62.0, 67.0 and 68.0). Each method ran twice with its own viewer, file, Account and transaction.

The recipient could read one private document through either direct User link, AllUsers or SharedUsers. The same viewer could read zero parent Accounts. The public-record assertion from the original Developer fixture consequently failed at its parent-count check. Its complete failure remains in the receipts. A separate successful control inserted a private file and queried it as its owner in user mode. The control directory contains the source, cases and two successful executions at each API. One intervening control request returned a CLI error during concurrent requests and produced no counted observation.

All 42 retained HTTP responses have status 200 and report one executed method. The tables retain receipt time, Content-Type, Allow and the JSON body. Component and log identifiers are replaced with [record]. Durations and request times vary between executions. Session, limit and tracking headers are omitted.

The guard deleted this scratch org. An independent Dev Hub query for its unique signup found zero active allocations.
