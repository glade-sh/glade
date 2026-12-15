package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

const r6AssignmentCapture = "../dml/testdata/r6flow_assignment_active"

// Replay both native requests from ../dml/testdata/r6flow_assignment_active.
// A compile rejection covers the entire request, including its three cases.
func TestPermissionAssignmentActiveNativeRoutes(t *testing.T) {
	rows := readScopeRunnerTSV(t, filepath.Join(r6AssignmentCapture, "org.tsv"), []string{"api", "route", "case", "IsActive", "IsRevoked"})
	if len(rows) != 19*2*3 {
		t.Fatalf("expected six cases per API, got %d rows", len(rows))
	}
	want := map[[3]string]string{}
	for _, row := range rows {
		key := [3]string{row[0], row[1], row[2]}
		if _, exists := want[key]; exists {
			t.Fatalf("duplicate row %v", key)
		}
		if row[3] == "true" || row[3] == "false" {
			want[key] = row[3] + "|" + row[4]
		} else if row[3] == row[4] {
			want[key] = row[3]
		} else {
			t.Fatalf("invalid native flags: %v", row)
		}
	}
	faults := r6AssignmentNativeFaults(t)
	source := readFixtureFile(t, filepath.Join(r6AssignmentCapture, "anonymous.apex"))
	for n := 50; n <= 68; n++ {
		api := fmt.Sprintf("%d.0", n)
		t.Run(api, func(t *testing.T) {
			root := r6AssignmentProject(t, api)
			index := loadTestIndex(t, root)
			for _, route := range []string{"anonymous", "isTest"} {
				t.Run(route, func(t *testing.T) {
					got := map[string]string{}
					outcome := "DEPLOY_ERROR"
					var analysis sema.Result
					if route == "anonymous" {
						outcome = "COMPILE_ERROR"
						analysis = sema.AnalyzeAnonymous(index, source, api)
					} else {
						analysis = sema.Analyze(index)
					}
					if messages := faults[[2]string{api, route}]; len(messages) > 0 {
						requireR6AssignmentNativeFaults(t, analysis, messages, route)
						for _, mode := range []string{"future", "past", "revoked"} {
							got[mode] = outcome
						}
					} else if analysis.HasErrors() {
						t.Fatalf("unexpected compile diagnostics: %v", analysis.Diagnostics)
					} else if route == "anonymous" {
						program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						org := orgFromIndex(index)
						org.APIVersion = api
						runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
						result, err := runner.execute(program)
						if err != nil {
							t.Fatal(err)
						}
						for _, line := range result.Debug {
							if marker, ok := strings.CutPrefix(line, "R6ACTIVE|"); ok {
								mode, value, _ := strings.Cut(marker, "|")
								if _, exists := got[mode]; exists {
									t.Fatalf("duplicate %s marker", mode)
								}
								got[mode] = value
							}
						}
					} else {
						report := Run(index, Options{SelectedClasses: []string{"R6ActiveTest"}, Parallelism: 1, NoDiskCache: true})
						if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 3 {
							t.Fatalf("missing method results: %v", report.Summary())
						}
						for _, c := range report.Suites[0].Cases {
							if c.Problem == nil || c.Problem.Type != "System.AssertException" {
								t.Fatalf("%s: %+v", c.MethodName, c.Problem)
							}
							_, marker, ok := strings.Cut(c.Problem.ResultMessage(), "R6ACTIVE|"+c.MethodName+"|")
							if !ok {
								t.Fatalf("%s: %s", c.MethodName, c.Problem.ResultMessage())
							}
							got[c.MethodName] = marker
						}
					}
					for _, mode := range []string{"future", "past", "revoked"} {
						native, ok := want[[3]string{api, route, mode}]
						if !ok || got[mode] != native {
							t.Errorf("%s got %q, native %q", mode, got[mode], native)
						}
					}
				})
			}
		})
	}
}

func r6AssignmentProject(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf("{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":%q}", api))
	const pkg = "force-app/main/default"
	for _, path := range []string{"customPermissions/R6_Bypass.customPermission-meta.xml", "permissionsets/R6_Bypass.permissionset-meta.xml"} {
		writeFile(t, filepath.Join(root, pkg, path), readFixtureFile(t, filepath.Join("testdata/conformance/r6flow_expiry/api62", pkg, path)))
	}
	class := filepath.Join(root, pkg, "classes/R6ActiveTest.cls")
	writeFile(t, class, readFixtureFile(t, filepath.Join(r6AssignmentCapture, "test.cls")))
	writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	return root
}

func r6AssignmentNativeFaults(t *testing.T) map[[2]string][]string {
	t.Helper()
	faults := map[[2]string][]string{}
	for _, line := range strings.Split(readFixtureFile(t, filepath.Join(r6AssignmentCapture, "RUN-FACTS.txt")), "\n") {
		v := strings.Split(line, "\t")
		if len(v) == 5 && v[2] == "*" && (v[3] == "DEPLOY_ERROR" || v[3] == "COMPILE_ERROR") {
			key := [2]string{v[0], v[1]}
			var message string
			if err := json.Unmarshal([]byte(v[4]), &message); err != nil {
				t.Fatalf("invalid native diagnostic for %v: %v", key, err)
			}
			faults[key] = append(faults[key], message)
		}
	}
	return faults
}

func requireR6AssignmentNativeFaults(t *testing.T, analysis sema.Result, messages []string, route string) {
	t.Helper()
	captured := make([]string, 0, len(messages))
	for _, d := range analysis.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		captured = append(captured, d.NativeMessage)
		if route == "anonymous" {
			break
		} // Execute Anonymous reports the first compiler error.
	}
	slices.Sort(captured)
	messages = slices.Clone(messages)
	slices.Sort(messages)
	if !slices.Equal(captured, messages) {
		t.Fatalf("local compile diagnostics %q, native %q", captured, messages)
	}
}

// The revoked projection is captured in r6flow_assignment_active/org.tsv.
// Clearing revocation on that queried record must restore the original grant.
func TestPermissionAssignmentClearRevocation(t *testing.T) {
	const api = "62.0"
	index := loadTestIndex(t, "testdata/conformance/r6flow_expiry/api62")
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
	program, err := vm.CompileAnonymousWithOptions(`
PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name='R6_Bypass' LIMIT 1];
for (PermissionSetAssignment old : [SELECT Id FROM PermissionSetAssignment WHERE AssigneeId=:UserInfo.getUserId() AND PermissionSetId=:ps.Id]) delete old;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=ps.Id);
insert a;
update new PermissionSetAssignment(Id=a.Id, IsRevoked=true);
a = [SELECT Id, isactive FROM PermissionSetAssignment WHERE Id=:a.Id AND IsActive=false ALL ROWS];
System.assertEquals(false, a.IsActive);
System.assertEquals(false, FeatureManagement.checkPermission('R6_Bypass'));
a.IsRevoked=false;
update a;
a = [SELECT Id, IsActive FROM PermissionSetAssignment WHERE Id=:a.Id AND IsActive=true ALL ROWS];
System.assertEquals(true, a.IsActive);
System.assertEquals(true, FeatureManagement.checkPermission('R6_Bypass'));
`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runner.execute(program); err != nil {
		t.Fatal(err)
	}
}
