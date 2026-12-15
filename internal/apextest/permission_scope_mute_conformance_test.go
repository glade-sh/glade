package apextest

import "testing"

// Native rows: testdata/conformance/permission_scope_mute/org.tsv. Scoped
// permission sets add to the running user's grants and a permission-set
// group's muting set removes a grant for its own group only.
func TestPermissionScopeMuteNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "permission_scope_mute", "ScopeMuteProbeTest", []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}, 18)
}
