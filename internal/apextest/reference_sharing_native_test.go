package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE changed_references/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestChangedLookupSharing(t *testing.T) {
	replayGrantChecks(t, "changed_references", "owner_rules_more", "ChangedReferences", 4)
}

// NATIVE junction_references/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestJunctionLookupSharing(t *testing.T) {
	replayGrantChecks(t, "junction_references", "owner_rules_more", "JunctionReferences", 4)
}

func replayGrantChecks(t *testing.T, family, base, class string, methods int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	source, err := os.ReadFile(filepath.Join(dir, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	type capture struct{ api, run string }
	rows := map[capture]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		key := capture{row["api"], row["run"]}
		if rows[key] != nil || row["id"] != class || row["class_api"] != key.api || row["route"] != "istest" || row["compiled"] != "true" || row["success"] != "Failed" || row["residue"] != "n/a" {
			t.Fatalf("invalid capture %v", key)
		}
		rows[key] = map[string]string{}
		for _, outcome := range strings.Split(row["outcome"], "; ") {
			method, message, ok := strings.Cut(outcome, "=Fail System.AssertException: ")
			if !ok || method == "" || message == "" || rows[key][method] != "" {
				t.Fatalf("invalid method for %v: %s", key, outcome)
			}
			rows[key][method] = message
		}
		if len(rows[key]) != methods {
			t.Fatalf("%v captured %d methods", key, len(rows[key]))
		}
	}
	if len(rows) != 8 {
		t.Fatalf("got %d runs", len(rows))
	}
	type observation struct{ api, run, method string }
	gaps := map[observation]string{}
	path := filepath.Join(dir, "gaps.tsv")
	if _, err := os.Stat(path); err == nil {
		for _, gap := range readNativeTSV(t, path) {
			for _, api := range strings.Split(gap["api"], ",") {
				for _, run := range strings.Split(gap["run"], ",") {
					for _, method := range strings.Split(gap["method"], ",") {
						k := observation{api, run, method}
						want := rows[capture{api, run}][method]
						if want == "" || gap["glade"] == "" || gap["glade"] == want || gaps[k] != "" {
							t.Fatalf("invalid gap %v", k)
						}
						gaps[k] = gap["glade"]
					}
				}
			}
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		project := sharingProbeProject(t, filepath.Join("testdata", "conformance", base), api)
		if family == "junction_references" {
			copyTreePlain(t, filepath.Join(dir, "force-app"), filepath.Join(project, "force-app"))
		}
		if base == "sharing_grants" {
			if err := os.RemoveAll(filepath.Join(project, "force-app", "main", "default", "sharingRules")); err != nil {
				t.Fatal(err)
			}
		}
		if family == "sharing_set_paths" || family == "portal_role_links" {
			stageSharingDefaults(t, project, family)
		}
		path := filepath.Join(project, "force-app", "main", "default", "classes", class+".cls")
		writeFile(t, path, string(source))
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		index := loadTestIndex(t, project)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				report := Run(index, Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{class}})
				seen := map[string]bool{}
				matched := 0
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.ClassName != class || seen[c.MethodName] || c.Problem == nil || c.Problem.Type != "System.AssertException" {
							t.Fatalf("unexpected result for %s: %+v", c.MethodName, c.Problem)
						}
						seen[c.MethodName] = true
						for _, run := range []string{"one", "two"} {
							want := rows[capture{api, run}][c.MethodName]
							gap := gaps[observation{api, run, c.MethodName}]
							if want != "" && c.Problem.Message == want {
								matched++
								if gap != "" {
									t.Errorf("%s run %s matches now, remove its gap", c.MethodName, run)
								}
							} else if gap == "" || c.Problem.Message != gap {
								t.Errorf("%s run %s got %q, want %q", c.MethodName, run, c.Problem.Message, want)
							}
						}
					}
				}
				if len(seen) != methods {
					t.Fatalf("ran %d of %d methods", len(seen), methods)
				}
				t.Logf("%d/%d native observations match", matched, methods*2)
			})
		}
	}
}

// NATIVE transfer_rights/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestOwnerOnlyTransfers(t *testing.T) {
	replayGrantChecks(t, "transfer_rights", "owner_rules_more", "TransferRights", 7)
}

// NATIVE sharing_set_paths/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestSharingSetPaths(t *testing.T) {
	replayGrantChecks(t, "sharing_set_paths", "sharing_grants", "SharedPaths", 2)
}

func stageSharingDefaults(t *testing.T, project, family string) {
	t.Helper()
	base := filepath.Join("force-app", "main", "default")
	for _, object := range []string{"Account", "Contact", "Case", "Opportunity"} {
		if err := os.RemoveAll(filepath.Join(project, base, "objects", object)); err != nil {
			t.Fatal(err)
		}
	}
	overlay := filepath.Join("testdata", "conformance", "sharing_set_paths")
	if family == "sharing_set_paths" {
		copyTreePlain(t, filepath.Join(overlay, "force-app"), filepath.Join(project, "force-app"))
	} else {
		copyTreePlain(t, filepath.Join(overlay, base, "roles"), filepath.Join(project, base, "roles"))
	}
	config := filepath.Join("config", "project-scratch-def.json")
	copyTreePlain(t, filepath.Join("testdata", "conformance", "owner_rules_more", "project", config), filepath.Join(project, config))
}

// NATIVE portal_role_groups/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestPortalRoleGroups(t *testing.T) {
	replayGrantChecks(t, "portal_role_groups", "sharing_grants", "PortalGrants", 6)
}

// NATIVE portal_role_links/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestPortalRoleLinks(t *testing.T) {
	replayGrantChecks(t, "portal_role_links", "sharing_grants", "RoleLinks", 2)
}

// NATIVE activity_group_members/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestActivityGroupMembers(t *testing.T) {
	replayGrantChecks(t, "activity_group_members", "activity_group_members", "GroupActivity", 7)
}

// NATIVE community_home_lookup/org.tsv:2-9 istest 50.0,62.0,67.0,68.0.
func TestCommunityHomeLookup(t *testing.T) {
	replayGrantChecks(t, "community_home_lookup", "community_home_lookup", "HomeReference", 2)
}
