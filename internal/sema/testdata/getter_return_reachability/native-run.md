# Named getter return reachability

Captured 2026-11-30 UTC in a fresh Developer scratch org with an empty feature list, empty settings and no namespace or packages. The payload contained only the synthetic Apex sources. The deployment transport and package manifest used API 68.0 throughout. Each active `ProbeGetter.cls-meta.xml` set the class source API to the value in `cases.tsv`.

Each row in `org.tsv` comes from a separate single-class Metadata API validation. The component result for `ProbeGetter` supplied the outcome and, on rejection, the compiler message, line and column. Reproduce each row with its source saved as `classes/ProbeGetter.cls` and a single-package archive containing that class, its metadata and the package manifest.

```sh
sf project deploy start --metadata-dir probe.zip --single-package --dry-run \
  --test-level NoTestRun --api-version 68.0 --target-org "$SCRATCH_ORG" --json
```

The final return after two returning branches compiled at every integer source API from 20.0 through 41.0. At 42.0 and every later version sampled, Salesforce reported `Unreachable statement` at that return. The fall-through control compiled on both sides of the boundary. The direct-return and throw controls locate the diagnostic at the next return. At 20.0 and 41.0 the compiler still rejected a trailing return of the wrong type.

For the selected-test check, the same scratch org received the getter and `selected/ProbeGetterTest.cls` (source API 68.0) via a saved Metadata API deployment. A Tooling API query confirmed the saved getter version after each deployment. With the original getter saved at 20.0, `sf apex run test --tests ProbeGetterTest.readsReady` ran one test and passed. With the fall-through control saved at 68.0, the same test ran once and passed. The original getter at 68.0 failed to compile before the selected test could run.

On pinned Glade commit `e15f33b0d4587649bac58b319829bd2ef8fb708f`, `glade check --no-cache` reported `GLADESEMA030` for the 20.0 getter at line 10, column 17. The control compiled. At 68.0 Glade rejected the original getter and accepted the control. With project API 68.0, `glade test --class ProbeGetterTest --method readsReady --no-cache` reported a compile error for the original 20.0 and 68.0 getters and passed for the 68.0 control. The pinned checker also accepted the 42.0 getter return immediately following a throw. Salesforce rejected that return at line 6, column 17.
