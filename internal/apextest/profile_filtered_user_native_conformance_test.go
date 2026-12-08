package apextest

import "testing"

func TestProfileFilteredUserNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "profile_filtered_user", "ProfileFilteredUserProbeTest", "67.0")
}
