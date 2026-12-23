package apextest

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE a child query in a child query runs from API 61, but not through a query locator or in a for loop over a query
// internal/apextest/testdata/conformance/soql_child_depth_routes/org.tsv anonymous and istest 50.0, 60.0-62.0, 67.0 and 68.0
func TestSOQLChildDepthRoutesNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_child_depth_routes"
	source := map[string]string{}
	text := func(encoded string) (out string) {
		if err := json.Unmarshal([]byte(encoded), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	lines := func(name string) []string {
		return strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join(fixture, name))), "\n")[1:]
	}
	for _, line := range lines("cases.tsv") {
		name, code, _ := strings.Cut(line, "\t")
		source[name] = text(code)
	}
	className := regexp.MustCompile(`(?i)class (\w+)`)
	indexes := map[string]typesys.Index{}
	for _, line := range lines("org.tsv") {
		row := strings.Split(line, "\t")
		name, api, route, native := row[0], row[1], row[2], text(row[3])
		code := source[name]
		if route == "anonymous" {
			if _, loaded := indexes[api]; !loaded {
				indexes[api] = loadTestIndex(t, emptyProjectAtAPI(t, api))
			}
		}
		runConformanceSubtestParallel(t, name+"/"+api, func(t *testing.T) {
			got := ""
			if route == "anonymous" {
				got = accessModeOutcome(t, indexes[api], code, api)
				// AccessLevel.SYSTEM_MODE in anonymous Apex is not part of this rule.
				system := regexp.MustCompile(`Sys=[^;]*;`)
				native, got = system.ReplaceAllString(native, ""), system.ReplaceAllString(got, "")
			} else {
				class := className.FindStringSubmatch(code)[1]
				root := emptyProjectAtAPI(t, api)
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, code)
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				report := Run(loadTestIndex(t, root), Options{Parallelism: 1, NoDiskCache: true})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("result = %+v", report)
				}
				_, got, _ = strings.Cut(report.Suites[0].Cases[0].Problem.ResultMessage(), "OBS|")
			}
			if got != native {
				t.Fatalf("native = %s\n glade = %s", native, got)
			}
		})
	}
}
