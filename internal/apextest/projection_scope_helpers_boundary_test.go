package apextest_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// The utility routes compile the moved projection at the entry's own API
// version (same API) or at a version that differs from it (different API),
// whatever version the entry declares.
func TestProjectionHelperUtilityAPIFollowsEntry(t *testing.T) {
	for _, tc := range []struct{ entry, route string }{
		{"62.0", "utility at same API"},
		{"68.0", "utility at same API"},
		{"61.0", "utility at different API"},
		{"68.0", "utility at different API"},
		{"50.0", "utility at different API"},
	} {
		t.Run(tc.entry+" "+tc.route, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "Entry.cls")
			c12WriteFile(t, path, []byte("private without sharing class Entry { @IsTest static void probe(){ } }"))
			c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>"+tc.entry+"</apiVersion><status>Active</status></ApexClass>"))
			moveProjectionToHelper(t, path, "Entry", "probe", tc.route)
			meta := string(c12Read(t, filepath.Join(dir, "ProjectionReader.cls-meta.xml")))
			same := strings.Contains(meta, "<apiVersion>"+tc.entry+"</apiVersion>")
			if want := tc.route == "utility at same API"; same != want {
				t.Fatalf("entry %s, route %q: utility metadata %s", tc.entry, tc.route, meta)
			}
		})
	}
}

// The native order requires the What keys to be exactly [field, Id] and the
// merge-base order exactly [Id, field]; a What without Id matches neither.
func TestProjectionHelperTypeofOrderRequiresNestedId(t *testing.T) {
	for _, tc := range []struct {
		name, row string
		native    bool
		ok        bool
	}{
		{"native", `{"What":{"Phone":"p","Id":"x"},"WhatId":"x","Id":"y"}`, true, true},
		{"native without nested Id", `{"What":{"Phone":"p","Name":"n"},"WhatId":"x","Id":"y"}`, true, false},
		{"native with merge-base nested order", `{"What":{"Id":"x","Phone":"p"},"WhatId":"x","Id":"y"}`, true, false},
		{"merge base", `{"Id":"y","WhatId":"x","What":{"Id":"x","Phone":"p"}}`, false, true},
		{"merge base without nested Id", `{"Id":"y","WhatId":"x","What":{"Name":"n","Phone":"p"}}`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte(`{"status":"observed","rows":[` + tc.row + `]}`)
			if err := typeofOrderError(raw, "Phone", tc.native); (err == nil) != tc.ok {
				t.Fatalf("row %s native=%v: got %v", tc.row, tc.native, err)
			}
		})
	}
}
