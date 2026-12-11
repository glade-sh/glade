package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestR6FlowExpiryNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "r6flow_expiry")
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*6 {
		t.Fatalf("rows=%d error=%v", len(rows), err)
	}
	for _, row := range rows[1:] {
		row := row
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			root := r6ExpiryVersionedProject(t, fixture, row[0])
			if r6ExpiryDeployRejected(t, root, row[3]) {
				return
			}
			index := loadTestIndex(t, root)
			if row[1] == "isTest" {
				run := Run(index, Options{SelectedClasses: []string{"R6ExpiryTest"}, SelectedMethod: row[2], NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 1 {
					t.Fatalf("selection: %+v", run.Summary())
				}
				message := firstRunProblem(run)
				_, got, ok := strings.Cut(message, "R6|")
				// The native test result omits a trailing space in the DML diagnostic.
				if !ok || strings.TrimRight(got, " ") != row[3] {
					t.Fatalf("native=%q local=%q", row[3], message)
				}
				return
			}
			org := orgFromIndex(index)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			p.Test.PermissionSets = []string{"R6_Bypass"}
			if err := applyConfiguredTestPermissions(&org, p); err != nil {
				t.Fatal(err)
			}
			setID, ok := recordFieldID(org.Objects["PermissionSet"], "Name", "R6_Bypass")
			if !ok {
				t.Fatal("missing permission set")
			}
			state := org.Objects["PermissionSetAssignment"]
			// The conformance VM's initial clock is the documented default.
			now, err := time.Parse(time.RFC3339, config.DefaultTestClockStart)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for id, record := range state.Records {
				value := record.Fields["PermissionSetId"]
				idValue := value.ID
				if value.Kind == storage.ValueString {
					idValue = storage.ID(value.String)
				}
				if !storage.IDsEqual(idValue, setID) {
					continue
				}
				switch row[2] {
				case "future":
					record.Fields["ExpirationDate"] = storage.DateTimeValue(now.Add(48 * time.Hour).Format(time.RFC3339))
				case "past":
					record.Fields["ExpirationDate"] = storage.DateTimeValue(now.Add(-48 * time.Hour).Format(time.RFC3339))
				case "revoked":
					record.Fields["IsRevoked"] = storage.BooleanValue(true)
				}
				state.Records[id] = record
				found = true
			}
			if !found {
				t.Fatal("missing assignment")
			}
			org.Objects["PermissionSetAssignment"] = state
			program, err := vm.CompileAnonymousWithOptions("System.debug('R6='+FeatureManagement.checkPermission('R6_Bypass')+'|'+R6Probe.observe('R6Perm'));", vm.CompileOptions{APIVersion: row[0]})
			if err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range result.Debug {
				if line == "R6="+row[3] {
					return
				}
			}
			t.Fatalf("native=%s local=%v", row[3], result.Debug)
		})
	}
}

// The two original projects differ only in the class, flow and project versions.
// Build intermediate versions from the same metadata used by the native capture.
func r6ExpiryVersionedProject(t *testing.T, fixture, api string) string {
	t.Helper()
	root := t.TempDir()
	if api == "67.0" {
		copyDiskRuntimeScopeProject(t, filepath.Join(fixture, "api67"), root)
		return root
	}
	copyDiskRuntimeScopeProject(t, filepath.Join(fixture, "api62"), root)
	for _, rel := range []string{
		"sfdx-project.json",
		"force-app/main/default/classes/R6Probe.cls-meta.xml",
		"force-app/main/default/classes/R6ExpiryTest.cls-meta.xml",
		"force-app/main/default/flows/R6_Permission.flow-meta.xml",
	} {
		path := filepath.Join(root, rel)
		writeFile(t, path, strings.ReplaceAll(readFixtureFile(t, path), "62.0", api))
	}
	return root
}

func r6ExpiryDeployRejected(t *testing.T, root, want string) bool {
	t.Helper()
	metadata, err := automation.LoadProject(loadProjectForTest(t, root))
	if err != nil {
		t.Fatal(err)
	}
	var rejected []string
	for _, d := range metadata.Diagnostics {
		if d.Severity == diagnostic.Error {
			component := strings.TrimSuffix(filepath.Base(d.File), ".flow-meta.xml")
			rejected = append(rejected, component+": "+d.Message)
		}
	}
	if len(rejected) == 0 {
		if strings.HasPrefix(want, "DeployError: ") {
			t.Fatalf("native=%q, Glade accepted the deployment", want)
		}
		return false
	}
	if got := "DeployError: " + strings.Join(rejected, " | "); got != want {
		t.Fatalf("native=%q Glade=%q", want, got)
	}
	return true
}

// Crossed dry-run controls recorded in r6flow_expiry/RUN-FACTS.txt.
func TestR6FlowCustomErrorMetadataVersion(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "r6flow_expiry")
	for _, tc := range []struct{ flowAPI, packageAPI, rejection string }{
		{"50.0", "67.0", ""},
		{"62.0", "50.0", "DeployError: R6_Permission: Property 'customErrors' not valid in version 50.0"},
	} {
		t.Run(tc.flowAPI+"/package"+tc.packageAPI, func(t *testing.T) {
			root := r6ExpiryVersionedProject(t, fixture, tc.flowAPI)
			manifest := filepath.Join(root, "sfdx-project.json")
			writeFile(t, manifest, strings.ReplaceAll(readFixtureFile(t, manifest), tc.flowAPI, tc.packageAPI))
			r6ExpiryDeployRejected(t, root, tc.rejection)
		})
	}
}

func TestR6FlowSavedAssignmentActiveState(t *testing.T) {
	faults := r6AssignmentNativeFaults(t)
	for i, row := range tier2NativeRows(t, filepath.Join(r6AssignmentCapture, "org.tsv")) {
		api, route, mode := row[0], row[1], row[2]
		if route != "isTest" {
			continue
		}
		t.Run(api+"/"+mode, func(t *testing.T) {
			t.Logf("NATIVE %s internal/dml/testdata/r6flow_assignment_active/org.tsv:%d %s %s", mode, i+2, route, api)
			index := loadTestIndex(t, r6AssignmentProject(t, api))
			if row[3] == "DEPLOY_ERROR" {
				messages := faults[[2]string{api, route}]
				if row[4] != "DEPLOY_ERROR" || len(messages) == 0 {
					t.Fatalf("missing native deployment diagnostics for %s", api)
				}
				requireR6AssignmentNativeFaults(t, sema.Analyze(index), messages, route)
				return
			}
			run := Run(index, Options{SelectedClasses: []string{"R6ActiveTest"}, SelectedMethod: mode, NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 1 {
				t.Fatalf("selection: %+v", run.Summary())
			}
			tc := run.Suites[0].Cases[0]
			want := "Assertion Failed: R6ACTIVE|" + mode + "|" + row[3]
			if row[3] != "SETUP" {
				want += "|" + row[4]
			}
			if tc.Status != testreport.StatusFail || tc.Problem == nil || tc.Problem.Type != "System.AssertException" || tc.Problem.Message != want {
				t.Fatalf("saved result = %s %v, want assertion %q", tc.Status, tc.Problem, want)
			}
		})
	}
}
