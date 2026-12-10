# Optional Account lookups on standard cascade children

The capture used a disposable Developer scratch org. Setup selected standard Account child relationships whose describe reported `cascadeDelete=true`, `restrictedDelete=false`, and a nillable child `AccountId`. Every source ran twice through Tooling GET at API 62.0, 67.0, and 68.0. The selected children were Opportunity and Asset. Both rejected the missing Account with INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY and accepted the existing Account. With AccountId omitted, Opportunity succeeded and Asset required an Account or Contact.

Each body inserted its own Account and verified that a same-prefix synthetic ID had no matching Account. It then attempted a child insert with that missing ID, the existing parent's ID, or an omitted lookup. The missing-target probe reports the first SaveResult error through an assertion, including its status, message, and fields. It replaces its synthetic target with `[target]` in the result text. Successful operations roll back to a savepoint. Uncaught assertions roll back the transaction.

The UTC column records receipt time. JSON whitespace was normalized. Responses preserve status, Content-Type, Allow, compile and runtime diagnostics, and stack text. Session, time-dependent limit usage, and request-tracing headers were omitted.

The lifecycle guard deleted the scratch org after the batch. Independent Dev Hub queries confirmed one job-owned allocation before deletion and zero afterward.
