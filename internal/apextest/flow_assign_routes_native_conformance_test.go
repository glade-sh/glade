package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Record-triggered flow routing (org capture flow_assign_routes, API 62.0 and
// 67.0, anonymous and isTest): assignments ahead of a routed Decision, in
// sequence, inside a loop and after branches merge back all apply together
// with the chosen outcome; a Decision reads values an earlier Assignment set;
// after-save flows read stored and cross-object formula fields; custom error
// text finishes its formula merge fields.
func TestFlowAssignRoutesNativeConformance(t *testing.T) {
	runInnerTypeNativeConformanceWithComparison(t, "flow_assign_routes", "FasgProbeTest", nil, "62.0", "67.0")
}

// The saved Apex test at APIs 67 and 68 deploys the same field permissions
// as the flow routing capture, but leaves the permission set unassigned.
// The Contact list insert fails before sample returns to the debug call.
func TestContactListInsertWithoutAssignedFieldGrant(t *testing.T) {
	const message = "Operation failed due to fields being inaccessible on Sobject Contact, check errors on Exception or Result!"
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := copyNativeBehaviorProject(t, filepath.Join("testdata", "conformance", "flow_assign_routes", "project"), api)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			path := filepath.Join(root, "force-app/main/default/classes/ContactInsertTest.cls")
			writeFile(t, path, `@IsTest private class ContactInsertTest {
                @IsTest static void probe() {
                    System.debug('OBS|' + FasgProbe.sample());
                }
            }`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			var debugCount int
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"ContactInsertTest"}, SelectedMethod: "probe",
				NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { debugCount += len(lines) },
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test method, got %+v", run.Summary())
			}
			row := run.Suites[0].Cases[0]
			if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != "System.DmlException" || row.Problem.ResultMessage() != message || debugCount != 0 {
				t.Fatalf("status=%s problem=%+v debug count=%d", row.Status, row.Problem, debugCount)
			}
			// The DML exception retains the trailing space omitted by the test report.
			if row.Problem.Message != message+" " {
				t.Fatalf("raw DML message = %q", row.Problem.Message)
			}
		})
	}
}
