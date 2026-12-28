package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE parent_by_shared_external_id/org.tsv, both runs of each saved method.
func TestParentBySharedExternalID(t *testing.T) {
	const dir = "testdata/conformance/parent_by_shared_external_id"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue,run")
	if len(rows) != 784 {
		t.Fatalf("got %d rows", len(rows))
	}
	byAPI := map[string][][]string{}
	for _, row := range rows {
		if row[2] != "istest" || row[3] != "true" || row[6] != row[1] || row[7] != "n/a" || row[8] != "n/a" {
			t.Fatalf("unexpected capture: %v", row)
		}
		byAPI[row[1]] = append(byAPI[row[1]], row)
	}
	projects := newConformanceProjectCache(t)
	for _, api := range slices.Sorted(maps.Keys(byAPI)) {
		const base = "force-app/main/default/"
		read := func(name string) string { return readSavedApexFixture(t, filepath.Join(dir, name)) }
		files := map[string]string{
			base + "objects/Account/fields/ProbeKey__c.field-meta.xml":  read("ProbeKey__c.field-meta.xml"),
			base + "objects/Contact/fields/Alternate__c.field-meta.xml": read("Alternate__c.field-meta.xml"),
		}
		for _, name := range []string{"ParentControl", "ParentMatch"} {
			files[base+"classes/"+name+".cls"] = read(name + ".cls")
			files[base+"classes/"+name+".cls-meta.xml"] = gapClassMeta(api)
		}
		index := projects.index(t, api, files)
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%v", api, bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				type answer struct{ status, text string }
				got := map[string]answer{}
				for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
					for _, c := range suite.Cases {
						id := c.ClassName + "." + c.MethodName
						if _, ok := got[id]; ok {
							t.Fatalf("duplicate result %s", id)
						}
						a := answer{"Pass", ""}
						if c.Problem != nil {
							message := c.Problem.Type + ": " + c.Problem.ResultMessage()
							message = nullOrderRecordID.ReplaceAllStringFunc(message, func(word string) string {
								if nullOrderDigits.MatchString(word) {
									return "<record-id>"
								}
								return word
							})
							a = answer{"Fail", message}
						}
						got[id] = a
					}
				}
				seen := map[[2]string]bool{}
				for _, row := range byAPI[api] {
					id, run := row[0], row[9]
					key := [2]string{id, run}
					if seen[key] || (run != "one" && run != "two") {
						t.Fatalf("unexpected run %v", key)
					}
					seen[key] = true
					want := answer{row[4], row[5]}
					if got[id] != want {
						t.Errorf("DIFFERS\t%s\t%s\t%s\t%v\t%s\t%s\t%s\t%s", id, api, run, bound, want.status, want.text, got[id].status, got[id].text)
					}
				}
				if len(got) != 98 || len(seen) != 2*len(got) {
					t.Fatalf("%d answers, %d captured rows", len(got), len(seen))
				}
			})
		}
	}
}
