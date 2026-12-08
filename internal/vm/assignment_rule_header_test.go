package vm_test

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAssignmentRuleHeaderUnknownIDAnonymousAndIsTestAPIRoutes(t *testing.T) {
	// The native assignment_rules A05 row accepts an unknown rule ID and keeps
	// the Lead with its ordinary user owner on both entry routes and APIs.
	const source = `
Lead row = new Lead(LastName='Synthetic', Company='route-match');
Database.DMLOptions options = new Database.DMLOptions();
options.assignmentRuleHeader.assignmentRuleId = '01Q000000000001';
Database.SaveResult saved = Database.insert(row, options);
System.assertEquals(true, saved.isSuccess());
row = [SELECT OwnerId FROM Lead WHERE Id = :saved.Id];
System.assertEquals(false, String.valueOf(row.OwnerId).startsWith('00G'));
`
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := storage.NewOrgState()
				org.APIVersion = api
				storage.EnsureStandardObject(&org, "Lead")
				machine := vm.New(nil)
				machine.SetOrg(&org)
				if route == "istest" {
					machine.EnableTestContext()
					if err := machine.RegisterMethod(vm.Method{Name: "AssignmentHeaderTest.observe", ClassName: "AssignmentHeaderTest", IsStatic: true, Access: "public", Modifiers: []string{"isTest"}, APIVersion: api, Program: program}); err != nil {
						t.Fatal(err)
					}
					invoke, compileErr := vm.CompileAnonymousWithOptions("AssignmentHeaderTest.observe();", vm.CompileOptions{APIVersion: api})
					if compileErr != nil {
						t.Fatal(compileErr)
					}
					_, err = machine.ExecuteTestInClass(invoke, "AssignmentHeaderTest")
				} else {
					_, err = machine.Execute(program)
				}
				if err != nil {
					t.Fatalf("native unknown-rule insert succeeds with user ownership: %v", err)
				}
			})
		}
	}
}

func TestCaseDefaultAssignmentWithoutActiveRule(t *testing.T) {
	// A default-rule insert succeeds without firing update triggers. An
	// ordinary update still reaches the trigger and rejects the same Case.
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			options := vm.CompileOptions{APIVersion: api}
			trigger, err := vm.CompileAnonymousWithOptions(
				"for (Case row : Trigger.new) { row.addError('Update rejected'); }", options)
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(`
Case row = new Case(Subject='Reject', Origin='Web', Status='New');
Database.DMLOptions opts = new Database.DMLOptions();
opts.assignmentRuleHeader.useDefaultRule = true;
System.assert(Database.insert(row, opts).isSuccess());
Database.SaveResult result = Database.update(row, false);
System.assertEquals(false, result.isSuccess());
System.assertEquals('Update rejected', result.getErrors()[0].getMessage());
`, options)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "Case")
			machine := vm.New(nil)
			machine.SetOrg(&org)
			if err := machine.RegisterTrigger(vm.Trigger{
				Name: "RejectCaseUpdate", Object: "Case", Operation: "update",
				Timing: "before", APIVersion: api, Program: trigger,
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
