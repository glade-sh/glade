package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native rows: testdata/conformance/ext_upsert_capture/org.tsv (see RUN-FACTS.txt).
// An external-id upsert as an administrator without a grant on the key field
// throws SecurityException before API 58 and SObjectException from API 58
// before any record check in user mode. With the key
// granted and an optional field ungranted, upserts onto existing and new
// records fail alike. Rows replay through the isTest route.
func TestExtUpsertNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "ext_upsert_capture")
	type key struct{ set, api string }
	want := map[key][][2]string{}
	for _, f := range readVMCoreNativeTSV(t, dir, "org.tsv")[1:] {
		if f[0] == "invalidSelector" {
			continue
		}
		want[key{f[0], f[1]}] = append(want[key{f[0], f[1]}], [2]string{f[2], f[3]})
	}
	apis := conformanceAPIs50Through68()
	sets := []string{"keyUngranted", "keyGranted"}
	if len(want) != len(sets)*len(apis) {
		t.Fatalf("expected %d set/api groups, got %d", len(sets)*len(apis), len(want))
	}
	for _, set := range sets {
		for _, api := range apis {
			rows := want[key{set, api}]
			seen := make(map[string]bool, len(rows))
			for _, row := range rows {
				if seen[row[0]] {
					t.Fatalf("%s/%s: duplicate native case %s", set, api, row[0])
				}
				seen[row[0]] = true
			}
			if len(seen) != 48 {
				t.Fatalf("%s/%s: expected 48 native cases, got %d", set, api, len(seen))
			}
		}
	}
	for k, rows := range want {
		k, rows := k, rows
		runConformanceSubtestParallel(t, k.set+"/"+k.api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			err := filepath.Walk(project, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return err
				}
				rel, _ := filepath.Rel(project, path)
				if strings.HasSuffix(rel, ".apex") || strings.HasSuffix(rel, "scratch-def.json") {
					return nil
				}
				if strings.Contains(rel, "permissionsets") && k.set == "keyUngranted" {
					return nil
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(data), "67.0", k.api))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if k.set == "keyGranted" {
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [ExtKey]\n")
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"ExtProbeTest"}, SelectedMethod: "extProbe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one observation: %+v", run.Summary())
			}
			_, observed, _ := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "OBSERVED_EXT\n")
			got := map[string]string{}
			for _, line := range strings.Split(observed, "\n") {
				name, value, ok := strings.Cut(line, "=")
				if ok {
					got[name] = value
				}
			}
			for _, row := range rows {
				if g, ok := got[row[0]]; !ok {
					t.Errorf("%s: Glade produced no observation", row[0])
				} else if g != row[1] {
					t.Errorf("%s:\n native: %s\n Glade:  %s", row[0], row[1], g)
				}
			}
		})
	}
}

// The ungranted Text__c selector fails field access in a saved helper on
// both entry routes, even though it resolves to a non-indexed field.
func TestExtUpsertInvalidSelectorNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "ext_upsert_capture")
	type key struct{ api, route string }
	want := make(map[key]string)
	for _, row := range readVMCoreNativeTSV(t, dir, "org.tsv")[1:] {
		if row[0] == "invalidSelector" {
			want[key{row[1], row[2]}] = row[3]
		}
	}
	for _, api := range []string{"50.0", "57.0", "58.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			project := loadShareMdtProject(t, dir, api)
			for _, route := range []string{"anonymous", "istest"} {
				t.Run(route, func(t *testing.T) {
					expected, ok := want[key{api, route}]
					if !ok {
						t.Fatal("missing native invalidSelector observation")
					}
					var got string
					if route == "anonymous" {
						got = project.runAnonymous(t, filepath.Join(dir, "a_invalid_selector.apex"))
					} else {
						run := Run(project.index, Options{SelectedClasses: []string{"ExtProbeTest"}, SelectedMethod: "invalidSelector", NoDiskCache: true, Parallelism: 1})
						if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
							t.Fatalf("expected one observation: %+v", run.Summary())
						}
						message := run.Suites[0].Cases[0].Problem.Message
						var found bool
						_, got, found = strings.Cut(message, "OUT:")
						if !found {
							t.Fatalf("missing OUT in %q", message)
						}
					}
					if got != expected {
						t.Errorf("native <%s>, Glade <%s>", expected, got)
					}
				})
			}
		})
	}
}
