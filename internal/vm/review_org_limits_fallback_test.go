package vm

import "testing"

// The restored scratch Developer snapshot is independent of API version.
func TestReviewOrgLimitsScratchSnapshotWithoutVersionBoundary(t *testing.T) {
	for _, api := range []string{"", "61.0", "62.0", "67.0", "68.0", "69.0"} {
		for _, testRoute := range []bool{false, true} {
			machine := New(nil)
			machine.currentMethod.APIVersion = api
			if testRoute {
				machine.testContext = &TestContext{}
			}
			machine.limits.Callouts = 3
			machine.limitCaps.Callouts = 88
			got := machine.orgLimitValues()
			if len(got) != 75 {
				t.Errorf("API %q test=%v: got %d limits, want 75", api, testRoute, len(got))
			}
			byName := map[string]Value{}
			for _, item := range got {
				byName[item.Fields["name"].Text] = item
			}
			daily, ok := byName["DailyApiRequests"]
			if !ok || daily.Fields["value"].Int != 3 || daily.Fields["limit"].Int != 5000000 {
				t.Errorf("API %q test=%v: DailyApiRequests = %+v; want value 3, cap 5000000", api, testRoute, daily)
			}
			storage, ok := byName["DataStorageMB"]
			if !ok || storage.Fields["limit"].Int != 500 {
				t.Errorf("API %q test=%v: DataStorageMB = %+v; want cap 500", api, testRoute, storage)
			}
		}
	}
}
