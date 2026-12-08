package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestEventForwardingVersionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/event-forwarding-version-oracle"
	const classFile = "VersionProbe39060591b55e.cls"
	body, err := os.ReadFile(filepath.Join(fixture, classFile))
	if err != nil {
		t.Fatal(err)
	}
	rows := readVMCoreNativeTSV(t, fixture, "org.tsv")
	if len(rows) != 20 {
		t.Fatalf("native matrix: %d rows", len(rows)-1)
	}
	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			var want []vmCoreNativeObservation
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || len(want) != 1 || want[0].Method != "probe" || row[2] != "istest" {
				t.Fatalf("invalid native observation: %v", err)
			}
			runVMCoreSavedTest(t, classFile, body, nil, row[1], want[0], filepath.Join(fixture, "EventForwardingProbe.cls"))
		})
	}
}
