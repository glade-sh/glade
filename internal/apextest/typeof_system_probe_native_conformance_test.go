package apextest

import "testing"

// These saved tests pin the bind-map overload, a Task record bind without a
// What parent, convertTimezone over LastModifiedDate, and the populated-map
// order in a with sharing class and in an @future method. Each class passed
// on Salesforce at all three class APIs.
//
// NATIVE reject-record-bind-map query_projection_typeof_probes/org.tsv:2 istest 62.0
// NATIVE reject-record-bind-map query_projection_typeof_probes/org.tsv:3 istest 67.0
// NATIVE reject-record-bind-map query_projection_typeof_probes/org.tsv:4 istest 68.0
// NATIVE reject-convertTimezone-map query_projection_typeof_probes/org.tsv:5 istest 62.0
// NATIVE reject-convertTimezone-map query_projection_typeof_probes/org.tsv:6 istest 67.0
// NATIVE reject-convertTimezone-map query_projection_typeof_probes/org.tsv:7 istest 68.0
// NATIVE reject-convertTimezone-modified query_projection_typeof_probes/org.tsv:8 istest 62.0
// NATIVE reject-convertTimezone-modified query_projection_typeof_probes/org.tsv:9 istest 67.0
// NATIVE reject-convertTimezone-modified query_projection_typeof_probes/org.tsv:10 istest 68.0
// NATIVE with-sharing-keys query_projection_typeof_probes/org.tsv:11 istest 62.0
// NATIVE with-sharing-keys query_projection_typeof_probes/org.tsv:12 istest 67.0
// NATIVE with-sharing-keys query_projection_typeof_probes/org.tsv:13 istest 68.0
// NATIVE reject-record-bind-no-parent query_projection_typeof_probes/org.tsv:14 istest 62.0
// NATIVE reject-record-bind-no-parent query_projection_typeof_probes/org.tsv:15 istest 67.0
// NATIVE reject-record-bind-no-parent query_projection_typeof_probes/org.tsv:16 istest 68.0
// NATIVE future-keys query_projection_typeof_probes/org.tsv:17 istest 62.0
// NATIVE future-keys query_projection_typeof_probes/org.tsv:18 istest 67.0
// NATIVE future-keys query_projection_typeof_probes/org.tsv:19 istest 68.0
func TestSystemTypeofProbesNativeConformance(t *testing.T) {
	compareRouteRows(t, "query_projection_typeof_probes", []string{"62.0", "67.0", "68.0"})
}
