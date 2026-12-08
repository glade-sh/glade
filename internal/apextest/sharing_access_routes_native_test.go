package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Replay each complete test class with its own setup and permission metadata.
// Each Salesforce method asserts its observation so that ApexTestResult carries
// both ordinary return values and caught exception details without debug logs.
func TestSharingAccessRoutesNativeConformance(t *testing.T) {
	for _, family := range []struct {
		name    string
		methods int
	}{
		{"runas_private_query_routes", 17},
		{"child_subquery_edit_access", 12},
		{"user_mode_bulk_error_positions", 36},
	} {
		t.Run(family.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "conformance", family.name)
			read := func(name string) []string {
				t.Helper()
				raw, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				return strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
			}
			methods := map[string]bool{}
			var class string
			for _, line := range read("cases.tsv")[1:] {
				cols := strings.Split(line, "\t")
				if len(cols) != 3 || cols[1] != "istest" || methods[cols[0]] {
					t.Fatalf("invalid case %q", line)
				}
				name := strings.TrimSuffix(filepath.Base(cols[2]), ".cls")
				if class != "" && name != class {
					t.Fatalf("unexpected class %q", name)
				}
				class = name
				methods[cols[0]] = true
			}
			if len(methods) != family.methods {
				t.Fatalf("got %d cases, want %d", len(methods), family.methods)
			}
			got := map[string]map[string]string{}
			apis := []string{"62.0", "67.0"}
			if family.name == "runas_private_query_routes" {
				apis = nativeAPIs50Through68()
			}
			for _, api := range apis {
				project := loadShareMdtProject(t, dir, api)
				got[api] = project.runTestClass(t, class)
				if len(got[api]) != len(methods) {
					t.Fatalf("API %s ran %d of %d methods", api, len(got[api]), len(methods))
				}
			}
			seen := map[[3]string]bool{}
			for i, line := range read("org.tsv")[1:] {
				cols := strings.Split(line, "\t")
				if len(cols) != 7 {
					t.Fatalf("org.tsv:%d malformed", i+2)
				}
				method, api, repeat := cols[0], cols[1], cols[6]
				key := [3]string{method, api, repeat}
				if !methods[method] || got[api] == nil || cols[2] != "istest" || cols[3] != "true" || cols[4] != "Fail" || (repeat != "1" && repeat != "2") || seen[key] {
					t.Fatalf("org.tsv:%d unexpected observation", i+2)
				}
				seen[key] = true
				t.Run(method+"/"+api+"/repeat"+repeat, func(t *testing.T) {
					actual := got[api][method]
					if actual != cols[5] {
						t.Fatalf("NATIVE %s internal/apextest/testdata/conformance/%s/org.tsv:%d istest %s\nnative <%s>\nGlade  <%s>", method, family.name, i+2, api, cols[5], actual)
					}
				})
			}
			if len(seen) != 2*len(apis)*len(methods) {
				t.Fatalf("got %d observations, want %d", len(seen), 2*len(apis)*len(methods))
			}
		})
	}
}
