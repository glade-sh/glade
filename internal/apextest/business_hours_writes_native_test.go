package apextest

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Every user has every right on a business hours record in UserRecordAccess,
// and Salesforce still refuses every write from Apex: at compile time for a
// typed operand, at run time for a generic SObject. gaps.tsv lists the rows
// that Glade does not follow yet.
//
// NATIVE business_hours_writes internal/apextest/testdata/conformance/business_hours_writes/org.tsv:2-1167 istest 50.0-68.0, anonymous 50.0-68.0
func TestBusinessHoursWritesMatchNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "business_hours_writes")
	byAPI := map[string][]routeRow{}
	rows := readRouteRows(t, dir)
	if len(rows) != 1166 {
		t.Fatalf("%d native rows, want 1166", len(rows))
	}
	for _, row := range rows {
		byAPI[row.fields["api"]] = append(byAPI[row.fields["api"]], row)
	}
	gaps := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Fields(row["apis"]) {
			gaps[row["id"]+"/"+api] = row["glade"]
		}
	}
	// payload splits an outcome into the prefix of its probe and its answers.
	payload := func(outcome string) (string, any) {
		_, text, _ := strings.Cut(outcome, "Assertion Failed: ")
		probe, answer, _ := strings.Cut(text, "|")
		var facts map[string]any
		if json.Unmarshal([]byte(answer), &facts) == nil {
			return probe, facts
		}
		return probe, answer
	}
	for _, api := range slices.Sorted(maps.Keys(byAPI)) {
		t.Run(api, func(t *testing.T) {
			t.Parallel()
			f := newRouteRowsFixture(t, dir, api)
			observed := map[string]string{}
			for _, suite := range Run(f.index, Options{NoDiskCache: true, Parallelism: 2}).Suites {
				for _, result := range suite.Cases {
					if result.Problem != nil {
						observed[result.ClassName] = result.Problem.Message
					}
				}
			}
			for _, row := range byAPI[api] {
				id, want := row.fields["id"], row.fields["outcome"]
				if row.fields["compiled"] == "false" { // a typed operand in a saved class
					got := "compiled"
					broken := newRouteRowsFixture(t, dir, api, func(root string) {
						classes := filepath.Join(root, "force-app", "main", "default", "classes")
						writeFile(t, filepath.Join(classes, id+".cls"), readFixtureFile(t, filepath.Join(dir, "static", id+".cls")))
						writeFile(t, filepath.Join(classes, id+".cls-meta.xml"), readFixtureFile(t, filepath.Join(classes, "R4Bh.cls-meta.xml")))
					})
					if errs := broken.projectErrors(); len(errs) > 0 {
						got = id + ": " + routeRowsDiagnosticText(errs[0])
					}
					if got != want {
						t.Errorf("%s %s\nGlade  %q\nnative %q", row.cite("business_hours_writes", dir), id, got, want)
					}
					continue
				}
				got := observed[id]
				if row.fields["route"] == "anonymous" {
					_, got = f.anonymous(id + ".apex")
				}
				if row.fields["compiled"] == "False" {
					if got != want {
						t.Errorf("%s %s\nGlade  %q\nnative %q", row.cite("business_hours_writes", dir), id, got, want)
					}
					continue
				}
				wantProbe, wantFacts := payload(want)
				if gap, ok := gaps[id+"/"+api]; ok {
					_, wantFacts = payload("Assertion Failed: " + wantProbe + "|" + gap)
				}
				gotProbe, gotFacts := payload(got)
				if wantProbe == "" || wantProbe != gotProbe || !reflect.DeepEqual(wantFacts, gotFacts) {
					t.Errorf("%s %s\nGlade  %q\nnative %q", row.cite("business_hours_writes", dir), id, got, want)
				}
			}
		})
	}
}
