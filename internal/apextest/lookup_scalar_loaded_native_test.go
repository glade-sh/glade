package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// NATIVE lkm-loaded internal/apextest/testdata/conformance/lookup_model_loaded/org.tsv:2-20 istest 50.0-68.0
// LkmProbeTest inserts one untouched newSObject(null, true) record with a bare
// insert statement. CampaignMember and Event reach the fresh-row validation at
// 50.0-66.0 and fail on the checked loaded fields at 67.0-68.0.
func TestLookupScalarLoadedNative(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "lookup_model_loaded")
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source := readFixtureFile(t, filepath.Join(fixture, "project", "LkmProbeTest.cls"))
	cell := func(outcome, object string) string {
		m := regexp.MustCompile(`OBS\|` + object + `\|[^|]*\|.*?\|loadedInsert=(.*?)\|plainInsert=`).FindStringSubmatch(outcome)
		if m == nil {
			return ""
		}
		return normalizeLookupSetupResult(m[1])
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 20 {
		t.Fatalf("org.tsv has %d rows, want 19 APIs", len(lines)-1)
	}
	for i, line := range lines[1:] {
		cols := strings.Split(line, "\t")
		api, native := cols[1], cols[5]
		t.Run(api, func(t *testing.T) {
			got := lookupSetupResults(t, api, map[string]string{"classes/LkmProbeTest.cls": source}, nil, []string{"LkmProbeTest"})
			for _, object := range []string{"CampaignMember", "Event"} {
				want := cell(native, object)
				have := cell(got["LkmProbeTest.o_"+object], object)
				if want == "" {
					t.Fatalf("org.tsv:%d has no %s loadedInsert cell", i+2, object)
				}
				t.Logf("NATIVE lkm-loaded %s/org.tsv:%d istest %s %s loadedInsert=%s", fixture, i+2, api, object, want)
				const denied = "n=1;0:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:"
				if !strings.HasPrefix(want, denied) {
					// Below the edge the fresh-row validation is merge-base
					// behavior this branch does not model (CampaignMember's
					// member/campaign message, Event's DurationInMinutes); only
					// the absence of the loaded-field denial is compared.
					if strings.HasPrefix(have, denied) {
						t.Errorf("org.tsv:%d %s at %s: loaded-field denial %q, native %q", i+2, object, api, have, want)
					}
					continue
				}
				if have != want {
					t.Errorf("org.tsv:%d %s at %s:\n got    %q\n native %q", i+2, object, api, have, want)
				}
			}
		})
	}
}

// NATIVE grid-lists lookup_grid_loaded_lists/org.tsv:2-13 istest 66.0-68.0
// OracleNullOrder builds parents and children as generic lists of loaded
// rows with written values. At 67.0-68.0 the CampaignMember and Event inserts
// fail on the checked loaded fields; at 66.0 they reach the setup.
func TestLookupGridLoadedListsNative(t *testing.T) {
	const fixture = "testdata/conformance/lookup_grid_loaded_lists"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 13 {
		t.Fatalf("org.tsv has %d rows, want 12", len(rows)-1)
	}
	helper := readFixtureFile(t, "testdata/conformance/saved_lookup_inputs/OracleNullOrder.cls")
	for _, api := range []string{"66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			expected := map[string][]string{}
			var methods strings.Builder
			for i, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				if row[3] != "pass" {
					t.Fatalf("org.tsv:%d native status %s", i+2, row[3])
				}
				method := row[1] + "_" + row[2]
				var want []string
				if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
					t.Fatal(err)
				}
				expected["LkgGridTest."+method] = want
				fmt.Fprintf(&methods, "@IsTest static void %s(){OracleNullOrder.probe('%s','%s');}\n", method, row[1], row[2])
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			for name, source := range map[string]string{"OracleNullOrder": helper, "LkgGridTest": "@IsTest private class LkgGridTest{\n" + methods.String() + "}"} {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", gapClassMeta(api))
			}
			got := map[string][]string{}
			result := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(c, m string, lines []string) { got[c+"."+m] = slices.Clone(lines) }})
			if result.Summary().Passed != len(expected) {
				t.Fatalf("saved test results: %+v", result.Summary())
			}
			for entry, want := range expected {
				if !slices.Equal(got[entry], want) {
					t.Errorf("%s at %s\n got %q\nwant %q", entry, api, got[entry], want)
				}
			}
		})
	}
}
