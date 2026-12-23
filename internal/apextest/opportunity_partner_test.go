package apextest

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestOpportunityPartnerMatchesNative inserts AccountPartner rows for
// opportunities with and without an account, deletes them, deletes and restores
// their parents, changes the account of the opportunity and lists the targets
// and child relationships of the polymorphic parent lookups.
//
// NATIVE opportunity_partner/org.tsv, @IsTest at 50.0-68.0. The rows of the
// OpportunityPartner and Partner views are recorded there and not compared:
// Glade does not project AccountPartner rows into those objects. Nor is the
// type of PaymentGateway.Comments, which Glade describes as STRING.
func TestOpportunityPartnerMatchesNative(t *testing.T) {
	const dir = "testdata/conformance/opportunity_partner/"
	data, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 3)
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][row[1]] = strings.ReplaceAll(row[2], `\n`, "\n")
		}
	}
	projects := newConformanceProjectCache(t)
	for _, api := range conformanceAPIVersions() {
		t.Run(api, func(t *testing.T) {
			files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
			for _, class := range []string{"L2Pr", "L2Pd", "L2Rc"} {
				files["force-app/main/default/classes/"+class+".cls"] = readSavedApexFixture(t, dir+class+".cls")
				files["force-app/main/default/classes/"+class+".cls-meta.xml"] = gapClassMeta(api)
			}
			index := projects.index(t, api, files)
			seen := 0
			for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					want, ok := native[api][result.MethodName]
					if !ok || result.Problem == nil {
						t.Errorf("%s: native row %t, problem %v", result.MethodName, ok, result.Problem)
						continue
					}
					seen++
					want = comparedPartnerLines(want)
					if got := comparedPartnerLines(strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")); got != want {
						t.Errorf("%s\ngot  %s\nwant %s", result.MethodName, got, want)
					}
				}
			}
			if seen == 0 || seen != len(native[api]) {
				t.Errorf("compared %d methods, native has %d", seen, len(native[api]))
			}
		})
	}
}

var partnerRecordID = regexp.MustCompile(`\b[a-zA-Z0-9]{15}[A-Z0-5]{3}\b`)

func comparedPartnerLines(message string) string {
	lines := slices.DeleteFunc(strings.Split(message, "\n"), func(line string) bool {
		name, _, _ := strings.Cut(line, "=")
		return strings.HasSuffix(name, ".OpportunityPartner") || strings.HasSuffix(name, ".Partner") || name == "PaymentGateway.Comments"
	})
	for i, line := range lines {
		if strings.HasPrefix(line, "childOpp=") {
			lines[i] = partnerRecordID.ReplaceAllString(line, "<id>")
		}
	}
	return strings.Join(lines, "\n")
}
