package apextest

import "testing"

// These saved tests assert iteration and serialization independently. All
// three class APIs run the same probes and the same custom Phone metadata.
//
// NATIVE task-and-parent-keys query_projection_typeof_maps/org.tsv:2 istest 62.0
// NATIVE task-and-parent-keys query_projection_typeof_maps/org.tsv:3 istest 67.0
// NATIVE task-and-parent-keys query_projection_typeof_maps/org.tsv:4 istest 68.0
// NATIVE parent-map query_projection_typeof_maps/org.tsv:5 istest 62.0
// NATIVE parent-map query_projection_typeof_maps/org.tsv:6 istest 67.0
// NATIVE parent-map query_projection_typeof_maps/org.tsv:7 istest 68.0
// NATIVE queueable-map query_projection_typeof_maps/org.tsv:8 istest 62.0
// NATIVE queueable-map query_projection_typeof_maps/org.tsv:9 istest 67.0
// NATIVE queueable-map query_projection_typeof_maps/org.tsv:10 istest 68.0
// NATIVE custom-phone query_projection_typeof_maps/org.tsv:11 istest 62.0
// NATIVE custom-phone query_projection_typeof_maps/org.tsv:12 istest 67.0
// NATIVE custom-phone query_projection_typeof_maps/org.tsv:13 istest 68.0
// NATIVE formatted-system-stamp query_projection_typeof_maps/org.tsv:14 istest 62.0
// NATIVE formatted-system-stamp query_projection_typeof_maps/org.tsv:15 istest 67.0
// NATIVE formatted-system-stamp query_projection_typeof_maps/org.tsv:16 istest 68.0
// NATIVE map-after-write query_projection_typeof_maps/org.tsv:17 istest 62.0
// NATIVE map-after-write query_projection_typeof_maps/org.tsv:18 istest 67.0
// NATIVE map-after-write query_projection_typeof_maps/org.tsv:19 istest 68.0
func TestSystemTypeofPopulatedMapsNativeConformance(t *testing.T) {
	compareRouteRows(t, "query_projection_typeof_maps", []string{"62.0", "67.0", "68.0"})
}
