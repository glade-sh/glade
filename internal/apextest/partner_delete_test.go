package apextest

import (
	"os"
	"strings"
	"testing"
)

// TestPartnerDeleteMatchesNative deletes and undeletes AccountPartner pairs,
// moves a contract with an order to another account and inserts work order
// lines without a work order.
//
// NATIVE partner_delete/org.tsv, @IsTest at 50.0-68.0.
func TestPartnerDeleteMatchesNative(t *testing.T) {
	const dir = "testdata/conformance/partner_delete/"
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
			index := projects.index(t, api, map[string]string{
				"config/project-scratch-def.json":                   `{"edition":"Developer"}`,
				"force-app/main/default/classes/L2Nbr.cls":          readSavedApexFixture(t, dir+"L2Nbr.cls"),
				"force-app/main/default/classes/L2Nbr.cls-meta.xml": gapClassMeta(api),
			})
			seen := 0
			for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					want, ok := native[api][result.MethodName]
					if !ok || result.Problem == nil {
						t.Errorf("%s: native row %t, problem %v", result.MethodName, ok, result.Problem)
						continue
					}
					seen++
					if got := strings.TrimPrefix(result.Problem.Message, "Assertion Failed: "); got != want {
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
