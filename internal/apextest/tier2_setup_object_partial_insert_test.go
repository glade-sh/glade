package apextest

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSetupObjectPartialInsertSavesAccount(t *testing.T) {
	const api = "62.0"
	const body = `
		for (String objectName : new List<String>{'ChatterExtension', 'EmailServicesFunction'}) {
			for (Integer accountIndex = 0; accountIndex < 2; accountIndex++) {
				Account account = new Account(Name = objectName + accountIndex);
				SObject setup = Schema.getGlobalDescribe().get(objectName).newSObject();
				List<SObject> rows = new List<SObject>{setup, setup};
				rows[accountIndex] = account;
				Integer rowsBefore = Limits.getDmlRows();
				Integer statementsBefore = Limits.getDmlStatements();
				List<Database.SaveResult> saves = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
				System.assertEquals(2, Limits.getDmlRows() - rowsBefore);
				System.assertEquals(1, Limits.getDmlStatements() - statementsBefore);
				System.assertEquals(2, saves.size());
				Database.SaveResult saved = saves[accountIndex];
				System.assert(saved.isSuccess(), objectName + ' blocked Account: ' + saved.getErrors());
				System.assertNotEquals(null, saved.getId());
				System.assertEquals(saved.getId(), account.Id);
				System.assertEquals(saved.getId(), rows[accountIndex].Id);
				Database.SaveResult refused = saves[1 - accountIndex];
				System.assertEquals(false, refused.isSuccess(), objectName);
				System.assertEquals(null, refused.getId());
				Database.Error failure = refused.getErrors()[0];
				System.assertEquals(StatusCode.CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, failure.getStatusCode());
				System.assertEquals('DML not allowed on ' + objectName, failure.getMessage());
				System.assertEquals(0, failure.getFields().size());
			}
		}
		System.assertEquals(4, [SELECT COUNT() FROM Account]);
	`
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/SetupPartialInsertTest.cls"),
		"@IsTest private class SetupPartialInsertTest { @IsTest static void probe() {"+body+"} }")
	index := loadTestIndex(t, root)

	t.Run("isTest", func(t *testing.T) {
		run := Run(index, Options{SelectedClasses: []string{"SetupPartialInsertTest"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("expected one test result: %+v", run.Summary())
		}
		if problem := run.Suites[0].Cases[0].Problem; problem != nil {
			t.Fatalf("mixed partial insert: %+v", problem)
		}
	})
	t.Run("anonymous", func(t *testing.T) {
		// Execute Anonymous disallows explicit SYSTEM_MODE.
		source := strings.Replace(body, ", AccessLevel.SYSTEM_MODE", "", 1)
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		org := orgFromIndex(index)
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
		if _, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) }); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSetupObjectPartialInsertRowGovernor(t *testing.T) {
	// The API 62 setup-object-partial-insert-governor captures charge both input rows.
	const api = "62.0"
	program, err := vm.CompileAnonymousWithOptions(`
		SObject setup = Schema.getGlobalDescribe().get('ChatterExtension').newSObject();
		Database.insert(new List<SObject>{new Account(Name = 'Governor probe'), setup}, false);
	`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = api
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "ChatterExtension")
	runner := newConformanceRunner(t, typesys.Index{}, conformanceRunnerOptions{Org: &org})
	machine := runner.newMachine()
	machine.SetToolingExecuteAnonymous(true)
	caps, _ := vm.LimitCapsForProfile("default")
	caps.DMLRows = 1
	machine.SetLimitCaps(caps)
	machine.SetLimitMode(vm.LimitModeStrict)

	result, err := machine.Execute(program)
	if result.Limits.DMLRows != 2 || result.Limits.DMLStatements != 1 {
		t.Errorf("governor charged %d rows and %d statements, want 2 rows and 1 statement",
			result.Limits.DMLRows, result.Limits.DMLStatements)
	}
	var limit *vm.RuntimeError
	if !errors.As(err, &limit) || limit.Type != "System.LimitException" {
		t.Fatalf("want a DML row limit exception, got %v", err)
	}
	if len(machine.Org.Objects["Account"].Records) != 0 {
		t.Fatal("Account persisted after exceeding the DML row limit")
	}
}

func TestSetupObjectPartialInsertRowGovernorWithCRUDDenial(t *testing.T) {
	const api = "67.0"
	program, err := vm.CompileAnonymousWithOptions(duplicateReaderSetup+`
		System.runAs(u) {
			Test.startTest();
			SObject setup = Schema.getGlobalDescribe().get('ChatterExtension').newSObject();
			List<Database.SaveResult> saves = Database.insert(new List<SObject>{
				new CapObj__c(Name = 'First', Optional__c = 'x'),
				new CapObj__c(Name = 'Second', Optional__c = 'y'),
				setup
			}, false, AccessLevel.USER_MODE);
			System.assertEquals(3, saves.size());
			for (Database.SaveResult save : saves) {
				System.assertEquals(false, save.isSuccess());
			}
		}
	`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, "testdata/conformance/admin_optional_field_api_matrix/project")
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	machine := runner.newMachine()
	machine.EnableTestContext()
	caps, _ := vm.LimitCapsForProfile("default")
	caps.DMLRows = 2
	machine.SetLimitCaps(caps)
	machine.SetLimitMode(vm.LimitModeStrict)

	result, err := machine.ExecuteInClass(program, "AdminProbe")
	if result.Limits.DMLRows != 3 || result.Limits.DMLStatements != 1 {
		t.Errorf("governor charged %d rows and %d statements, want 3 rows and 1 statement",
			result.Limits.DMLRows, result.Limits.DMLStatements)
	}
	var limit *vm.RuntimeError
	if !errors.As(err, &limit) || limit.Type != "System.LimitException" {
		t.Fatalf("want a DML row limit exception, got %v", err)
	}
}

func TestSetupObjectPartialInsertRowGovernorWithFieldDenial(t *testing.T) {
	const api = "67.0"
	const insert = `
		CapObj__c denied = new CapObj__c(Name = 'Permission denied', Required__c = 'required', Optional__c = 'inaccessible');
		SObject setup = Schema.getGlobalDescribe().get('ChatterExtension').newSObject();
		List<Database.SaveResult> saves = Database.insert(new List<SObject>{new Account(Name = 'Governor probe'), denied, setup}, false);
		System.assertEquals(3, saves.size());
		System.assert(saves[0].isSuccess());
		System.assertEquals(new List<String>{'Optional__c'}, saves[1].getErrors()[0].getFields());
		System.assertEquals('DML not allowed on ChatterExtension', saves[2].getErrors()[0].getMessage());
	`
	program, err := vm.CompileAnonymousWithOptions(insert, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, "testdata/conformance/admin_optional_field_api_matrix/project")
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})

	for _, test := range []struct {
		name         string
		rowCap       int
		statementCap int
		wantAccounts int
	}{
		{name: "row cap", rowCap: 2, statementCap: 2, wantAccounts: 0},
		{name: "statement cap", rowCap: 3, statementCap: 1, wantAccounts: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			machine := runner.newMachine()
			machine.EnableTestContext()
			caps, _ := vm.LimitCapsForProfile("default")
			caps.DMLRows = test.rowCap
			caps.DMLStatements = test.statementCap
			machine.SetLimitCaps(caps)
			machine.SetLimitMode(vm.LimitModeStrict)

			// Named Apex can construct the row even when its write is denied.
			result, err := machine.ExecuteInClass(program, "AdminProbe")
			if result.Limits.DMLRows != 3 || result.Limits.DMLStatements != 1 {
				t.Errorf("governor charged %d rows and %d statements, want 3 rows and 1 statement",
					result.Limits.DMLRows, result.Limits.DMLStatements)
			}
			if test.wantAccounts > 0 {
				if err != nil {
					t.Errorf("mixed insert under the statement cap: %v", err)
				}
			} else {
				var limit *vm.RuntimeError
				if !errors.As(err, &limit) || limit.Type != "System.LimitException" {
					t.Errorf("want a DML row limit exception, got %v", err)
				}
			}
			if got := len(machine.Org.Objects["Account"].Records); got != test.wantAccounts {
				t.Errorf("saved %d Accounts, want %d", got, test.wantAccounts)
			}
		})
	}
}
