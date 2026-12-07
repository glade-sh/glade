package vm

import (
	"errors"
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// Grid int6 chunk 00, remaining-a3c6ebb1379e1ec187f873bb, APIs 50–68.
func TestLeadPartialApprovalLockPreferenceNativeConformance(t *testing.T) {
	const source = `
Lead lead = new Lead(LastName='Approver', Company='Example', Status='Open - Not Contacted');
insert lead;
Approval.lock(lead, false);
`
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			err := executeDefaultDeveloperGridProbe(t, version, source)
			var fault *RuntimeError
			if !errors.As(err, &fault) || fault.Type != "System.UnexpectedException" ||
				fault.Message != approvalLockPreferenceDisabledMessage {
				t.Fatalf("partial Lead lock returned %v", err)
			}
		})
	}
}

// Native observations are recorded in testdata/approval_lock_missing_row/org.tsv.
func TestScalarApprovalLockMissingRowNativeConformance(t *testing.T) {
	cases := []struct {
		name    string
		source  string
		fault   string
		message string
	}{
		{"missing Account", `
Account record = new Account(Id='001000000000001');
System.assertEquals(0, [SELECT count() FROM Account WHERE Id = :record.Id]);
Approval.lock(record);
`, "System.UnexpectedException", approvalLockPreferenceDisabledMessage},
		{"missing Contact", `
Contact record = new Contact(Id='003000000000001');
System.assertEquals(0, [SELECT count() FROM Contact WHERE Id = :record.Id]);
Approval.lock(record, false);
`, "System.UnexpectedException", approvalLockPreferenceDisabledMessage},
		{"missing Lead", `
Lead record = new Lead(Id='00Q000000000001');
System.assertEquals(0, [SELECT count() FROM Lead WHERE Id = :record.Id]);
Approval.lock(record, false);
`, "System.UnexpectedException", approvalLockPreferenceDisabledMessage},
		{"stored Account", `
Account record = new Account(Name='Approval preference probe');
insert record;
Approval.lock(record);
`, "System.UnexpectedException", approvalLockPreferenceDisabledMessage},
		{"Account without an ID", "Approval.lock(new Account());", "System.StringException", "Invalid id at index 0: null"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("istest", func(t *testing.T) {
				assertApprovalLockFault(t, executeDefaultDeveloperGridProbe(t, "61.0", tc.source), tc.fault, tc.message)
			})
			t.Run("anonymous", func(t *testing.T) {
				program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: "61.0"})
				if err != nil {
					t.Fatal(err)
				}
				machine := newFinanceOrderProbeVM("61.0")
				machine.Org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
				_, err = machine.Execute(program)
				assertApprovalLockFault(t, err, tc.fault, tc.message)
			})
		})
	}
	t.Run("enabled preference/anonymous", func(t *testing.T) {
		const source = `
Account record = new Account(Name='Approval preference probe');
insert record;
System.assert(Approval.lock(record).isSuccess());
`
		program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "61.0"})
		if err != nil {
			t.Fatal(err)
		}
		machine := newFinanceOrderProbeVM("61.0")
		machine.Org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "ApexApprovalLockUnlock"}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	})
}

func assertApprovalLockFault(t *testing.T, err error, wantType, wantMessage string) {
	t.Helper()
	var fault *RuntimeError
	if !errors.As(err, &fault) || fault.Type != wantType || fault.Message != wantMessage {
		t.Fatalf("Approval.lock returned %v, want %s: %s", err, wantType, wantMessage)
	}
}

// Grid int6 chunk 03, fixture-435eb124efe93826159b and
// fixture-f9fc31620e9e8f201ffc. PrivacyRTBFRequest enters the map at API 59.
func TestPrivacyRequestGlobalDescribeNativeConformance(t *testing.T) {
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			source := fmt.Sprintf(`
Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
System.assertEquals(%t, objects.containsKey('PrivacyRTBFRequest'));
System.assertEquals(%t, objects.get('PrivacyRTBFRequest') != null);
`, api >= 59, api >= 59)
			if err := executeDefaultDeveloperGridProbe(t, version, source); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Grid int6 chunk 09, fixture-6923e22b70d2ef1808a6, APIs 59–68.
func TestPrivacyRequestFieldMapNativeConformance(t *testing.T) {
	const source = `
Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get('PrivacyRTBFRequest').getDescribe().fields.getMap();
System.assertEquals(true, fields.containsKey('PolicyNameId'));
System.assertEquals(false, fields.containsKey('RecordTypeId'));
`
	for api := 59; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			if err := executeDefaultDeveloperGridProbe(t, version, source); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func executeDefaultDeveloperGridProbe(t *testing.T, version, source string) error {
	t.Helper()
	options := CompileOptions{APIVersion: version}
	program, err := CompileAnonymousWithOptions(source, options)
	if err != nil {
		t.Fatal(err)
	}
	caller, err := CompileAnonymousWithOptions("DeveloperGridProbe.run();", options)
	if err != nil {
		t.Fatal(err)
	}
	machine := newFinanceOrderProbeVM(version)
	machine.Org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	machine.EnableTestContext()
	if err := machine.RegisterClass(Class{
		Name: "DeveloperGridProbe", APIVersion: version,
		Methods: map[string]Method{"run": {
			Name: "DeveloperGridProbe.run", ClassName: "DeveloperGridProbe", ReturnType: "void",
			IsStatic: true, APIVersion: version, Program: program,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	_, err = machine.Execute(caller)
	return err
}
