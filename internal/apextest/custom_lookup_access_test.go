package apextest

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// TestCustomLookupWithoutGrantIsNotAccessible describes a deployed custom
// lookup on an industry object that no profile or permission set grants.
//
// NATIVE custom_lookup_access/org.tsv, @IsTest and @TestSetup at 50.0-68.0.
func TestCustomLookupWithoutGrantIsNotAccessible(t *testing.T) {
	const dir = "testdata/conformance/custom_lookup_access/"
	data, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	row := strings.Split(strings.Split(strings.TrimSpace(string(data)), "\n")[1], "\t")
	want := strings.ReplaceAll(row[2], `\n`, "\n")
	const field = "objects/BusinessLicenseApplication/fields/ClosedBy__c.field-meta.xml"
	projects := newConformanceProjectCache(t)
	for _, api := range conformanceAPIVersions() {
		t.Run(api, func(t *testing.T) {
			if !slices.Contains(strings.Fields(row[0]), api) {
				t.Fatal("no native row")
			}
			suites := Run(projects.index(t, api, map[string]string{
				"config/project-scratch-def.json":                  readSavedApexFixture(t, dir+"project-scratch-def.json"),
				"force-app/main/default/classes/L2Il.cls":          readSavedApexFixture(t, dir+"L2Il.cls"),
				"force-app/main/default/classes/L2Il.cls-meta.xml": gapClassMeta(api),
				"force-app/main/default/" + field:                  readSavedApexFixture(t, dir+field),
			}), Options{NoDiskCache: true}).Suites
			if len(suites) != 1 || len(suites[0].Cases) != 1 || suites[0].Cases[0].Problem == nil {
				t.Fatalf("suites = %+v", suites)
			}
			if got := strings.TrimPrefix(suites[0].Cases[0].Problem.Message, "Assertion Failed: "); got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}
