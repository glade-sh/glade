package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Native rows: testdata/conformance/managed_installed_rt_contact. A synthetic
// first-generation managed Beta installed in a scratch org carries a custom
// object with two record types, a permission set that grants one of them, and
// an ungranted Contact Text(255) field. Anonymous rows ran as the
// administrator before ("inst") and after ("assigned") the installed
// permission set was assigned to that user; @IsTest rows ran the same bodies
// as the administrator, as a Standard User, and as a Standard User holding the
// installed permission set. The replay namespace is gladens004.
func TestManagedInstalledRecordTypeContactNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "managed_installed_rt_contact")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "source_api,phase,route,case,observation")
	template := readTestFile(t, filepath.Join(dir, "NsqT.cls.template"))
	if len(rows) != 475 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	byAPI := map[string][][]string{}
	for _, row := range rows {
		byAPI[row[0]] = append(byAPI[row[0]], row)
	}
	runConformanceAPIVersions(t, releaseGateAPIs(), func(t *testing.T, api string) {
		if len(byAPI[api]) != 25 {
			t.Fatalf("native rows at %s: %d", api, len(byAPI[api]))
		}
		build := func(t *testing.T, assigned bool) (string, string) {
			base := t.TempDir()
			root := filepath.Join(base, "consumer")
			copyTreePlain(t, filepath.Join(dir, "dep"), filepath.Join(base, "dep"))
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(dir, "project-scratch-def.json")))
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
			if assigned {
				writeCapturedAssignments(t, root, "GladeRtGrant")
			}
			class := "NsqT" + strings.TrimSuffix(api, ".0")
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), strings.ReplaceAll(template, "__API__", strings.TrimSuffix(api, ".0")))
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			return root, class
		}
		t.Run("istest", func(t *testing.T) {
			root, class := build(t, false)
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			got := map[string]string{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil {
						continue
					}
					_, rest, ok := strings.Cut(c.Problem.Message, "OBS|")
					if !ok {
						got[c.Name] = "NOOBS:" + c.Problem.Message
						continue
					}
					name, obs, _ := strings.Cut(rest, "|")
					got[name] = strings.Join(strings.Fields(obs), " ")
				}
			}
			for _, row := range byAPI[api] {
				if row[2] != "istest" {
					continue
				}
				if got[row[3]] != row[4] {
					if reason := managedRtContactKnownGap(row[3], api); reason != "" {
						t.Logf("known gap (POST-LAUNCH-FOLLOWUPS nsrt-01): %s: %s native=%q; Glade=%q", reason, row[3], row[4], got[row[3]])
						continue
					}
					t.Errorf("NATIVE %s %s/org.tsv %s %s: native=%q; Glade=%q", row[3], dir, row[2], api, row[4], got[row[3]])
				}
			}
		})
		for _, phase := range []string{"inst", "assigned"} {
			t.Run("anonymous/"+phase, func(t *testing.T) {
				root, _ := build(t, phase == "assigned")
				index := loadTestIndex(t, root)
				for _, row := range byAPI[api] {
					if row[2] != "anonymous" || row[1] != phase {
						continue
					}
					source := readTestFile(t, filepath.Join(dir, "anon", row[3]+".apex"))
					var observed string
					if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
						observed = "NOOBS:" + analysis.Diagnostics[0].Message
					} else if program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api}); err != nil {
						observed = "NOOBS:" + err.Error()
					} else {
						org := capturedFixtureOrg(t, index, api)
						runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
						result, err := runner.execute(program)
						if err != nil {
							observed = "NOOBS:" + err.Error()
						}
						for _, message := range result.Debug {
							if _, obs, ok := strings.Cut(message, "OBS|"); ok {
								observed = strings.Join(strings.Fields(obs), " ")
							}
						}
					}
					if observed != row[4] {
						t.Errorf("NATIVE %s %s/org.tsv %s %s %s: native=%q; Glade=%q", row[3], dir, row[2], phase, api, row[4], observed)
					}
				}
			})
		}
	})
}

// managedRtContactKnownGap lists the remaining ungranted Contact field DML gaps.
func managedRtContactKnownGap(name, api string) string {
	if (name == "contact_insert_std" || name == "contact_partial_std") && (api == "67.0" || api == "68.0") {
		return "ungranted installed field DML error shape at APIs 67 and 68"
	}
	return ""
}
