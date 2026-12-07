package apextest

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestTypeLookupExplicitNestedNamespaceNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/type-lookup-explicit-nested-namespace"
	const class = "VersionProbeaa23edfdc317"
	file := filepath.Join(dir, class+".cls")
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := os.ReadFile(filepath.Join(dir, "project-scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,entry,observation")
	if len(rows) != 19 {
		t.Fatalf("native version matrix: got %d rows, want 19", len(rows))
	}
	for _, row := range rows {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			var capture []vmCoreNativeObservation
			err := json.Unmarshal([]byte(row[4]), &capture)
			if err != nil || len(capture) != 1 || capture[0].Status != testreport.StatusPass ||
				capture[0].Method != "probe" || len(capture[0].Debug) != 1 ||
				row[2] != "istest" || row[3] != class+".probe" {
				t.Fatalf("invalid native observation: %v", err)
			}
			capture[0].Debug[0] = html.UnescapeString(capture[0].Debug[0])
			runVMCoreSavedTest(t, file, body, shape, api, capture[0],
				filepath.Join(dir, "NsVis.cls"), filepath.Join(dir, "NsVisTest.cls"))
		})
	}
}
