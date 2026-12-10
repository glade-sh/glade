package apextest

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSavedDmlEnvelopeDebugAcrossRuns(t *testing.T) {
	const dir = "testdata/conformance/dml_envelope_other"
	const class = "DmlEnvelopeCapture"
	classes := map[string]string{
		"DmlEnvelopeOtherProbe": readTestFile(t, dir+"/project/force-app/main/default/classes/DmlEnvelopeOtherProbe.cls"),
		class:                   "@IsTest private class DmlEnvelopeCapture { @IsTest static void probe() { System.debug('OBS|' + JSON.serialize(DmlEnvelopeOtherProbe.observe())); } }",
	}
	rows := strings.Split(strings.TrimSpace(readTestFile(t, dir+"/saved-debug.tsv")), "\n")[1:]
	if len(rows) != 8 {
		t.Fatalf("got %d native runs", len(rows))
	}
	for version := 55; version <= 57; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			got, problem := runTier2SavedProbe(t, api, classes, class, "probe")
			if problem != nil || len(got) == 0 {
				t.Fatalf("expected passing DML envelope, got %d lines, problem %v", len(got), problem)
			}
			for i := range got {
				got[i] = strings.ReplaceAll(got[i], "|", "&#124;")
			}
			observed := false
			var payload string
			for _, line := range rows {
				row := strings.SplitN(line, "\t", 3)
				if len(row) != 3 {
					t.Fatal("invalid native observation")
				}
				if row[0] != api {
					continue
				}
				var native []string
				if json.Unmarshal([]byte(row[2]), &native) != nil || len(native) == 0 {
					t.Fatal("invalid debug array")
				}
				if payload == "" {
					payload = native[0]
				}
				for _, record := range native {
					if record != payload {
						t.Fatal("native runs disagree on debug contents")
					}
				}
				if slices.Equal(got, native) {
					observed = true
				}
			}
			if !observed {
				t.Fatal("debug payload or record count differs from every observed Salesforce run")
			}
		})
	}
}
