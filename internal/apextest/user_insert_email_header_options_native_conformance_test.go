package apextest

import "testing"

func TestUserInsertEmailHeaderOptionsNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "user-insert-email-header-options", 4, "loose-c0101bb43b16e8b203fa8ade")
}

func TestUserInsertEmailSuppressionNativeConformance(t *testing.T) {
	dir := "testdata/conformance/user-insert-email-header-options/r3g5-12"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != 58 {
		t.Fatalf("expected 57 native rows, got %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		id, api := row[0], row[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			var class, method string
			switch id {
			case "R3G5-12-third-flag-false":
				class, method = "G5UserOptionsProbe.cls", "thirdFlagFalse"
			case "R3G5-12-per-record-SYSTEM_MODE":
				class, method = "G5UserAccessProbe.cls", "systemMode"
			case "R3G5-12-per-record-USER_MODE":
				class, method = "G5UserAccessProbe.cls", "userMode"
			default:
				t.Fatalf("unexpected native case %s", id)
			}
			runVMCoreSavedTest(t, class, vmCoreNeighborSource(t, dir, class), nil, api, vmCoreNeighborAssert(method, "G5USER|", row[5]))
		})
	}
}
