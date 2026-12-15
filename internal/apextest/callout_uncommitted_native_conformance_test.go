package apextest

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/vm"
)

const pendingWorkFixture = "testdata/conformance/callout_uncommitted_work"

func pendingWorkNativeRows(t *testing.T, api, route string) map[string]string {
	t.Helper()
	root := filepath.Join(pendingWorkFixture, "native")
	facts, err := os.ReadFile(filepath.Join(root, route+"-run-facts.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var receipt string
	for _, run := range strings.Split(string(facts), "\n\n") {
		if strings.HasPrefix(run, "api="+api+"\n") {
			receipt = run + "\n"
		}
	}
	for _, fact := range []string{"api=" + api + "\n", "context=" + route + "\n", "rows=17\n", "native_complete=true\n", "deployment_success=true\n"} {
		if !strings.Contains(receipt, fact) {
			t.Fatalf("missing native fact %q", fact)
		}
	}
	if api == "62.0" || api == "67.0" {
		root := filepath.Join(pendingWorkFixture, "native", "api"+strings.TrimSuffix(api, ".0"), route)
		facts, err := os.ReadFile(filepath.Join(root, "RUN-FACTS.txt"))
		if err != nil {
			t.Fatal(err)
		}
		for _, fact := range []string{"api=" + api + "\n", "context=" + route + "\n", "rows=17\n", "native_complete=true\n", "deployment_success=true\n"} {
			if !strings.Contains(string(facts), fact) {
				t.Fatalf("missing native fact %q", fact)
			}
		}
	}
	raw, err := testutil.ReadVersionedNativeTable(filepath.Join(pendingWorkFixture, "native"), api, route, "id\tvalue", "anonymous", "istest")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		key, value, ok := strings.Cut(line, "\t")
		if !ok || rows[key] != "" {
			t.Fatalf("invalid row %q", line)
		}
		rows[key] = value
	}
	if len(rows) != 17 {
		t.Fatalf("got %d native rows", len(rows))
	}
	return rows
}

func TestCalloutUncommittedNativeRows(t *testing.T) {
	t.Run("test_boundaries", checkCalloutUncommittedBoundaryNativeRows)
	raw, err := os.ReadFile(filepath.Join(pendingWorkFixture, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 18 || lines[0] != "id\tshape\troutes\tapis" {
		t.Fatal("incomplete callout case table")
	}
	for _, api := range testutil.NativeCaptureAPIs() {
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				rows := pendingWorkNativeRows(t, api, route)
				for _, line := range lines[1:] {
					cells := strings.Split(line, "\t")
					if len(cells) != 4 || cells[1] == "" || cells[2] != "anonymous,istest" || cells[3] != "62.0,67.0" || rows[cells[0]] == "" {
						t.Fatalf("invalid or unobserved case %q", line)
					}
					delete(rows, cells[0])
				}
				if len(rows) != 0 {
					t.Fatal("native capture contains an unknown case")
				}
			})
		}
	}
}

func pendingWorkProject(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	sourceRoot := filepath.Join(pendingWorkFixture, "project")
	if err := filepath.WalkDir(sourceRoot, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() && (entry.Name() == ".sf" || entry.Name() == ".sfdx") {
			return fs.SkipDir
		}
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(sourceRoot, path)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(raw), "67.0", api))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestCalloutUncommittedNativeConformance(t *testing.T) {
	t.Run("rollback_source_versions", checkRollbackSourceVersions)
	t.Run("test_boundaries", checkCalloutUncommittedBoundaryNativeConformance)
	for _, api := range testutil.NativeCaptureAPIs() {
		t.Run(api, func(t *testing.T) {
			root := pendingWorkProject(t, api)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native project accepted; diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			t.Run("anonymous", func(t *testing.T) {
				wantRows := pendingWorkNativeRows(t, api, "anonymous")
				// The qualified invocation twins the captured lexical UW10 route.
				wantRows["UW10Qualified"] = wantRows["UW10"]
				for id, want := range wantRows {
					t.Run(id, func(t *testing.T) {
						switch id {
						case "UW02", "UW07", "UW12":
							t.Logf("Native hosted endpoint rejection retained as a transport boundary observation: %s", want)
							return
						case "UW03", "UW04":
							t.Logf("Native test-only entry rejection retained outside callout transaction conformance: %s", want)
							return
						}
						invocation := "PendingWorkProbe.observe('" + id + "')"
						if id == "UW10Qualified" {
							invocation = "PendingWorkProbe.qualifiedFuture()"
						}
						program, err := vm.CompileAnonymousWithOptions("System.debug('OBSERVED|"+id+"|'+"+invocation+");", vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						result, err := runner.newMachine().Execute(program)
						if strings.HasPrefix(want, "uncaught|") {
							var fault *vm.RuntimeError
							if !errors.As(err, &fault) || "uncaught|"+fault.Type+"|"+fault.ExceptionMessage() != want {
								t.Errorf("native %q; Glade error %v", want, err)
							}
							return
						}
						if err != nil {
							t.Fatal(err)
						}
						got := ""
						for _, line := range result.Debug {
							if _, value, ok := strings.Cut(line, "OBSERVED|"+id+"|"); ok {
								got = value
							}
						}
						if got != want {
							t.Errorf("native %q; Glade %q", want, got)
						}
					})
				}
			})
			t.Run("project_istest", func(t *testing.T) {
				want := pendingWorkNativeRows(t, api, "istest")
				want["UW10Qualified"] = want["UW10"]
				run := Run(index, Options{SelectedClasses: []string{"PendingWorkObservationTest"}, NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != len(want) {
					t.Fatalf("unexpected project selection: %+v excluded=%+v", run.Summary(), run.ExcludedClasses)
				}
				seen := map[string]bool{}
				for _, suite := range run.Suites {
					for _, row := range suite.Cases {
						if row.Problem == nil {
							t.Errorf("%s: missing observation", row.Name)
							continue
						}
						_, payload, ok := strings.Cut(row.Problem.Message, "OBSERVED|")
						if !ok {
							t.Errorf("%s: %s", row.Name, row.Problem.Message)
							continue
						}
						id, value, ok := strings.Cut(payload, "|")
						if !ok || want[id] == "" || seen[id] {
							t.Fatalf("invalid project observation %q", payload)
						}
						seen[id] = true
						t.Run(id, func(t *testing.T) {
							if value != want[id] {
								t.Errorf("native %q; Glade %q", want[id], value)
							}
						})
					}
				}
				if len(seen) != len(want) {
					t.Errorf("observed %d/%d project rows", len(seen), len(want))
				}
			})
		})
	}
}

// TestCalloutUncommittedFutureNativeConformance replays the saved tests from
// round-three bucket de68a8c2fa using the same Apex and metadata as capture.
// Source: an archived campaign branch at 8cd4ff168 (native
// file suffixes f415eacdf2 and b5082a7219). The lexical probe is
// remaining-67d7e3cc11f540f356c629ac and the qualified probe is
// remaining-4d182b60631d6b0c2cbb70ab.
func TestCalloutUncommittedFutureNativeConformance(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join(pendingWorkFixture, "r3-future-org.tsv"), "source_api,uw10,UW10Qualified")
	if len(rows) != 19 {
		t.Fatalf("expected 19 source APIs, got %d", len(rows))
	}
	for number, row := range rows {
		api := row[0]
		if api != fmt.Sprintf("%d.0", 50+number) {
			t.Fatalf("unexpected source API %q", api)
		}
		t.Run(api, func(t *testing.T) {
			index := loadTestIndex(t, pendingWorkProject(t, api))
			for column, method := range []string{"uw10", "UW10Qualified"} {
				t.Run(method, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{"PendingWorkObservationTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("unexpected test selection: %+v", run.Summary())
					}
					result := run.Suites[0].Cases[0]
					if result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Fatalf("missing assertion observation: %+v", result.Problem)
					}
					if want := row[column+1]; result.Problem.Message != want {
						t.Errorf("native %q; Glade %q", want, result.Problem.Message)
					}
				})
			}
		})
	}
}

func checkRollbackSourceVersions(t *testing.T) {
	t.Helper()
	dir := filepath.Join(pendingWorkFixture, "native", "rollback_controls")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "observations.tsv"), "api,helper_api,request_api,shape,route,case,observation")
	shapes := map[string]string{
		"developer":     `{"edition":"Developer"}`,
		"developer_cdc": `{"edition":"Developer","features":["ChangeDataCapture"],"settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`,
	}
	seen := map[[3]string]bool{}
	for _, row := range rows {
		if row[4] != "tooling_saved_test" {
			continue
		}
		testAPI, helperAPI, shape := row[0], row[1], row[3]
		key := [3]string{testAPI, helperAPI, shape}
		if row[2] != testAPI || shapes[shape] == "" || row[5] != "callAfterRollback" || row[6] == "" || seen[key] {
			t.Fatalf("invalid or repeated saved helper control %v", row)
		}
		seen[key] = true
		t.Run(strings.Join(key[:], "/"), func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), shapes[shape])
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, testAPI))
			for name, api := range map[string]string{"NvRollbackLegacy": helperAPI, "NvRollbackLegacyTest": testAPI} {
				body, err := os.ReadFile(filepath.Join(dir, name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, file, string(body))
				writeFile(t, file+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"NvRollbackLegacyTest"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one rollback control at %v, got %+v", key, run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || problem.Type != "System.AssertException" || problem.Message != "Assertion Failed: OBS|"+row[6] {
				t.Fatalf("native %q, Glade %+v", row[6], problem)
			}
		})
	}
	for shape := range shapes {
		for _, pair := range [][2]string{{"50.0", "50.0"}, {"50.0", "62.0"}, {"62.0", "50.0"}, {"59.0", "59.0"}, {"59.0", "62.0"}, {"60.0", "60.0"}} {
			if !seen[[3]string{pair[0], pair[1], shape}] {
				t.Fatalf("missing saved helper capture for %v in %s", pair, shape)
			}
		}
	}
	if len(seen) != 12 {
		t.Fatalf("got %d saved helper controls, want 12", len(seen))
	}
}
