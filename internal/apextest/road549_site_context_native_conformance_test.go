package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSiteContextRoutesNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/road549_site_context/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 229 {
		t.Fatalf("native rows = %d, want 228", len(rows)-1)
	}
	observations := map[string]string{}
	for _, row := range rows[1:] {
		key := fmt.Sprintf("%s/%s/%s/%s", row[0], row[1], row[2], row[3])
		if _, exists := observations[key]; exists {
			t.Fatalf("duplicate observation %s", key)
		}
		observations[key] = row[4]
	}
	for _, state := range []string{"absent", "present"} {
		for _, api := range nativeAPIs50Through68() {
			t.Run(state+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				count := 0
				if state == "present" {
					count = 1
				}
				body := fmt.Sprintf("System.assertEquals(%d, [SELECT COUNT() FROM Site]);\n", count)
				if state == "present" {
					body += "Site captured = [SELECT MasterLabel, SiteType, IsActive, UrlPathPrefix FROM Site LIMIT 1];" +
						"System.assertEquals('Synthetic Site', captured.MasterLabel);" +
						"System.assertEquals('Visualforce', captured.SiteType);" +
						"System.assertEquals(false, captured.IsActive);" +
						"System.assertEquals('synthetic', captured.UrlPathPrefix);\n"
				}
				for _, method := range []string{"getPathPrefix", "getBaseUrl", "getSiteId"} {
					var expected string
					for _, route := range []string{"anonymous", "istest"} {
						key := fmt.Sprintf("%s/%s/%s/%s", state, api, route, method)
						value, ok := observations[key]
						if !ok {
							t.Fatalf("missing native observation %s", key)
						}
						if expected != "" && expected != value {
							t.Fatalf("route mismatch for %s", key)
						}
						expected = value
					}
					switch expected {
					case "VALUE|":
						body += fmt.Sprintf("System.assert(Site.%s() != null); System.assertEquals('', Site.%s());\n", method, method)
					case "NULL":
						body += fmt.Sprintf("System.assertEquals(null, Site.%s());\n", method)
					default:
						t.Fatalf("unsupported native observation %q", expected)
					}
				}
				runSiteContextRoutes(t, root, api, state, body)
			})
		}
	}
}

// NATIVE testdata/conformance/g2p_site/org.tsv:5-194, API 50.0 through 68.0.
// Probes 7 and 8 observed both synchronous routes in mixed and inactive-only
// Site configurations. Probe 9 observed the Queueable route in the latter.
func TestSiteContextWithTwoSitesNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_prompt_experience_two/synthetic"
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, state := range []string{"mixed", "inactive"} {
			t.Run(api+"/"+state, func(t *testing.T) {
				root := t.TempDir()
				meta := filepath.Join(root, "force-app/main/default")
				for _, dir := range []string{"sites", "pages"} {
					if err := os.CopyFS(filepath.Join(meta, dir), os.DirFS(filepath.Join(fixture, dir))); err != nil {
						t.Fatal(err)
					}
				}
				active := 0
				if state == "mixed" {
					active = 1
					path := filepath.Join(meta, "sites/Synthetic.site-meta.xml")
					writeFile(t, path, strings.Replace(readTestFile(t, path), "<active>false</active>", "<active>true</active>", 1))
				}
				body := fmt.Sprintf(`System.assertEquals(2, [SELECT COUNT() FROM Site]);
System.assertEquals(%d, [SELECT COUNT() FROM Site WHERE IsActive = true]);
System.assert(Site.getPathPrefix() != null);
System.assertEquals('', Site.getPathPrefix());
System.assertEquals(null, Site.getSiteId());`, active)
				runSiteContextRoutes(t, root, api, state, body)
			})
		}
	}
}

// Exercise the captured anonymous and @IsTest routes against independent
// clones of the same Sites-enabled org. The absent route clears the local
// fallback Site to replay the native org before metadata deployment.
func runSiteContextRoutes(t *testing.T, root, api, state, body string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [Sites]\n")
	const class = "SiteContextEvidenceTest"
	if state == "present" {
		const fixture = "testdata/conformance/nulls_order_prompt_experience/synthetic"
		for _, dir := range []string{"sites", "pages"} {
			if err := os.CopyFS(filepath.Join(root, "force-app/main/default", dir), os.DirFS(filepath.Join(fixture, dir))); err != nil {
				t.Fatal(err)
			}
		}
	}
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	members := ""
	sample := "System.assertEquals(true, Test.isRunningTest());" + body
	if state == "inactive" {
		// Record the Queueable result so a job that never executed cannot pass.
		members = `private class ProbeJob implements Queueable {
			public void execute(QueueableContext context) {
				String prefix = Site.getPathPrefix();
				String observed = (prefix == null ? 'NULL' : prefix == '' ? 'EMPTY' : 'NONEMPTY') +
					'|' + (Site.getSiteId() == null ? 'NULL' : 'NONNULL');
				insert new Account(Name='Site queue result', Description=observed);
			}
		}`
		sample += `Test.startTest(); System.enqueueJob(new ProbeJob()); Test.stopTest();
			Account observed = [SELECT Description FROM Account WHERE Name = 'Site queue result'];
			System.assertEquals('EMPTY|NULL', observed.Description);`
	}
	writeFile(t, path, "@IsTest private class "+class+" { "+members+" @IsTest static void sample(){"+sample+"} }")
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	index := loadTestIndex(t, root)
	anonymous := "System.assertEquals(false, Test.isRunningTest());" + body
	if analysis := sema.AnalyzeAnonymous(index, anonymous, api); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("anonymous compilation: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("test compilation: %v", analysis.Diagnostics)
	}
	org := orgFromIndex(index)
	if !org.HasFeature("Sites") {
		t.Fatal("Sites feature is not enabled")
	}
	site := org.Objects["Site"]
	if state == "absent" {
		site.SetRecords(map[storage.ID]storage.Record{})
		site.Indexes = nil
		site.RecordsShared = false
		site.IndexesShared = false
		org.Objects["Site"] = site
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	cases := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: "sample"})
	if len(cases) != 1 {
		t.Fatalf("discovered %d tests, want 1", len(cases))
	}
	methods, methodErrors := compileTestMethods(cases)
	programs, programErrors := compileTestInvokePrograms(cases)
	tc := cases[0]
	key := testCaseKey(tc)
	if methodErrors[key] != nil || programErrors[key] != nil {
		t.Fatalf("test compile: %v %v", methodErrors[key], programErrors[key])
	}
	for _, temperature := range []string{"cold", "warm"} {
		t.Run(temperature, func(t *testing.T) {
			if _, err := runner.execute(program); err != nil {
				t.Fatalf("anonymous: %v", err)
			}
			machine := runner.newMachine()
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			machine.EnableTestContext()
			machine.SetTestSeeAllData(tc.SeeAllData)
			if _, err := machine.ExecuteInClass(programs[key], tc.ClassName); err != nil {
				t.Fatalf("@IsTest: %v", err)
			}
		})
	}
}
