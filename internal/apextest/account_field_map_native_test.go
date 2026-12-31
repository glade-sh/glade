package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The field map of Account in an org without record types and portals. A
// record type of Account in the project brings RecordTypeId back
// (standard_recordtype_field_policy). A project that declares no org shape
// says nothing about record types or portals, which other captured shapes have
// (standard_describe_profiles P2, P4, P11), so it keeps both fields.
//
// NATIVE heap5 testdata/conformance/account_field_map/org.tsv:2-29 isTest 50.0-68.0
func TestAccountFieldMapNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/account_field_map"
	const object = "force-app/main/default/objects/Account/"
	source := readFixtureFile(t, filepath.Join(dir, "Hp5Fields.cls"))
	recordType := map[string]string{object + "recordTypes/Partner.recordType-meta.xml": `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Partner</fullName><active>true</active><label>Partner</label></RecordType>`}
	native := map[string]string{}
	for i, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if held, seen := native[row["api"]]; seen && held != row["names"] {
			t.Fatalf("org.tsv:%d differs from the other readings at %s", i+2, row["api"])
		}
		native[row["api"]] = row["names"]
	}
	if len(native) != 7 {
		t.Fatalf("%d captured API versions, want 7", len(native))
	}
	for _, shape := range []struct {
		name, declaration string
		recordTypes       bool
		extra             []string
	}{
		{name: "scratch definition", declaration: `{"edition":"Developer"}`},
		{name: "scratch definition and record type", declaration: `{"edition":"Developer"}`, recordTypes: true},
		{name: "no declaration", extra: []string{"iscustomerportal", "recordtypeid"}},
		{name: "no declaration and record type", recordTypes: true, extra: []string{"iscustomerportal"}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			for api, names := range native {
				t.Run(api, func(t *testing.T) {
					files := map[string]string{}
					want := strings.Split(names, ",")
					if shape.recordTypes {
						for path, text := range recordType {
							files[path] = text
						}
						want = append(want, "recordtypeid")
						slices.Sort(want)
					}
					if shape.declaration != "" {
						files["config/project-scratch-def.json"] = shape.declaration
					}
					run := Run(flowRefsIndex(t, api, map[string]string{"Hp5Fields": source}, files), Options{NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("no answer: %+v", run)
					}
					message := run.Suites[0].Cases[0].Problem.Message
					parts := strings.Split(message, "|")
					if len(parts) != 3 {
						t.Fatal(message)
					}
					got := strings.Split(parts[2], ",")
					var missing, extra []string
					for _, name := range want {
						if !slices.Contains(got, name) {
							missing = append(missing, name)
						}
					}
					for _, name := range got {
						if !slices.Contains(want, name) {
							extra = append(extra, name)
						}
					}
					slices.Sort(extra)
					if len(missing) != 0 || !slices.Equal(extra, shape.extra) {
						t.Errorf("missing %v, extra %v; want none and %v", missing, extra, shape.extra)
					}
				})
			}
		})
	}
}
