package apextest

import (
	"slices"
	"strings"
	"testing"
)

func TestCreatedDateOrderingNativeRepeat(t *testing.T) {
	// Match one complete recorded result, including every explicitly tied
	// and filtered control and the count for the selected natural parent.
	checkRepeatedSavedAssertions(t, "U0421", "created_date_ties/sources", 56, 56, []string{"CedarRenewalProbeTest.observeRows"}, func(t *testing.T, got string, native []string) {
		if !slices.Contains(native, got) {
			t.Fatalf("no native run returned the complete selected-parent observation: %s", got)
		}
		t.Run("inserts in distinct seconds", func(t *testing.T) {
			const file = "CedarRenewalProbeTest.cls"
			source := vmCoreNeighborSource(t, "testdata/conformance/created_date_ties/sources", file)
			separated := strings.Replace(string(source), "insert earlier;", `insert earlier;
				Long second = System.currentTimeMillis() / 1000;
				while (System.currentTimeMillis() / 1000 == second) {}`, 1)
			for _, row := range native {
				if strings.Contains(row, `"natural_dates_equal":false`) {
					runVMCoreSavedTest(t, file, []byte(separated), nil, "56.0", vmCoreNativeObservation{
						Method: "observeRows", Status: "fail", ExceptionType: "System.AssertException", Message: row,
					})
					return
				}
			}
			t.Fatal("missing distinct-seconds native observation")
		})
	})
}
