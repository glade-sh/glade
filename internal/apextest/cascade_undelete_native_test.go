package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCascadeUndeleteMatchesNative deletes and undeletes masters and details
// in different orders and lists the active and deleted rows after each step:
// custom master-detail chains and junctions, contact roles, partner pairs and
// work orders with their lines, plans and steps.
//
// NATIVE cascade_undelete/org.tsv, @IsTest at 50.0, 62.0 and 68.0.
func TestCascadeUndeleteMatchesNative(t *testing.T) {
	const dir = "testdata/conformance/cascade_undelete"
	data, err := os.ReadFile(dir + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 4)
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][row[2]] = strings.ReplaceAll(row[3], `\n`, "\n")
		}
	}
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer","features":["FieldService:1"]}`}
			for _, class := range []string{"L2Casc", "L2Cusc"} {
				files["force-app/main/default/classes/"+class+".cls"] = readSavedApexFixture(t, dir+"/"+class+".cls")
				files["force-app/main/default/classes/"+class+".cls-meta.xml"] = gapClassMeta(api)
			}
			err := filepath.WalkDir(dir+"/force-app", func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				source, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(dir, path)
				files[filepath.ToSlash(name)] = string(source)
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			seen := 0
			for _, suite := range Run(cache.index(t, api, files), Options{NoDiskCache: true, Parallelism: 4}).Suites {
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
			if seen != len(native[api]) {
				t.Errorf("compared %d methods, native has %d", seen, len(native[api]))
			}
		})
	}
}
