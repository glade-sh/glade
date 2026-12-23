package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// A delete of a record without an Id fails before any access check, whatever the
// object. Only a single event record has its own error.
//
// NATIVE internal/apextest/testdata/conformance/delete_without_id/org.tsv anonymous 50.0, 57.0, 62.0, 66.0-68.0
func TestDeleteWithoutIDNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/delete_without_id/"
	expected := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, fixture+"org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		if expected[row[1]] == nil {
			expected[row[1]] = map[string]string{}
		}
		expected[row[1]][row[0]] = row[2]
	}
	if len(expected) != 6 {
		t.Fatalf("native APIs = %d", len(expected))
	}
	source := readTestFile(t, fixture+"delete.apex")
	for api, want := range expected {
		runConformanceSubtestParallel(t, api, func(t *testing.T) {
			root := emptyProjectAtAPI(t, api)
			const custom = `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">`
			objects := filepath.Join(root, "force-app/main/default/objects")
			writeFile(t, filepath.Join(objects, "N1Ev__e/N1Ev__e.object-meta.xml"), custom+"<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><publishBehavior>PublishAfterCommit</publishBehavior><label>N1Ev</label><pluralLabel>N1Evs</pluralLabel></CustomObject>")
			writeFile(t, filepath.Join(objects, "N1Mdt__mdt/N1Mdt__mdt.object-meta.xml"), custom+"<label>N1Mdt</label><pluralLabel>N1Mdts</pluralLabel><visibility>Public</visibility></CustomObject>")
			_, observed, ok := strings.Cut(accessModeOutcome(t, loadTestIndex(t, root), source, api), "OBS|")
			if !ok {
				t.Fatal("no observation")
			}
			got := map[string]string{}
			for _, object := range strings.Split(observed, "#") {
				name, answers, _ := strings.Cut(object, "|")
				for _, answer := range strings.Split(answers, ";") {
					if route, value, ok := strings.Cut(answer, "="); ok {
						got[name+"/"+route] = value
					}
				}
			}
			for id, native := range want {
				if got[id] != native {
					t.Errorf("%s: native = %s, glade = %s", id, native, got[id])
				}
			}
		})
	}
}
