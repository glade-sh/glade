package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Grid chunks 00, 09 and 11 capture generic and concrete USER_MODE and
// pre-start USER_MODE/SYSTEM_MODE. Chunks 06 and 10 cover in-window SYSTEM_MODE.
func TestVersionedAccountAsyncInsertNative(t *testing.T) {
	const invalidEntity = "Invalid entity type in input for this operation"
	const notAllowed = "Asynchronous DML not allowed on Account"
	for _, tc := range []struct {
		api, mode, element string
		inWindow           bool
		dml                int
		exception          string
	}{
		{"50.0", "USER_MODE", "SObject", true, 1, ""},
		{"50.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"51.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"52.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"53.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"54.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"55.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"56.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"57.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"58.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"59.0", "USER_MODE", "SObject", true, 1, ""},
		{"59.0", "SYSTEM_MODE", "SObject", true, 1, ""},
		{"60.0", "USER_MODE", "SObject", true, 0, invalidEntity},
		{"60.0", "SYSTEM_MODE", "SObject", true, 0, invalidEntity},
		{"64.0", "USER_MODE", "SObject", true, 0, invalidEntity},
		{"50.0", "USER_MODE", "Account", true, 1, ""},
		{"59.0", "USER_MODE", "Account", true, 1, ""},
		{"60.0", "USER_MODE", "Account", true, 0, ""},
		{"59.0", "SYSTEM_MODE", "Account", true, 1, notAllowed},
		{"60.0", "SYSTEM_MODE", "Account", true, 0, notAllowed},
		{"50.0", "USER_MODE", "SObject", false, 1, ""},
		{"59.0", "SYSTEM_MODE", "SObject", false, 1, ""},
		{"60.0", "USER_MODE", "SObject", false, 0, invalidEntity},
		{"60.0", "SYSTEM_MODE", "SObject", false, 0, invalidEntity},
	} {
		name := fmt.Sprintf("%s/%s/%s/inWindow=%t", tc.api, tc.mode, tc.element, tc.inWindow)
		t.Run(name, func(t *testing.T) {
			check := `System.assertEquals(1,results.size());System.assertEquals(false,results[0].isSuccess());System.assertEquals(null,results[0].getId());System.assertEquals(1,results[0].getErrors().size());Database.Error e=results[0].getErrors()[0];System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY',String.valueOf(e.getStatusCode()));System.assertEquals('Asynchronous DML not allowed on Account',e.getMessage());System.assertEquals(0,e.getFields().size());System.assertEquals(null,Database.getAsyncLocator(results[0]));`
			call := fmt.Sprintf(`results=Database.insertAsync(draft,new OwnedAsyncCallback(),AccessLevel.%s);`, tc.mode)
			if tc.exception != "" {
				call = fmt.Sprintf(`Boolean caught=false;try{%s}catch(TypeException e){caught=true;System.assertEquals('%s',e.getMessage());}System.assert(caught);`, call, tc.exception)
				check = `System.assertEquals(0,results.size());`
			}
			start, stop := "", ""
			if tc.inWindow {
				start = "Test.startTest();"
				stop = `Test.stopTest();System.assertEquals(0,OwnedAsyncCallback.calls);System.assertEquals(0,Limits.getDmlStatements());System.assertEquals(0,Limits.getDmlRows());`
			}
			body := fmt.Sprintf(`
List<SObject> draft=new List<%s>{new Account(Name='OwnedAsyncBoundary')};
List<Database.SaveResult> results=new List<Database.SaveResult>();
%s%s%s
System.assertEquals(null,draft[0].Id);
System.assertEquals(0,OwnedAsyncCallback.calls);
System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name='OwnedAsyncBoundary']);
System.assertEquals(%d,Limits.getDmlStatements());
System.assertEquals(%d,Limits.getDmlRows());
%s
return true;`, tc.element, start, call, check, tc.dml, tc.dml, stop)
			helper, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			callback, err := CompileAnonymous(`OwnedAsyncCallback.calls++;`)
			if err != nil {
				t.Fatal(err)
			}
			caller, err := CompileAnonymousWithOptions(`System.assertEquals(true,OwnedAsyncHelper.run());`, CompileOptions{APIVersion: "64.0"})
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			if tc.api < "59.0" {
				org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
			}
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "Account")
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			for _, class := range []Class{
				{Name: "OwnedAsyncCallback", APIVersion: tc.api, SuperClass: "DataSource.AsyncSaveCallback", StaticFields: map[string]Field{"calls": {Name: "calls", Type: "Integer", Static: true, Value: Int(0), InitialValue: Int(0)}}, Methods: map[string]Method{"processSave": {Name: "OwnedAsyncCallback.processSave", ClassName: "OwnedAsyncCallback", ReturnType: "void", APIVersion: tc.api, Params: []Param{{Name: "saved", Type: "Database.SaveResult"}}, Program: callback}}},
				{Name: "OwnedAsyncHelper", APIVersion: tc.api, Methods: map[string]Method{"run": {Name: "OwnedAsyncHelper.run", ClassName: "OwnedAsyncHelper", ReturnType: "Boolean", IsStatic: true, APIVersion: tc.api, Program: helper}}},
			} {
				if err := machine.RegisterClass(class); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := machine.Execute(caller); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Execute Anonymous controls are recorded in the async_callback_validation capture.
func TestAnonymousAccountAsyncInsertNativeConformance(t *testing.T) {
	const callbackSource = `OwnedAsyncCallback.calls++;`
	callback, err := CompileAnonymous(callbackSource)
	if err != nil {
		t.Fatal(err)
	}
	type observation struct {
		api, backing, mode, exception string
		dml                           int
	}
	cases := []observation{
		{"60.0", "SObject", "SYSTEM_MODE", "Cannot use SYSTEM_MODE access level in anonymous execution of Apex.", 0},
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		if major < 60 {
			cases = append(cases, observation{api, "SObject", "USER_MODE", "", 1}, observation{api, "Account", "USER_MODE", "", 1})
		} else {
			cases = append(cases,
				observation{api, "SObject", "USER_MODE", "Invalid entity type in input for this operation", 0},
				observation{api, "Account", "USER_MODE", "", 0},
			)
		}
	}
	for _, tc := range cases {
		t.Run(tc.api+"/"+tc.backing+"/"+tc.mode, func(t *testing.T) {
			check := `
System.assertEquals(1, saved.size());
System.assertEquals(false, saved[0].isSuccess());
System.assertEquals(null, saved[0].getId());
System.assertEquals(1, saved[0].getErrors().size());
Database.Error issue = saved[0].getErrors()[0];
System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(issue.getStatusCode()));
System.assertEquals('Asynchronous DML not allowed on Account', issue.getMessage());
System.assertEquals(0, issue.getFields().size());
System.assertEquals(null, Database.getAsyncLocator(saved[0]));
`
			if tc.exception != "" {
				kind := "TypeException"
				if tc.mode == "SYSTEM_MODE" {
					kind = "SecurityException"
				}
				check = fmt.Sprintf(`
} catch (%s issue) {
    System.assertEquals('%s', issue.getMessage());
}
System.assertEquals(false, returned);
`, kind, tc.exception)
			}
			call := fmt.Sprintf(`List<Database.SaveResult> saved = Database.insertAsync(draft, new OwnedAsyncCallback(), AccessLevel.%s);`, tc.mode)
			if tc.exception != "" {
				call = "Boolean returned = false; try { " + call + " returned = true;"
			}
			source := fmt.Sprintf(`
List<SObject> draft = new List<%s>{new Account(Name='AnonymousAsyncBoundary')};
%s
%s
System.assertEquals(null, draft[0].Id);
System.assertEquals(0, OwnedAsyncCallback.calls);
System.assertEquals(%d, Limits.getDmlStatements());
System.assertEquals(%d, Limits.getDmlRows());
System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='AnonymousAsyncBoundary']);
`, tc.backing, call, check, tc.dml, tc.dml)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := newFinanceOrderProbeVM(tc.api)
			machine.Org.Features = []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
			if err := machine.RegisterClass(Class{
				Name: "OwnedAsyncCallback", APIVersion: tc.api, SuperClass: "DataSource.AsyncSaveCallback",
				StaticFields: map[string]Field{"calls": {Name: "calls", Type: "Integer", Static: true, Value: Int(0), InitialValue: Int(0)}},
				Methods: map[string]Method{"processSave": {
					Name: "OwnedAsyncCallback.processSave", ClassName: "OwnedAsyncCallback", ReturnType: "void",
					APIVersion: tc.api, Params: []Param{{Name: "saved", Type: "Database.SaveResult"}}, Program: callback,
				}},
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
