package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestCustomMetadataGetInstanceFromSavedProjectNativeConformance(t *testing.T) {
	const class = "ShareProbeTest"
	dir := filepath.Join("testdata", "conformance", "custom_metadata_getinstance_version")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,observation")
	if len(rows) != 19 {
		t.Fatalf("expected one native capture per API from 50 through 68, got %d", len(rows))
	}
	for _, row := range rows {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			var observations []vmCoreNativeObservation
			if err := json.Unmarshal([]byte(row[3]), &observations); err != nil || len(observations) != 1 {
				t.Fatalf("invalid native observation %s: %v", row[3], err)
			}
			want := observations[0]
			root := copyNativeBehaviorProject(t, filepath.Join(dir, "project"), api)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: want.Method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved-test result: %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0].Problem
			if got == nil || got.Type != want.ExceptionType || got.Message != want.Message {
				t.Fatalf("native %s: %q; Glade %+v", want.ExceptionType, want.Message, got)
			}
		})
	}
}
