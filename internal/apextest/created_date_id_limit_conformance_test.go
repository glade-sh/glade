package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:2 istest 62.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:3 istest 63.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:4 istest 67.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:5 istest 68.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:10 anonymous 62.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:11 anonymous 63.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:12 anonymous 67.0
// NATIVE tied custom row selection testdata/conformance/created_date_id_limit/org.tsv:13 anonymous 68.0
func TestCreatedDateIDLimitNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/created_date_id_limit"
	const class = "ChronologyNoteTest"
	const object = "Chronology_Note__c"
	const perm = "ChronologyNoteCapture"
	read := func(path string) string { return readFixtureFile(t, filepath.Join(fixture, path)) }
	const metadata = "force-app/main/default/"
	classes := map[string]string{class: read(metadata + "classes/" + class + ".cls")}
	objects := map[string]string{object: read(metadata + "objects/" + object + "/" + object + ".object-meta.xml")}
	permissions := nativeBoundaryMetadata{permissionSets: map[string]string{
		perm: read(metadata + "permissionsets/" + perm + ".permissionset-meta.xml"),
	}}
	anonymous := read("observe.apex")
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))

	for _, api := range []string{"62.0", "63.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, objects, nil, permissions)
			for _, route := range []string{"istest", "anonymous"} {
				t.Run(route, func(t *testing.T) {
					var observed string
					if route == "istest" {
						observed = runIsTestRouteProbe(t, index, class, "compareTies")
					} else {
						observed = runAnonymousRouteProbe(t, index, api, anonymous)
					}
					const marker = "ORDER_OBSERVATION|"
					_, got, ok := strings.Cut(observed, marker)
					if !ok {
						t.Fatalf("probe stopped before reporting its selection: %s", observed)
					}
					var repeats int
					for _, row := range rows {
						if row["api"] != api || row["route"] != route {
							continue
						}
						repeats++
						_, want, ok := strings.Cut(nativeOutcome(row["outcome"]), marker)
						if !ok || want != got {
							t.Errorf("%s: native %q, Glade %q", row["id"], want, got)
						}
					}
					if repeats != 2 {
						t.Fatalf("expected two native observations, found %d", repeats)
					}
				})
			}
		})
	}
}
