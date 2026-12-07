# Native Tooling enum-key map diagnostic

Tooling Execute Anonymous at request APIs 62.0 and 65.0 used the checked-in
Apex body and the enum declaration deployed at source API 65.0. The native compile status, coordinates, and diagnostic are
in `org.tsv`. The replay checks the response with source API 65.0.

The two-call anonymous replay uses the eight matching rows at API 50.0 and
62.0–68.0. A Date call to addDays succeeds in the same source statement
where the Object-typed receiver is rejected. The table records the token
position of the rejected call.

- [Tooling Apex body](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/05/string-key.anonymous.apex)
- [Deployed enum](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/05/NeighborG3EnumInput.cls)
- [Two-call Apex body](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/08/two-calls.anonymous.apex)
- [Captured rows](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/org.tsv)

| Case | Request API | Receiver and outcome | Capture lines |
| --- | --- | --- | --- |
| R3G3-5_string-key_tooling | 62.0, 65.0 | A map keyed by the deployed Hue enum rejects a String key at the put token, line 2, column 25. | org.tsv 2–3 |
| R3G3-8_two-calls_anonymous | 50.0, 62.0–68.0 | The second addDays call uses an Object receiver and fails at line 3, column 63. | org.tsv 4–11 |

The table has ten captured observations and one header. The 90-line target
leaves 79 observations without identifiable rows in this checkout. A case
manifest or the missing capture is needed to identify their case IDs, APIs
and receiver expressions individually.

The transitive dependency capture uses R3G3-2 and a different call body.
The G6-23, G6-25 and G6-26 captures are named-class deployments with different
source coordinates. The saved type-lookup and failed-update captures below
also have their own case matrices.

- [Transitive anonymous call](../../../internal/apextest/testdata/conformance/compile_diagnostics/neighbor_r3g3/transitive/org.tsv)
- [Named enum-map put](../../../internal/apextest/testdata/conformance/surf_collections_strings/neighbor-probes-r2/exec/G6-23/org.tsv)
- [Named Object call at column 57](../../../internal/apextest/testdata/conformance/surf_collections_strings/neighbor-probes-r2/exec/G6-25/org.tsv)
- [Named Object call at column 32](../../../internal/apextest/testdata/conformance/surf_collections_strings/neighbor-probes-r2/exec/G6-26/org.tsv)
- [Named type lookup through a helper](../../../internal/apextest/testdata/conformance/type-lookup-namespace/r3g5-2/org.tsv)
- [Failed update, scalar and list](../../../internal/vm/testdata/conformance/failed_update_id/org.tsv)
