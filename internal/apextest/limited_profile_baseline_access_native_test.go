package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A user reads BusinessHours, Holiday, files and activities without a grant,
// nobody writes BusinessHours, and stripInaccessible names the object exactly
// when the user reads it. RUN-FACTS.txt explains the facts of a row; gaps.tsv
// lists the facts Glade does not model.
//
// NATIVE limited_profile_baseline_access internal/apextest/testdata/conformance/limited_profile_baseline_access/org.tsv:2-265 istest 50.0,62.0,67.0,68.0
// NATIVE limited_profile_baseline_access internal/apextest/testdata/conformance/limited_profile_baseline_access/org.tsv:266-273 anonymous and istest 50.0,62.0,67.0,68.0
func TestLimitedProfileBaselineAccessMatchesNative(t *testing.T) {
	base := filepath.Join("testdata", "conformance", "limited_profile_baseline_access")
	native := map[string]map[string]any{}
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	if len(rows) != 272 {
		t.Fatalf("%d native rows, want 272", len(rows))
	}
	for i, row := range rows {
		var want map[string]any
		if err := json.Unmarshal([]byte(row["observation_json"]), &want); err != nil {
			t.Fatalf("org.tsv:%d: %v", i+2, err)
		}
		native[strings.Join([]string{row["shape"], row["api"], row["class"], row["method"]}, "/")] = want
	}
	gaps := map[string]bool{}
	for _, row := range readNativeTSV(t, filepath.Join(base, "gaps.tsv")) {
		for _, shape := range strings.Fields(row["shapes"]) {
			for _, api := range strings.Fields(row["apis"]) {
				gaps[strings.Join([]string{shape, api, row["class"], row["method"], row["fact"]}, "/")] = true
			}
		}
	}
	for _, shape := range []string{"developer", "b2b"} {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			t.Run(shape+"/"+api, func(t *testing.T) {
				t.Parallel()
				compared := 0
				compare := func(class, method, message string) {
					name := strings.Join([]string{shape, api, class, method}, "/")
					want, ok := native[name]
					if !ok {
						return
					}
					payload, ok := strings.CutPrefix(message, "Assertion Failed: R2|")
					var got map[string]any
					if !ok || json.Unmarshal([]byte(payload), &got) != nil {
						t.Errorf("%s: %s", name, message)
						return
					}
					compared++
					facts := make([]string, 0, len(want))
					for fact := range want {
						facts = append(facts, fact)
					}
					for fact := range got {
						if _, ok := want[fact]; !ok {
							facts = append(facts, fact)
						}
					}
					sort.Strings(facts)
					for _, fact := range facts {
						equal := reflect.DeepEqual(got[fact], want[fact])
						switch gap := gaps[name+"/"+fact]; {
						case equal && gap:
							t.Errorf("GAPCLOSED\t%s/%s", name, fact)
						case !equal && !gap:
							t.Errorf("GAP\t%s/%s\tGlade %v\tnative %v", name, fact, got[fact], want[fact])
						}
					}
				}
				root := t.TempDir()
				if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(base, "force-app"))); err != nil {
					t.Fatal(err)
				}
				for _, class := range []string{"R2AccMin", "R2AccStd", "R2AccCus", "R2AccAdm"} {
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"), fmt.Sprintf(nullOrderMeta, api))
				}
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readFixtureFile(t, filepath.Join(base, "shapes", shape+".json")))
				index := loadTestIndex(t, root)
				for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 4}).Suites {
					for _, result := range suite.Cases {
						message := "passed"
						if result.Problem != nil {
							message = result.Problem.ResultMessage()
						}
						compare(result.ClassName, result.MethodName, message)
					}
				}
				wantRows := 33
				if shape == "developer" {
					wantRows = 35
					org := orgFromIndex(index)
					org.APIVersion = api
					program, err := vm.CompileAnonymousWithOptions(readFixtureFile(t, filepath.Join(base, "admin.apex")), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org}).execute(program)
					compare("-", "admin", anonymousAssertionMessage(t, err))
				}
				if compared != wantRows {
					t.Errorf("compared %d rows, want %d", compared, wantRows)
				}
			})
		}
	}
}
