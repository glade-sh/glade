package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE owner_rules_more/org.tsv:2-249. Public and private defaults
// precede the owner rules. The two runs must agree, including controls.
func TestOwnerRuleAccessNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "owner_rules_more")
	type observation struct{ status, message string }
	type key struct{ api, id string }
	want := map[key]observation{}
	runs := map[key]map[string]bool{}
	for _, r := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		k := key{r["api"], r["id"]}
		run := r["run"]
		if r["route"] != "istest" || r["compiled"] != "true" || r["class_api"] != k.api || (run != "one" && run != "two") || runs[k][run] {
			t.Fatalf("invalid native row %v %s", k, run)
		}
		obs := observation{r["success"], r["outcome"]}
		if runs[k] == nil {
			runs[k] = map[string]bool{}
		} else if want[k] != obs {
			t.Fatalf("inconsistent repeated capture %v", k)
		}
		runs[k][run] = true
		want[k] = obs
	}
	gaps := map[key]string{}
	for _, r := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Split(r["api"], ",") {
			for _, id := range strings.Split(r["id"], ",") {
				k := key{api, id}
				if _, ok := want[k]; !ok || gaps[k] != "" || r["glade"] == "" {
					t.Fatalf("invalid gap %v", k)
				}
				gaps[k] = r["glade"]
			}
		}
	}
	if len(want) != 124 {
		t.Fatalf("got %d probes", len(want))
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, stage := range []struct {
			class string
			count int
		}{{"PublicAccessTest", 3}, {"PrivateAccessTest", 3}, {"RightsTest", 25}} {
			t.Run(api+"/"+stage.class, func(t *testing.T) {
				project := sharingProbeProject(t, dir, api)
				base := filepath.Join(project, "force-app", "main", "default")
				if stage.class == "PublicAccessTest" {
					for _, obj := range []string{"Case", "Lead"} {
						writeFile(t, filepath.Join(base, "objects", obj, obj+".object-meta.xml"), "<CustomObject><sharingModel>ReadWriteTransfer</sharingModel><externalSharingModel>Private</externalSharingModel></CustomObject>")
					}
					for _, obj := range []string{"Account", "Opportunity", "Contact"} {
						writeFile(t, filepath.Join(base, "objects", obj, obj+".object-meta.xml"), "<CustomObject><sharingModel>ReadWrite</sharingModel><externalSharingModel>ReadWrite</externalSharingModel></CustomObject>")
					}
				}
				if stage.class == "RightsTest" {
					if err := os.Rename(filepath.Join(project, "rules"), filepath.Join(base, "sharingRules")); err != nil {
						t.Fatal(err)
					}
				}
				index := loadTestIndex(t, project)
				for _, tier := range []string{"interpreter", "bound"} {
					t.Run(tier, func(t *testing.T) {
						defer vm.SetBoundTier(tier == "bound")()
						report := Run(index, Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{stage.class}})
						seen := map[key]bool{}
						matched := 0
						for _, suite := range report.Suites {
							for _, c := range suite.Cases {
								k := key{api, stage.class + "." + c.MethodName}
								if seen[k] || len(runs[k]) != 2 {
									t.Fatalf("unexpected or unpaired case %v", k)
								}
								seen[k] = true
								got := observation{status: string(c.Status)}
								switch c.Status {
								case testreport.StatusPass:
									got.status = "Pass"
								case testreport.StatusFail:
									got.status = "Fail"
								}
								if c.Problem != nil {
									got.message = c.Problem.Type + ": " + c.Problem.Message
								}
								if got == want[k] {
									matched += 2
									if gaps[k] != "" {
										t.Errorf("%s matches now, remove its gap", k.id)
									}
								} else if got.status != "Fail" || got.message != gaps[k] || gaps[k] == "" {
									t.Errorf("%s got %s %q, want %s %q", k.id, got.status, got.message, want[k].status, want[k].message)
								}
							}
						}
						if len(seen) != stage.count {
							t.Fatalf("ran %d/%d probes", len(seen), stage.count)
						}
						t.Logf("%d/%d native rows match", matched, 2*len(seen))
					})
				}
			})
		}
	}
}
