# Receiver diagnostic captures

The capture contains 89 observations and one header. Line numbers below refer to the original Salesforce results. [org.tsv](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/org.tsv)

The earlier 11-line fixture kept the header, both Tooling String-key rejections
(lines 9 and 12), and the eight anonymous two-call failures (lines 15–22).
The port selected those cases for execute-anonymous diagnostics. The two
Tooling cases still had a CLI replay, but the saved-class and field cases had
lost their replay. Restoring the original capture adds 73 receiver observations
and the six failures described below.

| Lines | Probe and route | Captured request or class APIs |
| --- | --- | --- |
| 2 | Anonymous enum-keyed map rejects a String key at 2:25 | 62 |
| 3–8 | Anonymous requests fail at 1:1 on an unrelated `System.DisplayType` reference | 63–68 |
| 9, 12 | Tooling Execute Anonymous rejects the String key at 2:25 | 62, 65 |
| 10, 13 | Tooling Execute Anonymous compiles and runs the enum-key control | 62, 65 |
| 11, 14 | The same String key in an @IsTest method fails at 5:33 | 62, 65 |
| 15–22, 23–30, 31–38 | Of two calls to addDays in one statement, the Object call fails. Anonymous reports 3:63. Both @IsTest and named classes report 5:71. | 50, 62–68 on each route |
| 39–46, 47–50 | Chained call to Object.addDays fails at 2:46 in anonymous Apex and 4:54 in a named class | Anonymous 50, 62–68. Named 63–66. |
| 51–58, 59–62 | Standalone call to Object.addDays fails at 2:21 in anonymous Apex and 4:29 in a named class | Anonymous 50, 62–68. Named 63–66. |
| 63–66 | Anonymous chained field access fails on lastDate at 2:24 | 63–66 |
| 67–74, 75–82, 83–90 | Anonymous direct read, safe-navigation read and write fail on lastDate at 2:19, 2:20 and 2:8 respectively | 50, 62–68 for each expression |

Lines 3–8 are retained for provenance. Neither the anonymous body nor its enum
declaration references `System.DisplayType`. The receiver tests replay the
other 83 observations at their captured APIs. [Anonymous body](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/05/string-key.anonymous.apex) · [Enum declaration](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/05/NeighborG3EnumInput.cls)

Both clean Tooling requests used an enum deployed at class API 65. The positive
control replaces the String literal with `NeighborG3EnumInput.Hue.Amber`.
For the @IsTest capture, the method starts on line three and the body is
indented eight spaces. [Enum-key control](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/05/enum-key.anonymous.apex)

In the repeated-call case, the Date call precedes the Object call in the same
statement. [Two-call body](../../../internal/apextest/testdata/conformance/receiver_diagnostics_r3g3/08/two-calls.anonymous.apex)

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
